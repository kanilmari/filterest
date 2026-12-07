// top_row_builder.js
// Builds the filter bar's top-row action controls for dataset views.
// Bridges add-row, sorting, permissions, and URL/filter state controls into one toolbar area.
// Exists to keep the filter bar's primary actions assembled consistently across datasets.

import { createAddRowButton } from "../../general_tables/gt_toolbar/toolbar_button_creator.js";
import { appendAdminFeatures } from "../../admin_tools/admin_button_builder.js";
import {
    datasetSearchLocationState,
    datasetSearchState,
} from "../text_search/create_text_search_panel.js";
import { createSortDropdown } from "./sort_dropdown_builder.js";
import { emitDatasetSortSelection } from "./sort_sync_state.js";
import {
    getUnifiedTableState,
    setUnifiedTableState,
    refreshTableUnified,
} from "../../general_tables/gt_1_row_crud/gt_1_2_row_read/table_refresh_unified.js";
import {
    getParams,
    setParams,
    updateURL,
} from "../../navigation/nav_engine/query_params.js";
import { clearOpenedFilters } from "../filterbar_engine/filterbar_state_saver.js";
import { hasDatasetPermission } from "../../route_permission_checker.js";
import { buildFilterbarDisclosureSection } from "../filterbar_section_heading_builder.js";
import { show_filterbar_search_basic_controls_section } from "../../../ui_config.js";

import { resolveSortSelection } from "./sort_sync_state_helpers.js";
import { ongoingSearchResults } from "../text_search/dataset_search_executor.js";
import { TAB_ONLY_KEY_PREFIXES } from "../../state_stores/browser_data_policy.js";
import { writeTabSessionValue } from "../../state_stores/tab_session_storage.js";

/** Reset query filters while preserving the chosen ordinary ordering, the view and the address's language. */
export function clearAllFilters(tableName, filterBar) {
    const state = getUnifiedTableState(tableName);
    const oldParams = getParams(tableName);
    const selection = resolveSortSelection({ ...oldParams, search: "" }, state);
    const [column, direction] = selection.split(":");
    // The language an address names is the page's, not a filter: clearing the filters keeps it.
    const params = { ...(oldParams.lang ? { lang: oldParams.lang } : {}), sort_column: column, sort_order: direction };
    if (oldParams.view) params.view = oldParams.view;
    ongoingSearchResults[tableName]?.abortController?.abort();
    ongoingSearchResults[tableName] = null;
    setUnifiedTableState(tableName, {
        sort: { column, direction },
        filters: {},
        offset: 0,
    });
    clearOpenedFilters(tableName);
    datasetSearchState.set(tableName, "", "clear-all-filters");
    datasetSearchLocationState.set(tableName, false, "clear-all-filters");
    writeTabSessionValue(`${TAB_ONLY_KEY_PREFIXES.searchDraft}${tableName}`, "");
    writeTabSessionValue(`${TAB_ONLY_KEY_PREFIXES.searchLocationChoice}${tableName}`, "false");
    setParams(tableName, params);
    updateURL(tableName, params);
    emitDatasetSortSelection(tableName, selection);
    filterBar?.querySelectorAll("input, select").forEach((el) => {
        if (el.closest(".sort-dropdown-wrapper")) return;
        if (el.type === "checkbox" || el.type === "radio") {
            el.checked = false;
        } else {
            el.value = "";
        }
    });
    refreshTableUnified(tableName, { skipUrlParams: true });
}

/* ===========================================================
 *  UI‑rakentajat pieninä funktioina
 * =========================================================*/

/**
 * Luo tai hakee table-kohtaisen pääcontainerin.
 */
export function ensureTableContainers(tableName) {
    let tablePartsContainer = document.getElementById(
        `${tableName}_tab_parts_container`
    );
    if (!tablePartsContainer) {
        tablePartsContainer = document.createElement("div");
        tablePartsContainer.id = `${tableName}_tab_parts_container`;
        document.body.appendChild(tablePartsContainer);
    }
    return tablePartsContainer;
}

