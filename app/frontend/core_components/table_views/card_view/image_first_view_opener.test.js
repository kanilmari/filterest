// @vitest-environment jsdom
// Proves that image-first is a standalone, always-available image modal view.

import { beforeEach, describe, expect, onTestFinished, test, vi } from "vitest";

const {
    buildContentMock,
    loadSession,
    openImageModalContentMock,
    transitionImageFirstModalContentMock,
} = vi.hoisted(() => ({
    buildContentMock: vi.fn(),
    loadSession: { fetchDynamicChildren: vi.fn() },
    openImageModalContentMock: vi.fn(),
    transitionImageFirstModalContentMock: vi.fn(),
}));

vi.mock("./row_article_section_defaults.js", () => ({
    loadRowArticleSectionDefaults: vi.fn(async () => ({})),
}));

vi.mock("../../disclosure/disclosure_state_controller.js", async importOriginal => ({
    ...await importOriginal(), holdDisclosureOpen: vi.fn(),
}));

vi.mock("../../navigation/menu_button/navbar_visibility_handler.js", async importOriginal => ({
    ...await importOriginal(), showNavbarVisibility: vi.fn(),
}));

vi.mock("../../pipeline/navigation_pipeline.js", () => ({
    runNavigationPipeline: vi.fn(async context => context),
}));
vi.mock("../../navigation/nav_engine/dataset_aliases.js", () => ({
    buildDatasetPath: name => "/" + name,
}));
vi.mock("../../navigation/nav_engine/query_params.js", () => ({ DATASET_PREFIX: "/" }));
vi.mock("../../endpoints/endpoint_data_fetcher.js", () => ({ fetchDatasetData: vi.fn() }));

vi.mock("./card_image_modal.js", () => ({
    isImageFirstModalOpen: () => document.querySelector(".image_first_view") !== null,
    openImageModalContent: openImageModalContentMock,
    transitionImageFirstModalContent: transitionImageFirstModalContentMock,
}));

vi.mock("./row_article_content_builder.js", () => ({
    buildRowArticleContent: buildContentMock,
}));

vi.mock("./row_article_data_types_resolver.js", () => ({
    resolveRowArticleDataTypes: vi.fn(() => ({
        title: { card_element: "header" },
        description: { card_element: "description" },
    })),
}));

vi.mock("./row_article_load_session.js", () => ({
    createRowArticleLoadSession: vi.fn(() => loadSession),
}));

vi.mock("../../route_permission_checker.js", () => ({
    hasRoutePermission: vi.fn(route => route === "/ui/view/article_view"),
    hasDatasetPermission: vi.fn(async () => true),
}));

vi.mock("../../user_tools/current_user_profile_fetcher.js", () => ({
    fetchCurrentUserProfile: vi.fn(async () => ({ user_id: 1 })),
}));

vi.mock("../../lang/translation_handler.js", () => ({
    getTranslationForKey: vi.fn((key) => key),
}));

vi.mock("../../../ui_config.js", () => ({
    enable_experimental_row_article_row_navigation: true,
    image_first_view_details_position: "after_description",
}));

import { openImageFirstView } from "./image_first_view_opener.js";
import { IMAGE_FIRST_ARTICLE_CHANGED, findImageFirstArticle } from "../../navigation/nav_engine/image_first_article_presence.js";
import { loadRowArticleSectionDefaults } from "./row_article_section_defaults.js";
import { holdDisclosureOpen } from "../../disclosure/disclosure_state_controller.js";
import { resolveRowArticleDataTypes } from "./row_article_data_types_resolver.js";
import { datasetAppearanceState } from '../dataset_appearance_state.js';
import { DEFAULT_DATASET_APPEARANCE } from '../../../shared/dataset_appearance/validator.js';
import { setAllSpecs } from '../../state_stores/table_specs_reader.js';
import { showNavbarVisibility } from "../../navigation/menu_button/navbar_visibility_handler.js";

test.each(['ownership', 'mismatched snapshot'])('image-first history restore discards a late %s response', async reason => {
    const { fetchDatasetData } = await import('../../endpoints/endpoint_data_fetcher.js');
    datasetAppearanceState.clear(); setAllSpecs({ examples: { table_uid: 11 } });
    const snapshot = { dataset_uid: 11, schema_version: 1, version: '1', overrides: {}, effective: DEFAULT_DATASET_APPEARANCE };
    datasetAppearanceState.accept('examples', snapshot);
    openImageModalContentMock.mockClear(); transitionImageFirstModalContentMock.mockClear();
    history.replaceState({ imageFirstView: { dataset: 'examples', rowId: '3' } }, '', '/examples/3?view=image_first_view');
    let complete;
    fetchDatasetData.mockImplementationOnce(() => new Promise(resolve => { complete = resolve; }));
    const pending = openImageFirstView({ tableName: 'examples', rowItem: { id: 3 }, restoringHistory: true,
        imageRows: [{ filename: 'first.png' }] });
    await vi.waitFor(() => expect(complete).toBeTypeOf('function'));
    if (reason === 'ownership') setAllSpecs({ examples: { table_uid: 22 }, renamed: { table_uid: 11 } });
    complete({ data: [{ id: 3, title: 'Private' }], types: {}, dataset_appearance:
        { ...snapshot, dataset_uid: reason === 'ownership' ? 11 : 22 } });
    expect(await pending).toBeNull();
    expect(openImageModalContentMock).not.toHaveBeenCalled();
    expect(transitionImageFirstModalContentMock).not.toHaveBeenCalled();
    setAllSpecs({}); datasetAppearanceState.clear();
});

test.each(['a list reload', 'a denial'])('an image-first opening outlives %s answered while its row was loading', async event => {
    // The list behind an article keeps loading (a saved sort, a further page). Its answer may
    // arrive first; the article must still open. A denial in the same window must still close it.
    const { fetchDatasetData } = await import('../../endpoints/endpoint_data_fetcher.js');
    datasetAppearanceState.clear(); setAllSpecs({ examples: { table_uid: 11 } });
    const snapshot = { dataset_uid: 11, schema_version: 1, version: '1', overrides: {}, effective: DEFAULT_DATASET_APPEARANCE };
    datasetAppearanceState.accept('examples', snapshot);
    document.body.innerHTML = "";
    vi.mocked(loadRowArticleSectionDefaults).mockReset().mockResolvedValue({});
    buildContentMock.mockReset().mockImplementation(async () => ({ rowArticleContentElement: buildArticleContent() }));
    openImageModalContentMock.mockReset().mockImplementation(({ contentElement }) => {
        document.body.appendChild(contentElement);
        return { modal: document.createElement("div"), close: vi.fn() };
    });
    history.replaceState({ imageFirstView: { dataset: 'examples', rowId: '3' } }, '', '/examples/3?view=image_first_view');
    let complete;
    fetchDatasetData.mockImplementationOnce(() => new Promise(resolve => { complete = resolve; }));
    const pending = openImageFirstView({ tableName: 'examples', rowItem: { id: 3 }, restoringHistory: true,
        imageRows: [{ filename: 'first.png' }] });
    await vi.waitFor(() => expect(complete).toBeTypeOf('function'));
    if (event === 'a list reload') {
        expect(datasetAppearanceState.accept('examples', snapshot, { token: datasetAppearanceState.capture('examples') })).toBe(true);
    } else {
        expect(datasetAppearanceState.revoke('examples')).toBe(true);
    }
    complete({ data: [{ id: 3, title: 'Readable' }], types: {}, dataset_appearance: snapshot });
    const opened = await pending;
    if (event === 'a list reload') {
        expect(opened).not.toBeNull();
        expect(openImageModalContentMock).toHaveBeenCalled();
        opened?.close?.();
    } else {
        expect(opened).toBeNull();
        expect(openImageModalContentMock).not.toHaveBeenCalled();
    }
    setAllSpecs({}); datasetAppearanceState.clear();
});

/** Collects the datasets whose image-first article was announced until `stop()` is called. */
function listenForArticleAnnouncements() {
    const datasets = [];
    const listen = event => datasets.push(event.detail.tableName);
    document.addEventListener(IMAGE_FIRST_ARTICLE_CHANGED, listen);
    return { stop() { document.removeEventListener(IMAGE_FIRST_ARTICLE_CHANGED, listen); return datasets; } };
}

/** Reads every stage image from the active one onwards through the stage's own Next control. */
function readStageImageSources() {
    const view = document.querySelector('[data-testid="image-first-view"]');
    const next = view.querySelector('[data-testid="row-article-image-next"]');
    const readActive = () => view
        .querySelector('[data-testid="row-article-image-first-media"]')
        .getAttribute("src");
    const sources = [readActive()];
    while (!next.disabled) {
        next.click();
        sources.push(readActive());
    }
    return sources;
}

