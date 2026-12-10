// public-bootstrap-fixture.ts
// Names the maintained public examples and their actual database fields for browser proofs.
// Connects read-only E2E fixtures to the public bootstrap manifest, never to private data.
// Tests needing more rows create owned datasets instead of extending these shared examples.
import manifest from '../../../server_tools/public_bootstrap/manifest.json';

export const PUBLIC_SERVICE_CATALOG = 'palvelukatalogi';
export const PUBLIC_SERVICE_CATALOG_TITLE_COLUMN = 'palvelu';
export const PUBLIC_SERVICE_CATALOG_DESCRIPTION_COLUMN = 'kuvaus';
export const PUBLIC_DOCUMENTATION = 'dokumentaatio';
export const PUBLIC_DOCUMENTATION_TITLE_COLUMN = 'otsikko';
export const PUBLIC_DOCUMENTATION_FOREIGN_KEY_COLUMN = 'palvelu_id';
export const PUBLIC_DOCUMENTATION_MIN_ROWS = 2;

const requiredExamples = [
  [PUBLIC_SERVICE_CATALOG, 1],
  [PUBLIC_DOCUMENTATION, PUBLIC_DOCUMENTATION_MIN_ROWS],
] as const;
for (const [name, minimum] of requiredExamples) {
  const table = `public.${name}`;
  if (!manifest.allowed_schema_tables.includes(table)
      || Number((manifest.seed_row_counts as Record<string, number>)[table] || 0) < minimum) {
    throw new Error(`Public bootstrap fixture contract is missing ${table} (${minimum} rows).`);
  }
}
