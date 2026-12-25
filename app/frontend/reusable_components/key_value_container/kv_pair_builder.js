// kv_pair_builder.js
// Builds key/value pair DOM while preserving existing text, link and icon handling.
// Connects the responsive KV container to the shared site layout setting.
// Keeps pair composition separate from the container's responsive column count.
import { appendCompactCardValue } from '../http_link_list/http_link_list_renderer.js';
import { resolveSafeExternalHttpUrl } from "../safe_external_http_url.js";
import { cardLinksClickable, appendTextWithHttpLinks } from "../http_text_linkifier.js";
import { applyLabelValueLayout } from "./label_value_layout.js";
import { setReadingLanguage } from "../reading_hyphenation/reading_hyphenation.js";
import { isEmptyValue, printEmptyValue } from "./empty_value_printer.js";

/**
 * The arrangements a caller's key hook may state for one pair: leave the name
 * out, put it on the value's line, or keep it on its own line above the value.
 */
const STATED_LABEL_PLACEMENTS = new Set(["hidden", "inline", "stacked"]);
const HIDDEN_LABEL_PLACEMENT = "hidden";

/**
 * Read the caller's legacy name marker. Only `hidden` affects name visibility;
 * the site-wide adapter decides placement independently of this marker.
 */
function readStatedLabelPlacement(decoration) {
    const stated = String(decoration?.labelPlacement || "").trim().toLowerCase();
    return STATED_LABEL_PLACEMENTS.has(stated) ? stated : null;
}

const OPEN_IN_NEW_TAB_LANG_KEY = "open_in_new_tab";
const OPEN_IN_NEW_TAB_FALLBACK = "Avaa uudessa välilehdessä";
const OPEN_IN_NEW_TAB_ICON_PATHS = [
    "M14 3h7v7",
    "M10 14 21 3",
    "M21 14v5a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5",
];
function appendOpenInNewTabIcon(linkElement) {
    linkElement.classList.add("open-in-new-tab-icon-button");
    linkElement.dataset.titleLangKey = OPEN_IN_NEW_TAB_LANG_KEY;
    linkElement.dataset.ariaLabelLangKey = OPEN_IN_NEW_TAB_LANG_KEY;
    linkElement.title = OPEN_IN_NEW_TAB_FALLBACK;
    linkElement.setAttribute("aria-label", OPEN_IN_NEW_TAB_FALLBACK);

    const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
    svg.setAttribute("viewBox", "0 0 24 24");
    svg.setAttribute("aria-hidden", "true");
    svg.setAttribute("focusable", "false");
    svg.classList.add("open-in-new-tab-icon");

    OPEN_IN_NEW_TAB_ICON_PATHS.forEach((pathData) => {
        const path = document.createElementNS("http://www.w3.org/2000/svg", "path");
        path.setAttribute("d", pathData);
        svg.appendChild(path);
    });

    linkElement.appendChild(svg);
}


/**
 * Build one renderer's pair factories with its localized copy and key decoration.
 *
 * @param {object} options
 * @param {Function} options.translate - the caller's translation lookup
 * @param {Function|null} [options.decorateKeyElement] - the caller's key hook. It
 *   decorates the key element, and it may return `{labelPlacement}` — `hidden`,
 *   `inline` or `stacked`. The caller owns name visibility; the shared site
 *   adapter decides the arrangement. The marker is repeated on the pair as
 *   `data-card-label-placement` for legacy renderer metadata, never for placement.
 */
