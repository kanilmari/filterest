// image_first_view_opener.js
// Opens a standalone image-led article without changing the ordinary article view.
// Bridges the existing image modal, row content builder, and already-visible result cards.
// Exists so every real content image can lead into a full-height media view by default.

import { bindPageArticleReading } from "./row_article_page_reading.js";
import { announceImageFirstArticle, markImageFirstArticle } from "../../navigation/nav_engine/image_first_article_presence.js";
import { getLanguageWithBrowserFallback } from "../../state_stores/lang_preference_reader.js";
import { buildRowArticlePageImage } from "./row_article_page_image.js";
import { buildRowArticlePageTopBar } from "./row_article_page_topbar.js";
import { articlePresentation } from "../../../shared/article_presentations/contract_reader.js";
import { IMAGE_FIRST_VIEW_KEY } from "../dataset_view_registry.js";
import { datasetAppearanceState } from '../dataset_appearance_state.js';
import { loadRowArticleSectionDefaults } from "./row_article_section_defaults.js";
import { holdDisclosureOpen } from "../../disclosure/disclosure_state_controller.js";

import { buildDatasetPath } from "../../navigation/nav_engine/dataset_aliases.js";
import { DATASET_PREFIX } from "../../navigation/nav_engine/query_params.js";
import { fetchDatasetData } from "../../endpoints/endpoint_data_fetcher.js";
import {
    authorizeImageFirstView, beginImageFirstViewOpen, attachImageFirstView,
    imageFirstViewDidClose, updateImageFirstViewImage,
} from "../../navigation/nav_engine/image_first_view_history.js";
import { parseRoleString } from "./card_field_formatter.js";
import {
    isImageFirstModalOpen,
    openImageModalContent,
    transitionImageFirstModalContent,
} from "./card_image_modal.js";
import { cardImageFrameFollowsStoredShape } from "./card_image_presentation.js";
import { buildRowArticleContent } from "./row_article_content_builder.js";
import { resolveRowArticleDataTypes } from "./row_article_data_types_resolver.js";
import { sortColumnsByRole } from "./row_article_opener_helpers.js";
import { resolveImagePath } from "./row_article_content_builder_helpers.js";
import {
    activateImageFirstStageTransitionMedia,
    buildRowArticleImageFirstStage,
} from "./row_article_image_first_stage.js";
import {
    buildRowArticleRowNavigation,
    placeRowArticleDetails,
    resolveCardImageSource,
} from "./row_article_presentation.js";
import {
    resolveImageAltText,
    resolveRowArticleImageRows,
    resolveRowArticleMainImageRow,
    resolveRowArticlePictureIdentity,
} from "./row_article_image_rows.js";
import {
    resolveRowArticleDisplayedImageRows,
    resolveRowArticleImageGalleryChild,
    resolveRowArticleParentImageRows,
} from "./row_article_asset_resolver.js";
import { createRowArticleLoadSession } from "./row_article_load_session.js";
import { fetchCurrentUserProfile } from "../../user_tools/current_user_profile_fetcher.js";
import { getTranslationForKey } from "../../lang/translation_handler.js";
import {
    enable_experimental_row_article_row_navigation,
    image_first_view_details_position,
} from "../../../ui_config.js";
import { resolveRecordTitle } from '../record_title_resolver.js';

/**
 * Picks the picture the view opens on: one the viewer chose (a clicked thumbnail or
 * article image, the picture in the address) while the rows list it, otherwise the
 * main picture, the card's picture wherever the rows list it, otherwise the first row.
 */
function resolveActiveImageRow(rows, chosenRow, chosenSrc, cardPicture) {
    if (chosenRow && rows.includes(chosenRow)) {
        return chosenRow;
    }
    const chosenPicture = resolveRowArticlePictureIdentity(chosenRow?.filename || chosenSrc);
    return (chosenPicture && rows.find((row) => resolveRowArticlePictureIdentity(row?.filename) === chosenPicture))
        || resolveRowArticleMainImageRow(rows, cardPicture);
}

/**
 * Resolves the pictures the view shows ({ rows }), the picture the server says the card
 * shows ({ cardPicture }), and whether the opened image is the viewer's own choice
 * ({ openedImageChosen }) or only the picture the caller last knew for the row.
 */
