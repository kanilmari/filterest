// @vitest-environment jsdom
// Proves where the page's "Skip to content" link takes keyboard focus: the application's content
// region once it is on screen, and the article index's readable list before that (K66).

import { afterEach, beforeEach, expect, test, vi } from "vitest";

const shown = new Set();

async function setUp(href) {
    document.body.innerHTML = `<a id="skipToContentLink" href="${href}">Skip to content</a>`
        + '<main id="server-article"><h1>Kaikki artikkelit</h1></main>'
        + '<div id="tabs_container" role="main" tabindex="-1"></div>';
    for (const id of ["server-article", "tabs_container"]) {
        const element = document.getElementById(id);
        // jsdom lays nothing out; a shown element has a box, a hidden one none.
        element.getClientRects = () => (shown.has(id) ? [{ width: 1, height: 1 }] : []);
        element.scrollIntoView = vi.fn();
    }
    vi.resetModules();
    await import("./skip_to_content_link.js");
}

function activate() {
    const click = new MouseEvent("click", { bubbles: true, cancelable: true });
    document.getElementById("skipToContentLink").dispatchEvent(click);
    return click;
}

beforeEach(() => shown.clear());
afterEach(() => { document.body.replaceChildren(); });

test("leads to the application's content region once it is on screen, keeping the address", async () => {
    await setUp("#server-article");
    shown.add("tabs_container");
    expect(activate().defaultPrevented).toBe(true);
    expect(document.activeElement.id).toBe("tabs_container");
    expect(window.location.hash).toBe("");
});

test("on the article index before the application is on screen it leads to the server's list", async () => {
    await setUp("#server-article");
    shown.add("server-article");
    expect(activate().defaultPrevented).toBe(true);
    const list = document.getElementById("server-article");
    expect(document.activeElement).toBe(list);
    expect(list.getAttribute("tabindex")).toBe("-1");
    expect(list.scrollIntoView).toHaveBeenCalledWith({ block: "start" });
});

test("elsewhere a hidden content region leaves focus where it was", async () => {
    await setUp("#tabs_container");
    shown.add("server-article");
    activate();
    expect(document.activeElement).toBe(document.body);
});
