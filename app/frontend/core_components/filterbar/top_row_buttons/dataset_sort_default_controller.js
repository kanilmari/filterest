// dataset_sort_default_controller.js
// Loads and saves persistent sorting defaults for the shared dataset sort dropdown.
// Bridges route-permission state, the backend settings API, modal scope choice, and sort controls.
// Exists so hero and filterbar controls share one behavior and one database-backed source of truth.

import { endpoint_router } from "../../endpoints/endpoint_router.js";
import {
    deleteDatasetSortDefault,
    deletePersonalDatasetSortDefault,
    saveDatasetSortDefault,
    savePersonalDatasetSortDefault,
} from "../../endpoints/stable_endpoint_router.js";
import { getTranslationForKey } from "../../lang/translation_handler.js";
import { getUnifiedTableState } from "../../state_stores/table_state_store.js";
import { getParams } from "../../navigation/nav_engine/query_params.js";
import { ensureHistoryEntryId, HISTORY_ENTRY_ID } from "../../navigation/nav_engine/history_entry_state.js";
import { imageFirstViewOwnsEntry } from "../../navigation/nav_engine/image_first_view_history.js";
import { postponeUntilDatasetOwnsAddress } from "../../navigation/nav_engine/dataset_address_writer.js";
import { hasRoutePermission } from "../../route_permission_checker.js";
import { fetchCurrentUserProfile } from "../../user_tools/current_user_profile_fetcher.js";
import { showErrorToast, showSuccessToast } from "../../../reusable_components/notifications/toast_notification_printer.js";
import { showSortDefaultScopeModal } from "./sort_default_scope_modal_builder.js";
import { NEWEST_SORT_COLUMN } from "./sort_dropdown_builder_helpers.js";
import {
    createSortDefaultStarControl,
    markSortDefaultStarControl,
} from "./sort_default_star_builder.js";

const ADMIN_SAVE_ROUTE = "/api/admin/dataset-sort-default";
const attemptedDefaultApplications = new Map();
const defaultRequestCache = new Map();
const displayedDefaults = new Map();
const defaultDisplayListeners = new Map();
const t = (key, fallback) => getTranslationForKey(key, { fallback }) || fallback;

export function normalizeStoredDatasetSortValue(value) {
    const normalized = String(value || "").trim();
    const match = normalized.match(/^created:(ASC|DESC)$/i);
    if (!match) return normalized;
    return `${NEWEST_SORT_COLUMN}:${match[1].toUpperCase()}`;
}

export function isSavedDatasetSortDefault(optionValue, savedDefault) {
    if (!savedDefault?.configured) return false;
    return normalizeStoredDatasetSortValue(optionValue) === normalizeStoredDatasetSortValue(savedDefault.value);
}

export function getDisplayedDatasetSortDefault(tableName) {
    return displayedDefaults.get(tableName) || { configured: false, value: "" };
}

export function subscribeDatasetSortDefaultDisplay(tableName, listener) {
    if (!defaultDisplayListeners.has(tableName)) defaultDisplayListeners.set(tableName, new Set());
    defaultDisplayListeners.get(tableName).add(listener);
    return () => defaultDisplayListeners.get(tableName)?.delete(listener);
}

function publishDisplayedDatasetSortDefault(tableName, response) {
    const next = {
        configured: Boolean(response?.configured),
        value: normalizeStoredDatasetSortValue(response?.value),
        scope: response?.scope || "",
    };
    displayedDefaults.set(tableName, next);
    defaultDisplayListeners.get(tableName)?.forEach((listener) => listener(next));
}

async function viewerMaySetSortDefault() {
    if (hasRoutePermission(ADMIN_SAVE_ROUTE)) return true;
    try {
        const profile = await fetchCurrentUserProfile();
        return Number(profile?.user_id) > 1;
    } catch {
        return false;
    }
}