async function resolveImageRowsForView({
    rowItem,
    tableName,
    imageRoleColumns,
    imageRows,
    imageSrc,
}) {
    // Rows handed over by an article or its gallery are already what that article
    // shows, composed from its fresh response; adding the row's own image fields here
    // would bring back a picture that response no longer lists. The opened image is
    // the one the viewer clicked among them.
    if (Array.isArray(imageRows) && imageRows.length > 0) {
        return { rows: resolveRowArticleImageRows(imageRows), cardPicture: "", openedImageChosen: true };
    }

    let dynamicChildren = null;
    if (rowItem?.id != null && tableName) {
        try {
            const freshChildren = await createRowArticleLoadSession({ tableName, rowId: rowItem.id })
                .fetchDynamicChildren();
            if (Array.isArray(freshChildren?.child_tables)) {
                dynamicChildren = freshChildren;
            }
        } catch (error) {
            console.warn("image-first media lookup failed", error?.message || error);
        }
    }

    // A fresh response alone decides what the view shows, its gallery or else only the
    // card's picture, and the view starts on the card's picture: the opened image and
    // the row's own image fields are what a card or article showed before, possibly a
    // picture deleted or replaced since. They stand in, the opened image first, only
    // without a response.
    if (dynamicChildren) {
        return {
            rows: resolveRowArticleDisplayedImageRows(
                dynamicChildren,
                resolveRowArticleImageGalleryChild(dynamicChildren),
            ),
            cardPicture: dynamicChildren.card_picture,
            openedImageChosen: false,
        };
    }
    const rowImageRows = resolveRowArticleParentImageRows(rowItem, imageRoleColumns);
    if (imageSrc) {
        rowImageRows.unshift({
            asset_kind: "image",
            filename: imageSrc,
            is_image_first_fallback: true,
        });
    }
    return {
        rows: resolveRowArticleDisplayedImageRows(null, null, rowImageRows),
        cardPicture: "",
        openedImageChosen: true,
    };
}

/**
 * Loads and decodes a picture outside the page and resolves once it is decoded
 * or has failed. The stage later asks for the same address, which the browser
 * then already holds. The opened picture starts here at once instead of after
 * the picture list arrives; a picture the list replaces is merely unused.
 */
function decodePicture(src) {
    const path = typeof src === "string" ? resolveImagePath(src) : "";
    if (!path || typeof Image !== "function") return Promise.resolve();
    const image = new Image();
    image.decoding = "async";
    image.src = path;
    return typeof image.decode === "function"
        ? image.decode().catch(() => undefined)
        : Promise.resolve();
}

/**
 * The photo a card already shows, when the view can grow from it at once: a plain
 * raster card photo that is decoded on screen. Logos, SVGs and contrast frames
 * return "" and open once their own presentation is known.
 */
function resolveShownCardPhoto(sourceMedia) {
    // Plain card photos are the frames that follow stored photo geometry.
    if (!(sourceMedia instanceof HTMLElement) || !cardImageFrameFollowsStoredShape(sourceMedia)) {
        return "";
    }
    const image = sourceMedia.querySelector(":scope > img");
    if (!(image instanceof HTMLImageElement) || !image.complete || !(image.naturalWidth > 0)) {
        return "";
    }
    return image.currentSrc || image.getAttribute("src") || "";
}

function lockRowNavigation(navigation) {
    if (!(navigation instanceof HTMLElement)) {
        return () => {};
    }
    // Loading is transient busy state, not evidence that a neighboring record
    // does not exist. Keep the controls visually stable while their click
    // handlers suppress duplicate navigation through the navigation's
    // aria-busy contract.
    navigation.setAttribute("aria-busy", "true");
    let restored = false;
    return () => {
        if (restored) return;
        restored = true;
        navigation.removeAttribute("aria-busy");
    };
}

/**
 * One opening's section defaults with the named blocks starting open, such as
 * Details when a card's details were clicked. Only the presentation's own blocks
 * can open, and nothing is saved: the dataset's stored defaults stay as they are.
 */
export function withArticleBlocksOpen(defaults, openBlocks = []) {
    const opened = openBlocks.filter(key => Object.hasOwn(defaults || {}, key));
    if (opened.length === 0) return defaults;
    return Object.freeze({ ...defaults, ...Object.fromEntries(opened.map(key => [key, true])) });
}

// Room left between a revealed block and the sheet's edges.
const REVEALED_BLOCK_MARGIN_PX = 16;
// A picture above the block may take this long to appear before the view scrolls anyway.
const REVEAL_PICTURE_WAIT_MS = 2000;

