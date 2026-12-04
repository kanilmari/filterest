// card_element_builder.js
// Builds individual card DOM elements from row data for the card view.
// Bridges raw row objects and the card DOM structure, including avatars, maps, and modals.
// Exists to centralise card element construction so card layout logic stays out of the view printer.

import { bindRowActivation, canActivateRow, createRowOpenerElement, bindRowOpeningHref, rowArticleLinkAddress } from "./default_row_affordance.js";
import { asksBrowserToOpenElsewhere } from "../../navigation/nav_engine/live_link_address.js";
import { createImageElement, create_seeded_avatar, updateCardImageFrame } from "./card_avatar_builder.js";
import { cardImageFrameFollowsStoredShape } from "./card_image_presentation.js";
import { openDefaultRowPresentation } from "../row_presentation/row_presentation_dispatcher.js";
import { canChooseRowPresentation, IMAGE_FIRST_PAGE_VIEW_KEY } from "../row_presentation/row_presentation_choice.js";
import { bindArticleViewActivation } from "./article_view_access.js";
import { bindImageFirstViewActivation, refreshCardListImageAffordance } from "./image_first_view_activation.js";
import { setRowArticleImageCaption } from "./row_article_image_caption.js";
import { createKeyValueElement } from "./card_field_formatter.js";
import { count_this_function } from "../../dev_tools/function_counter.js";
import {
    show_more_button_on_cards,
    predictCardImageCssWidth,
    resolveCardMediaFolderForImageWidth,
} from "../../../ui_config.js";
import { extractLangValue } from "../../../reusable_components/lang_value_reader.js";
import { setElementSvgContent } from "../../../icons/icon_loader.js";
import { getLanguageWithBrowserFallback } from "../../state_stores/lang_preference_reader.js";
import { buildGoogleMapsEmbedUrl, resolveImagePaths } from "./card_element_builder_helpers.js";
import { resolveRowMediaDisplayPath } from "../storage_media_urls.js";
import { createDatasetIconElement } from "./dataset_icon_builder.js";
import { removeBlankLinesFromCardDescription, trimEmptyEdgesFromCardDescription } from "./card_description_blank_line_remover.js";
import { markCardReadingPair } from "./card_reading_language.js";
import { removeHeadingsFromCardDescription } from "./card_description_heading_remover.js";

/* ----------------------------------------------------------- */
/** Palauttaa Google Maps -Embed-iframe-src-osoitteen. */
function generateGoogleMapsEmbedSrcFromRow(rowItem) {
    count_this_function("generateGoogleMapsEmbedSrcFromRow");
    return buildGoogleMapsEmbedUrl(rowItem);
}

// A link, button or editor inside a card's text keeps its own action; the card
// does not open the row from it.
const NESTED_CONTROL_SELECTOR = 'a, button, input, select, textarea, [contenteditable]:not([contenteditable="false"]), [role="button"]';

function isNestedControlEvent(event, container) {
    const nested = event.target?.closest?.(NESTED_CONTROL_SELECTOR);
    return Boolean(nested && nested !== container && container.contains(nested));
}

/** Card text that opens the row: its links and editors keep their action, and a drag selects text. */
function ignoresTextActivation(container) {
    return event => {
        if (isNestedControlEvent(event, container)) return true;
        if (event.type !== "click") return false;
        const selection = window.getSelection();
        return event.defaultPrevented || Boolean(selection?.rangeCount && !selection.isCollapsed
            && selection.getRangeAt(0).intersectsNode(container));
    };
}

/**
 * A card's details (Sources, Created and the like) open the row's Page-sized
 * image-first article with its Details block open and in view, so a value the
 * card cuts short can be read whole. A reader without the Page right gets what
 * the card's title opens; its Details start open there too when it is an
 * image-first view. The dataset's stored defaults are not changed.
 */
function bindCardDetailsActivation(container, row_item, table_name) {
    const canOpenPage = () => canChooseRowPresentation(table_name, IMAGE_FIRST_PAGE_VIEW_KEY);
    container.tabIndex = 0;
    container.setAttribute("role", "link");
    // A Page-only reader may open the details even where the row's ordinary
    // opening (Article, say) is not theirs to open.
    bindArticleViewActivation(container, () => {
        void openDefaultRowPresentation(row_item, table_name, container.closest(".card"), {
            openBlocks: ["details"], ...(canOpenPage() ? { viewKey: IMAGE_FIRST_PAGE_VIEW_KEY } : {}),
        });
    }, { keyboard: true, ignoreEvent: ignoresTextActivation(container),
        canOpen: () => canOpenPage() || canActivateRow(table_name) });
    return container;
}

