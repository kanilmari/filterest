// dataset_search_tab_state.test.js
// Verifies the verified reader boundary for saved dataset search controls.

import { beforeEach, expect, test } from 'vitest';
import { acceptSessionIdentity, getSessionGeneration,
    invalidateSessionGeneration } from '../../auth/session_generation_store.js';
import { clearUserBrowserData, TAB_ONLY_KEY_PREFIXES } from '../../state_stores/browser_data_policy.js';
import { datasetSearchState, datasetSearchLocationState } from './dataset_search_state_reader.js';
import { getSearchSessionRevision, readDatasetSearchTabState, writeDatasetSearchTabState } from './dataset_search_tab_state.js';

const dataset = 'app_synthetic';
const values = { history: ['own history'], draft: 'own draft', useLocation: true, gps: '12.5,34.5' };
const confirmViewer = viewerID => expect(acceptSessionIdentity(viewerID, getSessionGeneration())).toBe(true);

beforeEach(() => {
    sessionStorage.clear();
    invalidateSessionGeneration({ reason: 'logout', revalidate: false });
});

test('a saved snapshot is restored only once its own account is verified again', () => {
    confirmViewer(42);
    writeDatasetSearchTabState(dataset, values);
    datasetSearchState.set(dataset, values.draft);
    datasetSearchLocationState.set(dataset, true);
    const revision = getSearchSessionRevision();
    invalidateSessionGeneration({ reason: 'restore', revalidate: false });
    expect(getSearchSessionRevision()).toBeGreaterThan(revision);
    expect(readDatasetSearchTabState(dataset)).toEqual({});
    expect(datasetSearchState.get(dataset)).toBe('');
    expect(datasetSearchLocationState.get(dataset)).toBe(false);
    writeDatasetSearchTabState(dataset, { draft: 'unverified' });
    confirmViewer(42);
    expect(readDatasetSearchTabState(dataset)).toEqual(values);
});

test('a changed account starts empty and cannot recover the preceding account later', () => {
    confirmViewer(42);
    writeDatasetSearchTabState(dataset, values);
    invalidateSessionGeneration({ reason: 'resume', revalidate: false });
    confirmViewer(84);
    expect(readDatasetSearchTabState(dataset)).toEqual({});
    expect(sessionStorage.getItem(TAB_ONLY_KEY_PREFIXES.searchState)).toBeNull();
    invalidateSessionGeneration({ reason: 'resume', revalidate: false });
    confirmViewer(42);
    expect(readDatasetSearchTabState(dataset)).toEqual({});
});

test('ownerless storage, anonymous resume and sign-out each start empty', async () => {
    sessionStorage.setItem(`${TAB_ONLY_KEY_PREFIXES.searchDraft}${dataset}`, 'legacy');
    sessionStorage.setItem(TAB_ONLY_KEY_PREFIXES.searchState, JSON.stringify({ datasets: { [dataset]: values } }));
    confirmViewer(1);
    expect(readDatasetSearchTabState(dataset)).toEqual({});
    expect(sessionStorage.getItem(`${TAB_ONLY_KEY_PREFIXES.searchDraft}${dataset}`)).toBeNull();
    writeDatasetSearchTabState(dataset, values);
    expect(readDatasetSearchTabState(dataset)).toEqual(values);
    expect(sessionStorage.getItem(TAB_ONLY_KEY_PREFIXES.searchState)).toBeNull();
    invalidateSessionGeneration({ reason: 'resume', revalidate: false });
    confirmViewer(1);
    expect(readDatasetSearchTabState(dataset)).toEqual({});
    invalidateSessionGeneration({ reason: 'login', revalidate: false });
    confirmViewer(42);
    writeDatasetSearchTabState(dataset, values);
    datasetSearchLocationState.set(dataset, true);
    await clearUserBrowserData();
    expect(readDatasetSearchTabState(dataset)).toEqual({});
    expect(datasetSearchLocationState.get(dataset)).toBe(false);
});