function buildArticleContent() {
    const content = document.createElement("div");
    content.classList.add("row_article_content");

    const title = document.createElement("div");
    title.classList.add("big_card_header");
    const description = document.createElement("div");
    description.classList.add("big_card_description_container");
    const details = document.createElement("section");
    details.classList.add("row_article_details_section");
    const inlineImage = document.createElement("div");
    inlineImage.classList.add("big_card_image");
    content.append(title, details, description, inlineImage);
    return content;
}

describe("openImageFirstView", () => {
    beforeEach(() => {
        document.body.innerHTML = "";
        history.replaceState({}, "", "/examples?view=table&search=needle");
        vi.mocked(loadRowArticleSectionDefaults).mockReset();
        vi.mocked(loadRowArticleSectionDefaults).mockResolvedValue({});
        buildContentMock.mockReset();
        openImageModalContentMock.mockReset();
        transitionImageFirstModalContentMock.mockReset();
        buildContentMock.mockImplementation(async () => ({
            rowArticleContentElement: buildArticleContent(),
        }));
        openImageModalContentMock.mockImplementation(({ contentElement }) => {
            document.body.appendChild(contentElement);
            return { modal: document.createElement("div"), close: vi.fn() };
        });
        loadSession.fetchDynamicChildren.mockReset();
    });

    test.each([
        ['image_first_view', 'image_first'], ['image_first_page_view', 'image_first_page_view'],
    ])('mounts the shared heading DOM unchanged in %s', async (viewKey, sectionKey) => {
        if (viewKey === 'image_first_page_view') {
            const { hasRoutePermission } = await import('../../route_permission_checker.js');
            hasRoutePermission.mockReturnValueOnce(true);
            const { fetchDatasetData } = await import('../../endpoints/endpoint_data_fetcher.js');
            fetchDatasetData.mockResolvedValueOnce({ columns: ['title'], data: [{ id: 3, title: 'Contact' }],
                types: { title: { card_element: 'header' } } });
        }
        const content = document.createElement('div');
        content.className = 'big_card_content row_article_content';
        content.innerHTML = '<h1 class="big_card_header">Contact</h1><h2 data-demoted-from="h1">Section</h2>';
        buildContentMock.mockResolvedValueOnce({ rowArticleContentElement: content });
        await openImageFirstView({ tableName: 'examples', rowItem: { id: 3, title: 'Contact' },
            viewKey, imageRows: [{ filename: 'proof.png' }] });
        expect(buildContentMock).toHaveBeenCalledOnce();
        expect(buildContentMock.mock.calls[0][5]).toMatchObject({ presentationKey: viewKey });
        // Only Page, redrawn on a language change, names the language it draws.
        expect(Object.hasOwn(buildContentMock.mock.calls[0][5], 'chosenLanguage')).toBe(viewKey === 'image_first_page_view');
        expect(loadRowArticleSectionDefaults).toHaveBeenCalledExactlyOnceWith('examples', sectionKey);
        expect(document.querySelector('.image_first_view').dataset.articlePresentation).toBe(viewKey);
        expect(document.querySelector('.image_first_view .row_article_content')).toBe(content);
        expect(content.querySelectorAll('h1')).toHaveLength(1);
        expect(content.querySelector('h2').dataset.demotedFrom).toBe('h1');
    });

    test.each(['article_view', 'big_card', 'card', 'page', 'toString', '', null])('opens nothing for the key %s', async viewKey => {
        const { fetchDatasetData } = await import('../../endpoints/endpoint_data_fetcher.js');
        fetchDatasetData.mockClear();
        expect(await openImageFirstView({ tableName: 'examples', rowItem: { id: 3 }, viewKey,
            imageRows: [{ filename: 'proof.png' }] })).toBeNull();
        expect(fetchDatasetData).not.toHaveBeenCalled();
        expect(buildContentMock).not.toHaveBeenCalled();
        expect(openImageModalContentMock).not.toHaveBeenCalled();
    });

    describe("instant opening from a photo on the card", () => {
        const galleryRelation = { dataset: "examples_assets", column: "examples_id" };
        const first = { id: 1, asset_kind: "image", filename: "first.png", is_primary: true };
        const second = { id: 2, asset_kind: "image", filename: "second.png", sort_order: 9 };

        /** The card's own media: a plain photo frame whose image has already decoded. */
        function buildShownCardPhoto({ photo = true, decoded = true } = {}) {
            const media = document.createElement("div");
            media.classList.add("wrapper");
            if (photo) media.classList.add("card_photo_presentation");
            const image = document.createElement("img");
            image.setAttribute("src", "/storage/cards/first.png");
            Object.defineProperty(image, "complete", { value: decoded });
            Object.defineProperty(image, "naturalWidth", { value: decoded ? 1000 : 0 });
            media.appendChild(image);
            document.body.appendChild(media);
            return media;
        }

        function pendingLookup() {
            let finish;
            loadSession.fetchDynamicChildren.mockImplementationOnce(
                () => new Promise((resolve) => { finish = resolve; }),
            );
            return (response) => finish(response);
        }

        beforeEach(() => {
            vi.mocked(resolveRowArticleDataTypes).mockReturnValueOnce({
                title: { card_element: "header" },
                cached_image: { card_element: "image" },
            });
        });

        test("grows at once from the card's photo, then shows the fresh pictures and the article", async () => {
            const finishLookup = pendingLookup();
            const pending = openImageFirstView({
                imageSrc: "/storage/first.png",
                rowItem: { id: 3, title: "Example", cached_image: "first.png" },
                tableName: "examples",
                sourceMedia: buildShownCardPhoto(),
            });

            await vi.waitFor(() => expect(openImageModalContentMock).toHaveBeenCalledOnce());
            const view = document.querySelector('[data-testid="image-first-view"]');
            expect(view.querySelector('[data-testid="row-article-image-first-media"]').getAttribute("src"))
                .toBe("/storage/cards/first.png");
            expect(view.querySelector(".image_first_view_article_content")).toBeNull();

            finishLookup({
                gallery_relation: galleryRelation,
                card_picture: "first.png",
                child_tables: [{ ...galleryRelation, relation_kind: "shared_asset", rows: [first, second] }],
            });
            expect(await pending).not.toBeNull();
            expect(view.querySelector(".image_first_view_article_content")).not.toBeNull();
            expect(readStageImageSources()).toEqual(["/storage/first.png", "/storage/second.png"]);
            expect(openImageModalContentMock).toHaveBeenCalledOnce();
        });

        test("closes again when the fresh list no longer offers a picture", async () => {
            const finishLookup = pendingLookup();
            const pending = openImageFirstView({
                imageSrc: "/storage/first.png",
                rowItem: { id: 3, title: "Example", cached_image: "first.png" },
                tableName: "examples",
                sourceMedia: buildShownCardPhoto(),
            });
            await vi.waitFor(() => expect(openImageModalContentMock).toHaveBeenCalledOnce());
            const { close } = openImageModalContentMock.mock.results[0].value;

            finishLookup({ gallery_relation: galleryRelation, card_picture: "",
                child_tables: [{ ...galleryRelation, relation_kind: "shared_asset", rows: [] }] });
            expect(await pending).toBeNull();
            expect(close).toHaveBeenCalledOnce();
        });

        test("adds nothing to a view the viewer closed before its data arrived", async () => {
            const finishLookup = pendingLookup();
            const pending = openImageFirstView({
                imageSrc: "/storage/first.png",
                rowItem: { id: 3, title: "Example", cached_image: "first.png" },
                tableName: "examples",
                sourceMedia: buildShownCardPhoto(),
            });
            await vi.waitFor(() => expect(openImageModalContentMock).toHaveBeenCalledOnce());
            const { onClose, contentElement } = openImageModalContentMock.mock.calls[0][0];
            const { close } = openImageModalContentMock.mock.results[0].value;
            onClose();

            finishLookup({ gallery_relation: galleryRelation, card_picture: "first.png",
                child_tables: [{ ...galleryRelation, relation_kind: "shared_asset", rows: [first, second] }] });
            expect(await pending).toBeNull();
            expect(contentElement.querySelector(".image_first_view_article_content")).toBeNull();
            expect(close).not.toHaveBeenCalled();
            // Closing goes Back to the list; let that traversal land before the next test.
            await vi.waitFor(() => expect(location.search).not.toContain("image_first_view"));
        });

        test.each([
            ["no longer lists a picture", { card_picture: "", rows: [] }],
            ["lists its pictures", { card_picture: "first.png", rows: [first, second] }],
        ])("a record opened meanwhile is neither closed nor readdressed when the earlier reply %s", async (_name, reply) => {
            const finishFirst = pendingLookup();
            const earlier = openImageFirstView({
                imageSrc: "/storage/first.png",
                rowItem: { id: 3, title: "Example", cached_image: "first.png" },
                tableName: "examples",
                sourceMedia: buildShownCardPhoto(),
            });
            await vi.waitFor(() => expect(openImageModalContentMock).toHaveBeenCalledOnce());
            const earlierClose = openImageModalContentMock.mock.results[0].value.close;

            // The next record opens inside the same view and history entry.
            loadSession.fetchDynamicChildren.mockResolvedValueOnce({ gallery_relation: galleryRelation,
                card_picture: "second.png", child_tables: [{ ...galleryRelation, relation_kind: "shared_asset", rows: [second] }] });
            expect(await openImageFirstView({
                imageSrc: "/storage/second.png", rowItem: { id: 4, title: "Next" }, tableName: "examples",
            })).not.toBeNull();
            const nextAddress = location.href;

            finishFirst({ gallery_relation: galleryRelation, card_picture: reply.card_picture,
                child_tables: [{ ...galleryRelation, relation_kind: "shared_asset", rows: reply.rows }] });
            expect(await earlier).toBeNull();
            expect(earlierClose).not.toHaveBeenCalled();
            expect(location.href).toBe(nextAddress);
        });

        test("a newer opening still loading keeps its address while the earlier view completes", async () => {
            const finishFirst = pendingLookup();
            const earlier = openImageFirstView({
                imageSrc: "/storage/first.png",
                rowItem: { id: 3, title: "Example", cached_image: "first.png" },
                tableName: "examples",
                sourceMedia: buildShownCardPhoto(),
            });
            await vi.waitFor(() => expect(openImageModalContentMock).toHaveBeenCalledOnce());
            const finishNext = pendingLookup();
            const next = openImageFirstView({
                imageSrc: "/storage/second.png", rowItem: { id: 4, title: "Next" }, tableName: "examples",
            });
            await vi.waitFor(() => expect(loadSession.fetchDynamicChildren).toHaveBeenCalledTimes(2));

            finishFirst({ gallery_relation: galleryRelation, card_picture: "first.png",
                child_tables: [{ ...galleryRelation, relation_kind: "shared_asset", rows: [first, second] }] });
            expect(await earlier).not.toBeNull();
            finishNext({ gallery_relation: galleryRelation, card_picture: "second.png",
                child_tables: [{ ...galleryRelation, relation_kind: "shared_asset", rows: [second] }] });
            expect(await next).not.toBeNull();
        });

        test("leaves closing to a newer opening still loading when the earlier picture is gone", async () => {
            // Closing here would let the close animation finish on the next record.
            const finishFirst = pendingLookup();
            const earlier = openImageFirstView({
                imageSrc: "/storage/first.png",
                rowItem: { id: 3, title: "Example", cached_image: "first.png" },
                tableName: "examples",
                sourceMedia: buildShownCardPhoto(),
            });
            await vi.waitFor(() => expect(openImageModalContentMock).toHaveBeenCalledOnce());
            const earlierClose = openImageModalContentMock.mock.results[0].value.close;
            const finishNext = pendingLookup();
            const next = openImageFirstView({
                imageSrc: "/storage/second.png", rowItem: { id: 4, title: "Next" }, tableName: "examples",
            });
            await vi.waitFor(() => expect(loadSession.fetchDynamicChildren).toHaveBeenCalledTimes(2));

            finishFirst({ gallery_relation: galleryRelation, card_picture: "",
                child_tables: [{ ...galleryRelation, relation_kind: "shared_asset", rows: [] }] });
            expect(await earlier).toBeNull();
            expect(earlierClose).not.toHaveBeenCalled();
            finishNext({ gallery_relation: galleryRelation, card_picture: "second.png",
                child_tables: [{ ...galleryRelation, relation_kind: "shared_asset", rows: [second] }] });
            expect(await next).not.toBeNull();
        });

        test("replaces the card's copy at once when the fresh list names another picture", async () => {
            const finishLookup = pendingLookup();
            let finishArticle;
            buildContentMock.mockImplementationOnce(() => new Promise((resolve) => { finishArticle = resolve; }));
            const pending = openImageFirstView({
                imageSrc: "/storage/first.png",
                rowItem: { id: 3, title: "Example", cached_image: "first.png" },
                tableName: "examples",
                sourceMedia: buildShownCardPhoto(),
            });
            await vi.waitFor(() => expect(openImageModalContentMock).toHaveBeenCalledOnce());
            const shownSource = () => document
                .querySelector('[data-testid="image-first-view"] [data-testid="row-article-image-first-media"]')
                .getAttribute("src");

            finishLookup({ gallery_relation: galleryRelation, card_picture: "second.png",
                child_tables: [{ ...galleryRelation, relation_kind: "shared_asset", rows: [first, second] }] });
            // The article is still loading; the replaced picture must not wait for it.
            await vi.waitFor(() => expect(shownSource()).toBe("/storage/second.png"));
            // A view grown from a card photo has no heading yet: it is announced when its text arrives.
            const announced = listenForArticleAnnouncements();
            finishArticle({ rowArticleContentElement: buildArticleContent() });
            expect(await pending).not.toBeNull();
            expect(announced.stop()).toEqual(["examples"]);
        });

        test("closes instead of adding the article once the dataset's appearance changed", async () => {
            const finishLookup = pendingLookup();
            const pending = openImageFirstView({
                imageSrc: "/storage/first.png",
                rowItem: { id: 3, title: "Example", cached_image: "first.png" },
                tableName: "examples",
                sourceMedia: buildShownCardPhoto(),
            });
            await vi.waitFor(() => expect(openImageModalContentMock).toHaveBeenCalledOnce());
            const { contentElement } = openImageModalContentMock.mock.calls[0][0];
            const { close } = openImageModalContentMock.mock.results[0].value;
            // The article finished building before the change.
            await vi.waitFor(() => expect(buildContentMock).toHaveBeenCalledOnce());
            await new Promise((resolve) => setTimeout(resolve, 0));
            datasetAppearanceState.clear();

            finishLookup({ gallery_relation: galleryRelation, card_picture: "first.png",
                child_tables: [{ ...galleryRelation, relation_kind: "shared_asset", rows: [first] }] });
            expect(await pending).toBeNull();
            expect(close).toHaveBeenCalledOnce();
            expect(contentElement.querySelector(".image_first_view_article_content")).toBeNull();
        });

        test.each([
            ["a logo or other non-photo frame", { photo: false }],
            ["a photo that has not decoded yet", { decoded: false }],
        ])("waits for the data as before for %s", async (_name, shape) => {
            const finishLookup = pendingLookup();
            const pending = openImageFirstView({
                imageSrc: "/storage/first.png",
                rowItem: { id: 3, title: "Example", cached_image: "first.png" },
                tableName: "examples",
                sourceMedia: buildShownCardPhoto(shape),
            });
            await vi.waitFor(() => expect(buildContentMock).toHaveBeenCalledOnce());
            expect(openImageModalContentMock).not.toHaveBeenCalled();

            finishLookup({ gallery_relation: galleryRelation, card_picture: "first.png",
                child_tables: [{ ...galleryRelation, relation_kind: "shared_asset", rows: [first] }] });
            expect(await pending).not.toBeNull();
            expect(openImageModalContentMock).toHaveBeenCalledOnce();
        });
    });

    describe("image rows", () => {
        const pictureTypes = {
            title: { card_element: "header" },
            cached_image: { card_element: "image" },
        };
        const galleryRelation = { dataset: "examples_assets", column: "examples_id" };
        const second = { id: 2, asset_kind: "image", filename: "second.png", sort_order: 9 };
        const first = { id: 1, asset_kind: "image", filename: "first.png", is_primary: true };

        beforeEach(() => {
            vi.mocked(resolveRowArticleDataTypes).mockReturnValueOnce(pictureTypes);
        });

        test("shows only the fresh gallery, card-only picture first, never the row fields or the opened image", async () => {
            loadSession.fetchDynamicChildren.mockResolvedValueOnce({
                gallery_relation: galleryRelation,
                card_picture: "https://cdn.example/card.png",
                child_tables: [{ ...galleryRelation, relation_kind: "shared_asset", rows: [second, first] }],
            });

            await openImageFirstView({
                imageSrc: "/storage/stale.png",
                rowItem: { id: 3, title: "Example", cached_image: "stale.png" },
                tableName: "examples",
            });

            expect(readStageImageSources()).toEqual([
                "https://cdn.example/card.png",
                "/storage/second.png",
                "/storage/first.png",
            ]);
        });

        test("starts loading the opened picture and building the article before the picture list arrives", async () => {
            // The view used to wait for the list, then the picture, then the article,
            // one after another: about half a second before anything moved.
            let finishLookup;
            loadSession.fetchDynamicChildren.mockImplementationOnce(
                () => new Promise((resolve) => { finishLookup = resolve; }),
            );
            const createdImages = [];
            const OriginalImage = globalThis.Image;
            globalThis.Image = class extends OriginalImage {
                constructor(...args) {
                    super(...args);
                    createdImages.push(this);
                }
            };
            try {
                const pending = openImageFirstView({
                    imageSrc: "/storage/opened.png",
                    rowItem: { id: 3, title: "Example", cached_image: "row.png" },
                    tableName: "examples",
                });
                await vi.waitFor(() => expect(buildContentMock).toHaveBeenCalledOnce());
                expect(createdImages.map((image) => image.getAttribute("src")))
                    .toContain("/storage/opened.png");
                expect(openImageModalContentMock).not.toHaveBeenCalled();

                finishLookup({ child_tables: [], card_picture: "opened.png" });
                await pending;
                expect(openImageModalContentMock).toHaveBeenCalledOnce();
            } finally {
                globalThis.Image = OriginalImage;
            }
        });

        test("never opens a picture the fresh gallery no longer lists", async () => {
            loadSession.fetchDynamicChildren.mockResolvedValueOnce({
                gallery_relation: galleryRelation,
                card_picture: "",
                child_tables: [{ ...galleryRelation, relation_kind: "shared_asset", rows: [] }],
            });

            const result = await openImageFirstView({
                imageSrc: "/storage/deleted.png",
                rowItem: { id: 3, title: "Example", cached_image: "deleted.png" },
                tableName: "examples",
            });

            expect(result).toBeNull();
            expect(openImageModalContentMock).not.toHaveBeenCalled();
            expect(transitionImageFirstModalContentMock).not.toHaveBeenCalled();
        });

        test("falls back to the row fields, the opened image first, only when the lookup fails", async () => {
            const warn = vi.spyOn(console, "warn").mockImplementation(() => {});
            loadSession.fetchDynamicChildren.mockRejectedValueOnce(new Error("Unavailable"));

            await openImageFirstView({
                imageSrc: "/storage/opened.png",
                rowItem: { id: 3, title: "Example", cached_image: "row.png" },
                tableName: "examples",
            });

            expect(readStageImageSources()).toEqual(["/storage/opened.png", "/storage/row.png"]);
            expect(warn).toHaveBeenCalledWith("image-first media lookup failed", "Unavailable");
            warn.mockRestore();
        });

        test("shows only the card's picture, never the opened image or the row fields, when the response has no gallery", async () => {
            loadSession.fetchDynamicChildren.mockResolvedValueOnce({ child_tables: [], card_picture: "card.png" });

            await openImageFirstView({
                imageSrc: "/storage/opened.png",
                rowItem: { id: 3, title: "Example", cached_image: "row.png" },
                tableName: "examples",
            });

            expect(readStageImageSources()).toEqual(["/storage/card.png"]);
        });

        test.each([
            ["an empty card picture", { child_tables: [], card_picture: "" }],
            ["no card picture", { child_tables: [] }],
            // Only the relation the response names is the gallery; the browser never picks another.
            ["pictures only in a relation it does not name", { child_tables: [{ ...galleryRelation, rows: [second, first] }] }],
        ])("opens nothing for a response with no gallery and %s", async (_label, response) => {
            loadSession.fetchDynamicChildren.mockResolvedValueOnce(response);

            const result = await openImageFirstView({
                imageSrc: "/storage/stale.png",
                rowItem: { id: 3, title: "Example", cached_image: "stale.png" },
                tableName: "examples",
            });

            expect(result).toBeNull();
            expect(openImageModalContentMock).not.toHaveBeenCalled();
        });

        test("opens on the card's picture when a later gallery row shows it, keeping the gallery order", async () => {
            const primary = { id: 1, asset_kind: "image", filename: "primary.png", is_primary: true };
            const logo = { id: 2, asset_kind: "image", filename: "logo.png" };
            loadSession.fetchDynamicChildren.mockResolvedValueOnce({
                gallery_relation: galleryRelation,
                card_picture: "logo.png",
                child_tables: [{ ...galleryRelation, relation_kind: "shared_asset", rows: [primary, logo] }],
            });

            // The card showed a picture the gallery no longer lists.
            await openImageFirstView({
                imageSrc: "/storage/stale.png",
                rowItem: { id: 3, title: "Example", cached_image: "stale.png" },
                tableName: "examples",
            });

            const view = document.querySelector('[data-testid="image-first-view"]');
            const activeSource = () => view
                .querySelector('[data-testid="row-article-image-first-media"]')
                .getAttribute("src");
            expect(activeSource()).toBe("/storage/logo.png");
            expect(view.querySelector('[data-testid="row-article-image-next"]').disabled).toBe(true);
            view.querySelector('[data-testid="row-article-image-previous"]').click();
            expect(activeSource()).toBe("/storage/primary.png");
            expect(view.querySelector('[data-testid="row-article-image-previous"]').disabled).toBe(true);
        });

        test("starts on the card's picture even when the gallery also lists the row's earlier picture it opened from", async () => {
            const primary = { id: 1, asset_kind: "image", filename: "primary.png", is_primary: true };
            const logo = { id: 2, asset_kind: "image", filename: "logo.png" };
            loadSession.fetchDynamicChildren.mockResolvedValueOnce({
                gallery_relation: galleryRelation,
                card_picture: "logo.png",
                child_tables: [{ ...galleryRelation, relation_kind: "shared_asset", rows: [primary, logo] }],
            });

            // The card still showed the row's earlier picture; the fresh response decides.
            await openImageFirstView({
                imageSrc: "/storage/primary.png",
                rowItem: { id: 3, title: "Example", cached_image: "primary.png" },
                tableName: "examples",
            });

            const view = document.querySelector('[data-testid="image-first-view"]');
            expect(view.querySelector('[data-testid="row-article-image-first-media"]').getAttribute("src"))
                .toBe("/storage/logo.png");
            view.querySelector('[data-testid="row-article-image-previous"]').click();
            expect(view.querySelector('[data-testid="row-article-image-first-media"]').getAttribute("src"))
                .toBe("/storage/primary.png");
        });

        test("opens on the picture the viewer chose in the article, not on the card's picture", async () => {
            const primary = { id: 1, asset_kind: "image", filename: "primary.png", is_primary: true };
            const logo = { id: 2, asset_kind: "image", filename: "logo.png" };

            await openImageFirstView({
                imageSrc: "/storage/primary.png",
                imageRows: [primary, logo],
                activeImageRow: primary,
                rowItem: { id: 3, title: "Example", cached_image: "logo.png" },
                tableName: "examples",
            });

            expect(readStageImageSources()).toEqual(["/storage/primary.png", "/storage/logo.png"]);
            expect(loadSession.fetchDynamicChildren).not.toHaveBeenCalled();
        });

        // The same path on another host, or with another query, is another picture.
        test.each([
            ["another host", "https://old.example/logo.png", "https://new.example/logo.png", "https://new.example/logo.png"],
            ["another query", "pic.png?v=1", "pic.png?v=2", "/storage/pic.png?v=2"],
        ])("opens on the picture clicked, not another at the same path on %s", async (
            _label, otherPicture, clickedPicture, clickedAddress,
        ) => {
            await openImageFirstView({
                imageSrc: clickedAddress,
                imageRows: [
                    { id: 1, asset_kind: "image", filename: otherPicture },
                    { id: 2, asset_kind: "image", filename: clickedPicture },
                ],
                rowItem: { id: 3, title: "Example" },
                tableName: "examples",
            });

            expect(document.querySelector('[data-testid="row-article-image-first-media"]').getAttribute("src"))
                .toBe(clickedAddress);
        });

        test("starts on a multilingual card picture in the viewer's language", async () => {
            const { setLanguage } = await import("../../state_stores/lang_preference_reader.js");
            const fiPicture = { id: 1, asset_kind: "image", filename: "fi.png" };
            const enPicture = { id: 2, asset_kind: "image", filename: "en.png" };
            loadSession.fetchDynamicChildren.mockResolvedValueOnce({
                gallery_relation: galleryRelation,
                card_picture: JSON.stringify({ fi: "fi.png", en: "en.png" }),
                child_tables: [{ ...galleryRelation, relation_kind: "shared_asset", rows: [enPicture, fiPicture] }],
            });
            setLanguage("fi");
            try {
                await openImageFirstView({
                    imageSrc: "/storage/en.png",
                    rowItem: { id: 3, title: "Example", cached_image: "en.png" },
                    tableName: "examples",
                });
            } finally {
                localStorage.clear();
            }

            expect(document.querySelector('[data-testid="row-article-image-first-media"]').getAttribute("src"))
                .toBe("/storage/fi.png");
        });

        test("reopens on the picture its address names rather than the card's picture", async () => {
            const { fetchDatasetData } = await import("../../endpoints/endpoint_data_fetcher.js");
            const primary = { id: 1, asset_kind: "image", filename: "primary.png", is_primary: true };
            const logo = { id: 2, asset_kind: "image", filename: "logo.png" };
            vi.mocked(fetchDatasetData).mockResolvedValueOnce({
                data: [{ id: 3, title: "Example", cached_image: "logo.png" }],
                types: pictureTypes,
            });
            loadSession.fetchDynamicChildren.mockResolvedValueOnce({
                gallery_relation: galleryRelation,
                card_picture: "logo.png",
                child_tables: [{ ...galleryRelation, relation_kind: "shared_asset", rows: [primary, logo] }],
            });
            history.replaceState(
                { imageFirstView: { dataset: "examples", rowId: "3" } },
                "",
                "/examples/3?view=image_first_view#image=primary.png",
            );

            await openImageFirstView({ tableName: "examples", rowItem: { id: 3 }, restoringHistory: true });

            expect(document.querySelector('[data-testid="row-article-image-first-media"]').getAttribute("src"))
                .toBe("/storage/primary.png");
        });

        test("uses the rows an article hands over as given, without adding the row fields", async () => {
            await openImageFirstView({
                imageSrc: "/storage/second.png",
                imageRows: [second, first],
                rowItem: { id: 3, title: "Example", cached_image: "stale.png" },
                tableName: "examples",
            });

            expect(readStageImageSources()).toEqual(["/storage/second.png", "/storage/first.png"]);
            expect(loadSession.fetchDynamicChildren).not.toHaveBeenCalled();
        });
    });

    test("loads only image-first defaults once for this row opening", async () => {
        vi.mocked(loadRowArticleSectionDefaults).mockResolvedValueOnce({ details: false });
        await openImageFirstView({
            imageRows: [{ filename: "hero.png" }],
            rowItem: { id: 3, title: "Example" }, tableName: "examples",
        });
        expect(loadRowArticleSectionDefaults).toHaveBeenCalledExactlyOnceWith("examples", "image_first");
        expect(buildContentMock.mock.calls[0][5]).toEqual({ sectionDefaults: { details: false }, presentationKey: 'image_first_view' });
    });

    test('image-first label uses a localized fallback name without a header', async () => {
        localStorage.setItem('chosen_language', 'fi');
        vi.mocked(resolveRowArticleDataTypes).mockReturnValueOnce({
            name: { data_type: 'text', is_multilingual: true, show_value_on_card: true },
            token: { data_type: 'text', card_element: 'header', show_value_on_card: true },
        });
        await openImageFirstView({ imageSrc: '/storage/hero.png',
            imageRows: [{ id: 11, asset_kind: 'image', filename: 'hero.png' }],
            rowItem: { id: 3, name: { fi: 'Otsikko', en: 'Title' }, token: 'Private' }, tableName: 'examples' });
        expect(document.querySelector('[data-testid="row-article-image-first-reveal-title"]').textContent).toBe('Otsikko');
    });

    test("opens globally without dataset activation and keeps a one-image stage bounded", async () => {
        const announced = listenForArticleAnnouncements();
        await openImageFirstView({
            imageSrc: "/storage/hero.png",
            imageRows: [{ id: 11, asset_kind: "image", filename: "hero.png" }],
            activeImageRow: { id: 11, asset_kind: "image", filename: "hero.png" },
            rowItem: { id: 3, title: "Example", description: "Body" },
            tableName: "examples",
        });

        expect(new URL(location.href).searchParams.get("view")).toBe("image_first_view");
        const view = document.querySelector('[data-testid="image-first-view"]');
        const article = view.querySelector(".image_first_view_article_content");
        expect(view).not.toBeNull();
        // The browser tab is named after this article: the view says whose it is and that its text is drawn.
        expect(findImageFirstArticle("examples")).toBe(view);
        expect(announced.stop()).toEqual(["examples"]);
        expect(view.querySelector('[data-testid="row-article-image-first-media"]')?.getAttribute("src"))
            .toBe("/storage/hero.png");
        expect(view.querySelector('[data-testid="row-article-image-previous"]').disabled).toBe(true);
        expect(view.querySelector('[data-testid="row-article-image-next"]').disabled).toBe(true);
        expect(article.querySelector(":scope > .big_card_image")).toBeNull();
        expect(article.querySelector(".big_card_description_container")?.nextElementSibling)
            .toBe(article.querySelector(".row_article_details_section"));
        expect(openImageModalContentMock).toHaveBeenCalledWith(expect.objectContaining({
            classNames: ["image_first_view_modal"],
            overlayClassNames: ["image_first_view_overlay"],
        }));
        expect(transitionImageFirstModalContentMock).toHaveBeenCalledWith(
            expect.objectContaining({ contentElement: view }),
        );
        const closeView = openImageModalContentMock.mock.results[0].value.close;
        view.querySelector('[data-testid="row-article-image-first-stage"]').click();
        expect(closeView).toHaveBeenCalledOnce();
    });

    test("hands record navigation to the modal controls instead of the image shell", async () => {
        const cardContainer = document.createElement("div");
        cardContainer.className = "card_container";
        const cards = [2, 3, 4].map((id) => {
            const card = document.createElement("div");
            card.className = "card";
            card.dataset.id = String(id);
            card._row = { id, title: `Row ${id}` };
            cardContainer.appendChild(card);
            return card;
        });
        document.body.appendChild(cardContainer);

        await openImageFirstView({
            imageSrc: "/storage/hero.png",
            imageRows: [{ id: 11, asset_kind: "image", filename: "hero.png" }],
            rowItem: { id: 3, title: "Example", description: "Body" },
            tableName: "examples",
            selectedCard: cards[1],
        });

        const modalOptions = openImageModalContentMock.mock.calls[0][0];
        const navigation = modalOptions.topControlElements[0];
        expect(navigation).toBeInstanceOf(HTMLElement);
        expect(navigation.classList).toContain("row_article_row_navigation");
        expect(modalOptions.contentElement.contains(navigation)).toBe(false);
        expect(modalOptions.contentElement.firstElementChild.classList)
            .toContain("row_article_image_first_stage");
    });
    test("Escape while the next record loads closes the view without mounting that record", async () => {
        const cardContainer = document.createElement("div");
        cardContainer.className = "card_container";
        const cards = [3, 4].map((id) => {
            const card = document.createElement("div");
            card.className = "card";
            card.dataset.id = String(id);
            card._row = { id, title: `Row ${id}` };
            card.innerHTML = `<div class="card_image"><img src="/storage/row${id}.png"></div>`;
            cardContainer.appendChild(card);
            return card;
        });
        document.body.appendChild(cardContainer);
        let closing = false;
        // The view under test never finishes its close; later openings must not find it leaving.
        onTestFinished(() => { closing = false; });
        openImageModalContentMock.mockImplementation(({ contentElement }) => {
            document.body.appendChild(contentElement);
            return { modal: document.createElement("div"), close: vi.fn(), isClosing: () => closing };
        });
        await openImageFirstView({
            imageSrc: "/storage/row3.png",
            imageRows: [{ id: 11, asset_kind: "image", filename: "row3.png" }],
            rowItem: { id: 3, title: "Example", description: "Body" },
            tableName: "examples",
            selectedCard: cards[0],
        });
        const shown = location.href;
        transitionImageFirstModalContentMock.mockClear();
        let finishLoading;
        loadSession.fetchDynamicChildren.mockImplementationOnce(() => new Promise((resolve) => {
            finishLoading = () => resolve(null);
        }));
        const navigation = openImageModalContentMock.mock.calls[0][0].topControlElements[0];
        navigation.querySelector('[data-testid="row-article-next-row"]').click();
        await vi.waitFor(() => expect(finishLoading).toBeTypeOf("function"));
        // Escape: the exit animation has begun while the next record is still loading.
        closing = true;
        finishLoading();
        await vi.waitFor(() => expect(navigation.hasAttribute("aria-busy")).toBe(false));
        expect(transitionImageFirstModalContentMock).not.toHaveBeenCalled();
        expect(openImageModalContentMock).toHaveBeenCalledOnce();
        expect(location.href).toBe(shown);
    });

    test("closes from the text gutter through the current modal close lifecycle", async () => {
        await openImageFirstView({
            imageSrc: "/storage/hero.png",
            imageRows: [{ id: 11, asset_kind: "image", filename: "hero.png" }],
            rowItem: { id: 3, title: "Example", description: "Body" },
            tableName: "examples",
        });
        const view = document.querySelector('[data-testid="image-first-view"]');
        const closeView = openImageModalContentMock.mock.results[0].value.close;

        view.dispatchEvent(new MouseEvent("pointerdown", { bubbles: true }));
        view.dispatchEvent(new MouseEvent("click", { bubbles: true, detail: 1 }));

        expect(closeView).toHaveBeenCalledOnce();
    });

    test("keeps article text, links, disclosure buttons and editors interactive", async () => {
        await openImageFirstView({
            imageSrc: "/storage/hero.png",
            imageRows: [{ id: 11, asset_kind: "image", filename: "hero.png" }],
            rowItem: { id: 3, title: "Example", description: "Body" },
            tableName: "examples",
        });
        const view = document.querySelector('[data-testid="image-first-view"]');
        const article = view.querySelector(".image_first_view_article_content");
        const closeView = openImageModalContentMock.mock.results[0].value.close;
        const link = document.createElement("a");
        link.href = "https://example.test/original-photo";
        const linkAction = vi.fn((event) => event.preventDefault());
        link.addEventListener("click", linkAction);
        const disclosure = document.createElement("button");
        const disclosureAction = vi.fn();
        disclosure.addEventListener("click", disclosureAction);
        const input = document.createElement("input");
        input.value = "Unsaved title";
        const editor = document.createElement("div");
        editor.contentEditable = "true";
        editor.textContent = "Unsaved article";
        article.append(link, disclosure, input, editor);

        for (const target of [article, ...article.children]) {
            target.dispatchEvent(new MouseEvent("pointerdown", { bubbles: true }));
            target.dispatchEvent(new MouseEvent("click", { bubbles: true, detail: 1, cancelable: true }));
        }

        expect(closeView).not.toHaveBeenCalled();
        expect(linkAction).toHaveBeenCalledOnce();
        expect(disclosureAction).toHaveBeenCalledOnce();
        expect(input.value).toBe("Unsaved title");
        expect(editor.textContent).toBe("Unsaved article");
        // Releasing a text-selection drag in the gutter must not dismiss it.
        editor.dispatchEvent(new MouseEvent("pointerdown", { bubbles: true }));
        view.dispatchEvent(new MouseEvent("click", { bubbles: true, detail: 1 }));
        expect(closeView).not.toHaveBeenCalled();
        // A subsequent intentional background click still closes normally.
        view.dispatchEvent(new MouseEvent("pointerdown", { bubbles: true }));
        view.dispatchEvent(new MouseEvent("click", { bubbles: true, detail: 1 }));
        expect(closeView).toHaveBeenCalledOnce();
    });

    test("keeps gutter closing connected after an existing image-first record transition", async () => {
        const closeView = vi.fn();
        transitionImageFirstModalContentMock.mockImplementation(({ contentElement }) => {
            document.body.appendChild(contentElement);
            return { modal: document.createElement("div"), close: closeView };
        });
        await openImageFirstView({
            imageSrc: "/storage/hero.png",
            imageRows: [{ id: 11, asset_kind: "image", filename: "hero.png" }],
            rowItem: { id: 4, title: "Next example", description: "Body" },
            tableName: "examples",
        });
        const view = document.querySelector('[data-testid="image-first-view"]');
        view.dispatchEvent(new MouseEvent("pointerdown", { bubbles: true }));
        view.dispatchEvent(new MouseEvent("click", { bubbles: true, detail: 1 }));
        expect(closeView).toHaveBeenCalledOnce();
        expect(openImageModalContentMock).not.toHaveBeenCalled();
    });

});