/**
 * Holds a filterbar section's place in the compact panel until rights resolve.
 * Between unknown dataset permissions and the later labeled disclosure section.
 * Exists so unauthorized tool headings never enter the document, even for a frame.
 */
function createPermissionPendingFilterbarSectionMount(sectionKey) {
    const mount = document.createElement("div");
    mount.hidden = true;
    mount.setAttribute("aria-hidden", "true");
    mount.dataset.filterbarSectionKey = sectionKey;
    mount.dataset.filterbarSectionPending = "true";
    return mount;
}

function sectionHasInteractiveControls(container) {
    return container.querySelectorAll("button, a, select, input").length > 0;
}

function replacePendingSectionMount(mount, section) {
    if (!(mount instanceof HTMLElement) || !mount.isConnected) {
        section?.destroy?.();
        return null;
    }
    mount.replaceWith(section);
    return section;
}

function discardPendingSectionMount(mount) {
    if (mount instanceof HTMLElement) {
        mount.remove();
    }
}

/**
 * Builds the permission-gated Tools and Views disclosures only after rights resolve.
 * Between dataset permission checks and the compact filterbar section list.
 * Exists so guests never paint Add & manage content or View content as… labels.
 */
async function mountPermissionedFilterbarSections({
    tableUID,
    tableName,
    currentView,
    columns,
    dataTypes,
    toolsMount,
    viewsMount,
    isDestroyed,
    onSectionMounted,
}) {
    const actionContent = document.createElement("div");
    actionContent.classList.add(
        "dataset-filter-primary-actions",
        "dataset-filter-primary-actions--tools"
    );
    const adminButtonsContainer = document.createElement("div");
    adminButtonsContainer.classList.add("dataset-filter-management-buttons");
    actionContent.appendChild(adminButtonsContainer);

    const viewContent = document.createElement("div");
    viewContent.classList.add("dataset-filter-secondary-row");
    const viewSelectorContainer = document.createElement("div");
    viewContent.appendChild(viewSelectorContainer);

    const [canAdd] = await Promise.all([
        hasDatasetPermission("/api/add-row-multipart", tableName),
        appendAdminFeatures(
            tableName,
            adminButtonsContainer,
            viewSelectorContainer,
            currentView,
            { columns, dataTypes }
        ),
    ]);

    if (isDestroyed()) {
        discardPendingSectionMount(toolsMount);
        discardPendingSectionMount(viewsMount);
        onSectionMounted?.({ actionRow: null, viewRow: null });
        return { actionRow: null, viewRow: null };
    }

    if (canAdd) {
        actionContent.insertBefore(
            createAddRowButton(tableUID, tableName),
            adminButtonsContainer
        );
    }
    if (adminButtonsContainer.children.length === 0) {
        adminButtonsContainer.remove();
    }

    let actionRow = null;
    if (sectionHasInteractiveControls(actionContent)) {
        actionRow = buildFilterbarDisclosureSection({
            iconPath: "/frontend/icons/general/table-tools-icon.svg",
            iconClassName: "filterbar-section-heading-icon--tools",
            langKey: "filterbar_add_manage_content",
            fallbackText: "Add & manage content",
            contentElement: actionContent,
            sectionClassNames: ["dataset-filter-tools-section"],
            startOpen: false,
        });
        actionRow.dataset.filterbarSectionKey = "tools";
        actionRow = replacePendingSectionMount(toolsMount, actionRow);
    } else {
        discardPendingSectionMount(toolsMount);
    }

    let viewRow = null;
    if (viewSelectorContainer.children.length > 0) {
        viewRow = buildFilterbarDisclosureSection({
            iconPath: "/frontend/icons/general/view-palette-icon.svg",
            iconClassName: "view-selector-heading-icon",
            langKey: "filterbar_view_content_as",
            fallbackText: "View content as…",
            contentElement: viewContent,
            sectionClassNames: ["dataset-filter-views-section"],
            startOpen: false,
        });
        viewRow.dataset.filterbarSectionKey = "views";
        viewRow = replacePendingSectionMount(viewsMount, viewRow);
    } else {
        discardPendingSectionMount(viewsMount);
    }

    onSectionMounted?.({ actionRow, viewRow });
    return { actionRow, viewRow };
}

