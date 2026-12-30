// sort_default_star_builder.js
// Builds the personal-default star, the site-default globe, and their speech-bubble tooltips.
// Bridges the owner-provided family star artwork with the shared sort-default save flow.
// Exists so visitors see no icons while signed-in rows keep one stable control position.

import { setElementSvgContent } from "../../../icons/icon_loader.js";
import { getTranslationForKey } from "../../lang/translation_handler.js";

const FAMILY_STAR_ICON_PATH = "/frontend/icons/general/family-star-icon.svg";
// The query changes with the split-ring artwork so a normal reload does not keep an older globe drawing.
const SITE_GLOBE_ICON_PATH = "/frontend/icons/general/site-default-globe-icon.svg?v=split-ring";
const t = (key, fallback) => getTranslationForKey(key, { fallback }) || fallback;

function starTooltipCopy(isDefault) {
    return isDefault
        ? { key: "sort_unset_my_default", text: t("sort_unset_my_default", "Unset my default") }
        : { key: "sort_set_my_default", text: t("sort_set_my_default", "Set as my default") };
}

function globeTooltipCopy(isDefault, interactive) {
    if (!interactive) {
        return { key: "sort_default_for_everyone_indicator", text: t("sort_default_for_everyone_indicator", "Default for everyone") };
    }
    return isDefault
        ? { key: "sort_unset_default_for_everyone", text: t("sort_unset_default_for_everyone", "Unset default for everyone") }
        : { key: "sort_set_default_for_everyone", text: t("sort_set_default_for_everyone", "Set default for everyone") };
}

function createDefaultActionTooltip(copy) {
    const tooltip = document.createElement("span");
    tooltip.classList.add("sort-default-pill");
    tooltip.dataset.langKey = copy.key;
    tooltip.setAttribute("aria-hidden", "true");
    tooltip.textContent = copy.text;
    return tooltip;
}

function syncDefaultActionTooltip(control, copy) {
    let tooltip = control.querySelector(".sort-default-pill");
    if (!tooltip) {
        control.appendChild(createDefaultActionTooltip(copy));
        return;
    }
    tooltip.dataset.langKey = copy.key;
    tooltip.textContent = copy.text;
}

function createGlobeControl({ isDefault = false, interactive = true, onActivate = null } = {}) {
    const copy = globeTooltipCopy(isDefault, interactive);
    const globe = document.createElement(interactive ? "button" : "span");
    if (interactive) globe.type = "button";
    globe.classList.add("sort-default-globe");
    if (!interactive) globe.classList.add("sort-default-globe--passive");
    globe.dataset.testid = "sort-default-globe";
    globe.setAttribute("aria-label", copy.text);
    if (interactive) globe.setAttribute("aria-pressed", isDefault ? "true" : "false");
    if (isDefault) globe.classList.add("sort-default-globe--current");

    const icon = document.createElement("span");
    icon.classList.add("site-globe-icon");
    if (isDefault) icon.classList.add("site-globe-icon--selected");
    globe.appendChild(icon);
    void setElementSvgContent(icon, SITE_GLOBE_ICON_PATH);
    globe.appendChild(createDefaultActionTooltip(copy));

    if (interactive) {
        globe.addEventListener("click", async (event) => {
            event.preventDefault();
            event.stopPropagation();
            await globe.sortDefaultGlobeActivate?.();
        });
        globe.sortDefaultGlobeActivate = onActivate;
    } else {
        globe.addEventListener("click", (event) => {
            event.preventDefault();
            event.stopPropagation();
        });
    }
    return globe;
}

function markGlobeControl(globe, isDefault, interactive) {
    if (!(globe instanceof HTMLElement)) return;
    const copy = globeTooltipCopy(isDefault, interactive);
    const icon = globe.querySelector(".site-globe-icon");
    globe.classList.toggle("sort-default-globe--current", isDefault);
    icon?.classList.toggle("site-globe-icon--selected", isDefault);
    if (interactive) globe.setAttribute("aria-pressed", isDefault ? "true" : "false");
    globe.setAttribute("aria-label", copy.text);
    syncDefaultActionTooltip(globe, copy);
}

/**
 * @param {{
 *   isDefault?: boolean,
 *   interactive?: boolean,
 *   reservedOnly?: boolean,
 *   onActivate?: () => (void|Promise<void>),
 *   showGlobe?: boolean,
 *   globeInteractive?: boolean,
 *   globeIsDefault?: boolean,
 *   onGlobeActivate?: () => (void|Promise<void>),
 * }} options
 * @returns {HTMLElement}
 */
export function createSortDefaultStarControl({
    isDefault = false,
    interactive = true,
    reservedOnly = false,
    onActivate = null,
    showGlobe = false,
    globeInteractive = false,
    globeIsDefault = false,
    onGlobeActivate = null,
} = {}) {
    const cluster = document.createElement("div");
    cluster.classList.add("sort-default-controls");
    if (reservedOnly) {
        cluster.classList.add("sort-default-controls--reserved");
        cluster.setAttribute("aria-hidden", "true");
        return cluster;
    }

    if (showGlobe) {
        cluster.appendChild(createGlobeControl({
            isDefault: globeIsDefault,
            interactive: globeInteractive,
            onActivate: onGlobeActivate,
        }));
    }

    const starButton = document.createElement("button");
    starButton.type = "button";
    starButton.classList.add("sort-default-star");
    starButton.dataset.testid = "sort-default-star";
    starButton.setAttribute("aria-label", starTooltipCopy(isDefault).text);
    starButton.setAttribute("aria-pressed", isDefault ? "true" : "false");
    if (isDefault) starButton.classList.add("sort-default-star--current");

    const icon = document.createElement("span");
    icon.classList.add("family-star-icon");
    if (isDefault) icon.classList.add("family-star-icon--selected");
    starButton.appendChild(icon);
    void setElementSvgContent(icon, FAMILY_STAR_ICON_PATH);

    if (interactive) {
        cluster.sortDefaultActivate = onActivate;
        starButton.appendChild(createDefaultActionTooltip(starTooltipCopy(isDefault)));
        starButton.addEventListener("click", async (event) => {
            event.preventDefault();
            event.stopPropagation();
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

export function markSortDefaultStarControl(cluster, isDefault, globeState = null) {
    if (!(cluster instanceof HTMLElement) || cluster.classList.contains("sort-default-controls--reserved")) {
        return;
    }
    const starButton = cluster.querySelector(".sort-default-star");
    const icon = cluster.querySelector(".family-star-icon");
    if (!starButton || !icon) return;
    starButton.classList.toggle("sort-default-star--current", isDefault);
    icon.classList.toggle("family-star-icon--selected", isDefault);
    starButton.setAttribute("aria-pressed", isDefault ? "true" : "false");
    starButton.setAttribute("aria-label", starTooltipCopy(isDefault).text);
    syncDefaultActionTooltip(starButton, starTooltipCopy(isDefault));

    if (!globeState) return;
    let globe = cluster.querySelector(".sort-default-globe");
    if (globeState.show && !globe) {
        globe = createGlobeControl({
            isDefault: globeState.isDefault,
            interactive: globeState.interactive,
            onActivate: cluster.sortDefaultGlobeActivate,
        });
        cluster.insertBefore(globe, starButton);
    } else if (!globeState.show && globe) {
        globe.remove();
        return;
    }
    if (globe) markGlobeControl(globe, globeState.isDefault, globeState.interactive);
}
