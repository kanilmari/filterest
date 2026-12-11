// site_favicon_reader.js
// Reads the server-resolved display favicon and optionally binds Home's theme.
// Connects head metadata to identity images, including Home's moving phone node.
// Keeps dataset readers on the normal image and owns Home's observer cleanup.

function displayFavicon(doc = document) {
    const large = doc.querySelector('link[rel~="icon"][sizes="128x128"]');
    if (large) return { href: large.href, dark: large.getAttribute('data-home-dark-href') };
    // The article index keeps a plain page's single icon link (K66), so its
    // document names the large icon on the root element instead.
    const root = doc.documentElement;
    if (root?.dataset?.siteIcon) {
        return { href: new URL(root.dataset.siteIcon, doc.baseURI).href, dark: root.dataset.siteIconDark || null };
    }
    const link = doc.querySelector('link[rel~="icon"]');
    return link ? { href: link.href, dark: link.getAttribute('data-home-dark-href') } : null;
}

/** Prefer the large lossless asset; older heads retain their original icon. */
export function getSiteDisplayFaviconHref() {
    return displayFavicon()?.href || '';
}

/** Home opts in on its real img node; moving it never changes this binding. */
export function bindHomeSiteFavicon(icon) {
    const doc = icon.ownerDocument;
    const favicon = displayFavicon(doc);
    const original = favicon?.href || '';
    const dark = favicon?.dark || original;
    if (!original) { icon.hidden = true; return () => {}; }
    let failed = false;
    function sync() {
        const selected = !failed && doc.body.classList.contains('dark-mode') ? dark : original;
        if (icon.getAttribute('src') !== selected) icon.src = selected;
    }
    function fallback() {
        if (failed || icon.src === original) return;
        failed = true;
        sync();
    }
    sync();
    icon.addEventListener('error', fallback);
    // The resolved application theme is authoritative, including OS overrides.
    const observer = new MutationObserver(sync);
    observer.observe(doc.body, { attributes: true, attributeFilter: ['class'] });
    return () => { observer.disconnect(); icon.removeEventListener('error', fallback); };
}
