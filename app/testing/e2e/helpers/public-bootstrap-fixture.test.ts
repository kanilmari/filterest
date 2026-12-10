// public-bootstrap-fixture.test.ts
// Detects drift between browser field roles and the actual maintained public SQL schema.
// Keeps the readable examples distinct from owned multirow/relationship test datasets.
import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { expect, test } from 'vitest';
import manifest from '../../../server_tools/public_bootstrap/manifest.json';
import {
  PUBLIC_SERVICE_CATALOG, PUBLIC_SERVICE_CATALOG_TITLE_COLUMN,
  PUBLIC_SERVICE_CATALOG_DESCRIPTION_COLUMN, PUBLIC_DOCUMENTATION,
  PUBLIC_DOCUMENTATION_TITLE_COLUMN, PUBLIC_DOCUMENTATION_FOREIGN_KEY_COLUMN,
  PUBLIC_DOCUMENTATION_MIN_ROWS,
} from './public-bootstrap-fixture';

const schema = readFileSync(resolve(__dirname, '../../../server_tools/public_bootstrap/schema.sql'), 'utf8');
function definition(name: string): string {
  const start = schema.indexOf(`CREATE TABLE IF NOT EXISTS public.${name} (`);
  expect(start).toBeGreaterThanOrEqual(0);
  return schema.slice(start, schema.indexOf('\n);', start));
}

test('public browser field roles name real required columns, not private presentation labels', () => {
  const catalog = definition(PUBLIC_SERVICE_CATALOG);
  expect(catalog).toContain(`${PUBLIC_SERVICE_CATALOG_TITLE_COLUMN} text NOT NULL`);
  expect(catalog).toContain(`${PUBLIC_SERVICE_CATALOG_DESCRIPTION_COLUMN} text NOT NULL`);
  expect(catalog).not.toMatch(/\n\s+(header|service_name|description)\s/);
  const documents = definition(PUBLIC_DOCUMENTATION);
  expect(documents).toContain(`${PUBLIC_DOCUMENTATION_TITLE_COLUMN} text NOT NULL`);
  expect(documents).toContain(`${PUBLIC_DOCUMENTATION_FOREIGN_KEY_COLUMN} integer REFERENCES public.${PUBLIC_SERVICE_CATALOG}(id)`);
});

test('read-only public examples supply distinct rows for the documentation title proof', () => {
  const counts = manifest.seed_row_counts as Record<string, number>;
  expect(counts[`public.${PUBLIC_SERVICE_CATALOG}`]).toBeGreaterThanOrEqual(1);
  expect(counts[`public.${PUBLIC_DOCUMENTATION}`]).toBeGreaterThanOrEqual(PUBLIC_DOCUMENTATION_MIN_ROWS);
  expect(manifest.allowed_seed_tables).not.toContain('public.app_service_catalog');
});
