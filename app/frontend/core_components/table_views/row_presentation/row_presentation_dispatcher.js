// Resolves ordinary row openings against the target dataset's authorized settings.
// A configured presentation is never used to grant permission or substitute another row.
import { datasetAppearanceState } from "../dataset_appearance_state.js";
import { fetchDatasetData } from "../../endpoints/endpoint_data_fetcher.js";
import { ARTICLE_PRESENTATIONS } from "../../../shared/article_presentations/contract_reader.js";
import { showArticleViewAccessDenied } from "../card_view/article_view_access.js";
import {
    beginRowPresentationRequest, canChooseRowPresentation, DEFAULT_ROW_PRESENTATION,
    listPermittedRowPresentations, readRowOpeningChoice, showRowPresentationFailed,
} from "./row_presentation_choice.js";
import { showRowNotFoundToast } from "./row_not_found_notice.js";

// Full IFAV shares Article's projection. Page-only readers use their own route.
const ROW_PROJECTIONS = ARTICLE_PRESENTATIONS.map(({ key }) => key)
    .filter(key => ARTICLE_PRESENTATIONS.some(({ projection_view_key }) => projection_view_key === key));

/** The projection route a reader may ask for, in the contract's order; undefined when none is. */
const readableProjection = keys => ROW_PROJECTIONS.find(key => keys.includes(key));

const outcome = status => ({ status, viewKey: null, source: null });

// A successful answer without the row: removed, expired or never existed (the
// server answers such an address with 404). Not a loading failure.
const lacksRow = (response, rowId) => !response.data?.some(item => String(item.id) === String(rowId));

/**
 * An address decided without a lookup (it names its view, or the defaults are
 * already known) still has to name a row that exists. Only an answered lookup
 * without the row says not_found; any other outcome leaves the decision to the opener.
 */
async function confirmAddressedRow(tableName, rowId, decision, projection, isCurrent) {
    try {
        const response = await fetchDatasetData({
            dataset_name: tableName, view_key: projection, row_count: 0,
            filters: { id: rowId, limit: 1 }, callerName: "rowAddressCheck",
        });
        if (!isCurrent()) return outcome("stale");
        if (response?.error || !Array.isArray(response?.data)) return decision;
        return lacksRow(response, rowId) ? outcome("not_found") : decision;
    } catch (error) {
        return !isCurrent() || error?.name === "AbortError" ? outcome("stale") : decision;
    }
}

/**
 * Read an authorized appearance snapshot on cold direct links and foreign-dataset links.
 * verifyRow (row addresses: a landing, Back/Forward) also confirms a row whose
 * presentation was decided without a lookup, so a missing one answers not_found.
 */
export async function resolveRowOpening(tableName, { rowId = null, viewKey = null, useTabChoice = true, isCurrent = () => true,
    permitted: targetGrants = null, verifyRow = false } = {}) {
    if (!isCurrent()) return outcome("stale");
    // A target-specific grant can narrow the viewer's grants, including after a cold read.
    const allowed = () => listPermittedRowPresentations(tableName).filter(key => !targetGrants || targetGrants.includes(key));
    const choose = () => readRowOpeningChoice(tableName, { viewKey, useTabChoice, permitted: allowed() });
    const decision = choose();
    if (decision.status === "resolved" && verifyRow && rowId != null) {
        const projection = readableProjection(allowed());
        return projection ? confirmAddressedRow(tableName, rowId, decision, projection, isCurrent) : decision;
    }
    if (decision.status !== "pending") return decision;

    const token = datasetAppearanceState.capture(tableName);
    const permitted = allowed();
    const projection = readableProjection(permitted);
    if (!projection) return outcome("denied");
    try {
        const response = await fetchDatasetData({
            dataset_name: tableName, view_key: projection, row_count: 0,
            filters: rowId == null ? { limit: 1 } : { id: rowId, limit: 1 }, callerName: "rowOpeningDefaults",
        });
        if (!isCurrent() || !datasetAppearanceState.isCurrent(token)) return outcome("stale");
        if (response?.error || !response?.dataset_appearance || (rowId != null && !Array.isArray(response.data))) {
            return outcome("failed");
        }
        if (rowId != null && lacksRow(response, rowId)) return outcome("not_found");
        if (!datasetAppearanceState.accept(tableName, response.dataset_appearance, { token, isCurrent })) {
            // A newer authorized response can legitimately win the race.
            if (!isCurrent() || !datasetAppearanceState.isCurrent(token)) return outcome("stale");
        }
        const resolved = choose();
        return resolved.status === "pending" ? outcome("failed") : resolved;
    } catch (error) {
        return outcome(!isCurrent() || error?.name === "AbortError" ? "stale" : "failed");
    }
}

/**
 * Dispatch the exact row. Explicit links never write a tab preference.
 * `openBlocks` (a card's details: ["details"]) start open in an image-first
 * opening only; the classic Article keeps the dataset's own defaults.
 */
export async function openDefaultRowPresentation(rowItem, tableName, selectedCard = null, {
    viewKey = null, isCurrent: callerIsCurrent = () => true, restoringHistory = false, openClassic = null, search,
    openBlocks,
} = {}) {
    if (rowItem?.id == null || !tableName) return outcome("failed");
    const ticket = beginRowPresentationRequest(tableName);
    const isCurrent = () => ticket() && callerIsCurrent();
    const decision = await resolveRowOpening(tableName, { viewKey, rowId: rowItem.id, isCurrent });
    if (!isCurrent()) return outcome("stale");
    if (decision.status === "denied") showArticleViewAccessDenied();
    if (decision.status === "failed") showRowPresentationFailed();
    if (decision.status === "not_found") showRowNotFoundToast();
    if (decision.status !== "resolved") return decision;
    try {
        if (decision.viewKey === DEFAULT_ROW_PRESENTATION) {
            const open = openClassic || (await import("../card_view/row_article_opener.js")).openRowArticleView;
            if (!isCurrent()) return outcome("stale");
            if (!canChooseRowPresentation(tableName, decision.viewKey)) {
                showArticleViewAccessDenied();
                return outcome("denied");
            }
            await open(rowItem, tableName, selectedCard, { isCurrent, withOwnAddressWrite: ticket.withOwnAddressWrite,
                isLatestRequest: () => ticket.isLatestRequest() && callerIsCurrent() });
            return { ...decision, status: "dispatched" }; // Classic owns its final navigation outcome.
        }
        const { openImageFirstView } = await import("../card_view/image_first_view_opener.js");
        if (!isCurrent()) return outcome("stale");
        let status = "cancelled";
        const opened = await openImageFirstView({
            tableName, rowItem: { id: rowItem.id }, selectedCard, presentationChoice: true,
            viewKey: decision.viewKey, isCurrent, restoringHistory, search, openBlocks,
            onAccessDenied: () => { status = "denied"; },
            // The opener's fresh read no longer returns the row: it vanished after the
            // list was drawn, so the reader hears that it was not found.
            onRowUnavailable: () => { status = "not_found"; },
            onRowLoadFailed: () => { status = "failed"; },
        });
        if (opened) return { ...decision, status: "opened" };
        if (!isCurrent()) return outcome("stale");
        if (status === "not_found") showRowNotFoundToast();
        else if (status === "failed") showRowPresentationFailed();
        return outcome(status);
    } catch (error) {
        if (!isCurrent() || error?.name === "AbortError") return outcome("stale");
        showRowPresentationFailed();
        return outcome("failed");
    }
}
