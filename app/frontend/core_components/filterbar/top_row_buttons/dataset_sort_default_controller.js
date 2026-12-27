// dataset_sort_default_controller.js
// Loads and saves persistent sorting defaults for the shared dataset sort dropdown.
// Bridges route-permission state, the backend settings API, and the star and globe controls.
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

function normalizeChoice(choice) {
    return {
        configured: Boolean(choice?.configured),
        value: normalizeStoredDatasetSortValue(choice?.value),
    };
}

export function normalizeDatasetSortDefaultResponse(response) {
    const personal = response?.personal
        ? normalizeChoice(response.personal)
        : {
            configured: Boolean(response?.configured) && response?.scope === "user",
            value: response?.scope === "user" ? normalizeStoredDatasetSortValue(response?.value) : "",
        };
    const site = response?.site
        ? normalizeChoice(response.site)
        : {
            configured: Boolean(response?.configured) && response?.scope === "site",
            value: response?.scope === "site" ? normalizeStoredDatasetSortValue(response?.value) : "",
        };
    const configured = personal.configured || site.configured || Boolean(response?.configured);
    const value = personal.configured
        ? personal.value
        : (site.configured ? site.value : normalizeStoredDatasetSortValue(response?.value));
    const scope = personal.configured ? "user" : (site.configured ? "site" : (response?.scope || ""));
    return { configured, value, scope, personal, site };
}

export function isSavedDatasetSortDefault(optionValue, savedDefault) {
    if (!savedDefault?.configured) return false;
    return normalizeStoredDatasetSortValue(optionValue) === normalizeStoredDatasetSortValue(savedDefault.value);
}

function choiceMatches(optionValue, choice) {
    if (!choice?.configured) return false;
    return normalizeStoredDatasetSortValue(optionValue) === normalizeStoredDatasetSortValue(choice.value);
}

export function getDisplayedDatasetSortDefault(tableName) {
    return displayedDefaults.get(tableName) || normalizeDatasetSortDefaultResponse({ configured: false });
}

export function subscribeDatasetSortDefaultDisplay(tableName, listener) {
    if (!defaultDisplayListeners.has(tableName)) defaultDisplayListeners.set(tableName, new Set());
    defaultDisplayListeners.get(tableName).add(listener);
    return () => defaultDisplayListeners.get(tableName)?.delete(listener);
}

function publishDisplayedDatasetSortDefault(tableName, response) {
    const next = normalizeDatasetSortDefaultResponse(response);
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

function globeStateForOption(tableName, optionValue) {
    const saved = getDisplayedDatasetSortDefault(tableName);
    const isAdmin = hasRoutePermission(ADMIN_SAVE_ROUTE);
    const isDefault = choiceMatches(optionValue, saved.site);
    return {
        show: isAdmin || isDefault,
        interactive: isAdmin,
        isDefault,
    };
}

export function createDatasetSortDefaultAction(
    tableName,
    option,
    { refreshDefaultStars = null } = {}
) {
    if (option?.transient === true) {
        return createSortDefaultStarControl({ reservedOnly: true });
    }

    const saved = getDisplayedDatasetSortDefault(tableName);
    const globe = globeStateForOption(tableName, option.value);
    const cluster = createSortDefaultStarControl({
        isDefault: choiceMatches(option.value, saved.personal),
        interactive: true,
        showGlobe: globe.show,
        globeInteractive: globe.interactive,
        globeIsDefault: globe.isDefault,
        onActivate: () => {
            if (choiceMatches(option.value, getDisplayedDatasetSortDefault(tableName).personal)) {
                return unsetPersonalSortDefaultFromStar(tableName, refreshDefaultStars);
            }
            return savePersonalSortDefaultFromStar(tableName, option, refreshDefaultStars);
        },
        onGlobeActivate: () => {
            if (choiceMatches(option.value, getDisplayedDatasetSortDefault(tableName).site)) {
                return unsetSiteSortDefaultFromGlobe(tableName, refreshDefaultStars);
            }
            return saveSiteSortDefaultFromGlobe(tableName, option, refreshDefaultStars);
        },
    });
    cluster.sortDefaultGlobeActivate = () => {
        if (choiceMatches(option.value, getDisplayedDatasetSortDefault(tableName).site)) {
            return unsetSiteSortDefaultFromGlobe(tableName, refreshDefaultStars);
        }
        return saveSiteSortDefaultFromGlobe(tableName, option, refreshDefaultStars);
    };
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

async function publishAfterMutation(tableName, response, refreshDefaultStars) {
    defaultRequestCache.delete(tableName);
    const effective = await fetchDatasetSortDefault(tableName).catch(() => response);
    publishDisplayedDatasetSortDefault(tableName, effective);
    refreshDefaultStars?.();
}

async function savePersonalSortDefaultFromStar(tableName, option, refreshDefaultStars) {
    try {
        const response = await savePersonalDatasetSortDefault({
            dataset: tableName,
            value: option.value,
        });
        await publishAfterMutation(tableName, response, refreshDefaultStars);
        const optionLabel = option.label || t(option.langKey, option.value);
        const message = t("sort_default_saved_for_me", "Sorting was set as your default.").replace(/[.!?。！？]+$/u, "");
        showSuccessToast(`${message}: ${optionLabel}.`);
    } catch (error) {
        console.warn("dataset_sort_default_controller: save failed", error);
        showErrorToast(t("save_failed", "Saving failed."));
    }
}

async function unsetPersonalSortDefaultFromStar(tableName, refreshDefaultStars) {
    try {
        const response = await deletePersonalDatasetSortDefault({ dataset: tableName });
        await publishAfterMutation(tableName, response, refreshDefaultStars);
        showSuccessToast(t("sort_default_unset_for_me", "Sorting default was removed."));
    } catch (error) {
        console.warn("dataset_sort_default_controller: unset failed", error);
        showErrorToast(t("save_failed", "Saving failed."));
    }
}

async function saveSiteSortDefaultFromGlobe(tableName, option, refreshDefaultStars) {
    try {
        const response = await saveDatasetSortDefault({
            dataset: tableName,
            value: option.value,
            scope: "site",
        });
        await publishAfterMutation(tableName, response, refreshDefaultStars);
        const optionLabel = option.label || t(option.langKey, option.value);
        const message = t("sort_default_saved_for_everyone", "Sorting was set as the default for everyone.").replace(/[.!?。！？]+$/u, "");
        showSuccessToast(`${message}: ${optionLabel}.`);
    } catch (error) {
        console.warn("dataset_sort_default_controller: site save failed", error);
        showErrorToast(t("save_failed", "Saving failed."));
    }
}

async function unsetSiteSortDefaultFromGlobe(tableName, refreshDefaultStars) {
    try {
        const response = await deleteDatasetSortDefault({ dataset: tableName, scope: "site" });
        await publishAfterMutation(tableName, response, refreshDefaultStars);
        showSuccessToast(t("sort_default_unset_for_everyone", "Sorting default was removed for everyone."));
    } catch (error) {
        console.warn("dataset_sort_default_controller: site unset failed", error);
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
        markSortDefaultStarControl(
            cluster,
            choiceMatches(optionValue, saved.personal),
            globeStateForOption(tableName, optionValue),
        );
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
        if (!response?.configured && !normalizeDatasetSortDefaultResponse(response).configured) return;
        // A late settings response must not overwrite a choice made while it loaded.
        if (getUnifiedTableState(tableName).sortSelectionExplicit) return;
        const latestParams = getParams(tableName);
        if (latestParams.sort_column && latestParams.sort_order) return;
        const responseValue = normalizeDatasetSortDefaultResponse(response).value;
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