function addHeaderElement(
    val_str,
    label,
    column,
    hasLangKey,
    row_item,
    table_name,
    container,
    storedRawValue = val_str,
    columnMeta = {},
    sourceText = val_str,
    { rowAddress = null } = {}
) {
    const kvElem = createKeyValueElement(
        label, // näkyy vain jos show_key_on_card === true
        storedRawValue, // tallennetaan muokkausta varten
        column,
        hasLangKey, // jos true → data-lang-key attribuutti, ei tekstisisältöä
        "header_value", // css‑luokka arvolle
        sourceText,
        columnMeta
    );

    // The title is a real link to the row's article when this reader can open
    // it: search engines follow it, and a person can open it in a new tab or
    // copy it. A title whose own text holds a link or another control stays a
    // block, because a link inside a link is invalid HTML.
    const asLink = Boolean(rowAddress) && canActivateRow(table_name)
        && !kvElem.querySelector(NESTED_CONTROL_SELECTOR);
    const headerDiv = document.createElement(asLink ? "a" : "div");
    headerDiv.classList.add("card_header");
    headerDiv.dataset.testid = 'card-item-header';

    // Header needs the value wrapper directly so title width is governed by
    // the header container, not by an extra generic card_pair layer.
    const datasetIcon = createDatasetIconElement(table_name, "card_header_dataset_icon");
    if (datasetIcon) {
        headerDiv.classList.add("card_header--with-dataset-icon");
        headerDiv.appendChild(datasetIcon);
    }
    headerDiv.appendChild(kvElem);
    headerDiv.title = val_str;

    if (asLink) bindRowOpeningHref(headerDiv, rowAddress, table_name);
    // An ordinary click opens the row in place; Ctrl, Cmd, Shift or Alt on the
    // link is left to the browser (a new tab or window).
    bindRowActivation(headerDiv, table_name, (e) => {
        if (asLink && asksBrowserToOpenElsewhere(e)) return;
        e.preventDefault();
        openDefaultRowPresentation(row_item, table_name, headerDiv.closest(".card"));
    }, { ignoreEvent: event => isNestedControlEvent(event, headerDiv) });

    // liitetään korttiin ja palautetaan ref, jotta username voidaan liittää
    container.appendChild(headerDiv);
    return headerDiv;
}
/**
 * Lisää username-elementin korttiin (username-roolia vastaava).
 */
function addUsernameElement(val_str, label, column, hasLangKey) {
    const username_div = document.createElement("div");
    username_div.classList.add("card_username");

    const iconContainer = document.createElement("span");
    iconContainer.classList.add("card_username_icon");
    void setElementSvgContent(iconContainer, '/frontend/icons/general/user-person-icon.svg');

    const textSpan = document.createElement("span");
    textSpan.classList.add("card_username_text");

    if (hasLangKey) {
        textSpan.dataset.langKey = val_str;
    } else {
        textSpan.textContent = val_str;
    }

    username_div.appendChild(iconContainer);
    username_div.appendChild(textSpan);
    return username_div;
}

/**
 * Lisää kuvan tai avatarin. Klikattaessa kuvaa avautuu isompana modaalissa.
 */
