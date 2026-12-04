// row_article_page_image.js
// Builds the optional contained picture inside the Page article's text column.
// Pairs the selected, authorized asset with its localized caption, and browses the row's pictures
// with the ordinary article's controls (owner K64, 4.12.2026): arrows, position, keys and swipes.
// Missing and failed media leave no box, placeholder or broken-image affordance.
import { setRowArticleImageCaption } from './row_article_image_caption.js';
import { registerCardResource } from './card_resource_lifecycle.js';
import { buildRowArticleImageArrow, buildRowArticleImagePosition } from './row_article_image_controls.js';
import { bindRowArticleImageNavigation } from './row_article_image_navigator.js';
import { installImageControlsIdle } from './image_controls_idle.js';
import { rowArticleImageRowsMatch } from './row_article_image_rows.js';

/**
 * `imageRow` is the picture the Page opens on; `imageRows` are the row's pictures in
 * the article's order. `onSelect(row)` is told when the reader browses to another one.
 * The whole picture stays visible (contained); the frame, arrows and position are the
 * ordinary article's, so a single picture shows "1 / 1" with both arrows disabled, as there.
 */
export function buildRowArticlePageImage({ imageRow, imageRows = [], resolvePath, resolveAlt, onSelect }) {
    if (!imageRow?.filename) return null;
    const rows = imageRows.filter(row => row?.filename);
    if (!rows.some(row => rowArticleImageRowsMatch(row, imageRow))) rows.unshift(imageRow);
    let index = Math.max(0, rows.findIndex(row => rowArticleImageRowsMatch(row, imageRow)));

    const element = document.createElement('figure');
    element.className = 'row_article_page_image';
    element.dataset.testid = 'row-article-page-image';
    element.hidden = true;
    const caption = document.createElement('figcaption');
    caption.className = 'row_article_image_caption';
    caption.dataset.testid = 'row-article-page-image-caption';
    setRowArticleImageCaption(caption, rows[index]);

    const frame = document.createElement('div');
    frame.className = 'row_article_inline_media row_article_page_image_frame';
    frame.dataset.testid = 'row-article-inline-media';
    frame.tabIndex = 0;
    frame.setAttribute('role', 'group');
    frame.setAttribute('aria-roledescription', 'carousel');
    frame.dataset.ariaLabelLangKey = 'images';
    frame.setAttribute('aria-label', 'Images');

    let shownImage = document.createElement('img');
    let shownOnce = false;
    let pending = null;

    // Load replacements off-screen. Changing the mounted image's src can clear
    // Chromium's currentSrc and pixels before the new image arrives.
    function loadPicture(row, image = document.createElement('img')) {
        pending?.abort();
        const request = new AbortController();
        pending = request;
        const options = { signal: request.signal };
        const finish = () => {
            if (pending !== request) return false;
            pending = null;
            request.abort();
            return true;
        };
        const reveal = () => {
            if (!finish()) return;
            if (shownImage !== image) {
                shownImage.replaceWith(image);
                shownImage = image;
            }
            if (image.naturalWidth && image.naturalHeight) {
                element.style.setProperty('--page-image-ratio', String(image.naturalWidth / image.naturalHeight));
            }
            setRowArticleImageCaption(caption, row);
            frame.style.removeProperty('min-height');
            shownOnce = true;
            image.hidden = false;
            element.hidden = false;
        };
        image.addEventListener('load', reveal, options);
        image.addEventListener('error', () => {
            if (!finish()) return;
            if (!shownOnce) {
                element.remove();
                return;
            }
            // Keep the frame and navigation available, without painting or crediting a failed picture.
            shownImage.hidden = true;
            setRowArticleImageCaption(caption, null);
        }, options);
        image.hidden = true;
        image.alt = resolveAlt(row);
        image.src = resolvePath(row.filename);
        if (image.complete && image.naturalWidth > 0) reveal();
    }

    const previous = buildRowArticleImageArrow('previous', () => show(index - 1));
    const next = buildRowArticleImageArrow('next', () => show(index + 1));
    const position = buildRowArticleImagePosition();
    const topControls = document.createElement('div');
    topControls.className = 'row_article_inline_top_controls';
    topControls.append(position);
    frame.append(shownImage, previous, next, topControls);
    element.append(frame, caption);
    // The dialog's close disposes the article's resources, this idle timer among them.
    registerCardResource(frame, installImageControlsIdle(frame, 'article-image-controls-active'));
    const navigation = new AbortController();
    registerCardResource(frame, () => {
        navigation.abort();
        pending?.abort();
        pending = null;
    });

    function paintControls() {
        previous.disabled = index === 0;
        next.disabled = index === rows.length - 1;
        position.textContent = (index + 1) + ' / ' + rows.length;
    }
    /** Shows the picture at nextIndex; the position and address follow at once, its caption once it has loaded. */
    function show(nextIndex) {
        if (nextIndex < 0 || nextIndex >= rows.length || nextIndex === index) return;
        index = nextIndex;
        const row = rows[index];
        // Preserve the old frame height if the incoming picture fails.
        if (shownOnce && !shownImage.hidden) frame.style.minHeight = `${Math.round(frame.getBoundingClientRect().height)}px`;
        loadPicture(row);
        paintControls();
        onSelect?.(row);
    }
    bindRowArticleImageNavigation(frame, { step: delta => show(index + delta),
        canInteract: () => element.isConnected, signal: navigation.signal });
    paintControls();

    loadPicture(rows[index], shownImage);
    return { element };
}