export function createDatasetSortDefaultAction(
    tableName,
    option,
    { refreshDefaultStars = null } = {}
) {
    if (option?.transient === true) {
        return createSortDefaultStarControl({ reservedOnly: true });
    }

    const cluster = createSortDefaultStarControl({
        isDefault: isSavedDatasetSortDefault(option.value, getDisplayedDatasetSortDefault(tableName)),
        interactive: true,
        onActivate: () => {
            if (isSavedDatasetSortDefault(option.value, getDisplayedDatasetSortDefault(tableName))) {
                return unsetSortDefaultFromStar(tableName, refreshDefaultStars);
            }
            return saveSortDefaultFromStar(tableName, option, refreshDefaultStars);
        },
    });
    cluster.hidden = !hasRoutePermission(ADMIN_SAVE_ROUTE);
    if (cluster.hidden) {
        void viewerMaySetSortDefault().then((allowed) => {
            if (allowed) {
                cluster.hidden = false;
            } else {
                cluster.remove();
            }
        });
    }
    return cluster;
}

async function saveSortDefaultFromStar(tableName, option, refreshDefaultStars) {
    const canChooseSiteScope = hasRoutePermission(ADMIN_SAVE_ROUTE);
    let scope = "user";
    if (canChooseSiteScope) {
        scope = await showSortDefaultScopeModal();
        if (!scope) return;
    }

    try {
        const response = canChooseSiteScope
            ? await saveDatasetSortDefault({
                dataset: tableName,
                value: option.value,
                scope,
            })
            : await savePersonalDatasetSortDefault({
                dataset: tableName,
                value: option.value,
            });
        defaultRequestCache.delete(tableName);
        const effective = await fetchDatasetSortDefault(tableName).catch(() => response);
        publishDisplayedDatasetSortDefault(tableName, effective);
        refreshDefaultStars?.();

        const scopeMessage = scope === "site"
            ? t("sort_default_saved_for_everyone", "Sorting was set as the default for everyone.")
            : t("sort_default_saved_for_me", "Sorting was set as your default.");
        const optionLabel = option.label || t(option.langKey, option.value);
        const normalizedScopeMessage = scopeMessage.replace(/[.!?。！？]+$/u, "");
        showSuccessToast(`${normalizedScopeMessage}: ${optionLabel}.`);
    } catch (error) {
        console.warn("dataset_sort_default_controller: save failed", error);
        showErrorToast(t("save_failed", "Saving failed."));
    }
}

async function unsetSortDefaultFromStar(tableName, refreshDefaultStars) {
    const saved = getDisplayedDatasetSortDefault(tableName);
    const canChooseSiteScope = hasRoutePermission(ADMIN_SAVE_ROUTE);
    const scope = saved.scope === "site" ? "site" : "user";
    try {
        const response = canChooseSiteScope
            ? await deleteDatasetSortDefault({ dataset: tableName, scope })
            : await deletePersonalDatasetSortDefault({ dataset: tableName });
        defaultRequestCache.delete(tableName);
        const effective = await fetchDatasetSortDefault(tableName).catch(() => response);
        publishDisplayedDatasetSortDefault(tableName, effective);
        refreshDefaultStars?.();
        const message = scope === "site"
            ? t("sort_default_unset_for_everyone", "Sorting default was removed for everyone.")
            : t("sort_default_unset_for_me", "Sorting default was removed.");
        showSuccessToast(message);
    } catch (error) {
        console.warn("dataset_sort_default_controller: unset failed", error);
        showErrorToast(t("save_failed", "Saving failed."));
    }
}

export function refreshVisibleSortDefaultStars(listRoot, tableName) {
    if (!(listRoot instanceof HTMLElement)) return;
    const saved = getDisplayedDatasetSortDefault(tableName);
    listRoot.querySelectorAll(".vdw-option").forEach((row) => {
        const cluster = row.querySelector(".sort-default-controls");
        if (!cluster) return;
        const optionValue = row.dataset.sortOptionValue;
        markSortDefaultStarControl(cluster, isSavedDatasetSortDefault(optionValue, saved));
    });
}