async function addImageOrAvatar(
    val_str,
    tableHasImageRole,
    creation_seed,
    header_first_letter,
    imageContainer,
    table_name = "",
    row_label = "",
    image_render_options = {},
    row_item = null,
    selectedCard = null
) {
    let foundImage = false;
    const elem_div = document.createElement("div");
    elem_div.classList.add("card_image");

    const useLargeSize = tableHasImageRole;
    // Defensive: resolve multilingual JSON that may have slipped through
    const resolvedVal = extractLangValue(val_str, getLanguageWithBrowserFallback());
    if (resolvedVal.trim()) {
        foundImage = true;
        const mediaFolder = resolveCardMediaFolderForImageWidth(
            predictCardImageCssWidth({ large: useLargeSize })
        );
        const { displaySrc: display_src, originalSrc: original_src } =
            resolveImagePaths(resolvedVal.trim(), mediaFolder);

        // Luodaan kuva
        const blurredImageElement = createImageElement(display_src, useLargeSize, {
            tableName: table_name,
            rowLabel: row_label,
            ...image_render_options,
            loadWhenVisible: true,
        });
        bindImageFirstViewActivation(blurredImageElement, {
            imageSrc: original_src,
            rowItem: row_item,
            tableName: table_name,
            selectedCard,
            cardListImage: selectedCard?.dataset.cardPresentationView === "card",
        });

        elem_div.appendChild(blurredImageElement);
        if (image_render_options.imageCredit) {
            const caption = document.createElement("div");
            caption.className = "card_image_credit";
            setRowArticleImageCaption(caption, image_render_options.imageCredit, { compact: true });
            elem_div.appendChild(caption);
        }
    } else {
        // Avatar
        const avatar = await create_seeded_avatar(
            creation_seed,
            header_first_letter,
            useLargeSize
        );

        elem_div.appendChild(avatar);
    }

    imageContainer.appendChild(elem_div);
    return foundImage;
}

const CARD_MEDIA_FOLDER_ORDER = ["300", "1000", "2160", "original"];

function storageMediaFolder(pathname) {
    const folder = pathname.split("/")[4] || "";
    return CARD_MEDIA_FOLDER_ORDER.includes(folder) ? folder : "";
}

/**
 * Päivittää korttien kuvien polut kuvan todellisen piirtoleveyden mukaan.
 * Pieneksi piirretty kuva käyttää 300-kansiota ja suuri 1000-kansiota.
 * Valmiiksi ladattua suurempaa kuvaa ei vaihdeta pienempään: vaihto keskeyttäisi
 * tai toistaisi latauksen eikä säästäisi enää mitään.
 */
function updateCardImageSources() {
    document.querySelectorAll(".card_image [data-card-list-image]").forEach(element => refreshCardListImageAffordance(element));
    document
        .querySelectorAll(".card_image img, .card_small_image_inner img")
        .forEach((img) => {
            // Reuse the settled resize pass; SVG, logo and contrast frames keep their own rules.
            const wrapper = img.parentElement;
            if (cardImageFrameFollowsStoredShape(wrapper)) {
                updateCardImageFrame(wrapper);
            }
            const imageWidth = img.getBoundingClientRect?.().width || 0;
            // A held list picture has no address yet (background_media_hold.js).
            if (imageWidth <= 0 || !img.getAttribute("src")) {
                return;
            }
            const newFolder = resolveCardMediaFolderForImageWidth(imageWidth);
            const url = new URL(img.src, window.location.origin);
            const currentFolder = storageMediaFolder(url.pathname);
            const isDowngrade =
                CARD_MEDIA_FOLDER_ORDER.indexOf(newFolder) < CARD_MEDIA_FOLDER_ORDER.indexOf(currentFolder)
                && currentFolder !== "original";
            if (isDowngrade && img.complete && img.naturalWidth > 0) {
                return;
            }
            const nextPath = resolveRowMediaDisplayPath(url.pathname, newFolder);
            if (!nextPath || nextPath === url.pathname) {
                return;
            }
            url.pathname = nextPath;
            img.src = url.href;
        });
}

/**
 * Lisää kortille kuvausosion.
 * Jokaiselle luodulle elementille asetetaan data-hide-field-on-card
 * merkkijonoksi "true" tai "false" riippuen siitä, löytyykö localStoragesta
 * hide_fields_on_cards === "true".
 */
