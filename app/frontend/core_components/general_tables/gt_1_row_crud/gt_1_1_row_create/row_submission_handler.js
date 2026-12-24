// row_submission_handler.js
// Handles add-row form actions, submission flow, and success cleanup.
// Bridges modal UI events, endpoint submission, translations, and dataset refresh behavior.
// Exists to keep row-creation submit/cancel behavior out of the form-building layer.

import { isRequiredForeignKeyColumn } from "./row_input_builder_helpers.js";
import { mediaLibraryText } from "../../../../reusable_components/media_library_picker/media_library_picker.js";
import { getLanguageWithBrowserFallback } from "../../../state_stores/lang_preference_reader.js";
import { hideModal } from "../../../../reusable_components/modal/modal_builder.js";
import { refreshTableUnified } from "../gt_1_2_row_read/table_refresh_unified.js";
import { endpoint_router } from "../../../endpoints/endpoint_router.js";
import { getDatasetNameByUID } from "./row_api_fetcher.js";
import {
    showSuccessToast,
    showWarningToast,
} from "../../../../reusable_components/notifications/toast_notification_printer.js";
import { getTranslationForKey } from "../../../lang/translation_handler.js";
import { applySelectedFileMetadata, isSharedAssetChildState } from "./row_relation_builder.js";

// The server keeps one receipt per attempt id (#194): a resend with the same id
// and content returns the first save's result instead of saving the row again.
const SUBMISSION_ATTEMPT_FIELD = "submission_attempt_id";
const SUBMISSION_ATTEMPT_STATE_KEY = "_submissionAttemptId";

/** Lisää lomakkeen alalaitaan Peruuta- ja Lisää-painikkeet */
export function appendFormActions(form, table_uid, columns, modal_form_state, clearStateCallback) {
    const form_actions = document.createElement("div");
    form_actions.classList.add("form-actions");

    const cancel_button = document.createElement("button");
    cancel_button.type = "button";
    cancel_button.textContent = "Peruuta muutokset";
    cancel_button.dataset.langKey = "cancel_changes";
    cancel_button.dataset.testid = "btn-cancel-add-row";
    cancel_button.classList.add("cancel-button");
    cancel_button.addEventListener("click", () => {
        if (clearStateCallback) clearStateCallback();
        hideModal();
    });

    const submit_button = document.createElement("button");
    submit_button.type = "submit";
    // submit_button.textContent = 'Lisää';
    submit_button.dataset.langKey = "add";
    submit_button.dataset.testid = "btn-add-row-submit";
    submit_button.classList.add("submit-button");

    form_actions.appendChild(cancel_button);
    form_actions.appendChild(submit_button);
    const formSections = form.querySelectorAll(":scope > section[data-form-section]");
    const finalSection = formSections.item(formSections.length - 1);
    (finalSection || form).appendChild(form_actions);

    form.addEventListener("submit", async (e) => {
        e.preventDefault();
        if (!e.submitter || e.submitter !== submit_button) {
            return;
        }
        await submit_new_row(table_uid, form, columns, modal_form_state, clearStateCallback);
    });
    form.addEventListener("reset", () => {
        if (clearStateCallback) clearStateCallback();
    });
}