function pictureSettled(image) {
    if (image.complete) return Promise.resolve();
    return new Promise((resolve) => {
        const done = () => { clearTimeout(timer); resolve(); };
        const timer = setTimeout(done, REVEAL_PICTURE_WAIT_MS);
        image.addEventListener("load", done, { once: true });
        image.addEventListener("error", done, { once: true });
    });
}

// The reader's own scrolling: a wheel, a touch drag or a key such as Page Down.
const READER_SCROLL_EVENTS = ["wheel", "touchmove", "keydown"];

/** The first of the opening's blocks the view shows now; a language redraw replaces the article. */
function findOpenedBlock(shell, openBlocks) {
    const sections = [...shell.querySelectorAll("[data-article-disclosure-key]")];
    return openBlocks.map(key => sections.find(item => item.dataset.articleDisclosureKey === key)).find(Boolean) || null;
}

/**
 * Once the view has finished entering, scrolls the view's own sheet just far
 * enough to show the first block this opening asked to start open, keeping as
 * much of the article above it in sight: a click on a card's details lands on
 * Details. A block taller than the sheet starts at its top. The list behind
 * keeps its place. A picture above the block is let appear first, as it would
 * push the block down. A reader who scrolls at any point from the opening on,
 * or closes the block, is left where they are. `topInset` is the height a bar
 * stuck to the sheet's top covers, which the block's top stays below.
 */
export async function revealOpenedArticleBlock(shell, modalResult, openBlocks, { isWanted, reducedMotion, topInset = () => 0 }) {
    const sheet = findOpenedBlock(shell, openBlocks)?.closest(".modal_body");
    if (!sheet) return;
    const startScroll = sheet.scrollTop;
    let readerScrolled = false;
    const noteReader = () => { readerScrolled = true; };
    READER_SCROLL_EVENTS.forEach(type => sheet.addEventListener(type, noteReader, { passive: true }));
    try {
        await modalResult?.whenReady;
        const block = isWanted() ? findOpenedBlock(shell, openBlocks) : null;
        if (!block) return;
        await Promise.all([...shell.querySelectorAll("img")]
            .filter(image => image.compareDocumentPosition(block) & Node.DOCUMENT_POSITION_FOLLOWING)
            .map(pictureSettled));
    } finally {
        READER_SCROLL_EVENTS.forEach(type => sheet.removeEventListener(type, noteReader));
    }
    const section = findOpenedBlock(shell, openBlocks);
    if (!isWanted() || readerScrolled || sheet.scrollTop !== startScroll || section?.closest(".modal_body") !== sheet
        || section.dataset.disclosureState !== "expanded") return;
    const sheetTop = sheet.getBoundingClientRect().top - sheet.scrollTop;
    const box = section.getBoundingClientRect();
    // A bar stuck to the sheet's top (Page's own bar) covers that much of it.
    const startAtTop = box.top - sheetTop - REVEALED_BLOCK_MARGIN_PX - topInset();
    const endAtBottom = box.bottom - sheetTop + REVEALED_BLOCK_MARGIN_PX - sheet.clientHeight;
    const target = Math.max(0, Math.min(startAtTop, endAtBottom));
    if (target > sheet.scrollTop) sheet.scrollTo({ top: target, behavior: reducedMotion ? "auto" : "smooth" });
}

/**
 * Opens an always-available image-first view for one row and active image.
 * `viewKey` names the presentation; what it fetches and shows comes from its
 * descriptor (articlePresentation), and one that another host shows opens nothing.
 * Ordinary article state is neither read nor changed by this view.
 * `presentationChoice` is an explicit choice in the view picker's split button
 * (row_presentation/): only the row id is trusted, the permitted record and its
 * current fields are fetched again, and full IFAV opens as a text-only article
 * when that row has no permitted photo. Its history entry keeps the choice.
 * `onRowUnavailable` is called when an answered lookup has no matching row.
 * `onRowLoadFailed` reports a failed or incomplete answer, not a missing article.
 * `openBlocks` names article blocks (contract `blocks`) that start open in this
 * opening only and are brought into view; stored defaults are not changed.
 */
