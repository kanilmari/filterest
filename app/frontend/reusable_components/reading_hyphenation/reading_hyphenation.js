// reading_hyphenation.js
// Adds optional breaks to localized, sanitized reading fields.
// Empty inline markers paint a soft hyphen while text, selection and find retain the authored word.
// Modules are served by Filterest and loaded only for a supported language.

const loadPatterns = new Map([
    ['fi', () => import('./vendor/fi.js')],
    ['en', () => import('./vendor/en-us.js')],
]);

// Work only on complete natural-language tokens. Addresses, identifiers, numbers,
// paths and words with authored soft hyphens pass through, including plain-text URLs.
const wordToken = /^([("'“‘«]*)(\p{L}[\p{L}\p{M}]{4,127})([.,!?;:)"'”’»…]*)$/u;
// A card title is a reading surface even when the entire title opens a row.
const excluded = 'a:not(.card_header[data-multiline]), code, pre, kbd, samp, button, input, select, textarea, script, style, [contenteditable], [role="textbox"], .reading-no-hyphenate';
const eligible = 'h1,h2,h3,h4,h5,h6,p,li,blockquote,th,td,.reading-hyphenate,[data-reading-language],[data-article-heading-language]';
const languageOwner = '[lang],[data-reading-language],[data-article-heading-language]';
const limitOwner = '[data-reading-limit]';
// A long list pays for its breaks when they are needed: a container with this mark waits until it is near
// the visible part of its list. The mark's value is the selector of the element that the list scrolls in.
// Pixels, because an observer's percentages mean the width even for vertical margins.
const waitingOwner = '[data-reading-near]';
const nearMargin = '800px 0px';
const firstViewMs = 3000;
const released = new WeakSet();
const firstLaidOut = new WeakMap();
const observerByScroller = new WeakMap();
const observerOfWaiting = new WeakMap();
let sitePolicy = { fi: true, en: false };

export function setReadingHyphenation(policy) {
    if (!policy || (policy.fi === sitePolicy.fi && policy.en === sitePolicy.en)) return;
    sitePolicy = { fi: policy.fi === true, en: policy.en === true };
    if (typeof document !== 'undefined' && document.body) void refreshReadingHyphenation(document.body);
}

/**
 * Declare the stored language of one shown value; an unknown one ('') is never hyphenated.
 * A data attribute keeps fonts, :lang() rules and speech on the page's own language.
 * A limit hyphenates only the value's first characters, for a surface that shows just its start.
 */
export function setReadingLanguage(element, language, { limit } = {}) {
    element.dataset.readingLanguage = language || '';
    if (limit) element.dataset.readingLimit = String(limit);
}

/** Text that has been on screen for a while is left alone: its lines, a find highlight and a selection stay. */
function mayRelease(container, rect) {
    if (performance.now() - firstLaidOut.get(container) < firstViewMs) return true;
    // Above the screen a changed height would push what is being read, unless the browser keeps its place.
    const keepsPlace = globalThis.CSS?.supports?.('overflow-anchor', 'auto') === true;
    if (rect.top < window.innerHeight && !(keepsPlace && rect.bottom <= 0)) return false;
    const selection = document.getSelection();
    return !selection || selection.isCollapsed
        || !(container.contains(selection.anchorNode) || container.contains(selection.focusNode));
}

function releaseNear(entries, observer) {
    for (const { target, isIntersecting, boundingClientRect: rect } of entries) {
        if (rect.height && !firstLaidOut.has(target)) firstLaidOut.set(target, performance.now());
        // One that may not change now is offered again when it next comes near.
        if (!isIntersecting || !rect.height || !mayRelease(target, rect)) continue;
        observer.unobserve(target);
        released.add(target);
        void refreshReadingHyphenation(target);
    }
}

/**
 * A list scrolls in an element of its own, inside clips that no margin of the page reaches past, so the
 * margin belongs to that element. Its selector is stated, because reading styles here would cost a
 * layout pass of its own. The cards of one list share one observer.
 */
function getNearObserver(scroller) {
    if (!observerByScroller.has(scroller)) {
        observerByScroller.set(scroller, new IntersectionObserver(releaseNear, { root: scroller, rootMargin: nearMargin }));
    }
    return observerByScroller.get(scroller);
}

function isWaiting(element) {
    const container = element.closest(waitingOwner);
    if (!container || released.has(container) || typeof IntersectionObserver !== 'function') return false;
    const scroller = container.closest(container.dataset.readingNear);
    if (!scroller) return false;
    const observer = getNearObserver(scroller);
    const previous = observerOfWaiting.get(container);
    if (previous !== observer) previous?.unobserve(container);
    observerOfWaiting.set(container, observer);
    observer.observe(container);
    return true;
}

function readingLanguage(element, explicitField) {
    if (element.closest(excluded) || (!explicitField && !element.closest(eligible))) return '';
    const owner = element.closest(languageOwner);
    const language = owner?.dataset.readingLanguage ?? owner?.dataset.articleHeadingLanguage ?? owner?.lang ?? '';
    const base = language.toLowerCase().split('-')[0];
    return sitePolicy[base] === true ? base : '';
}

/** Reads how many characters of its value's preview limit remain at a text node. */
function createBudgetReader() {
    const owners = new Map();
    return node => {
        const owner = node?.parentElement?.closest(limitOwner);
        const limit = Number(owner?.dataset.readingLimit);
        if (!(limit > 0)) return Infinity;
        if (!owners.has(owner)) {
            const budgets = new Map();
            const walker = document.createTreeWalker(owner, NodeFilter.SHOW_TEXT);
            for (let used = 0; used < limit && walker.nextNode(); used += walker.currentNode.data.length) {
                budgets.set(walker.currentNode, limit - used);
            }
            owners.set(owner, budgets);
        }
        return owners.get(owner).get(node) ?? 0;
    };
}

function markTextNode(node, hyphenate, language, budget) {
    const source = node.data;
    const result = document.createDocumentFragment();
    let offset = 0;
    for (const token of source.matchAll(/\S+/gu)) {
        if (token.index + token[0].length > budget) break;
        const parts = wordToken.exec(token[0]);
        if (!parts) continue;
        const syllables = hyphenate(parts[2]).split('\u00ad');
        if (syllables.length < 2 || syllables.join('') !== parts[2]) continue;
        const start = token.index + parts[1].length;
        result.append(source.slice(offset, start), syllables[0]);
        for (const syllable of syllables.slice(1)) {
            const marker = document.createElement('span');
            marker.className = 'reading-hyphen';
            marker.setAttribute('aria-hidden', 'true');
            result.append(marker, syllable);
        }
        offset = start + parts[2].length;
    }
    if (offset) {
        // Keep one replaceable run per authored text node. Markers carry no selectable text.
        const run = document.createElement('span');
        run.dataset.hyphenatedRun = language;
        if (budget !== Infinity) run.dataset.hyphenatedBudget = String(budget);
        run.append(result, source.slice(offset));
        node.replaceWith(run);
    }
}

async function applyPatterns(language, nodes, scope, explicitField) {
    try {
        const [{ default: createHyphenator }, { default: patterns }] = await Promise.all([
            import('./vendor/hyphen.js'), loadPatterns.get(language)(),
        ]);
        const [levels, trie, exceptions] = patterns;
        // Each pass gets a fresh word dictionary, including on pages with private data.
        const hyphenate = createHyphenator([levels, trie, { ...exceptions }]);
        const nodeBudget = createBudgetReader();
        for (const node of nodes) {
            const element = node.parentElement;
            if (element && scope.contains(node) && readingLanguage(element, explicitField) === language) {
                markTextNode(node, hyphenate, language, nodeBudget(node));
            }
        }
    } catch {
        // Authored text remains readable if a pattern cannot be loaded.
    }
}

/** A finished run always holds markers; the page translator's textContent write leaves plain text. */
const wasRewritten = run => run.childElementCount === 0;
/** A browser's own translation wraps the pieces of a run in its elements; they stay as they are. */
const isBrowserTranslated = run => Boolean(run.querySelector(':not(.reading-hyphen)'));

export async function refreshReadingHyphenation(scope, explicitField = false) {
    const changedRun = scope.closest('[data-hyphenated-run]');
    if (changedRun) {
        if (!wasRewritten(changedRun) || !changedRun.parentElement) return;
        scope = changedRun.parentElement;
    }
    // One changed paragraph moves the preview limit for the paragraphs after it.
    scope = scope.closest(limitOwner) || scope;
    const runBudget = createBudgetReader();
    for (const run of scope.querySelectorAll('[data-hyphenated-run]')) {
        const current = isBrowserTranslated(run) || (!wasRewritten(run)
            && Number(run.dataset.hyphenatedBudget ?? Infinity) === runBudget(run.firstChild));
        if (!current || readingLanguage(run, explicitField) !== run.dataset.hyphenatedRun) {
            run.replaceWith(document.createTextNode(run.textContent));
        }
    }
    if (scope.closest(excluded) || isWaiting(scope)) return;
    const groups = new Map();
    const nodeBudget = createBudgetReader();
    const walker = document.createTreeWalker(scope, NodeFilter.SHOW_ELEMENT | NodeFilter.SHOW_TEXT, {
        acceptNode(node) {
            if (node.nodeType === Node.ELEMENT_NODE) {
                return node.matches(excluded + ',[data-hyphenated-run]') || (node.matches(waitingOwner) && isWaiting(node))
                    ? NodeFilter.FILTER_REJECT : NodeFilter.FILTER_SKIP;
            }
            return /\p{L}{5}/u.test(node.data) ? NodeFilter.FILTER_ACCEPT : NodeFilter.FILTER_SKIP;
        },
    });
    while (walker.nextNode()) {
        const node = walker.currentNode;
        const language = readingLanguage(node.parentElement, explicitField);
        if (!language || nodeBudget(node) <= 0) continue;
        if (!groups.has(language)) groups.set(language, []);
        groups.get(language).push(node);
    }
    await Promise.all(Array.from(groups, ([language, nodes]) => applyPatterns(language, nodes, scope, explicitField)));
}

export function hyphenateReadingField(field, language) {
    field.lang = language || '';
    return refreshReadingHyphenation(field, true);
}

/** Keep mounted reading content in sync with new rows, language and opt-out changes. */
export function observeReadingHyphenation(root) {
    const observer = new MutationObserver(records => {
        const changed = new Set();
        for (const record of records) {
            if (record.type === 'attributes') {
                if (record.attributeName === 'class') {
                    const classes = ['reading-hyphenate', 'reading-no-hyphenate'];
                    const previous = new Set((record.oldValue || '').split(/\s+/));
                    if (!classes.some(key => previous.has(key) !== record.target.classList.contains(key))) continue;
                }
                changed.add(record.target);
            } else if (record.type === 'characterData') {
                if (record.target.parentElement) changed.add(record.target.parentElement);
            } else {
                // A removed paragraph lets the ones after it into the preview limit.
                if (!record.addedNodes.length && record.target.closest(limitOwner)) changed.add(record.target);
                for (const node of record.addedNodes) {
                    // Our own replacement is already complete.
                    if (node.nodeType === Node.ELEMENT_NODE && !node.hasAttribute('data-hyphenated-run')) changed.add(node);
                    if (node.nodeType === Node.TEXT_NODE && node.parentElement) changed.add(node.parentElement);
                }
            }
        }
        for (const element of changed) {
            if (!root.contains(element)) continue;
            let parent = element.parentElement;
            while (parent && !changed.has(parent)) parent = parent.parentElement;
            if (!parent) void refreshReadingHyphenation(element);
        }
    });
    observer.observe(root, { subtree: true, childList: true, characterData: true, attributes: true,
        attributeOldValue: true, attributeFilter: ['lang', 'class', 'contenteditable', 'data-reading-language',
            'data-article-heading-language', 'data-reading-limit'] });
    void refreshReadingHyphenation(root);
    return observer;
}
