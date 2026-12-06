// front_page_share_image_control.js
// Stages the site's link-preview image and its removal before saving (K68).
// Connects a local PNG or JPEG file with the protected upload API and shows the shared crop.
// Keeps file checks, preview URLs and the saved setting's error inside one control.

import { endpoint_router } from '../endpoints/endpoint_router.js';
import {
    frontPageButton, frontPageField, frontPageLabel, frontPageSection, frontPageStatus,
} from './front_page_settings_controls.js';

// The server accepts at most this many bytes; one more is refused on both sides.
const MAX_FILE_BYTES = 10 * 1024 * 1024;
const IMAGE_EXTENSIONS = { 'image/png': /\.png$/i, 'image/jpeg': /\.jpe?g$/i };
// The server refuses a picture smaller than half of its 1200 × 630 frame.
const MIN_WIDTH = 600;
const MIN_HEIGHT = 315;
const STORED_KEY = /^site_media\/share\/original\/([^/]+)$/;

/** The cropped variant every page head shares, or '' for no stored image. */
export function shareImagePreviewUrl(stored) {
    const match = stored?.storage_key?.match(STORED_KEY);
    return match ? `/storage/site_media/share/1200x630/${encodeURIComponent(match[1])}` : '';
}

/** Builds a draft control; save() writes only the share image, never another Home setting. */
export function createFrontPageShareImageControl({ onChange, report }) {
    const element = frontPageSection('front_page_share_image');
    element.dataset.testid = 'front-page-share-image';
    const errorMessage = frontPageStatus('share-image-error');
    const help = frontPageLabel(document.createElement('p'), 'front_page_share_image_help');
    const fileInput = Object.assign(document.createElement('input'), {
        type: 'file', accept: '.png,.jpg,.jpeg,image/png,image/jpeg',
    });
    // The 1200:630 box with a centred cover fit shows a local file exactly as the
    // server will crop it; a saved image is already the crop.
    const preview = document.createElement('img');
    preview.className = 'front-page-settings-share-preview';
    preview.alt = ''; // Decorative crop preview; the original name is printed separately.
    const filename = document.createElement('p');
    filename.className = 'front-page-settings-filename';
    const removeButton = frontPageButton('front_page_remove_share_image', 'share-image-remove');
    const saveButton = frontPageButton('save', 'share-image-save', true);
    const status = frontPageStatus('share-image-status');
    element.append(help, errorMessage, frontPageField('front_page_upload_share_image', fileInput, 'share-image-file'),
        filename, preview, removeButton, saveButton, status);

    let stored = null;
    let storedError = false;
    let selectedFile = null;
    let previewUrl = '';
    let removing = false;
    let disposed = false;

    function revokePreview() {
        if (previewUrl) URL.revokeObjectURL(previewUrl);
        previewUrl = '';
    }

    function dirty() {
        return removing || Boolean(selectedFile);
    }

    function update() {
        const source = removing ? '' : previewUrl || shareImagePreviewUrl(stored);
        preview.hidden = !source;
        if (!source) preview.removeAttribute('src');
        else if (preview.getAttribute('src') !== source) preview.src = source;
        removeButton.disabled = removing || !(selectedFile || stored || storedError);
        saveButton.disabled = !dirty();
        filename.textContent = removing ? '' : selectedFile?.name || stored?.original_name || '';
        errorMessage.hidden = !storedError;
        if (storedError) frontPageLabel(errorMessage, 'front_page_share_image_error');
        else { errorMessage.textContent = ''; delete errorMessage.dataset.langKey; }
        if (dirty()) frontPageLabel(status, 'unsaved_changes');
        else { status.textContent = ''; delete status.dataset.langKey; }
        onChange();
    }

    function setSnapshot(image, error = '') {
        stored = image || null;
        storedError = Boolean(error);
        selectedFile = null;
        removing = false;
        revokePreview();
        fileInput.value = '';
        update();
    }

    function refuseSelection() {
        report('front_page_share_image_invalid');
        selectedFile = null;
        revokePreview();
        fileInput.value = '';
        update();
    }

    function selectFile(file) {
        if (disposed || !file) return;
        if (!IMAGE_EXTENSIONS[file.type]?.test(file.name) || file.size === 0 || file.size > MAX_FILE_BYTES) {
            refuseSelection();
            return;
        }
        revokePreview();
        selectedFile = file;
        previewUrl = URL.createObjectURL(file);
        removing = false;
        update();
    }

    fileInput.addEventListener('change', () => selectFile(fileInput.files?.[0]));
    // A picture the server would refuse is refused here already, once its size is known.
    preview.addEventListener('load', () => {
        if (!selectedFile || preview.getAttribute('src') !== previewUrl) return;
        if (preview.naturalWidth < MIN_WIDTH || preview.naturalHeight < MIN_HEIGHT) refuseSelection();
    });
    removeButton.addEventListener('click', () => {
        selectedFile = null;
        revokePreview();
        fileInput.value = '';
        removing = Boolean(stored || storedError);
        update();
    });

    return {
        element, saveButton, dirty, setSnapshot, update,
        async save(signal) {
            const options = { method: removing ? 'DELETE' : 'POST', suppressErrorToast: true, signal };
            if (!removing) {
                const body = new FormData();
                body.append('share_image', selectedFile);
                options.body_data = body;
            }
            const response = await endpoint_router('adminFrontPageShareImage', options);
            if (!disposed) {
                setSnapshot(response.share_image);
                frontPageLabel(status, 'settings_saved');
            }
        },
        destroy() {
            disposed = true;
            revokePreview();
        },
    };
}
