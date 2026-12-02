// translation-dictionary.ts
// Reads the language-key dictionary out of an /api/translations response.
// Connects browser specs and test cleanup with lang.go's two response shapes.
// The server answers a flat key -> text map, or in development an envelope whose
// `translations` member is that map. A flat map may serve the language key
// `translations` itself (its value is text), so only an object member is an envelope.

export function translationDictionary(payload: unknown): Record<string, string> {
  if (!payload || typeof payload !== 'object' || Array.isArray(payload)) {
    throw new Error('Malformed translations response.');
  }
  const envelope = (payload as { translations?: unknown }).translations;
  if (envelope && typeof envelope === 'object' && !Array.isArray(envelope)) {
    return envelope as Record<string, string>;
  }
  return payload as Record<string, string>;
}
