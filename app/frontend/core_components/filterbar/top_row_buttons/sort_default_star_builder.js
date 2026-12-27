// sort_default_star_builder.js
// Builds the always-visible default-sort star and its Set/Unset default speech-bubble tooltip.
// Bridges the owner-provided family star artwork with the shared sort-default save flow.
// Exists so visitors see no stars while signed-in rows keep one stable star position.

import { setElementSvgContent } from "../../../icons/icon_loader.js";
import { getTranslationForKey } from "../../lang/translation_handler.js";

const FAMILY_STAR_ICON_PATH = "/frontend/icons/general/family-star-icon.svg";
const t = (key, fallback) => getTranslationForKey(key, { fallback }) || fallback;

function tooltipCopy(isDefault) {
    return isDefault
        ? { key: "sort_unset_default", text: t("sort_unset_default", "Unset default") }
        : { key: "sort_set_default", text: t("sort_set_default", "Set default") };
}

function createDefaultActionTooltip(isDefault) {
    const copy = tooltipCopy(isDefault);
    const tooltip = document.createElement("span");
    tooltip.classList.add("sort-default-pill");
    tooltip.dataset.langKey = copy.key;
    tooltip.setAttribute("aria-hidden", "true");
    tooltip.textContent = copy.text;
    return tooltip;
}

function syncDefaultActionTooltip(starButton, isDefault) {
    const copy = tooltipCopy(isDefault);
    let tooltip = starButton.querySelector(".sort-default-pill");
    if (!tooltip) {
        tooltip = createDefaultActionTooltip(isDefault);
        starButton.appendChild(tooltip);
        return;
    }
    tooltip.dataset.langKey = copy.key;
    tooltip.textContent = copy.text;
}

/**
 * @param {{
 *   isDefault?: boolean,
 *   interactive?: boolean,
 *   reservedOnly?: boolean,
 *   onActivate?: () => (void|Promise<void>),
 * }} options
 * @returns {HTMLElement}
 */
export function createSortDefaultStarControl({
    isDefault = false,
    interactive = true,
    reservedOnly = false,
    onActivate = null,
} = {}) {
    const cluster = document.createElement("div");
    cluster.classList.add("sort-default-controls");
    if (reservedOnly) {
        cluster.classList.add("sort-default-controls--reserved");
        cluster.setAttribute("aria-hidden", "true");
        return cluster;
    }

    const starButton = document.createElement("button");
    starButton.type = "button";
    starButton.classList.add("sort-default-star");
    starButton.dataset.testid = "sort-default-star";
    starButton.setAttribute("aria-label", tooltipCopy(isDefault).text);
    starButton.setAttribute("aria-pressed", isDefault ? "true" : "false");
    if (isDefault) starButton.classList.add("sort-default-star--current");

    const icon = document.createElement("span");
    icon.classList.add("family-star-icon");
    if (isDefault) icon.classList.add("family-star-icon--selected");
    starButton.appendChild(icon);
    void setElementSvgContent(icon, FAMILY_STAR_ICON_PATH);

    if (interactive) {
        cluster.sortDefaultActivate = onActivate;
        starButton.appendChild(createDefaultActionTooltip(isDefault));
        starButton.addEventListener("click", async (event) => {
            event.preventDefault();
            event.stopPropagation();
            if (starButton.classList.contains("sort-default-star--current")) return;
            await cluster.sortDefaultActivate?.();
        });
    } else if (isDefault) {
        starButton.addEventListener("click", (event) => {
            event.stopPropagation();
        });
    }

    cluster.appendChild(starButton);
    return cluster;
}

export function markSortDefaultStarControl(cluster, isDefault) {
    if (!(cluster instanceof HTMLElement) || cluster.classList.contains("sort-default-controls--reserved")) {
        return;
    }
    const starButton = cluster.querySelector(".sort-default-star");
    const icon = cluster.querySelector(".family-star-icon");
    if (!starButton || !icon) return;
    starButton.classList.toggle("sort-default-star--current", isDefault);
    icon.classList.toggle("family-star-icon--selected", isDefault);
    starButton.setAttribute("aria-pressed", isDefault ? "true" : "false");
    starButton.setAttribute("aria-label", tooltipCopy(isDefault).text);
    syncDefaultActionTooltip(starButton, isDefault);
}