test("Forward fetches the row and metadata again and restores the selected image", async () => {
    document.body.innerHTML = "";
    const { fetchDatasetData } = await import("../../endpoints/endpoint_data_fetcher.js");
    fetchDatasetData.mockResolvedValue({ data: [{ id: 3, title: "Fresh" }], types: { title: { card_element: "header", is_multilingual: true } } });
    history.replaceState({ imageFirstView: { dataset: "examples", rowId: "3" } }, "", "/examples/3?view=image_first_view#image=second.png");
    await openImageFirstView({ tableName: "examples", rowItem: { id: 3 },
        restoringHistory: true, imageRows: [{ filename: "first.png" }, { filename: "second.png" }] });
    expect(fetchDatasetData).toHaveBeenCalledWith({ dataset_name: "examples", filters: { id: 3 },
        view_key: "article_view", callerName: "openImageFirstView" });
    expect(buildContentMock).toHaveBeenLastCalledWith(expect.objectContaining({ title: "Fresh" }), "examples",
        { title: { card_element: "header", is_multilingual: true } }, expect.anything(), expect.anything(),
        { sectionDefaults: {}, presentationKey: 'image_first_view' });
    expect(document.querySelector('[data-testid="row-article-image-first-media"]').getAttribute("src")).toContain("second.png");
});

