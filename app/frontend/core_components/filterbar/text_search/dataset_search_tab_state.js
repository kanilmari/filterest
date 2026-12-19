// dataset_search_tab_state.js
// Keeps the dataset search's tab snapshot and pending work tied to its verified reader.
// Reuses the session service for verification and the browser policy for sign-out clearing.

import { getVerifiedSessionIdentity, subscribeToSessionGeneration,
    subscribeToVerifiedSessionIdentity } from '../../auth/session_generation_store.js';
import { BROWSER_DATA_CLEARED_EVENT, TAB_ONLY_KEY_PREFIXES } from '../../state_stores/browser_data_policy.js';
import { readTabSessionValue, removeTabSessionValue, writeTabSessionValue } from '../../state_stores/tab_session_storage.js';

const { searchState: storageKey, searchHistory, searchDraft, searchLocationChoice, searchLocation } = TAB_ONLY_KEY_PREFIXES;
const legacyPrefixes = [searchHistory, searchDraft, searchLocationChoice, searchLocation];
const retainedReasons = new Set(['bootstrap', 'suspend', 'resume', 'restore']);
const subscribers = new Set();
let lastViewer = null;
let revision = 0;
let guestDatasets = {};

function readSnapshot(viewerID) {
    let snapshot;
    try { snapshot = JSON.parse(readTabSessionValue(storageKey)); } catch { /* Invalid old data. */ }
    if (snapshot?.viewerID === viewerID && snapshot.datasets && typeof snapshot.datasets === 'object'
        && !Array.isArray(snapshot.datasets)) return snapshot;
    removeTabSessionValue(storageKey);
    return { viewerID, datasets: {} };
}

function resetSearchSession(reason) {
    revision += 1;
    guestDatasets = {};
    if (!retainedReasons.has(reason)) {
        removeTabSessionValue(storageKey);
        lastViewer = null;
    }
    for (const subscriber of subscribers) subscriber(reason);
}

subscribeToSessionGeneration(reason => {
    // Taking focus away from a visible page (for example to the address bar)
    // keeps its controls. An actual suspension must cover them before they wake.
    if (reason !== 'blur' && reason !== 'focus') resetSearchSession(reason);
});

subscribeToVerifiedSessionIdentity(viewerID => {
    if (lastViewer !== null && lastViewer !== viewerID) resetSearchSession('viewer-changed');
    lastViewer = viewerID;
    if (viewerID === 1) removeTabSessionValue(storageKey);
    else readSnapshot(viewerID);
});

if (typeof window !== 'undefined') {
    window.addEventListener(BROWSER_DATA_CLEARED_EVENT, () => resetSearchSession('cleared'));
}

export function getSearchSessionRevision() { return revision; }

export function subscribeToSearchSessionReset(subscriber) {
    subscribers.add(subscriber);
    return () => subscribers.delete(subscriber);
}

/** Restore only the current reader's data, and retire ownerless values for this dataset. */
export function readDatasetSearchTabState(dataset) {
    const viewerID = getVerifiedSessionIdentity();
    if (viewerID === null) return {};
    for (const prefix of legacyPrefixes) removeTabSessionValue(`${prefix}${dataset}`);
    // The guest principal is shared by anonymous sessions. Keep its values only
    // in the running view, and drop them when that view resumes or resets.
    const datasets = viewerID === 1 ? guestDatasets : readSnapshot(viewerID).datasets;
    const state = Object.hasOwn(datasets, dataset) ? datasets[dataset] : null;
    return state && typeof state === 'object' ? state : {};
}

/** Mutate only data this tab can attribute to a verified reader now. */
export function writeDatasetSearchTabState(dataset, changes) {
    const viewerID = getVerifiedSessionIdentity();
    if (viewerID === null) return;
    if (viewerID === 1) {
        const previous = Object.hasOwn(guestDatasets, dataset) ? guestDatasets[dataset] : {};
        guestDatasets = { ...guestDatasets, [dataset]: { ...previous, ...changes } };
        return;
    }
    const snapshot = readSnapshot(viewerID);
    const previous = Object.hasOwn(snapshot.datasets, dataset) ? snapshot.datasets[dataset] : {};
    snapshot.datasets = { ...snapshot.datasets, [dataset]: { ...previous, ...changes } };
    writeTabSessionValue(storageKey, JSON.stringify(snapshot));
}
