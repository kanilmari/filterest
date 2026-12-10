/**
 * Replays an interrupted C14 fixture through real global cleanup and attribution.
 * The registry, wrapper, pre-drop recorder and teardown are maintained code;
 * only the normal HTTP transport is fake. No per-test ownership read runs first.
 */
// @vitest-environment node
import type { APIRequestContext, FullConfig } from '@playwright/test';
import * as fs from 'node:fs';
import * as path from 'node:path';
import { afterAll, beforeEach, expect, test, vi } from 'vitest';

const runtime = vi.hoisted(() => {
  const previous = process.env.FILTEREST_TEST_RUNTIME_ROOT;
  const root = `/tmp/filterest-interrupted-ownership-${process.pid}`;
  process.env.FILTEREST_TEST_RUNTIME_ROOT = root;
  return { root, previous };
});
const transport = vi.hoisted(() => ({ context: undefined as unknown }));
vi.mock('@playwright/test', async importOriginal => ({
  ...await importOriginal<typeof import('@playwright/test')>(),
  request: { newContext: vi.fn(async () => transport.context) },
}));
import globalTeardown from '../global-teardown';
import { confirmTestArtifact, initializeArtifactRunRegistry, registerTestArtifact } from './test-artifact-run-registry';
import { treeResponseForDatasets } from './test-artifact-tree-fixture';

const runId = 'run-interrupted-ownership';
const dataset = 'e2e_interrupted_product_cards';
const auth = path.join(runtime.root, 'e2e', '.auth');
const registry = path.join(auth, 'artifact-runs');
const runDirectory = path.join(registry, runId);
const retention = path.join(runtime.root, 'e2e', 'lang-key-retention', `${runId}.json`);
const config = { projects: [{ use: { baseURL: 'https://localhost:9999' } }] } as unknown as FullConfig;
const generated = (column: string) => [column, `${column}_asc`, `${column}_desc`, `search_for_${column}`];
const baselineKeys = ['baseline_key', ...generated('id'), ...generated('name')];
const addedKeys = generated('thumbnail');
const keys = [...baselineKeys, ...addedKeys];
const response = (value: unknown) => ({ ok: () => true, status: () => 200,
  json: async () => value, text: async () => JSON.stringify(value) });
let live: boolean;
let liveUID: unknown;
let metadataUID: unknown;
let foreign: boolean;
let userID: number;
let events: string[];

beforeEach(() => {
  vi.restoreAllMocks();
  vi.clearAllMocks();
  fs.rmSync(runtime.root, { recursive: true, force: true });
  initializeArtifactRunRegistry({ rootDirectory: registry, runId });
  fs.writeFileSync(path.join(auth, 'user.json'), '{}');
  fs.writeFileSync(path.join(auth, 'artifact-baseline.json'), JSON.stringify({
    runId, baseURL: 'https://localhost:9999', userId: 4, username: 'e2e_cleanup_owner',
    datasets: [{ tableUID: 100, name: 'manual_baseline' }], folders: [],
    langKeys: baselineKeys, totalLangKeyCount: baselineKeys.length, capturedAt: new Date().toISOString(),
  }));
  live = true; liveUID = 17; metadataUID = 17; foreign = false; userID = 4; events = [];
  vi.spyOn(console, 'log').mockImplementation(() => undefined);
  transport.context = {
    get: async (url: string, options?: { params?: Record<string, unknown> }) => {
      events.push(`GET ${url}`);
      if (url === '/api/user-profile') return response({ user_id: userID, username: 'e2e_cleanup_owner' });
      if (url === '/api/csrf-token') return response({ csrf_token: 'fixture-csrf' });
      if (url === '/api/admin/version-info') return response({ app_version: '9.10.0', db_version: '9.13.18' });
      if (url === '/api/translations?lang=en') return response(Object.fromEntries(keys.map(key => [key, 'fixture'])));
      if (url === '/api/tree_data') return response(treeResponseForDatasets({ manual_baseline: { uid: 100 },
        ...(live ? { [dataset]: { uid: liveUID } } : {}) }));
      if (url === '/api/datasets') return response({ datasets: [
        { dataset_name: 'manual_baseline', table_uid: 100 },
        ...(live ? [{ dataset_name: dataset, table_uid: liveUID }] : []),
      ] });
      if (url === `/api/card-visibility/${dataset}`) {
        expect(live).toBe(true);
        return response({ table_name: dataset, dataset_appearance: { dataset_uid: metadataUID },
          columns: ['id', 'name', 'thumbnail'].map(column_name => ({ column_name })) });
      }
      if (url === '/api/get-results') {
        const params = options!.params!;
        if (params.dataset === 'system_lang_keys') {
          const key = String(params.lang_key_from);
          const id = keys.indexOf(key) + 1;
          return response({ row_count: id > 0 ? 1 : 0, data: id > 0 ? [{ id, lang_key: key }] : [] });
        }
        expect(params.dataset).toBe('system_lang_key_sources');
        const keyID = Number(params.lang_key_id_from);
        const key = keys[keyID - 1];
        events.push(`sources:${key}:${live ? 'live' : 'absent'}`);
        const sources = [
          ...(live ? [{ source_type: 'column', source_high: dataset, source_low: 'thumbnail' }] : []),
          ...(foreign ? [{ source_type: 'column', source_high: 'manual_baseline', source_low: 'thumbnail' }] : []),
        ];
        return response({ row_count: sources.length,
          data: sources.map((source, index) => ({ id: index + 1, lang_key_id: keyID, ...source })) });
      }
      throw new Error('Unexpected fake GET');
    },
    post: async (url: string, options: { data: Record<string, unknown> }) => {
      expect(url).toBe('/api/drop-dataset');
      expect(options.data).toEqual({ dataset_name: dataset, confirm_dataset_name: dataset });
      events.push('DROP');
      live = false;
      return response({ message: 'dropped' });
    },
    dispose: vi.fn(async () => undefined),
  } as unknown as APIRequestContext;
});
afterAll(() => {
  fs.rmSync(runtime.root, { recursive: true, force: true });
  if (runtime.previous === undefined) delete process.env.FILTEREST_TEST_RUNTIME_ROOT;
  else process.env.FILTEREST_TEST_RUNTIME_ROOT = runtime.previous;
});