test.each([
    [{ error: "server unavailable" }, "failed"],
    [{}, "failed"],
    [{ data: [] }, "unavailable"],
])("distinguishes a missing image-first row from an incomplete read (%j)", async (response, outcome) => {
    const { fetchDatasetData } = await import("../../endpoints/endpoint_data_fetcher.js");
    const onRowUnavailable = vi.fn(), onRowLoadFailed = vi.fn();
    fetchDatasetData.mockResolvedValueOnce(response);
    expect(await openImageFirstView({ tableName: "examples", rowItem: { id: 3 },
        presentationChoice: true, onRowUnavailable, onRowLoadFailed })).toBeNull();
    expect(onRowUnavailable).toHaveBeenCalledTimes(outcome === "unavailable" ? 1 : 0);
    expect(onRowLoadFailed).toHaveBeenCalledTimes(outcome === "failed" ? 1 : 0);
});

test("an unsuccessful image-first read never calls the missing-row callback by default", async () => {
    const { fetchDatasetData } = await import("../../endpoints/endpoint_data_fetcher.js");
    const onRowUnavailable = vi.fn();
    fetchDatasetData.mockResolvedValueOnce({ error: "server unavailable" });
    expect(await openImageFirstView({ tableName: "examples", rowItem: { id: 3 },
        presentationChoice: true, onRowUnavailable })).toBeNull();
    expect(onRowUnavailable).not.toHaveBeenCalled();
});