function addDescriptionSection(
    description_entries,
    row_item,
    table_name,
    container,
    { rowAddress = null } = {}
) {
    count_this_function("addDescriptionSection");

    if (description_entries.length === 0) return;

    /* Luetaan käyttäjän asetus kerran. */
    const hideFieldsOnCardsString =
        localStorage.getItem("hide_fields_on_cards") === "true"
            ? "true"
            : "false";

    /** Asettaa data-attribuutin elementille aina ("true" tai "false"). */
    function setFieldHideAttribute(targetElement) {
        targetElement.dataset.hideFieldOnCard = hideFieldsOnCardsString;
    }

    // Järjestys numeron mukaan
    description_entries.sort((a, b) => a.suffix_number - b.suffix_number);

    const desc_container = document.createElement("div");
    desc_container.classList.add("card_description_container");
    setFieldHideAttribute(desc_container);

    // Rich-text links and editors keep their own action. A drag selects text.
    desc_container.tabIndex = 0;
    desc_container.setAttribute("role", "link");
    bindRowActivation(desc_container, table_name, () => {
        openDefaultRowPresentation(row_item, table_name, container.closest(".card"));
    }, { keyboard: true, ignoreEvent: ignoresTextActivation(desc_container) });

    container.appendChild(desc_container);

    for (const descObj of description_entries) {
        const outerDiv = document.createElement("div");
        outerDiv.classList.add("single_description_item", descObj.columnClass); // ★
        setFieldHideAttribute(outerDiv);

        // A card shows only the first couple of lines of this text, so its
        // blank lines, and its own subheadings (<h1>…</h1> to <h6>…</h6>),
        // would spend them on nothing and on a title. Both are left out of the
        // card's own short view only: the stored value below still travels with
        // the element, and the article view and the edit form show the text
        // whole. A language key names a translation rather than carrying the
        // text, so it is passed through untouched.
        const shortDescriptionText = descObj.hasLangKey
            ? descObj.rawValue
            : removeBlankLinesFromCardDescription(descObj.rawValue);

        // Itse key/value-elementti
        const wrapper = createKeyValueElement(
            descObj.label,
            descObj.rawValue,
            descObj.column,
            descObj.hasLangKey,
            "description_value",
            shortDescriptionText,
            descObj.columnMeta || {}
        );
        wrapper.classList.add(descObj.columnClass); // ★
        setFieldHideAttribute(wrapper);
        markCardReadingPair(wrapper, descObj.readingLanguage, "description");

        // "Näytä enemmän" + rivinvaihdot
        const valueDiv = wrapper.querySelector(
            `[data-column="${descObj.column}"]`
        );
        if (valueDiv) {
            if (!descObj.hasLangKey) {
                // Headings are taken out of what the card rendered, so the
                // browser's own reading of the text decides what one is. Empty
                // HTML edges are then trimmed from that sanitized preview only.
                removeHeadingsFromCardDescription(valueDiv, shortDescriptionText);
                trimEmptyEdgesFromCardDescription(valueDiv);
            }
            valueDiv.style.whiteSpace = "pre-wrap";
            if (show_more_button_on_cards) {
                valueDiv.appendChild(document.createTextNode(" "));
                const showMoreLink = createShowMoreLink(row_item, table_name, rowAddress);
                showMoreLink.style.display = "none";
                valueDiv.appendChild(showMoreLink);
            }
        }

        outerDiv.appendChild(wrapper);
        desc_container.appendChild(outerDiv);
    }
}

// Tarkistetaan DOMin latauksen jälkeen, onko teksti pidempi kuin kaksi riviä
document.addEventListener("DOMContentLoaded", function () {
    const descriptionValues = document.querySelectorAll(".description_value");
    descriptionValues.forEach(function (valueDiv) {
        const showMoreLink = valueDiv.querySelector(".show_more_link");
        if (showMoreLink) {
            const lineHeight = parseInt(
                window.getComputedStyle(valueDiv).lineHeight
            );
            const maxHeight = lineHeight * 2; // Kahden rivin korkeus
            if (valueDiv.scrollHeight > maxHeight) {
                showMoreLink.style.display = "inline"; // Näytä linkki, jos teksti on pidempi
            }
        }
    });
});

/**
 * A "show more" link to the row's article. rowAddress reads the row's readable
 * address (card_row_builder.js); without it the address has no words, which
 * the server redirects to the worded address.
 */
function createShowMoreLink(row_item, table_name, rowAddress = null, className = "show_more_link") {
    const link = createRowOpenerElement("a", table_name);
    if (link instanceof HTMLAnchorElement && row_item?.id != null) {
        bindRowOpeningHref(link, rowAddress || (() => rowArticleLinkAddress(table_name, row_item.id, "")), table_name);
    }
    link.classList.add(className);
    link.dataset.langKey = "show_more";
    bindRowActivation(link, table_name, (e) => {
        if (asksBrowserToOpenElsewhere(e)) return;
        e.preventDefault();
        openDefaultRowPresentation(row_item, table_name, link.closest(".card"));
    });
    return link;
}


export {
    generateGoogleMapsEmbedSrcFromRow,
    addHeaderElement,
    addUsernameElement,
    addImageOrAvatar,
    addDescriptionSection,
    bindCardDetailsActivation,
    createShowMoreLink,
    updateCardImageSources,
};