/**
 * Luo top_row‑elementin, joka sisältää:
 *  1) peruskäyttäjän napit
 *  2) (valinnaisesti) admin-napit ja näkymävalitsimen
 */
export function buildTopRow(
    tableUID,
    tableName,
    currentView,
    columns,
    dataTypes,
    filterBar
) {
    const existing = document.getElementById(`${tableUID}_filterBar_top_row`);
    if (existing) return existing; // luotu jo aiemmin

    const topRow = document.createElement("div");
    topRow.id = `${tableUID}_filterBar_top_row`;
    topRow.classList.add("dataset-filter-top-grid");

    let destroyed = false;
    let sortDropdown = null;
    let sortSearchRow = null;
    let actionRow = null;
    let viewRow = null;
    if (show_filterbar_search_basic_controls_section) {
        /* ---------- Rivi 1: Sort by (left) + Reset search (right) ---------- */
        const sortSearchContent = document.createElement("div");
        sortSearchContent.classList.add("dataset-filter-primary-actions");
        sortSearchContent.classList.add("dataset-filter-primary-actions--query");
        sortSearchContent.classList.add("dataset-filter-row-spread");

        const resetSearchBtn = document.createElement("button");
        resetSearchBtn.classList.add("reset-search-button");
        resetSearchBtn.classList.add("fw-btn");
        resetSearchBtn.dataset.testid = "btn-reset-search";
        resetSearchBtn.dataset.langKey = "reset_search";
        resetSearchBtn.textContent = "Reset search";
        resetSearchBtn.addEventListener("click", () =>
            clearAllFilters(tableName, filterBar)
        );

        sortDropdown = createSortDropdown(tableName, columns, dataTypes);

        sortSearchContent.appendChild(sortDropdown);
        sortSearchContent.appendChild(resetSearchBtn);
        sortSearchRow = buildFilterbarDisclosureSection({
            iconPath: "/frontend/icons/general/dataset-search-icon.svg",
            iconClassName: "filterbar-section-heading-icon--search-controls",
            langKey: "search_and_basic_controls",
            fallbackText: "Haku ja perustoiminnot",
            contentElement: sortSearchContent,
            sectionClassNames: ["dataset-filter-query-section"],
            startOpen: false,
        });
        sortSearchRow.dataset.filterbarSectionKey = "search_controls";
        topRow.appendChild(sortSearchRow);
    }

    const toolsMount = createPermissionPendingFilterbarSectionMount("tools");
    const viewsMount = createPermissionPendingFilterbarSectionMount("views");
    topRow.append(toolsMount, viewsMount);

    const ready = mountPermissionedFilterbarSections({
        tableUID,
        tableName,
        currentView,
        columns,
        dataTypes,
        toolsMount,
        viewsMount,
        isDestroyed: () => destroyed,
        onSectionMounted(mounted) {
            actionRow = mounted.actionRow;
            viewRow = mounted.viewRow;
        },
    }).catch((err) => {
        discardPendingSectionMount(toolsMount);
        discardPendingSectionMount(viewsMount);
        console.warn("filterbar permissioned sections failed to mount", err);
        return { actionRow: null, viewRow: null };
    });

    topRow.ready = ready;
    topRow.destroy = () => {
        destroyed = true;
        sortDropdown?.destroy?.();
        sortSearchRow?.destroy?.();
        actionRow?.destroy?.();
        viewRow?.destroy?.();
        discardPendingSectionMount(toolsMount);
        discardPendingSectionMount(viewsMount);
    };

    return topRow;
}