test("a denied Forward or a row removed by current permissions never opens stale content", async () => {
    const { runNavigationPipeline } = await import("../../pipeline/navigation_pipeline.js");
    const { fetchDatasetData } = await import("../../endpoints/endpoint_data_fetcher.js");
    openImageModalContentMock.mockClear(); transitionImageFirstModalContentMock.mockClear(); fetchDatasetData.mockClear();
    runNavigationPipeline.mockResolvedValueOnce({ abort: true, reason: "permission_denied" });
    expect(await openImageFirstView({ tableName: "examples", rowItem: { id: 3 }, restoringHistory: true })).toBeNull();
    expect(fetchDatasetData).not.toHaveBeenCalled();
    fetchDatasetData.mockResolvedValueOnce({ data: [], types: {} });
    expect(await openImageFirstView({ tableName: "examples", rowItem: { id: 3 }, restoringHistory: true })).toBeNull();
    expect(openImageModalContentMock).not.toHaveBeenCalled();
    expect(transitionImageFirstModalContentMock).not.toHaveBeenCalled();
});

test("an old media build cannot resurrect IFAV after the URL changed", async () => {
    let release;
    buildContentMock.mockReturnValueOnce(new Promise(resolve => { release = resolve; }));
    openImageModalContentMock.mockClear(); transitionImageFirstModalContentMock.mockClear();
    history.replaceState({}, "", "/examples?view=card");
    const opening = openImageFirstView({ tableName: "examples", rowItem: { id: 3 },
        imageRows: [{ filename: "first.png" }], imageSrc: "/storage/first.png" });
    await vi.waitFor(() => expect(release).toBeTypeOf("function"));
    history.replaceState({}, "", "/elsewhere?view=table");
    release({ rowArticleContentElement: buildArticleContent() });
    expect(await opening).toBeNull();
    expect(openImageModalContentMock).not.toHaveBeenCalled();
    expect(transitionImageFirstModalContentMock).not.toHaveBeenCalled();
    expect(location.pathname).toBe("/elsewhere");
});

