// sort_default_star_builder.js
// Builds the always-visible default-sort star and the left-expanding Set default pill.
// Bridges the owner-provided family star artwork with the shared sort-default save flow.
// Exists so visitors see no stars while signed-in rows keep one stable star position.

import { setElementSvgContent } from "../../../icons/icon_loader.js";
import { getTranslationForKey } from "../../lang/translation_handler.js";

const FAMILY_STAR_ICON_PATH = "/frontend/icons/general/family-star-icon.svg";
const t = (key, fallback) => getTranslationForKey(key, { fallback }) || fallback;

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
    const setDefaultLabel = t("sort_set_default", "Set default");
    const currentDefaultLabel = t("sort_default_star", "Default sorting");
    starButton.setAttribute("aria-label", isDefault ? currentDefaultLabel : setDefaultLabel);
    starButton.setAttribute("aria-pressed", isDefault ? "true" : "false");
    if (isDefault) starButton.classList.add("sort-default-star--current");

    const icon = document.createElement("span");
    icon.classList.add("family-star-icon");
    if (isDefault) icon.classList.add("family-star-icon--selected");
    starButton.appendChild(icon);
    void setElementSvgContent(icon, FAMILY_STAR_ICON_PATH);

    if (!interactive || isDefault) {
        starButton.disabled = false;
        if (isDefault) {
            starButton.addEventListener("click", (event) => {
                event.stopPropagation();
            });
        }
    }

    if (interactive && !isDefault) {
        const pill = document.createElement("span");
        pill.classList.add("sort-default-pill");
        pill.dataset.langKey = "sort_set_default";
        pill.textContent = setDefaultLabel;
        cluster.appendChild(pill);

        const activate = async (event) => {
            event.preventDefault();
            event.stopPropagation();
            await onActivate?.();
        };
        starButton.addEventListener("click", activate);
        pill.addEventListener("click", activate);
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
    const pill = cluster.querySelector(".sort-default-pill");
    if (!starButton || !icon) return;
    starButton.classList.toggle("sort-default-star--current", isDefault);
    icon.classList.toggle("family-star-icon--selected", isDefault);
    starButton.setAttribute("aria-pressed", isDefault ? "true" : "false");
    starButton.setAttribute(
        "aria-label",
        isDefault
            ? t("sort_default_star", "Default sorting")
            : t("sort_set_default", "Set default"),
    );
    if (pill) pill.hidden = isDefault;
}
