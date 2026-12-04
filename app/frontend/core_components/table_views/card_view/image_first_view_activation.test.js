// image_first_view_activation.test.js
// Verifies accessible pointer and keyboard activation for shared image-first media.
// Bridges ordinary card/article media elements with the lazy image-first opener.
// Exists so every image-first entry surface follows one durable DOM contract.
// @vitest-environment jsdom

import { beforeEach, describe, expect, test, vi } from "vitest";

const { openImageFirstViewMock } = vi.hoisted(() => ({
    openImageFirstViewMock: vi.fn(),
}));

import { activateImageFirstView, bindImageFirstViewActivation } from "./image_first_view_activation.js";

describe("bindImageFirstViewActivation", () => {
    beforeEach(() => {
        document.body.innerHTML = "";
        sessionStorage.setItem('user_permissions', JSON.stringify(['/ui/view/article_view']));
        openImageFirstViewMock.mockReset();
        openImageFirstViewMock.mockResolvedValue(null);
    });

    test("opens by pointer and keyboard without duplicating bindings", async () => {
        const media = document.createElement("div");
        const selectedCard = document.createElement("article");
        const options = {
            imageSrc: "/storage/104/392/original/firefox.svg",
            rowItem: { id: 392, title: "Firefox" },
            tableName: "app_service_catalog",
            selectedCard,
        };

        bindImageFirstViewActivation(media, {
            ...options,
            rowItem: { id: 392, title: "Stale Firefox" },
        }, openImageFirstViewMock);
        bindImageFirstViewActivation(media, options, openImageFirstViewMock);
        document.body.appendChild(media);

        expect(media.getAttribute("role")).toBe("button");
        expect(media.tabIndex).toBe(0);
        expect(media.dataset.imageFirstSrc).toBe(options.imageSrc);
        expect(media.dataset.ariaLabelLangKey).toBe("open_article");

        media.click();
        media.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", bubbles: true }));
        media.dispatchEvent(new KeyboardEvent("keydown", { key: " ", bubbles: true }));

        await vi.waitFor(() => {
            expect(openImageFirstViewMock).toHaveBeenCalledTimes(3);
        });
        // The clicked media travels along so the view can grow from the photo on screen.
        expect(openImageFirstViewMock).toHaveBeenLastCalledWith({ ...options, sourceMedia: media, viewKey: "image_first_view" });
    });
});

// A denied image remains readable and explains synthetic activation without opening IFAV.
test.each(['click', 'Enter', ' '])('denied image %s has no opener semantics', activation => {
    sessionStorage.setItem('user_permissions', '[]');
    document.body.replaceChildren();
    const image = document.createElement('div');
    const open = vi.fn();
    bindImageFirstViewActivation(image, { imageSrc: '/photo.jpg' }, open);
    expect(image.hasAttribute('role')).toBe(false);
    expect(image.hasAttribute('tabindex')).toBe(false);
    expect(image.dataset.articleAccess).toBe('denied');
    document.body.append(image);
    if (activation === 'click') image.click();
    else image.dispatchEvent(new KeyboardEvent('keydown', { key: activation }));
    expect(open).not.toHaveBeenCalled();
    expect(document.querySelector('[data-lang-key="article_view_permission_missing"]')).not.toBeNull();
});

// The gallery opens through this entry point, so it asks for the presentation's own route.
test.each([
    [undefined, '/ui/view/article_view'], ['image_first_view', '/ui/view/article_view'],
    ['image_first_page_view', '/ui/view/image_first_page_view'],
])('%s opens only with its route', async (viewKey, route) => {
    vi.doMock('./image_first_view_opener.js', () => ({ openImageFirstView: openImageFirstViewMock }));
    const options = { tableName: 'examples', rowItem: { id: 3 }, ...(viewKey ? { viewKey } : {}) };
    for (const granted of ['/ui/view/article_view', '/ui/view/image_first_page_view']) {
        openImageFirstViewMock.mockReset().mockResolvedValue('opened');
        sessionStorage.setItem('user_permissions', JSON.stringify([granted]));
        expect(await activateImageFirstView(options)).toBe(granted === route ? 'opened' : null);
        if (granted === route) expect(openImageFirstViewMock).toHaveBeenCalledExactlyOnceWith(options);
        else expect(openImageFirstViewMock).not.toHaveBeenCalled();
    }
    vi.doUnmock('./image_first_view_opener.js');
});

// The place of the image decides the presentation, whatever key its options carry.
test.each([700, 701])('the binder owns the presentation at %i px', async width => {
    vi.stubGlobal('innerWidth', width);
    sessionStorage.setItem('user_permissions', JSON.stringify(['/ui/view/article_view', '/ui/view/image_first_page_view']));
    const image = document.createElement('div');
    const open = vi.fn().mockResolvedValue(null);
    bindImageFirstViewActivation(image, { imageSrc: '/photo.jpg', cardListImage: true, viewKey: 'article_view' }, open);
    image.click();
    expect(open).toHaveBeenCalledExactlyOnceWith({ imageSrc: '/photo.jpg', sourceMedia: image,
        viewKey: width === 700 ? 'image_first_page_view' : 'image_first_view' });
    vi.unstubAllGlobals();
});