describe('opt-in Page layout', () => {
    beforeEach(async () => {
        document.body.replaceChildren(); history.replaceState({}, '', '/');
        datasetAppearanceState.clear(); setAllSpecs({});
        const { hasRoutePermission } = await import('../../route_permission_checker.js');
        hasRoutePermission.mockImplementation(() => true);
        const { fetchDatasetData } = await import('../../endpoints/endpoint_data_fetcher.js');
        fetchDatasetData.mockReset().mockResolvedValue({ columns: ['title'], data: [{ id: 3, title: 'Page' }],
            types: { title: { card_element: 'header' } } });
        buildContentMock.mockReset().mockImplementation(async () => ({ rowArticleContentElement: buildArticleContent() }));
        loadSession.fetchDynamicChildren.mockReset().mockResolvedValue(null);
        openImageModalContentMock.mockReset().mockImplementation(({ contentElement }) => {
            document.body.append(contentElement); return { modal: document.createElement('div'), close: vi.fn() };
        });
        transitionImageFirstModalContentMock.mockReset().mockReturnValue(null);
    });
    test('fetches Page fields and places a contained image inside the text column without a full-height stage', async () => {
        const { fetchDatasetData } = await import('../../endpoints/endpoint_data_fetcher.js');
        await openImageFirstView({ tableName: 'examples', rowItem: { id: 3 }, viewKey: 'image_first_page_view', imageRows: [{ filename: 'page.png' }] });
        const shell = document.querySelector('.image_first_page_view');
        expect(shell).not.toBeNull();
        expect(findImageFirstArticle('examples')).toBe(shell);
        expect(shell.querySelector('.image_first_view_article_content > .row_article_page_image img')).not.toBeNull();
        expect(shell.querySelector('.row_article_page_image figcaption').hidden).toBe(true);
        expect(shell.querySelector('.row_article_image_first_stage')).toBeNull();
        expect(shell.querySelector('.row_article_row_navigation')).toBeNull();
        expect(fetchDatasetData).toHaveBeenLastCalledWith(expect.objectContaining({ view_key: 'image_first_page_view' }));
        expect(new URL(location.href).searchParams.get('view')).toBe('image_first_page_view');
    });
    test('a card photo opens Page only when its article is ready, and without record controls', async () => {
        document.body.innerHTML = '<div id="examples_container"><div class="card_container">'
            + [2, 3, 4].map(id => `<div class="card" data-id="${id}"></div>`).join('')
            + '</div></div><div class="card_photo_presentation"><img src="/storage/cards/first.png"></div>';
        const sourceMedia = document.querySelector('.card_photo_presentation');
        Object.defineProperties(sourceMedia.firstChild, { complete: { value: true }, naturalWidth: { value: 1000 } });
        let finish;
        buildContentMock.mockImplementationOnce(() => new Promise(resolve => { finish = resolve; }));
        const opening = openImageFirstView({ tableName: 'examples', rowItem: { id: 3 }, viewKey: 'image_first_page_view',
            imageSrc: '/storage/first.png', sourceMedia });
        await vi.waitFor(() => expect(finish).toBeTypeOf('function'));
        await new Promise(resolve => setTimeout(resolve, 20));
        expect(openImageModalContentMock).not.toHaveBeenCalled();
        finish({ rowArticleContentElement: buildArticleContent() });
        expect(await opening).not.toBeNull();
        expect(openImageModalContentMock).toHaveBeenCalledExactlyOnceWith(expect.objectContaining({ topControlElements: [] }));
        expect(document.querySelector('.row_article_image_first_stage')).toBeNull();
    });
    test.each([['image_first_view', false], ['image_first_page_view', true]])('%s is drawn again on a language change: %s', async (viewKey, redrawn) => {
        const { refreshLocalizedDatasetValues } = await import('../dataset_value_localizer.js');
        await openImageFirstView({ tableName: 'examples', rowItem: { id: 3, title: 'Page' }, viewKey, imageRows: [{ filename: 'page.png' }] });
        for (const language of ['fi', 'en']) await refreshLocalizedDatasetValues(language);
        expect(buildContentMock.mock.calls.length > 1).toBe(redrawn);
    });
    test('Page credits the selected image with the localized photographer link', async () => {
        const { refreshLocalizedDatasetValues } = await import('../dataset_value_localizer.js');
        const url = 'https://unsplash.com/photos/vancouver-cityscape-with-convention-center-and-harbor-tower-GZRc_obGqE0';
        const selected = { id: 344, filename: 'vancouver.jpg', description: {
            fi: 'Kuvituskuva – [Anthony Maw](' + url + ')', en: 'Illustration – [Anthony Maw](' + url + ')',
        } };
        await openImageFirstView({ tableName: 'examples', rowItem: { id: 3 }, viewKey: 'image_first_page_view',
            imageRows: [{ id: 343, filename: 'first.jpg', description: 'Other image' }, selected], activeImageRow: selected });
        const figure = document.querySelector('.row_article_page_image');
        const img = figure.querySelector('img');
        expect(img.src).toContain('vancouver.jpg');
        const caption = figure.querySelector('figcaption');
        expect(caption).not.toBeNull();
        expect(figure.hidden).toBe(true);
        Object.defineProperties(img, { naturalWidth: { value: 400 }, naturalHeight: { value: 800 } });
        img.dispatchEvent(new Event('load'));
        expect(figure.hidden).toBe(false);
        expect(figure.style.getPropertyValue('--page-image-ratio')).toBe('0.5');
        await refreshLocalizedDatasetValues('fi');
        expect(caption.textContent).toBe('Kuvituskuva: Anthony Maw / Unsplash');
        await refreshLocalizedDatasetValues('en');
        expect(caption.textContent).toBe('Illustration: Anthony Maw / Unsplash');
        const link = caption.querySelector('a');
        expect(link.href).toBe(url);
        expect(link.target).toBe('_blank');
        expect(link.rel).toBe('noopener noreferrer');
        expect(loadSession.fetchDynamicChildren).not.toHaveBeenCalled();
    });
    test('browsing Page pictures replaces the picture in the address without adding Back steps', async () => {
        await openImageFirstView({ tableName: 'examples', rowItem: { id: 3 }, viewKey: 'image_first_page_view',
            imageRows: [{ filename: 'one.png' }, { filename: 'two.png' }] });
        const shell = document.querySelector('.image_first_page_view');
        expect(shell.querySelector('[data-testid="row-article-image-position"]').textContent).toBe('1 / 2');
        const steps = history.length;
        shell.querySelector('[data-testid="row-article-image-next"]').click();
        expect(new URLSearchParams(location.hash.slice(1)).get('image')).toBe('two.png');
        expect(new URL(location.href).searchParams.get('view')).toBe('image_first_page_view');
        expect(history.length).toBe(steps);
    });

    test('no image still opens the article and creates no image box or placeholder', async () => {
        expect(await openImageFirstView({ tableName: 'examples', rowItem: { id: 3 }, viewKey: 'image_first_page_view' })).not.toBeNull();
        const shell = document.querySelector('.image_first_page_view');
        expect(shell.querySelector('img, .row_article_page_image, .row_article_image_first_stage, .big_card_image')).toBeNull();
    });
    test('a failed image removes its complete box', async () => {
        await openImageFirstView({ tableName: 'examples', rowItem: { id: 3 }, viewKey: 'image_first_page_view', imageRows: [{ filename: 'broken.png' }] });
        const image = document.querySelector('.row_article_page_image img');
        expect(image.hidden).toBe(true);
        image.dispatchEvent(new Event('error'));
        expect(document.querySelector('.row_article_page_image, .image_first_page_view img')).toBeNull();
    });
    test('Page authorization uses its own permission route before fetching fields', async () => {
        const { hasRoutePermission } = await import('../../route_permission_checker.js');
        const { fetchDatasetData } = await import('../../endpoints/endpoint_data_fetcher.js');
        hasRoutePermission.mockImplementation(route => route === '/ui/view/article_view');
        expect(await openImageFirstView({ tableName: 'examples', rowItem: { id: 3 }, viewKey: 'image_first_page_view' })).toBeNull();
        expect(hasRoutePermission).toHaveBeenCalledWith('/ui/view/image_first_page_view');
        expect(fetchDatasetData).not.toHaveBeenCalled();
    });

    /** Mounts the view inside a scrolling sheet whose entrance the test finishes. */
    function mountInSheet() {
        const sheet = document.createElement('div');
        sheet.className = 'modal_body';
        sheet.scrollTo = vi.fn();
        const entrance = {};
        openImageModalContentMock.mockReset().mockImplementation(({ contentElement }) => {
            sheet.append(contentElement); document.body.append(sheet);
            return { modal: document.createElement('div'), close: vi.fn(),
                whenReady: new Promise(resolve => { entrance.finish = resolve; }) };
        });
        buildContentMock.mockReset().mockImplementation(async (...args) => {
            const content = buildArticleContent();
            const details = content.querySelector('.row_article_details_section');
            details.dataset.articleDisclosureKey = 'details';
            details.dataset.disclosureState = args[5].sectionDefaults.details ? 'expanded' : 'collapsed';
            return { rowArticleContentElement: content };
        });
        return { sheet, entrance };
    }

    test("a card's details open Page with Details open and scroll only the view to it", async () => {
        const stored = Object.freeze({ details: false });
        vi.mocked(loadRowArticleSectionDefaults).mockReset().mockResolvedValue(stored);
        const { sheet, entrance } = mountInSheet();
        // Where the sheet stands when the view mounts is not the reader's doing.
        sheet.scrollTop = 40;
        await openImageFirstView({ tableName: 'examples', rowItem: { id: 3 }, viewKey: 'image_first_page_view',
            presentationChoice: true, openBlocks: ['details', 'images'] });
        // Page has no Images block: only Details opens, and the stored defaults are not touched.
        expect(loadRowArticleSectionDefaults).toHaveBeenCalledExactlyOnceWith('examples', 'image_first_page_view');
        expect(buildContentMock.mock.calls[0][5].sectionDefaults).toEqual({ details: true });
        expect(stored).toEqual({ details: false });
        const details = sheet.querySelector('[data-article-disclosure-key="details"]');
        expect(details.dataset.disclosureState).toBe('expanded');
        // The view scrolls once it has finished entering, never before.
        await new Promise(resolve => setTimeout(resolve, 0));
        expect(sheet.scrollTo).not.toHaveBeenCalled();
        // Just far enough that the whole block ends 16 px above the sheet's bottom edge.
        details.getBoundingClientRect = () => ({ top: 900, bottom: 1100 });
        sheet.getBoundingClientRect = () => ({ top: 100 });
        Object.defineProperty(sheet, 'clientHeight', { value: 800 });
        const windowScroll = vi.spyOn(window, 'scrollTo').mockImplementation(() => {});
        entrance.finish();
        await vi.waitFor(() => expect(sheet.scrollTo).toHaveBeenCalledExactlyOnceWith({ top: 256, behavior: 'smooth' }));
        expect(windowScroll).not.toHaveBeenCalled();
        windowScroll.mockRestore();
    });

    test("Details stay held through a language redraw until the reader toggles them", async () => {
        const { refreshLocalizedDatasetValues } = await import('../dataset_value_localizer.js');
        vi.mocked(loadRowArticleSectionDefaults).mockReset().mockResolvedValue({ details: false });
        vi.mocked(holdDisclosureOpen).mockClear();
        mountInSheet();
        await openImageFirstView({ tableName: 'examples', rowItem: { id: 3 }, viewKey: 'image_first_page_view', openBlocks: ['details'] });
        const first = buildContentMock.mock.results[0].value;
        expect(holdDisclosureOpen).toHaveBeenCalledExactlyOnceWith((await first).rowArticleContentElement, ['details']);
        const { getLanguageWithBrowserFallback } = await import('../../state_stores/lang_preference_reader.js');
        const [next, after] = getLanguageWithBrowserFallback() === 'fi' ? ['en', 'fi'] : ['fi', 'en'];
        await refreshLocalizedDatasetValues(next);
        await vi.waitFor(() => expect(buildContentMock).toHaveBeenCalledTimes(2));
        expect(buildContentMock.mock.calls[1][5].sectionDefaults).toEqual({ details: true });
        expect(holdDisclosureOpen).toHaveBeenLastCalledWith(expect.any(HTMLElement), ['details']);
        const details = document.querySelector('.image_first_page_view [data-article-disclosure-key="details"]');
        details.dispatchEvent(new CustomEvent('animated-disclosure-user-toggle', { bubbles: true, detail: { section: details, expanded: false } }));
        await refreshLocalizedDatasetValues(after);
        await vi.waitFor(() => expect(buildContentMock).toHaveBeenCalledTimes(3));
        expect(buildContentMock.mock.calls[2][5].sectionDefaults).toEqual({ details: false });
        expect(holdDisclosureOpen).toHaveBeenLastCalledWith(expect.any(HTMLElement), []);
    });

    test.each([['image_first_page_view', true], ['image_first_view', false]])('%s has its own top bar: %s', async (viewKey, ownBar) => {
        await openImageFirstView({ tableName: 'examples', rowItem: { id: 3 }, viewKey, imageRows: [{ filename: 'page.png' }] });
        const shell = document.querySelector('.image_first_view');
        // The bar comes first, so it sticks to the top of the sheet and takes its height only there.
        expect(shell.firstElementChild?.classList.contains('row_article_page_topbar')).toBe(ownBar);
        expect(shell.querySelectorAll('.row_article_page_topbar')).toHaveLength(ownBar ? 1 : 0);
        // Its dialog class hides the corner close that the bar's own close replaces.
        expect(openImageModalContentMock.mock.calls[0][0].classNames.includes('image_first_page_modal')).toBe(ownBar);
    });

    test("the bar's menu closes Page first and opens the menu only once Page has closed", async () => {
        vi.mocked(showNavbarVisibility).mockClear();
        let onClose;
        const close = vi.fn(() => onClose());
        openImageModalContentMock.mockReset().mockImplementation(({ contentElement, onClose: closed }) => {
            onClose = closed;
            const modal = document.createElement('div');
            const sheet = document.createElement('div');
            sheet.className = 'modal_body';
            sheet.append(contentElement);
            modal.append(sheet);
            document.body.append(modal);
            return { modal, close };
        });
        await openImageFirstView({ tableName: 'examples', rowItem: { id: 3 }, viewKey: 'image_first_page_view' });
        document.querySelector('[data-testid="row-article-page-topbar-menu"]').click();
        expect(close).toHaveBeenCalledTimes(1);
        expect(document.querySelector('.image_first_page_view')).toBeNull();
        // After the dialog has returned focus (in a timer of its own) and the click is over.
        expect(showNavbarVisibility).not.toHaveBeenCalled();
        await new Promise(resolve => setTimeout(resolve, 0));
        expect(showNavbarVisibility).not.toHaveBeenCalled();
        await new Promise(resolve => setTimeout(resolve, 0));
        expect(showNavbarVisibility).toHaveBeenCalledTimes(1);

        // An ordinary close (its own button, Escape) opens nothing afterwards.
        await openImageFirstView({ tableName: 'examples', rowItem: { id: 3 }, viewKey: 'image_first_page_view' });
        document.querySelector('[data-testid="row-article-page-topbar-close"]').click();
        await new Promise(resolve => setTimeout(resolve, 0));
        await new Promise(resolve => setTimeout(resolve, 0));
        expect(close).toHaveBeenCalledTimes(2);
        expect(showNavbarVisibility).toHaveBeenCalledTimes(1);
    });

    test("Back during Page's exit drops what its menu asked for", async () => {
        vi.mocked(showNavbarVisibility).mockClear();
        let onClose;
        // The exit animation: only an immediate close finishes at once.
        const close = vi.fn(options => { if (options?.immediate) onClose(); });
        openImageModalContentMock.mockReset().mockImplementation(({ contentElement, onClose: closed }) => {
            onClose = closed;
            const modal = document.createElement('div');
            const sheet = document.createElement('div');
            sheet.className = 'modal_body';
            sheet.append(contentElement);
            modal.append(sheet);
            document.body.append(modal);
            return { modal, close };
        });
        await openImageFirstView({ tableName: 'examples', rowItem: { id: 3 }, viewKey: 'image_first_page_view' });
        document.querySelector('[data-testid="row-article-page-topbar-menu"]').click();
        expect(close).toHaveBeenCalledExactlyOnceWith();
        const { handleImageFirstViewHistory } = await import('../../navigation/nav_engine/image_first_view_history.js');
        await handleImageFirstViewHistory({ tableName: 'examples', rowId: null });
        expect(close).toHaveBeenLastCalledWith({ immediate: true });
        await new Promise(resolve => setTimeout(resolve, 0));
        await new Promise(resolve => setTimeout(resolve, 0));
        expect(showNavbarVisibility).not.toHaveBeenCalled();
    });

    test('an ordinary Page opening keeps the stored defaults and does not scroll', async () => {
        vi.mocked(loadRowArticleSectionDefaults).mockReset().mockResolvedValue({ details: false });
        const { sheet, entrance } = mountInSheet();
        await openImageFirstView({ tableName: 'examples', rowItem: { id: 3 }, viewKey: 'image_first_page_view' });
        expect(buildContentMock.mock.calls[0][5].sectionDefaults).toEqual({ details: false });
        entrance.finish();
        await new Promise(resolve => setTimeout(resolve, 0));
        expect(sheet.scrollTo).not.toHaveBeenCalled();
    });
});