/** Lomakkeen submit: lähetetään päärivi, asset-lapset ja olemassa olevien rivien liitokset. */
async function submit_new_row(table_uid, form, columns, modal_form_state, clearStateCallback) {
    // Custom FK comboboxes submit hidden values, which browser required-field
    // validation does not inspect. Reveal/focus their existing form section.
    const missingRelation = columns.find((column) =>
        isRequiredForeignKeyColumn(column)
        && !String(form.elements[column.column_name]?.value ?? "").trim()
    );
    if (missingRelation) {
        const control = form.elements[missingRelation.column_name];
        control?.dispatchEvent(new Event("invalid", { cancelable: true }));
        const chooser = control?.closest("fieldset")?.querySelector('[role="combobox"]');
        chooser?.setAttribute("aria-invalid", "true");
        chooser?.focus();
        const label = getTranslationForKey(missingRelation.lang_key || missingRelation.column_name,
            { fallback: missingRelation.column_name, countUsage: false });
        showWarningToast(`${getTranslationForKey("choose_from_existing") || "Choose from existing…"}: ${label}`);
        return;
    }

    const formData = new FormData();

    const mainData = {};
    columns.forEach((column) => {
        let value = form.elements[column.column_name]?.value ?? "";
        if (column.data_type.toLowerCase() === "boolean") {
            value = form.elements[column.column_name].checked;
        }
        // An empty optional import key means an ordinary form submission.
        // Preserve nonempty keys verbatim so database import guards still apply.
        if (column.omit_empty_import_key === true && column.column_default === ""
            && column.column_name === "external_id" && value === ""
            && column.data_type.toLowerCase() === "text"
            && column.is_nullable?.toLowerCase() === "yes"
            && columns.some(c => c.column_name === "published" && c.data_type.toLowerCase() === "boolean")) {
            return;
        }
        mainData[column.column_name] = value;
    });

    const { childRowsToSend, childFiles } = collectChildRowsForSubmission(
        modal_form_state["_childRowsArray"]
    );
    if (childRowsToSend.length > 0) {
        mainData["_childRows"] = childRowsToSend;
    }

    const existingImages = collectExistingImagesForSubmission(modal_form_state["_childRowsArray"]);
    if (existingImages.length > 0) mainData._existingImages = existingImages;

    const existingLinks = collectExistingLinksForSubmission(
        modal_form_state._existingRelationLinks
    );
    if (existingLinks.length > 0) {
        mainData._existingLinks = existingLinks;
    }

    const mainDataJSON = JSON.stringify(mainData);
    formData.append("jsonPayload", mainDataJSON);
    formData.append(SUBMISSION_ATTEMPT_FIELD, currentSubmissionAttemptId(modal_form_state));

    childFiles.forEach((file, index) => {
        if (file) {
            formData.append(`file_child_${index}`, file);
        }
    });

    try {
        const datasetName = getDatasetNameByUID(table_uid);
        await endpoint_router('addRowMultipart', {
            method: 'POST',
            url_params: `?dataset=${datasetName}`,
            body_data: formData,
        });

        // Confirmed: the next save from this form is a new intentional save.
        delete modal_form_state[SUBMISSION_ATTEMPT_STATE_KEY];
        showSuccessToast(getTranslationForKey('row_added_successfully') || "Rivi lisätty onnistuneesti!");
        if (clearStateCallback) clearStateCallback();
        hideModal();

        // Uusi "refresh" unifyed-tavalla:
        await refreshTableUnified(datasetName, {
            offsetOverride: 0, // Aloitetaan nollasta, jotta uusi rivi näkyy ylhäältä
            skipUrlParams: true, // Ei huomioida URL-parametreja
        });
    } catch (error) {
        console.warn("virhe uuden rivin lisäämisessä (multipart):", error);
        const reuseError = String(error?.message || "").includes("media_reuse");
        showWarningToast(
            (reuseError ? mediaLibraryText("unavailable", getLanguageWithBrowserFallback, getTranslationForKey) : error?.message)
            || getTranslationForKey("failed_to_save")
            || "The row could not be saved. Check every required language."
        );
    }
}

/**
 * Returns this form's attempt id, creating it before the first send. A failed or
 * unanswered send keeps it, so pressing Add again is recognised as the same save;
 * only a confirmed save clears it. It lives in the open form's memory only.
 */
function currentSubmissionAttemptId(modal_form_state) {
    if (!modal_form_state[SUBMISSION_ATTEMPT_STATE_KEY]) {
        modal_form_state[SUBMISSION_ATTEMPT_STATE_KEY] = newSubmissionAttemptId();
    }
    return modal_form_state[SUBMISSION_ATTEMPT_STATE_KEY];
}