function ownConfirmedDataset() {
  registerTestArtifact('dataset', dataset);
  confirmTestArtifact('dataset', dataset, 17, ['id', 'name', 'thumbnail']);
  expect(fs.existsSync(path.join(runDirectory, 'dataset-column-key-sources'))).toBe(false);
}

test('real global path records interrupted confirmed column sources BEFORE DROP and attributes them afterwards', async () => {
  ownConfirmedDataset();
  await expect(globalTeardown(config)).resolves.toBeUndefined();
  expect(live).toBe(false);
  const drop = events.indexOf('DROP');
  expect(drop).toBeGreaterThan(0);
  for (const key of addedKeys) {
    const snapshot = events.indexOf(`sources:${key}:live`);
    expect(snapshot).toBeGreaterThanOrEqual(0);
    expect(snapshot).toBeLessThan(drop);
    expect(events.indexOf(`sources:${key}:absent`)).toBeGreaterThan(drop);
  }
  const report = JSON.parse(fs.readFileSync(retention, 'utf8'));
  expect(report).toMatchObject({ status: 'complete', retainedOwnRunLangKeyCount: 4,
    unexplainedAddedLangKeys: [], removedLangKeys: [] });
  expect(report.retainedOwnRunLangKeys.sort()).toEqual([...addedKeys].sort());
  for (const proof of report.retainedOwnRunLangKeyEvidence) {
    expect(proof).toMatchObject({ column: 'thumbnail', datasets: [dataset],
      ownership: 'confirmed-pre-drop-column-records', countingSources: 'verified-pre-drop-column-sources' });
  }
  expect(events.filter(event => event === 'DROP')).toHaveLength(1);
});

test.each(['replaced live UID', 'unknown live UID', 'metadata UID changed', 'wrong cleanup identity'])(
  '%s refuses source capture or DROP rather than guessing ownership', async reason => {
    ownConfirmedDataset();
    if (reason === 'replaced live UID') liveUID = 18;
    if (reason === 'unknown live UID') liveUID = null;
    if (reason === 'metadata UID changed') metadataUID = 18;
    if (reason === 'wrong cleanup identity') userID = 5;
    await expect(globalTeardown(config)).rejects.toThrow();
    expect(events).not.toContain('DROP');
    expect(events.some(event => event.startsWith('sources:'))).toBe(false);
    expect(live).toBe(true);
    expect(fs.existsSync(path.join(registry, 'current-run.json'))).toBe(true);
  },
);

test('planned/null creation remains ambiguous and refuses before any cleanup HTTP', async () => {
  registerTestArtifact('dataset', dataset);
  await expect(globalTeardown(config)).rejects.toThrow('ambiguous planned artifacts');
  expect(events).toEqual([]);
  expect(live).toBe(true);
  expect(JSON.parse(fs.readFileSync(retention, 'utf8')).status).toBe('incomplete: planned artifact validation failed');
});

test('a complete foreign source inventory still prevents bare-key retention after exact owned DROP', async () => {
  ownConfirmedDataset();
  foreign = true;
  await expect(globalTeardown(config)).rejects.toThrow('lang-key baseline drifted');
  expect(live).toBe(false);
  const report = JSON.parse(fs.readFileSync(retention, 'utf8'));
  expect(report).toMatchObject({ status: 'incomplete: language-key drift comparison failed', retainedOwnRunLangKeyCount: 0 });
  expect(report.unexplainedAddedLangKeys.sort()).toEqual([...addedKeys].sort());
  expect(report.removedLangKeys).toEqual([]);
});
