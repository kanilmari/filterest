// supplemental_dataset_search.js
// Coordinates bounded read-only searches in the current permitted main-tab datasets.
// Connects the shared tab snapshot and each dataset's own listing to compact localized result groups.
// Follows every dataset's read right and nothing else: AI search is a separate stage with its own right.
// Owns cancellation, two actual concurrent requests, and a footer after all primary search stages.

import { getMainDatasetTabs, subscribeMainDatasetTabs } from "../../navigation/main_tabs/main_dataset_tabs.js";
import { readDatasetTextMatches, TEXT_MATCH_ROW_LIMIT } from "./dataset_text_match_reader.js";
import { createSupplementalDatasetGroup, getSupplementalSearchCopy } from "../../table_views/compact_dataset_group.js";
import { bindDatasetLanguageRenderer } from "../../table_views/dataset_value_localizer.js";
import { VIEW_DEACTIVATE_EVENT } from "../../../reusable_components/view_lifecycle_events.js";
import { datasetAppearanceState } from '../../table_views/dataset_appearance_state.js';

import { scheduleDatasetSearch as schedule } from "./dataset_search_queue.js";

export function createSupplementalDatasetSearch(tableName, query, { isCurrent, getContainer }) {
    const parentToken = datasetAppearanceState.capture(tableName);
    const callerIsCurrent = isCurrent;
    isCurrent = () => callerIsCurrent() && datasetAppearanceState.isCurrent(parentToken);
    query = String(query).trim();
    const host = document.createElement("section");
    host.className = "supplemental-dataset-results";
    host.dataset.sourceDataset = tableName;
    host.hidden = true;
    const heading = document.createElement("h2");
    bindDatasetLanguageRenderer(heading, language => {
        heading.textContent = getSupplementalSearchCopy(language).heading;
    });
    const groups = document.createElement("div");
    host.append(heading, groups);
    const owner = document.getElementById(tableName + "_container");
    let destroyed = false;
    let generation = 0;
    let snapshot = null;
    let entries = [];
    const connected = () => !destroyed && isCurrent() && Boolean(getContainer()?.isConnected);
    const searchActive = () => Boolean(query) && !destroyed && isCurrent()
        && (!owner || owner.isConnected) && !owner?.classList.contains("hidden");
    const active = () => searchActive() && connected();

    function placeHost() {
        if (!connected()) return;
        const container = getContainer();
        if (container.lastElementChild !== host) container.append(host);
    }
    function stopRequests() {
        generation += 1;
        for (const entry of entries) {
            entry.controller?.abort();
            entry.controller = null;
        }
    }
    async function searchEntry(entry, expectedGeneration) {
        const appearanceToken = entry.appearanceToken;
        const controller = new AbortController();
        entry.controller = controller;
        const current = () => searchActive() && generation === expectedGeneration && !controller.signal.aborted
            && datasetAppearanceState.isCurrent(appearanceToken);
        try {
            await schedule(async () => {
                if (!current()) return;
                const result = await readDatasetTextMatches(entry.tab.dataset, query, { signal: controller.signal });
                if (!current()) return;
                // Answered: a refused appearance must not ask again on every view change.
                entry.complete = true;
                if (result?.dataset_appearance != null && !datasetAppearanceState.accept(entry.tab.dataset,
                    result.dataset_appearance, { token: appearanceToken, isCurrent: current })) return;
                entry.rows = (result?.data || []).filter(row => row.id != null).slice(0, TEXT_MATCH_ROW_LIMIT);
                entry.group.render(entry.rows, result?.columns || [], result?.types || {});
                host.hidden = !entries.some(item => item.rows.length);
                placeHost();
            }, controller.signal);
        } catch (_error) {
            // Optional background results never replace/redirect the current page.
            if (current()) entry.complete = true;
        } finally {
            if (entry.controller === controller) entry.controller = null;
        }
    }
    function resume() {
        if (!active()) return;
        placeHost();
        for (const entry of entries) {
            if (!entry.complete && !entry.controller) void searchEntry(entry, generation);
        }
    }
    function setTargets(tabs) {
        if (destroyed || tabs === snapshot) return;
        stopRequests();
        snapshot = tabs;
        groups.replaceChildren();
        entries = tabs.filter(tab => tab.dataset !== tableName).map(tab => {
            const group = createSupplementalDatasetGroup(tab, query, { includeThumbnails: true });
            groups.append(group.element);
            return { tab, group, rows: [], complete: false, controller: null,
                appearanceToken: datasetAppearanceState.capture(tab.dataset) };
        });
        host.hidden = true;
        resume();
    }
    function onCommittedChange(event) {
        if (event.detail?.dataset === tableName && !event.detail.committed) destroy();
    }
    function onDeactivate() { stopRequests(); }
    const observer = new MutationObserver(records => {
        if (owner && !owner.isConnected) { destroy(); return; }
        if (!searchActive()) { stopRequests(); return; }
        // A renderer switch replaces only the inner view. Move the existing
        // result host when its successor appears; completed requests stay cached.
        // Ignore our own row/copy updates and never reappend an already-last host.
        if (records.some(record => record.target === owner
            || (record.type === "childList" && !host.contains(record.target)))) resume();
    });
    if (owner) observer.observe(owner, {
        attributes: true, attributeFilter: ["class"], childList: true, subtree: true,
    });
    if (owner?.parentElement) observer.observe(owner.parentElement, { childList: true });
    owner?.addEventListener(VIEW_DEACTIVATE_EVENT, onDeactivate);
    window.addEventListener("dataset-committed-search-changed", onCommittedChange);
    const unsubscribe = subscribeMainDatasetTabs(setTargets);
    function destroy() {
        if (destroyed) return;
        destroyed = true;
        stopRequests();
        unsubscribe();
        observer.disconnect();
        owner?.removeEventListener(VIEW_DEACTIVATE_EVENT, onDeactivate);
        window.removeEventListener("dataset-committed-search-changed", onCommittedChange);
        host.remove();
    }
    if (String(query).trim()) setTargets(getMainDatasetTabs());
    return { place: resume, destroy, element: host };
}