function newSubmissionAttemptId() {
    if (typeof globalThis.crypto?.randomUUID === "function") {
        return globalThis.crypto.randomUUID();
    }
    // A random version 4 UUID where randomUUID is missing (it needs a secure context).
    const bytes = globalThis.crypto.getRandomValues(new Uint8Array(16));
    bytes[6] = (bytes[6] & 0x0f) | 0x40;
    bytes[8] = (bytes[8] & 0x3f) | 0x80;
    const hex = Array.from(bytes, (byte) => byte.toString(16).padStart(2, "0")).join("");
    return `${hex.slice(0, 8)}-${hex.slice(8, 12)}-${hex.slice(12, 16)}-${hex.slice(16, 20)}-${hex.slice(20)}`;
}

export function collectChildRowsForSubmission(childRowsArray = []) {
    const childRowsToSend = [];
    const childFiles = [];

    if (!Array.isArray(childRowsArray) || childRowsArray.length === 0) {
        return { childRowsToSend, childFiles };
    }

    childRowsArray.forEach((child) => {
        if (!shouldSubmitChildRow(child)) {
            return;
        }

        expandChildRowsForSubmission(child).forEach((expandedChild) => {
            childRowsToSend.push(expandedChild);
            childFiles.push(expandedChild._actualFileObject || null);
        });
    });

    return { childRowsToSend, childFiles };
}

export function shouldSubmitChildRow(child) {
    if (!child || typeof child !== "object") {
        return false;
    }

    if (isSharedAssetChildState(child)) {
        if (Array.isArray(child._actualFileObjects)) {
            return child._actualFileObjects.length > 0;
        }
        return Boolean(child._actualFileObject);
    }
    if (child.ownedChildKind === "location") {
        return Object.values(child.data || {}).some(hasMeaningfulChildValue);
    }
    return false;
}

function hasMeaningfulChildValue(value) {
    if (value === null || value === undefined) return false;
    if (typeof value === "string") return value.trim() !== "";
    if (Array.isArray(value)) return value.some(hasMeaningfulChildValue);
    if (typeof value === "object") return Object.values(value).some(hasMeaningfulChildValue);
    return true;
}

export function collectExistingLinksForSubmission(existingRelationLinks = []) {
    if (!Array.isArray(existingRelationLinks)) return [];
    return existingRelationLinks.flatMap((relation) => {
        const relationId = Number(relation?.relationId);
        const rowIds = Array.from(new Set(
            (Array.isArray(relation?.rowIds) ? relation.rowIds : [])
                .map((rowId) => Number(rowId))
                .filter((rowId) => Number.isSafeInteger(rowId) && rowId > 0)
        ));
        if (!Number.isSafeInteger(relationId) || relationId <= 0 || rowIds.length === 0) {
            return [];
        }
        return [{
            relationKind: relation.relationKind,
            relationId,
            rowIds,
        }];
    });
}

function expandChildRowsForSubmission(child) {
    const selectedFiles = readSelectedFiles(child);
    if (selectedFiles.length === 0) {
        return [{ ...child }];
    }

    return selectedFiles.map((file) => {
        const safeChild = {
            ...child,
            data: {
                ...(child.data || {}),
            },
            _actualFileObject: file,
        };
        delete safeChild._actualFileObjects;
        applySelectedFileMetadata(safeChild, child.fileUploadSpec, file);
        return safeChild;
    });
}

function readSelectedFiles(child) {
    if (Array.isArray(child?._actualFileObjects) && child._actualFileObjects.length > 0) {
        return child._actualFileObjects.filter(Boolean);
    }
    if (child?._actualFileObject) {
        return [child._actualFileObject];
    }
    return [];
}


// Stored image selections are IDs only; no caller-provided path can bypass the
// server's source authorization and same-dataset audience check.
export function collectExistingImagesForSubmission(children = []) {
    if (!Array.isArray(children)) return [];
    return children.flatMap((child) => {
        const selected = child?._existingImage;
        if (!Number.isSafeInteger(selected?.relation_id) || selected.relation_id <= 0 ||
            !Number.isSafeInteger(selected?.source_row_id) || selected.source_row_id <= 0) return [];
        return [{ relation_id: selected.relation_id, source_row_id: selected.source_row_id }];
    });
}
