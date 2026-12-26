// filterbar_visibility_handler.js
// Controls filter bar visibility state across breakpoints and overlay modes.
// Bridges viewport width, local storage state, and overlay helpers with filter bar rendering.
// Exists to keep responsive filter bar open/close behavior consistent across dataset views.

import { ensureFilterOverlay, updateOverlayState } from "../../../reusable_components/dark_overlay/drawer_backdrop.js";
import { FILTERBAR_OVERLAY_BREAKPOINT_PX } from "../../../ui_config.js";
import { updateShowMenuButtonPosition } from "../../navigation/menu_button/navbar_visibility_handler.js";
import { getAllSpecs } from "../../state_stores/table_specs_reader.js";
import {
    buildLegacyVisibilityKey,
    buildVisibilityKey,
    parseStoredVisibility,
    resolveInitialVisibility,
} from "./filterbar_visibility_handler_helpers.js";

// Kynnysarvo, jonka alapuolella compact filterbar siirtyy overlay-käyttäytymiseen.
// Arvo pidetään tarkoituksella hieman 1280px-laptop-aluetta kapeampana, jotta
// oikea rail pysyy vielä selkeänä ja vakaana tavallisissa "narrow desktop" -leveyksissä.
export const FILTERBAR_BREAKPOINT_PX = FILTERBAR_OVERLAY_BREAKPOINT_PX;

export function getVisibilityKey(tableName) {
    return buildVisibilityKey(tableName);
}

export function getStoredVisibility(tableName) {
    const key = getVisibilityKey(tableName);
    let stored = localStorage.getItem(key);
    if (stored === null) {
        const legacyKey = buildLegacyVisibilityKey(
            tableName,
            window.innerWidth >= FILTERBAR_BREAKPOINT_PX
        );
        stored = localStorage.getItem(legacyKey);
        if (stored !== null) {
            localStorage.setItem(key, stored);
        }
    }
    return parseStoredVisibility(stored);
}

export function setStoredVisibility(tableName, isVisible) {
    const key = getVisibilityKey(tableName);
    localStorage.setItem(key, isVisible.toString());
}

export function resolveFilterBarElement(tableName) {
    return (
        document.getElementById(`${tableName}_filterBar_panel`) ||
        document.getElementById(`${tableName}_filterBar`)
    );
}

export function isFilterBarElementVisible(filterBarElement) {
    if (!filterBarElement) return false;
    if (filterBarElement.classList.contains("filterbar-panel")) {
        return !filterBarElement.classList.contains("filterbar-panel--hidden");
    }
    return !filterBarElement.classList.contains("hidden");
}

export { ensureFilterOverlay, updateOverlayState };

/* ===========================================================
 *  Näytä/piilota dataset-filter-panel
 * =========================================================*/
export function setFilterBarVisibility(
    tableName,
    filterBarElement,
    tablePartsContainer,
    showBtn,
    shouldBeVisible
) {
    const wasVisible = !filterBarElement.classList.contains("hidden");
    ensureFilterOverlay();

    if (!showBtn) {
        // console.warn("showBtn missing"); // Suppressed warning
        showBtn = {
            classList: { add: () => {}, remove: () => {} },
            style: {},
        }; // minimi-stub, ettei lennä virhettä
    }

    if (shouldBeVisible) {
        filterBarElement.classList.remove("hidden");
        requestAnimationFrame(() => {
            filterBarElement
                .querySelectorAll(".favefox-filterbar")
                .forEach((bar) => {
                    bar.adjustSideModeHeight?.();
                });
        });
    } else {
        filterBarElement.classList.add("hidden");
    }
    const isVisible = !filterBarElement.classList.contains("hidden");

    updateOverlayState();

    updateShowFilterBarButtonPosition(tablePartsContainer, showBtn);
    updateShowMenuButtonPosition();
    setStoredVisibility(tableName, isVisible);

    const searchButton = tablePartsContainer.querySelector(
        ".card_search_filter_button"
    );
    if (searchButton) {
        searchButton.classList.toggle("filterbar-visible", isVisible);
    }

    if (
        isVisible &&
        (!wasVisible || !filterBarElement.dataset.initialFocusApplied)
    ) {
        const searchInput = tablePartsContainer.querySelector(
            ".dataset-search-input[data-dataset-search-variant='filterbar']"
        );
        if (searchInput) {
            searchInput.focus();
            filterBarElement.dataset.initialFocusApplied = "true";
        }
    }

    document.dispatchEvent(
        new CustomEvent("dataset-filterbar-visibility-changed", {
            detail: { tableName, isVisible },
        })
    );
}

export function updateShowFilterBarButtonPosition(tablePartsContainer, showBtn) {
    const visibleScrollable = tablePartsContainer.querySelector(
        ".scrollable_content:not([style*='display: none'])"
    );
    if (!visibleScrollable) return;

    const _hasScroll =
        visibleScrollable.scrollHeight > visibleScrollable.clientHeight;
    // if (hasScroll) {
    //     const scrollbarWidth =
    //         visibleScrollable.offsetWidth - visibleScrollable.clientWidth;
    //     // const pos = scrollbarWidth === 0 ? 17 : scrollbarWidth + 10;
    //     const pos = scrollbarWidth === 0 ? 10 : scrollbarWidth + 10; // dynaaminen arvo filtteripalkin näyttämisen napille scrollbarin leveyden mukaan
    //     showBtn.style.right = `${pos}px`;
    // } else {
    showBtn.style.right = "8px";
    // }
}

// Tarkistaa näytön leveyden ja asettaa näkyvyyden tallennetun tilan tai oletuksen mukaan
//   – säilyttää tallennetun tilan ja huolehtii overlayn näkyvyydestä
// ==========================================================
export function checkWindowWidth(tableName) {
    const filterBar = document.getElementById(`${tableName}_filterBar`);
    const tablePartsContainer = document.getElementById(
        `${tableName}_tab_parts_container`
    );
    if (!filterBar || !tablePartsContainer) return;

    const showBtn = tablePartsContainer.querySelector(
        ".show_filter_bar_button"
    );

    const storedVisibility = getStoredVisibility(tableName);
    const tableSpecs = getAllSpecs();
    const dbDefault = tableSpecs[tableName]?.filterbar_visible_by_default;
    const isWide = window.innerWidth > FILTERBAR_BREAKPOINT_PX;

    const shouldBeVisible = resolveInitialVisibility(storedVisibility, dbDefault, isWide);

    setFilterBarVisibility(
        tableName,
        filterBar,
        tablePartsContainer,
        showBtn,
        shouldBeVisible
    );
}