export function createKvPairBuilders({ translate, decorateKeyElement }) {
    /* --------------------------------------------------
       YLEINEN ARVON RENDERÖINTI: teksti vs linkki
       -------------------------------------------------- */
    function fillValueElement(dest, pairObj) {

        const empty = isEmptyValue(pairObj?.value);
        const isExternalLinkField = pairObj?.isLink === true && !pairObj?.href;
        const requestedHref = String(
            pairObj?.href || (isExternalLinkField ? pairObj?.value : "") || ""
        ).trim();
        const href = isExternalLinkField
            ? resolveSafeExternalHttpUrl(requestedHref)
            : requestedHref;
        const linkText = String(pairObj?.value ?? "");
        const requestedOpenInNewTabHref = String(pairObj?.openInNewTabHref || "").trim();
        const openInNewTabHref = isExternalLinkField
            ? resolveSafeExternalHttpUrl(requestedOpenInNewTabHref)
            : requestedOpenInNewTabHref;
        const titleText = String(pairObj?.titleValue || "").trim();
        if (titleText) {
            dest.title = titleText;
        }
        // Only a caller that knows its values' languages opts them into hyphenation.
        if (typeof pairObj?.readingLanguage === "string") {
            setReadingLanguage(dest, pairObj.readingLanguage, { limit: pairObj.readingLimit });
        }

        const clickable = pairObj.httpLinkList !== 'compact' || Boolean(pairObj.bindLink)
            || cardLinksClickable(pairObj.labelMeta, pairObj.linkPolicy);
        if (pairObj.httpLinkList === 'compact' && !pairObj.href && appendCompactCardValue(dest, linkText, clickable)) return;
        if (href && !empty && clickable) {
            const linkGroup = document.createElement("span");
            linkGroup.className = "kv-link-group";

            const a = document.createElement("a");
            a.href = href;
            pairObj.bindLink?.(a);
            a.textContent = linkText;
            if (isExternalLinkField) {
                a.target = "_blank";
                a.rel = "noopener noreferrer";
            }
            linkGroup.appendChild(a);

            if (openInNewTabHref) {
                const openLink = document.createElement("a");
                openLink.href = openInNewTabHref;
                pairObj.bindLink?.(openLink);
                openLink.target = "_blank";
                openLink.rel = "noopener noreferrer";
                openLink.className = "kv-open-in-new-tab";
                appendOpenInNewTabIcon(openLink);
                linkGroup.appendChild(openLink);
            }

            dest.appendChild(linkGroup);
        } else if (empty) {
            dest.classList.add("kv-empty");
            printEmptyValue(dest, pairObj.value, translate);
        } else {
            appendTextWithHttpLinks(dest, pairObj.value, clickable);
        }
    }

    function decorateRenderedKey(keyElement, pairObj) {
        if (typeof decorateKeyElement === "function") {
            return readStatedLabelPlacement(decorateKeyElement(keyElement, pairObj));
        }
        return null;
    }

    function applyPairColumnClass(pairElement, pairObj) {
        const columnClass = String(pairObj?.columnClass || "").trim();
        if (columnClass) {
            pairElement.classList.add(columnClass);
        }
    }

    /** DEPRECATED inline mode: key and value share a 50/50 grid cell. */
    function createInlineElement(pairObj) {

        const wrap = document.createElement("div");
        wrap.className = "kv-pair-inline";
        applyPairColumnClass(wrap, pairObj);
        wrap.style.display = "grid";
        wrap.style.gridTemplateColumns = "1fr 1fr";

        const keySp = document.createElement("span");
        keySp.className = "kv-key";
        keySp.textContent = pairObj.labelText || pairObj.key;
        keySp.dataset.langKey = pairObj.labelKey || pairObj.key;

        const valSp = document.createElement("span");
        valSp.className = "kv-value";
        fillValueElement(valSp, pairObj);

        if (isEmptyValue(pairObj?.value)) {
            keySp.classList.add("kv-empty");
        }

        const placement = decorateRenderedKey(keySp, pairObj);
        const showsName = placement !== HIDDEN_LABEL_PLACEMENT;

        if (placement) wrap.dataset.cardLabelPlacement = placement;
        if (showsName) wrap.appendChild(keySp);
        wrap.appendChild(valSp);
        applyLabelValueLayout(
            wrap, showsName ? keySp : null, valSp
        );
        return wrap;
    }

    function createStackedElement(pairObj) {

        const wrap = document.createElement("div");
        wrap.className = "kv-pair-stacked";
        applyPairColumnClass(wrap, pairObj);

        const keyDiv = document.createElement("div");
        keyDiv.className = "kv-key";
        keyDiv.textContent = pairObj.labelText || pairObj.key;
        keyDiv.dataset.langKey = pairObj.labelKey || pairObj.key;

        const valDiv = document.createElement("div");
        valDiv.className = "kv-value";
        fillValueElement(valDiv, pairObj);

        if (isEmptyValue(pairObj?.value)) {
            keyDiv.classList.add("kv-empty");
        }

        const placement = decorateRenderedKey(keyDiv, pairObj);
        const showsName = placement !== HIDDEN_LABEL_PLACEMENT;

        if (placement) wrap.dataset.cardLabelPlacement = placement;
        if (showsName) wrap.appendChild(keyDiv);
        wrap.appendChild(valDiv);
        applyLabelValueLayout(
            wrap, showsName ? keyDiv : null, valDiv
        );
        return wrap;
    }

    /**
     * Luo "conditional"-tyyppisen elementin, joka käyttää älykästä rivityslogiikkaa.
     * Tämä perustuu docs/design_ideas/2025-11-30--container-text-cutter-query.html -demoon.
     * Arvo sijoitetaan avaimen viereen jos mahtuu, muuten pudotetaan omalle rivilleen.
     */
    function createConditionalElement(pairObj) {

        const wrap = document.createElement("div");
        wrap.className = "kv-pair-conditional kv-smart-row";
        applyPairColumnClass(wrap, pairObj);

        const keyDiv = document.createElement("div");
        keyDiv.className = "kv-key kv-conditional-key";
        keyDiv.textContent = pairObj.labelText || pairObj.key;
        keyDiv.dataset.langKey = pairObj.labelKey || pairObj.key;

        const valDiv = document.createElement("span");
        valDiv.className = "kv-value kv-conditional-value";
        fillValueElement(valDiv, pairObj);

        if (isEmptyValue(pairObj?.value)) {
            keyDiv.classList.add("kv-empty");
        }

        const placement = decorateRenderedKey(keyDiv, pairObj);
        const showsName = placement !== HIDDEN_LABEL_PLACEMENT;

        if (placement) wrap.dataset.cardLabelPlacement = placement;
        if (showsName) wrap.appendChild(keyDiv);
        wrap.appendChild(valDiv);
        applyLabelValueLayout(
            wrap, showsName ? keyDiv : null, valDiv
        );
        return wrap;
    }


    return { createInlineElement, createStackedElement, createConditionalElement };
}