/** Share the saved-sort request while applying it once in the current history entry. */
export async function applyDatasetSortDefault(tableName, dropdown, availableValues) {
    const params = getParams(tableName);
    const requestedEntryId = ensureHistoryEntryId();
    if (!attemptedDefaultApplications.has(tableName)) {
        attemptedDefaultApplications.set(tableName, { lastEntryId: null, entries: new Map() });
    }
    const applications = attemptedDefaultApplications.get(tableName);
    const previousApplication = applications.entries.get(requestedEntryId);
    // Same-entry controls share an attempt. Rebuilding after Back replaces a
    // pending control, while a retained control can still consume its own answer.
    if (previousApplication
        && (previousApplication.completed || applications.lastEntryId === requestedEntryId)) return;
    const application = { completed: false };
    applications.entries.set(requestedEntryId, application);
    applications.lastEntryId = requestedEntryId;
    const ownsApplication = () => applications.entries.get(requestedEntryId) === application;
    const isCurrentApplication = () => ownsApplication()
        && history.state?.[HISTORY_ENTRY_ID] === requestedEntryId;
    const inheritedRequest = defaultRequestCache.has(tableName);

    try {
        const response = await fetchDatasetSortDefault(tableName).catch((error) => {
            // A reopened control gets one fresh attempt if the request it
            // inherited fails. Departed controls cannot start that retry.
            if (!inheritedRequest || !isCurrentApplication()) throw error;
            return fetchDatasetSortDefault(tableName);
        });
        publishDisplayedDatasetSortDefault(tableName, response);
        if (params.sort_column && params.sort_order) return;
        // The dropdown's change handler writes the dataset address. Its async
        // default must not replace an entry the person has since navigated to,
        // even if both entries have the same URL. Startup replaceState keeps
        // this identity. The application object also rejects an obsolete control
        // when Back restores its entry and a rebuilt control now owns the answer.
        if (!isCurrentApplication()) return;
        // An image-first article owns this entry. The saved default is the list's
        // own choice: applying it writes the list's address and reloads the rows,
        // so it waits until the list has settled on this entry again. The attempt
        // is not counted meanwhile, so that later run, or a rebuilt control, can
        // still apply it.
        if (imageFirstViewOwnsEntry()) {
            applications.entries.delete(requestedEntryId);
            postponeUntilDatasetOwnsAddress(tableName,
                () => void applyDatasetSortDefault(tableName, dropdown, availableValues));
            return;
        }
        application.completed = true;
        if (!response?.configured) return;
        // A late settings response must not overwrite a choice made while it loaded.
        if (getUnifiedTableState(tableName).sortSelectionExplicit) return;
        const latestParams = getParams(tableName);
        if (latestParams.sort_column && latestParams.sort_order) return;
        const responseValue = normalizeStoredDatasetSortValue(response.value);
        if (!responseValue && !String(latestParams.search || "").trim()) return;
        if (!availableValues.has(responseValue)) return;
        dropdown.setValue(responseValue, true);
    } catch (error) {
        if (ownsApplication()) applications.entries.delete(requestedEntryId);
        console.warn("dataset_sort_default_controller: load failed", error);
    } finally {
        // An old waiter must never release a reopened entry's once-only claim.
        if (ownsApplication() && history.state?.[HISTORY_ENTRY_ID] !== requestedEntryId) {
            applications.entries.delete(requestedEntryId);
        }
    }
}

function fetchDatasetSortDefault(tableName) {
    if (!defaultRequestCache.has(tableName)) {
        const request = endpoint_router("getDatasetSortDefault", {
            url_params: `?dataset=${encodeURIComponent(tableName)}`,
            suppressAuthRedirect: true,
        }).catch((error) => {
            // Keep successful answers cached, but let a failed load recover.
            // A concurrent save may already have replaced this cached request.
            if (defaultRequestCache.get(tableName) === request) defaultRequestCache.delete(tableName);
            throw error;
        });
        defaultRequestCache.set(tableName, request);
    }
    return defaultRequestCache.get(tableName);
}
