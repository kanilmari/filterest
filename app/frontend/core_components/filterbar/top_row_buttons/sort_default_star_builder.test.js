// @vitest-environment jsdom

import { describe, expect, test, vi } from "vitest";

vi.mock("../../../icons/icon_loader.js", () => ({
    setElementSvgContent: vi.fn(async () => undefined),
}));
vi.mock("../../lang/translation_handler.js", () => ({
    getTranslationForKey: (_key, { fallback } = {}) => fallback || _key,
}));

import { setElementSvgContent } from "../../../icons/icon_loader.js";
import { createSortDefaultStarControl, markSortDefaultStarControl } from "./sort_default_star_builder.js";

describe("sort_default_star_builder", () => {
    test("reserves a silent slot for transient options", () => {
        const cluster = createSortDefaultStarControl({ reservedOnly: true });
        expect(cluster.classList.contains("sort-default-controls--reserved")).toBe(true);
        expect(cluster.querySelector(".sort-default-star")).toBeNull();
    });

    test("loads the site globe from a versioned icon address", () => {
        createSortDefaultStarControl({ showGlobe: true, globeInteractive: true });
        expect(setElementSvgContent).toHaveBeenCalledWith(
            expect.anything(),
            "/frontend/icons/general/site-default-globe-icon.svg?v=split-ring",
        );
    });

    test("marks the current default and keeps the selected star class", () => {
        const cluster = createSortDefaultStarControl({ isDefault: true, interactive: true });
        expect(cluster.querySelector(".family-star-icon--selected")).not.toBeNull();
        expect(cluster.querySelector(".sort-default-pill")?.textContent).toBe("Unset my default");
        expect(cluster.querySelector(".sort-default-star")?.getAttribute("aria-label")).toBe("Unset my default");
        markSortDefaultStarControl(cluster, false);
        expect(cluster.querySelector(".family-star-icon--selected")).toBeNull();
        expect(cluster.querySelector(".sort-default-pill")?.textContent).toBe("Set as my default");
    });

    test("keeps Set default as a visual tooltip on the star itself", async () => {
        const onActivate = vi.fn();
        const cluster = createSortDefaultStarControl({ interactive: true, onActivate });
        const star = cluster.querySelector(".sort-default-star");
        const tooltip = cluster.querySelector(".sort-default-pill");
        expect(tooltip).not.toBeNull();
        expect(star.contains(tooltip)).toBe(true);
        expect(tooltip.getAttribute("aria-hidden")).toBe("true");
        star.click();
        await vi.waitFor(() => expect(onActivate).toHaveBeenCalledTimes(1));
        markSortDefaultStarControl(cluster, true);
        expect(cluster.querySelector(".sort-default-pill")?.textContent).toBe("Unset my default");
        star.click();
        await vi.waitFor(() => expect(onActivate).toHaveBeenCalledTimes(2));
    });
});