export async function openImageFirstView({
    imageSrc = "",
    imageRows = null,
    activeImageRow = null,
    rowItem = null,
    tableName = "",
    selectedCard = null,
    sourceMedia = null,
    restoringHistory = false,
    search,
    isCurrent = () => true,
    onAccessDenied,
    viewKey = IMAGE_FIRST_VIEW_KEY,
    presentationChoice = false,
    onRowUnavailable,
    onRowLoadFailed,
    openBlocks = [],
} = {}) {
    const presentation = articlePresentation(viewKey);
    if (!rowItem || typeof rowItem !== "object" || !tableName || presentation?.host !== "image_modal") {
        return null;
    }

    const containedFigure = presentation.media_kind === "contained_figure";
    // Blocks this opening keeps open until the reader toggles them (a card's details: Details).
    let heldBlocks = openBlocks;
    const appearanceToken = datasetAppearanceState.capture(tableName);
    const callerIsCurrent = isCurrent;
    isCurrent = () => callerIsCurrent() && datasetAppearanceState.isCurrent(appearanceToken);
    const intent = beginImageFirstViewOpen({
        tableName, rowId: rowItem.id, listPath: buildDatasetPath(tableName, DATASET_PREFIX || "/"),
        restoring: restoringHistory, isCurrent, viewKey, presentationChoice, search,
    });
    // An explicit choice, also a restored one, may show the article without a photo.
    const photoRequired = presentation.photo_required && !intent.presentationChoice;
    if (!await authorizeImageFirstView(tableName, intent.isCurrent, onAccessDenied, viewKey)) return null;
    // The opened picture starts downloading now, not after the picture list arrives.
    void decodePicture(imageSrc);
    // Reopening history always obtains current row/column permissions. Its state
    // contains only identities, never a cached copy of protected article data.
    let dataTypes = resolveRowArticleDataTypes(tableName, selectedCard);
    if (restoringHistory || !presentation.instant_open || presentationChoice) {
        const response = await fetchDatasetData({
            dataset_name: tableName, filters: { id: rowItem.id },
            view_key: presentation.projection_view_key, callerName: "openImageFirstView",
        });
        if (!intent.isCurrent()) return null;
        if (response?.error || !Array.isArray(response?.data)) {
            onRowLoadFailed?.();
            return null;
        }
        rowItem = response.data.find(row => String(row.id) === String(rowItem.id));
        if (!rowItem) {
            // Deleted, filtered out or no longer readable: the caller may say it
            // did not open, without learning which.
            onRowUnavailable?.();
            return null;
        }
        // The list behind (a reload, a further page) may be answered first: its newer
        // authorized appearance then already stands, and this row is still a permitted read.
        const appearance = { token: appearanceToken, isCurrent };
        if (response.dataset_appearance != null
            && !datasetAppearanceState.accept(tableName, response.dataset_appearance, appearance)
            && !datasetAppearanceState.isSuperseded(tableName, response.dataset_appearance, appearance)) return null;
        dataTypes = response.types || {};
        Object.defineProperty(rowItem, '__articleTableMeta', { value: response.table_meta || {}, configurable: true });
        Object.defineProperty(rowItem, '__articleColumns', { value: response.columns || Object.keys(rowItem), configurable: true });
        selectedCard = Array.from(document.getElementById(tableName + "_container")
            ?.querySelectorAll(".card[data-id]") || [])
            .find(card => String(card.dataset.id) === String(rowItem.id)) || null;
    }
    const sortedColumns = sortColumnsByRole(rowItem.__articleColumns || Object.keys(rowItem), dataTypes);
    const imageRoleColumns = sortedColumns.filter((column) =>
        parseRoleString(dataTypes[column]?.card_element || "").baseRoles.includes("image")
    );

    let closeImageFirstView = null;
    let historyEntryId = null;
    let currentImageRow = null;
    // The stage reads this array whenever it syncs, so an instant opening can
    // replace its stand-in picture with the fresh list in place.
    const imageEntries = [];
    // Before the view is committed the opening intent decides; afterwards only
    // whether this opening's own view is still the open one.
    const stillWanted = () => (historyEntryId != null ? intent.isOpen() : intent.isCurrent());
    const reducedMotion = Boolean(window.matchMedia?.("(prefers-reduced-motion: reduce)")?.matches);

    const imageRowsRequest = resolveImageRowsForView({
        rowItem,
        tableName,
        imageRoleColumns,
        imageRows,
        imageSrc,
    });
    // Settled here only to keep an early return from leaving a rejection unhandled;
    // the awaits below still receive the same outcome.
    imageRowsRequest.catch(() => undefined);

    // The article text does not depend on which pictures the view shows, so it is
    // built while the picture list and the opened picture are still loading.
    const loadArticle = async () => {
        const [currentUserProfile, storedDefaults] = await Promise.all([
            fetchCurrentUserProfile().catch(() => null),
            loadRowArticleSectionDefaults(tableName, presentation.section_key),
        ]);
        if (!stillWanted()) return null;
        const recordTitle = resolveRecordTitle({ rowItem, columns: sortedColumns, tableName,
            dataTypes, surface: 'article', currentUserID: currentUserProfile?.user_id });
        const buildContent = async (chosenLanguage) => {
            const sectionDefaults = withArticleBlocksOpen(storedDefaults, heldBlocks);
            const { rowArticleContentElement: content } = await buildRowArticleContent(
                rowItem, tableName, dataTypes, sortedColumns, currentUserProfile?.user_id ?? null,
                { sectionDefaults, presentationKey: viewKey,
                    ...(presentation.language_redraw ? { chosenLanguage } : {}) },
            );
            if (!content || !datasetAppearanceState.isCurrent(appearanceToken)) return null;
            content.querySelectorAll(":scope > .big_card_image").forEach(image => image.remove());
            content.classList.add("image_first_view_article_content");
            placeRowArticleDetails(content, image_first_view_details_position);
            // The site's default and the tab's remembered choice would otherwise close it again.
            holdDisclosureOpen(content, heldBlocks);
            return content;
        };
        const language = getLanguageWithBrowserFallback();
        const contentRequest = buildContent(language);
        contentRequest.catch(() => undefined);
        return { recordTitle, buildContent, language, contentRequest };
    };
    const articleRequest = loadArticle();
    articleRequest.catch(() => undefined);

    // A restored address names the picture the viewer last showed; a clicked thumbnail
    // or article image arrives as activeImageRow, or as the opened imageSrc.
    const pickShownRow = (rows, cardPicture, openedImageChosen) => resolveActiveImageRow(
        rows,
        intent.image ? null : activeImageRow,
        intent.image || (openedImageChosen ? imageSrc : ""),
        cardPicture,
    );
    const buildStage = (rowLabel) => buildRowArticleImageFirstStage({
        imageEntries,
        getActiveRow: () => currentImageRow,
        onSelectRow: (row) => {
            currentImageRow = row;
            updateImageFirstViewImage(historyEntryId, row?.filename || "");
        },
        resolvePath: resolveImagePath,
        resolveAlt: resolveImageAltText,
        tableName,
        rowLabel,
        onBackdropActivate: () => closeImageFirstView?.(),
    });

    // Page's own top bar (row_article_page_topbar.js), and what its menu or filter
    // button asks to happen once the Page has closed.
    let pageTopBar = null;
    let afterPageClose = null;

    const shell = document.createElement("div");
    shell.classList.add("image_first_view");
    datasetAppearanceState.bind(shell, tableName);
    shell.dataset.testid = "image-first-view";
    shell.dataset.articlePresentation = viewKey;
    // The reader's own toggle ends the hold, also for a redraw in another language.
    shell.addEventListener("animated-disclosure-user-toggle", (event) => {
        heldBlocks = heldBlocks.filter(key => key !== event.target?.dataset?.articleDisclosureKey);
    });
    // The browser tab is named after the article on screen (image_first_article_presence.js).
    markImageFirstArticle(shell, tableName);
    const announceArticle = () => announceImageFirstArticle(tableName);
    // Ownership belongs to this disposable dialog content, never the singleton
    // overlay. Close removes it; reuse replaces it, including photo transitions.
    if (presentationChoice) shell.dataset.rowPresentationOwner = tableName;
    // The centered article leaves real background beside its text, outside the
    // image stage. Close only on that shell, never through article controls or
    // a text-selection drag that began inside the content.
    let pointerStartedOnBackground = false;
    shell.addEventListener("pointerdown", (event) => {
        pointerStartedOnBackground = event.target === shell;
    });
    shell.addEventListener("click", (event) => {
        if (event.target === shell && (event.detail === 0 || pointerStartedOnBackground)) {
            closeImageFirstView?.();
        }
        pointerStartedOnBackground = false;
    });

    let rowNavigation = null;
    if (presentation.record_navigation && enable_experimental_row_article_row_navigation) {
        const cardContainer = selectedCard?.closest?.(".card_container");
        rowNavigation = buildRowArticleRowNavigation({
            cardContainer,
            currentRowId: rowItem.id,
            onNavigate: (targetRow, targetCard) => {
                const restoreNavigation = lockRowNavigation(rowNavigation);
                void openImageFirstView({
                    // A chosen view reads each record afresh, never the card's last picture.
                    imageSrc: intent.presentationChoice ? "" : resolveCardImageSource(targetCard),
                    rowItem: targetRow,
                    tableName,
                    selectedCard: targetCard,
                    viewKey,
                    presentationChoice: intent.presentationChoice,
                }).catch((error) => {
                    console.warn(
                        "image-first record transition failed",
                        error?.message || error,
                    );
                }).finally(restoreNavigation);
            },
        });
    }
    const ariaLabel = getTranslationForKey("open_article") || "Open article";
    const topControlElements = rowNavigation ? [rowNavigation] : [];
    const mount = (image) => {
        historyEntryId = intent.commit(image);
        if (!historyEntryId) return null;
        const onClose = () => {
            shell.remove();
            pageTopBar?.destroy();
            const ownClose = imageFirstViewDidClose(historyEntryId);
            const action = afterPageClose;
            afterPageClose = null;
            // A navigation that took the view over (Back during the exit) decides
            // where the reader goes; the bar's request is then dropped. The dialog
            // returns focus in a timer queued after this callback, so the action
            // waits one turn more and its own focus (the filters' heading) stays.
            if (action && ownClose) setTimeout(() => setTimeout(action, 0), 0);
        };
        const modalResult = transitionImageFirstModalContent({
            contentElement: shell,
            ariaLabel,
            topControlElements,
            onClose,
        }) || openImageModalContent({
            contentElement: shell,
            classNames: ["image_first_view_modal", ...(containedFigure ? ["image_first_page_modal"] : [])],
            overlayClassNames: ["image_first_view_overlay"],
            ariaLabel,
            topControlElements,
            onClose,
        });
        attachImageFirstView(historyEntryId, modalResult);
        closeImageFirstView = modalResult?.close || null;
        return modalResult;
    };

    // A fresh opening from a photo already on screen starts growing at once from
    // that photo. Records handed over inside an open view, restored or chosen
    // views, Page, galleries and non-photo media wait for their data as before.
    const shownCardPhoto = presentation.instant_open && !restoringHistory && !presentationChoice
        && !(Array.isArray(imageRows) && imageRows.length > 0)
        && !isImageFirstModalOpen()
        ? resolveShownCardPhoto(sourceMedia)
        : "";
    if (shownCardPhoto) {
        const shownRow = { asset_kind: "image", filename: shownCardPhoto, is_image_first_fallback: true };
        imageEntries.push({ row: shownRow, index: 0 });
        currentImageRow = shownRow;
        // The viewer is not known yet; the full record label follows with the article.
        const stage = buildStage(resolveRecordTitle({ rowItem, columns: sortedColumns, tableName,
            dataTypes, surface: 'article', currentUserID: null }).text);
        await stage.whenTransitionMediaReady();
        if (!intent.isCurrent()) return null;
        shell.append(stage.element);
        if (!reducedMotion) activateImageFirstStageTransitionMedia(stage.element);
        // The address names the picture once the fresh list confirms it.
        const modalResult = mount("");
        if (!modalResult) return null;
        // Leaves the view this opening put up. A newer opening still pending will
        // replace the view itself: closing now would let the close animation finish
        // on that opening's record (or, without motion, cancel the opening).
        const leaveView = () => {
            if (intent.isOpen() && intent.isLatest()) closeImageFirstView?.();
        };
        // Leaves the view when its data may no longer be shown here; says whether
        // this opening should keep completing it.
        const keepCompleting = () => {
            if (!intent.isOpen()) return false;
            if (datasetAppearanceState.isCurrent(appearanceToken)) return true;
            leaveView();
            return false;
        };
        try {
            const { rows, cardPicture, openedImageChosen } = await imageRowsRequest;
            if (!keepCompleting()) return null;
            if (rows.length === 0) {
                // The fresh list no longer offers a picture: leave at once instead of
                // keeping the card's copy on screen.
                leaveView();
                return null;
            }
            const shownPicture = pickShownRow(rows, cardPicture, openedImageChosen);
            imageEntries.splice(0, imageEntries.length, ...rows.map((row, index) => ({ row, index })));
            currentImageRow = shownPicture;
            // A newer opening still pending must keep the address it captured.
            if (intent.isLatest()) updateImageFirstViewImage(historyEntryId, shownPicture?.filename || "");
            // The card's copy stays only while the fresh list confirms that very
            // picture and its full size decodes; any other picture replaces it now.
            const sameAsShown = resolveRowArticlePictureIdentity(shownPicture?.filename || "")
                === resolveRowArticlePictureIdentity(imageSrc);
            const fullPicture = sameAsShown ? decodePicture(shownPicture.filename) : null;
            stage.sync({ keepMedia: sameAsShown });

            const article = await articleRequest;
            const content = article ? await article.contentRequest : null;
            if (!keepCompleting()) return null;
            if (!content) {
                leaveView();
                return null;
            }
            stage.setRowLabel(article.recordTitle.text);
            shell.append(content);
            announceArticle();
            void revealOpenedArticleBlock(shell, modalResult, openBlocks, { isWanted: stillWanted, reducedMotion });

            if (fullPicture) {
                await fullPicture;
                if (!keepCompleting()) return null;
                // A picture the viewer chose meanwhile has already replaced the copy.
                if (currentImageRow === shownPicture) stage.sync();
            }
            return modalResult;
        } catch (error) {
            leaveView();
            throw error;
        }
    }

    const article = await articleRequest;
    if (!article || !stillWanted()) return null;
    const { rows: resolvedRows, cardPicture, openedImageChosen } = await imageRowsRequest;
    if (!stillWanted() || (photoRequired && resolvedRows.length === 0)) {
        return null;
    }
    currentImageRow = pickShownRow(resolvedRows, cardPicture, openedImageChosen);
    imageEntries.push(...resolvedRows.map((row, index) => ({ row, index })));
    const stage = containedFigure ? buildRowArticlePageImage({
        imageRow: currentImageRow, imageRows: resolvedRows, resolvePath: resolveImagePath, resolveAlt: resolveImageAltText,
        // Browsing replaces the entry's picture in the address; Back never steps through pictures.
        onSelect: (row) => {
            currentImageRow = row;
            updateImageFirstViewImage(historyEntryId, row?.filename || "");
        },
    }) : resolvedRows.length === 0 ? null : buildStage(article.recordTitle.text);
    if (!stage && photoRequired) {
        return null;
    }

    const [rowArticleContentElement] = await Promise.all([
        article.contentRequest, stage?.whenTransitionMediaReady?.(),
    ]);
    if (!rowArticleContentElement || !stillWanted()) return null;

    if (containedFigure) {
        shell.classList.add("image_first_page_view");
        pageTopBar = buildRowArticlePageTopBar({
            tableName,
            onClose: () => closeImageFirstView?.(),
            onLeave: (action) => {
                afterPageClose = action;
                closeImageFirstView?.();
            },
        });
        if (stage) rowArticleContentElement.prepend(stage.element);
        shell.append(pageTopBar.element, rowArticleContentElement);
    } else if (stage) {
        shell.append(stage.element, rowArticleContentElement);
    } else {
        // Text-only IFAV: the chosen row has no permitted photo, so no stage or placeholder.
        shell.classList.add("image_first_view--text-only");
        shell.append(rowArticleContentElement);
    }
    if (stage && !containedFigure && !reducedMotion) {
        activateImageFirstStageTransitionMedia(stage.element);
    }
    const modalResult = mount(currentImageRow?.filename || "");
    if (!historyEntryId) {
        pageTopBar?.destroy();
        return null;
    }
    pageTopBar?.bindScroll(modalResult?.modal?.querySelector(":scope > .modal_body"));
    announceArticle();
    void revealOpenedArticleBlock(shell, modalResult, openBlocks, { isWanted: stillWanted, reducedMotion,
        topInset: () => pageTopBar?.element.offsetHeight || 0 });
    if (presentation.language_redraw && modalResult) {
        // The article is drawn again when the reading language changes; its heading may differ.
        void bindPageArticleReading(shell, rowArticleContentElement, article.buildContent, article.language, announceArticle);
    }
    // The stage builder performs its initial synchronization before returning.
    // Rebuilding the same media after the modal animation has started forces
    // Firefox to decode and paint SVG presentations during their first frame.
    // Later image changes still synchronize through the stage's own controls.
    return modalResult;
}
