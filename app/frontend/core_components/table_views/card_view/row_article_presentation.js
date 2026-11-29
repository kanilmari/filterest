// row_article_presentation.js
// Places image-first article details and builds bounded result-row navigation.
// Bridges site configuration, image-first DOM ordering, and the already-filtered card result set.
// Exists to keep the standalone image-first view independent from the ordinary article opener.

import { getTranslationForKey } from "../../lang/translation_handler.js";
import { createMaskIconSpan } from "../../../icons/icon_mask_builder.js";
import {
    normalizeRowArticleDetailsPosition,
    ROW_ARTICLE_DETAILS_POSITIONS,
} from "./row_article_presentation_options.js";

export {
    normalizeRowArticleDetailsPosition,
    ROW_ARTICLE_DETAILS_POSITIONS,
} from "./row_article_presentation_options.js";

const ROW_NAVIGATION_ICON_PATHS = {
    previous: "/frontend/icons/general/record-previous-icon.svg",
    next: "/frontend/icons/general/record-next-icon.svg",
};

/**
 * Places the details disclosure immediately before or after the description.
 * Invalid metadata is normalized to the stable after-description layout.
 */
export function placeRowArticleDetails(contentElement, requestedPosition) {
    if (!(contentElement instanceof HTMLElement)) {
        return;
    }

    const details = contentElement.querySelector(":scope > .row_article_details_section");
    if (!details) {
        return;
    }

    const position = normalizeRowArticleDetailsPosition(requestedPosition);
    const description = contentElement.querySelector(":scope > .big_card_description_container");
    if (description) {
        if (position === ROW_ARTICLE_DETAILS_POSITIONS.BETWEEN_TITLE_AND_DESCRIPTION) {
            description.before(details);
        } else {
            description.after(details);
        }
        return;
    }

    const titleAnchor = contentElement.querySelector(
        ":scope > .ticket_status_badge--big, :scope > .big_card_header:last-of-type",
    );
    if (titleAnchor) {
        titleAnchor.after(details);
    } else {
        contentElement.prepend(details);
    }
}

/**
 * The picture a listed card shows, as the address record navigation previews and the
 * image-first view opens with. Returns "" for a card without a picture.
 */
export function resolveCardImageSource(targetCard) {
    const media = targetCard?.querySelector?.(
        ".card_image [data-image-first-src], .card_image img",
    );
    return media?.dataset?.imageFirstSrc
        || media?.getAttribute?.("src")
        || "";
}

function createRowPreviewSlot(direction, targetCard) {
    const previewSrc = resolveCardImageSource(targetCard);
    const previewSlot = document.createElement("span");
    previewSlot.classList.add("row_article_row_navigation_preview_slot");
    previewSlot.dataset.testid = `row-article-${direction}-preview-slot`;
    previewSlot.setAttribute("aria-hidden", "true");
    const preview = document.createElement("img");
    preview.classList.add("row_article_row_navigation_preview");
    preview.alt = "";
    preview.setAttribute("aria-hidden", "true");
    preview.decoding = "async";
    if (previewSrc) {
        preview.src = previewSrc;
    } else {
        preview.hidden = true;
        previewSlot.classList.add("row_article_row_navigation_preview_slot--empty");
    }
    previewSlot.appendChild(preview);
    return previewSlot;
}

function createRowNavigationButton({
    direction,
    disabled,
    onActivate,
    targetCard = null,
    showLabels = false,
}) {
    const isPrevious = direction === "previous";
    const langKey = isPrevious ? "previous_row" : "next_row";
    const fallback = isPrevious ? "Previous record" : "Next record";
    const button = document.createElement("button");
    button.type = "button";
    button.classList.add(
        "row_article_row_navigation_button",
        "fw-btn",
        "fw-btn--ghost",
    );
    button.dataset.testid = `row-article-${direction}-row`;
    button.dataset.titleLangKey = langKey;
    button.dataset.ariaLabelLangKey = langKey;
    const icon = createMaskIconSpan(
        ROW_NAVIGATION_ICON_PATHS[direction],
        ["row_article_row_navigation_icon"],
    );
    if (showLabels) {
        button.classList.add("row_article_record_bar_cell");
        const label = document.createElement("span");
        label.className = "row_article_record_bar_label";
        label.dataset.langKey = direction;
        label.textContent = getTranslationForKey(direction);
        button.append(icon, label);
    } else {
        const previewSlot = createRowPreviewSlot(direction, targetCard);
        if (isPrevious) button.append(icon, previewSlot);
        else button.append(previewSlot, icon);
    }
    button.title = getTranslationForKey(langKey) || fallback;
    button.setAttribute("aria-label", button.title);
    button.disabled = disabled;
    button.addEventListener("click", (event) => {
        const navigation = button.closest(".row_article_row_navigation");
        if (navigation?.getAttribute("aria-busy") === "true") {
            event.preventDefault();
            event.stopPropagation();
            return;
        }
        onActivate(event);
    });
    return button;
}

/**
 * Builds experimental row navigation from cards already returned by the active
 * query. It performs no unrestricted fetch, so filters, sorting, and row-level
 * permissions remain exactly those of the visible result set.
 */
export function buildRowArticleRowNavigation({
    cardContainer,
    currentRowId,
    onNavigate,
    allowUnavailable = false,
    showLabels = false,
} = {}) {
    if (typeof onNavigate !== "function" || (!(cardContainer instanceof HTMLElement) && !allowUnavailable)) {
        return null;
    }

    const resultCards = cardContainer instanceof HTMLElement
        ? Array.from(cardContainer.querySelectorAll(":scope > .card[data-id]")) : [];
    const currentIndex = resultCards.findIndex(
        (card) => String(card.dataset.id) === String(currentRowId),
    );
    if (currentIndex < 0 && !allowUnavailable) {
        return null;
    }

    const navigation = document.createElement("nav");
    navigation.classList.add("row_article_row_navigation");
    navigation.dataset.testid = "row-article-row-navigation";
    const navigationLabel = getTranslationForKey("article_records") || "Article records";
    navigation.dataset.ariaLabelLangKey = "article_records";
    navigation.setAttribute("aria-label", navigationLabel);

    const navigateToIndex = (targetIndex) => {
        const targetCard = resultCards[targetIndex];
        if (!targetCard?._row) {
            return;
        }
        onNavigate(targetCard._row, targetCard);
    };

    const previousCard = resultCards[currentIndex - 1] || null;
    const nextCard = currentIndex < 0 ? null : resultCards[currentIndex + 1] || null;

    navigation.append(
        createRowNavigationButton({
            direction: "previous",
            disabled: currentIndex <= 0,
            onActivate: () => navigateToIndex(currentIndex - 1),
            targetCard: previousCard,
            showLabels,
        }),
        createRowNavigationButton({
            direction: "next",
            disabled: currentIndex < 0 || currentIndex === resultCards.length - 1,
            onActivate: () => navigateToIndex(currentIndex + 1),
            targetCard: nextCard,
            showLabels,
        }),
    );
    return navigation;
}
