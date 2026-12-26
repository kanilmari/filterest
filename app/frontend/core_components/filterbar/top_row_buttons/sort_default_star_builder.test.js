// @vitest-environment jsdom

import { describe, expect, test, vi } from "vitest";

vi.mock("../../../icons/icon_loader.js", () => ({
    setElementSvgContent: vi.fn(async () => undefined),
}));
vi.mock("../../lang/translation_handler.js", () => ({
    getTranslationForKey: (_key, { fallback } = {}) => fallback || _key,
}));

import { createSortDefaultStarControl, markSortDefaultStarControl } from "./sort_default_star_builder.js";

describe("sort_default_star_builder", () => {
    test("reserves a silent slot for transient options", () => {
        const cluster = createSortDefaultStarControl({ reservedOnly: true });
        expect(cluster.classList.contains("sort-default-controls--reserved")).toBe(true);
        expect(cluster.querySelector(".sort-default-star")).toBeNull();
    });

    test("marks the current default and keeps the selected star class", () => {
        const cluster = createSortDefaultStarControl({ isDefault: true, interactive: true });
        expect(cluster.querySelector(".family-star-icon--selected")).not.toBeNull();
        expect(cluster.querySelector(".sort-default-pill")).toBeNull();
        markSortDefaultStarControl(cluster, false);
        expect(cluster.querySelector(".family-star-icon--selected")).toBeNull();
    });
});
