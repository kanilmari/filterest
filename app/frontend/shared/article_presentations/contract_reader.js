// contract_reader.js
// Reads the source-owned article presentation vocabulary used by Go and the browser.
// Connects legacy sections and current permission gates to the approved next-version keys.
// Keeps reserved keys and opener defaults descriptive until their implementation batch.
// Gives every browser owner one descriptor per presentation instead of its own list of view keys.
import source from './contract.json' with { type: 'json' };

function freeze(value) {
    if (value && typeof value === 'object') {
        Object.values(value).forEach(freeze);
        Object.freeze(value);
    }
    return value;
}

export const ARTICLE_PRESENTATION_CONTRACT = freeze(source);

/** Every presentation's descriptor, in the contract's order (the order menus offer them). */
export const ARTICLE_PRESENTATIONS = Object.freeze(Object.entries(source.presentations).map(([key, value]) => freeze({
    ...value,
    key,
    aliases: Object.keys(source.aliases).filter(alias => source.aliases[alias] === key),
    // What opening-default requests call the presentation: the legacy name where one is kept.
    section_key: value.legacy_section_key ?? key,
})));

const descriptors = new Map(ARTICLE_PRESENTATIONS.flatMap(presentation =>
    [presentation.key, ...presentation.aliases].map(name => [name, presentation])));

/**
 * The one lookup of what an article presentation is and does, by its view key or
 * a compatibility alias; null for anything else (other dataset views, unknown keys).
 * A caller that accepts only the canonical key compares it with the descriptor's `key`.
 */
export function articlePresentation(viewKey) {
    return descriptors.get(viewKey) ?? null;
}
