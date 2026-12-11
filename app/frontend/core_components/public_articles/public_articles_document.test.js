// @vitest-environment jsdom
// Proves how the article index reads the server's own page and keeps the head's search fields
// in step with the list shown (owner K66): one list builder, robots never loosened in the browser.

import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { createPublicArticlesHead, fetchPublicArticlesPage } from "./public_articles_document.js";

const SERVER_PAGE = `<!DOCTYPE html><html lang="en"><head>
<title>All articles · Koesivusto</title>
<meta name="description" content="Every article">
<meta name="robots" content="noindex">
<link rel="canonical" href="https://koe.test/articles?lang=en">
<link rel="alternate" type="application/rss+xml" href="/feed.xml">
<style nonce="abc">body { color: red }</style>
<script nonce="abc">window.__ranInline = true;</script>
</head><body>
<main data-server-article data-public-articles><h1>All articles</h1>
<section><h2><a href="/articles/news">News</a></h2><ul><li><a href="/news/1">First</a></li></ul></section></main>
<script type="module" src="/frontend/main.js"></script>
</body></html>`;

function answer(body, { ok = true, status = 200, url = "" } = {}) {
    return { ok, status, url, text: async () => body };
}

beforeEach(() => {
    document.head.replaceChildren();
});
afterEach(() => {
    vi.unstubAllGlobals();
});

describe("reading an index page", () => {
    test("takes the server's list, title, language and search fields, and the address it answered from", async () => {
        const fetchMock = vi.fn(async () => answer(SERVER_PAGE, { url: "https://koe.test/articles/news?lang=en" }));
        vi.stubGlobal("fetch", fetchMock);
        const page = await fetchPublicArticlesPage("/articles/uutiset?lang=en");
        expect(fetchMock).toHaveBeenCalledWith("/articles/uutiset?lang=en", expect.objectContaining({ credentials: "same-origin" }));
        // An alias answers from its preferred address after the server's redirect.
        expect(page.address).toBe("/articles/news?lang=en");
        expect(page.title).toBe("All articles · Koesivusto");
        expect(page.lang).toBe("en");
        expect(page.list.querySelector("h1").textContent).toBe("All articles");
        expect(page.list.querySelectorAll("a[href]")).toHaveLength(2);
        expect(page.head.map(node => node.getAttribute("rel") || node.getAttribute("name"))).toEqual([
            "description", "robots", "canonical", "alternate",
        ]);
    });

    test("leaves out the answer's inline style and script blocks, which this page's policy would refuse", async () => {
        vi.stubGlobal("fetch", vi.fn(async () => answer(SERVER_PAGE)));
        const page = await fetchPublicArticlesPage("/articles");
        const parsed = page.list.ownerDocument;
        expect(parsed.querySelector("style")).toBeNull();
        expect(parsed.querySelector("script")).toBeNull();
        expect(page.address).toBe("/articles");
    });

    test.each([
        ["a server error", answer("<html></html>", { ok: false, status: 503 })],
        ["a missing page", answer("<html></html>", { ok: false, status: 404 })],
        ["a page that is not an article index", answer("<html><body><main id='app'></main></body></html>")],
    ])("rejects %s so the browser can load the address itself", async (_name, response) => {
        vi.stubGlobal("fetch", vi.fn(async () => response));
        await expect(fetchPublicArticlesPage("/articles")).rejects.toThrow();
    });
});

describe("the head's search fields", () => {
    function fields(html) {
        const doc = new DOMParser().parseFromString(`<html><head>${html}</head></html>`, "text/html");
        return [...doc.head.children];
    }
    const headState = () => [...document.head.children].map(node => node.outerHTML).join("");

    test("entering from another view writes the list's fields and puts the earlier ones back on leaving", () => {
        document.head.innerHTML = '<meta name="description" content="Home"><link rel="canonical" href="https://koe.test/">';
        const before = headState();
        const head = createPublicArticlesHead({ direct: false });
        head.apply(fields('<meta name="description" content="Every article"><link rel="canonical" href="https://koe.test/articles">'));
        expect(document.head.querySelector('link[rel="canonical"]').getAttribute("href")).toBe("https://koe.test/articles");
        expect(document.head.querySelector('meta[name="description"]').content).toBe("Every article");
        head.leave();
        expect(headState()).toBe(before);
    });

    test("after a direct load the list's own fields go when the reader leaves the list", () => {
        document.head.innerHTML = '<meta name="robots" content="noindex"><link rel="canonical" href="https://koe.test/articles">'
            + '<link rel="alternate" type="application/rss+xml" href="/feed.xml"><meta name="description" content="Every article">';
        const head = createPublicArticlesHead({ direct: true });
        head.leave();
        expect(document.head.querySelector('link[rel="canonical"], link[rel="alternate"], meta[name="description"]')).toBeNull();
        // A page that may not be indexed stays so.
        expect(document.head.querySelector('meta[name="robots"]').content).toBe("noindex");
    });

    test("robots is added when the list forbids indexing and never removed or loosened", () => {
        const head = createPublicArticlesHead({ direct: false });
        head.apply(fields('<meta name="robots" content="noindex">'));
        expect(document.head.querySelector('meta[name="robots"]').content).toBe("noindex");
        head.apply(fields('<link rel="canonical" href="https://koe.test/articles">'));
        head.leave();
        expect(document.head.querySelector('meta[name="robots"]').content).toBe("noindex");
    });
});
