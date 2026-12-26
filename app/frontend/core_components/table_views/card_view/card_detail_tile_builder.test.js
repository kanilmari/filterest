// card_detail_tile_builder.test.js
// Verifies modern card detail tiles render icons, labels, values, and links.
// Bridges card_style_variant=modern behavior and per-column card_detail_icon_key metadata.
// Exists to keep the new modern card variant independent from legacy KV renderers.
// @vitest-environment jsdom

import { beforeEach, describe, expect, test } from "vitest";

import { renderModernCardDetails } from "./card_detail_tile_builder.js";

describe("card_detail_tile_builder", () => {
    beforeEach(() => { delete document.documentElement.dataset.labelValueLayout; });
    test.each([1, 2, 3, 4])("prepares column-first layouts up to the requested %i columns", (columns) => {
        const container = document.createElement("div");
        const entries = Array.from({ length: 5 }, (_, index) => ({
            column: "field_" + index, label: "Field " + index, rawValue: String(index),
        }));
        renderModernCardDetails(container, entries, {}, { columns });
        expect(container.classList.contains("card_details_modern_tiles--responsive")).toBe(true);
        expect([...container.querySelectorAll(".card_detail_tile:not(.card_detail_tile--placeholder)")]
            .map(tile => tile.querySelector(".card_detail_tile_value").textContent))
            .toEqual(["0", "1", "2", "3", "4"]);
        for (let limit = 1; limit <= 4; limit += 1) {
            const effective = Math.min(columns, limit);
            const rows = Math.ceil(entries.length / effective);
            expect(container.style.getPropertyValue("--card-details-columns-" + limit)).toBe(String(effective));
            expect(container.style.getPropertyValue("--card-details-rows-" + limit)).toBe(String(rows));
            const visibleTiles = [...container.children].filter(tile =>
                tile.style.getPropertyValue("--card-detail-display-" + limit) !== "none");
            expect(visibleTiles).toHaveLength(rows * effective);
            expect(visibleTiles.map(tile => tile.style.getPropertyValue("--card-detail-top-" + limit)))
                .toEqual(visibleTiles.map((_, index) => index % rows > 0 ? "1px" : "0px"));
            expect(visibleTiles.map(tile => tile.style.getPropertyValue("--card-detail-left-" + limit)))
                .toEqual(visibleTiles.map((_, index) => Math.floor(index / rows) > 0 ? "1px" : "0px"));
        }
        expect([...container.querySelectorAll(".card_detail_tile--placeholder")]
            .every(tile => tile.getAttribute("aria-hidden") === "true")).toBe(true);
    });

    test("renders configured icon keys with label and value text", () => {
        const container = document.createElement("div");

        renderModernCardDetails(container, [{
            column: "created_at",
            label: "Created",
            rawValue: "2026-05-07",
        }], {
            created_at: {
                card_detail_icon_key: "calendar",
                card_detail_label_mode: "both",
            },
        });

        expect(container.classList.contains("card_details_modern_tiles")).toBe(true);
        expect(container.querySelector(
            ".card_detail_tile_icon .card_detail_row_icon_svg"
        )).not.toBeNull();
        expect(container.querySelector(".card_detail_tile_label")?.textContent).toBe("Created");
        expect(container.querySelector(".card_detail_tile_value")?.textContent).toBe("2026-05-07");
    });

    test("preserves detail hover text from titleValue", () => {
        const container = document.createElement("div");

        renderModernCardDetails(container, [{
            column: "created_at",
            label: "Created",
            rawValue: "2026-06-15 21:36",
            titleValue: "2026-06-15 21:36:10",
        }]);

        const value = container.querySelector(".card_detail_tile_value");

        expect(value?.textContent).toBe("2026-06-15 21:36");
        expect(value?.title).toBe("2026-06-15 21:36:10");
    });

    test("falls back to column-name icon heuristics and handles links", () => {
        const container = document.createElement("div");

        renderModernCardDetails(container, [{
            column: "website_url",
            label: "Website",
            rawValue: "https://example.test",
            isLink: true,
        }], { website_url: { card_links_clickable: true } });

        const link = container.querySelector(".card_detail_tile_value_link");
        expect(container.querySelector(
            ".card_detail_tile_icon .card_detail_row_icon_svg"
        )).not.toBeNull();
        expect(link?.getAttribute("href")).toBe("https://example.test");
        expect(link?.getAttribute("target")).toBe("_blank");
        expect(link?.getAttribute("rel")).toBe("noopener noreferrer");
    });

    test("renders unsafe semantic link values as non-clickable text", () => {
        const container = document.createElement("div");

        renderModernCardDetails(container, [{
            column: "website_url",
            label: "Website",
            rawValue: "javascript:alert(1)",
            isLink: true,
        }]);

        expect(container.querySelector(".card_detail_tile_value_link")).toBeNull();
        expect(container.querySelector(".card_detail_tile_value")?.textContent).toBe(
            "javascript:alert(1)"
        );
    });

    test("keeps icon-only labels accessible through tile metadata", () => {
        const container = document.createElement("div");

        renderModernCardDetails(container, [{
            column: "priority",
            label: "Priority",
            rawValue: "high",
        }], {
            priority: {
                card_detail_icon_key: "alert-circle",
                card_detail_label_mode: "icon",
            },
        });

        expect(container.querySelector(".card_detail_tile_label")).toBeNull();
        expect(container.querySelector(".card_detail_tile")?.getAttribute("aria-label")).toBe("Priority");
        expect(container.querySelector(".card_detail_tile")?.classList.contains("card_detail_tile--value-only")).toBe(true);
    });

    test("keeps label/value DOM without a content-based width override", () => {
        const container = document.createElement("div");

        renderModernCardDetails(container, [
            { column: "website", label: "Website", rawValue: "https://example.test" },
            { column: "contact_details", label: "Contact details", rawValue: "support@example.test" },
        ]);

        expect(
            container.style.getPropertyValue("--card-detail-tile-label-width")
        ).toBe("");
        for (const tile of Array.from(container.querySelectorAll(".card_detail_tile"))) {
            const text = tile.querySelector(".card_detail_tile_text");
            expect(tile.children[0]?.classList.contains("card_detail_tile_icon")).toBe(true);
            expect(tile.children[1]?.classList.contains("card_detail_tile_text")).toBe(true);
            expect(text?.children[0]?.classList.contains("card_detail_tile_label")).toBe(true);
            expect(text?.children[1]?.classList.contains("card_detail_tile_value")).toBe(true);
        }
    });

    test("sets desktop rows for column-first visual ordering", () => {
        const container = document.createElement("div");

        renderModernCardDetails(container, [
            { column: "one", label: "One", rawValue: "1" },
            { column: "two", label: "Two", rawValue: "2" },
            { column: "three", label: "Three", rawValue: "3" },
            { column: "four", label: "Four", rawValue: "4" },
        ]);

        expect(
            container.style.getPropertyValue("--card-details-modern-rows")
        ).toBe("2");
        expect(
            Array.from(container.querySelectorAll(".card_detail_tile_value"))
                .map((valueElement) => valueElement.textContent)
        ).toEqual(["1", "2", "3", "4"]);

        const tiles = Array.from(container.querySelectorAll(".card_detail_tile"));
        expect(tiles[0].classList.contains("card_detail_tile--row-separated")).toBe(false);
        expect(tiles[0].classList.contains("card_detail_tile--column-separated")).toBe(false);
        expect(tiles[1].classList.contains("card_detail_tile--row-separated")).toBe(true);
        expect(tiles[1].classList.contains("card_detail_tile--column-separated")).toBe(false);
        expect(tiles[2].classList.contains("card_detail_tile--row-separated")).toBe(false);
        expect(tiles[2].classList.contains("card_detail_tile--column-separated")).toBe(true);
        expect(tiles[3].classList.contains("card_detail_tile--row-separated")).toBe(true);
        expect(tiles[3].classList.contains("card_detail_tile--column-separated")).toBe(true);
    });

    test("balances odd detail counts with a bordered empty desktop cell", () => {
        const container = document.createElement("div");

        renderModernCardDetails(container, [
            { column: "one", label: "One", rawValue: "1" },
            { column: "two", label: "Two", rawValue: "2" },
            { column: "three", label: "Three", rawValue: "3" },
        ]);

        expect(container.style.getPropertyValue("--card-details-modern-rows")).toBe("2");
        const tiles = Array.from(container.querySelectorAll(".card_detail_tile"));
        expect(tiles).toHaveLength(4);
        expect(tiles[3].classList.contains("card_detail_tile--placeholder")).toBe(true);
        expect(tiles[3].classList.contains("card_detail_tile--row-separated")).toBe(true);
        expect(tiles[3].classList.contains("card_detail_tile--column-separated")).toBe(true);
        expect(tiles[3].getAttribute("aria-hidden")).toBe("true");
    });
    test.each([null, "auto", "inline", "stacked"])(
        "ignores source-column layout %s and retains values, links and field order", (layout) => {
            const container = document.createElement("div");
            const entries = [
                { column: "display_name", sourceColumn: "website", label: "Website", rawValue: "https://example.test", isLink: true },
                { column: "note", label: "Note", rawValue: "Unchanged" },
            ];
            const before = JSON.stringify(entries);
            renderModernCardDetails(container, entries, {
                website: { card_links_clickable: true, label_value_layout: layout, card_detail_label_mode: "both" },
            });
            const pairs = container.querySelectorAll(".card_detail_tile_text");
            expect(pairs[0].dataset.labelValueLayout).toBe("stacked");
            expect(pairs[1].dataset.labelValueLayout).toBe("stacked");
            expect(pairs[0].querySelector("a")?.getAttribute("href")).toBe("https://example.test");
            expect(pairs[0].querySelector("a")?.getAttribute("rel")).toBe("noopener noreferrer");
            expect(pairs[1].textContent).toContain("Unchanged");
            expect(JSON.stringify(entries)).toBe(before);
        },
    );

    describe("where a tile puts the field's name", () => {
        test("a long text field prints no name above its text", () => {
            const container = document.createElement("div");

            renderModernCardDetails(container, [{
                column: "summary",
                label: "Summary",
                rawValue: "A paragraph that would otherwise spend a card line on its own name.",
            }], {
                summary: { card_element: "description", data_type: "text" },
            });

            const text = container.querySelector(".card_detail_tile_text");
            expect(text?.dataset.cardLabelPlacement).toBe("hidden");
            expect(container.querySelector(".card_detail_tile_label")).toBeNull();
            expect(container.querySelector(".card_detail_tile_value")?.textContent)
                .toContain("A paragraph");
            // The name still reaches assistive technology through the tile itself.
            expect(container.querySelector(".card_detail_tile")?.getAttribute("aria-label"))
                .toBe("Summary");
        });

        test("a column with no role but an unbounded type counts as long text", () => {
            const container = document.createElement("div");

            renderModernCardDetails(container, [{
                column: "notes", label: "Notes", rawValue: "Free text",
            }], { notes: { card_element: "", data_type: "text" } });

            expect(container.querySelector(".card_detail_tile_text")?.dataset.cardLabelPlacement)
                .toBe("hidden");
            expect(container.querySelector(".card_detail_tile_label")).toBeNull();
        });

        test("a short value keeps its name visible without punctuation", () => {
            const container = document.createElement("div");

            renderModernCardDetails(container, [{
                column: "price", label: "Price", rawValue: "129 €",
            }], { price: { card_element: "details", data_type: "numeric(10,2)" } });

            const text = container.querySelector(".card_detail_tile_text");
            expect(text?.dataset.cardLabelPlacement).toBe("inline");
            const label = container.querySelector(".card_detail_tile_label");
            // The field name stays unpunctuated when it is translated again.
            expect(label?.textContent).toBe("Price");
            expect(label?.dataset.langKey).toBe("price");
        });

        test("stored column layout cannot restore a hidden name or decide placement", () => {
            const container = document.createElement("div");

            renderModernCardDetails(container, [
                {
                    column: "summary", label: "Summary",
                    rawValue: "Long text the column wants headed after all.",
                },
                { column: "price", label: "Price", rawValue: "129 €" },
            ], {
                summary: {
                    card_element: "description", data_type: "text",
                    label_value_layout: "stacked",
                },
                price: {
                    card_element: "details", data_type: "numeric(10,2)",
                    label_value_layout: "stacked",
                },
            });

            const texts = container.querySelectorAll(".card_detail_tile_text");
            expect(texts[0].dataset.cardLabelPlacement).toBe("hidden");
            expect(texts[0].querySelector(".card_detail_tile_label")).toBeNull();
            expect(texts[1].dataset.cardLabelPlacement).toBe("inline");
            expect(texts[1].dataset.labelValueLayout).toBe("stacked");
        });

        test("keeps link handling and its safety rules untouched by the placement", () => {
            const container = document.createElement("div");

            renderModernCardDetails(container, [
                {
                    column: "homepage", label: "Homepage",
                    rawValue: "https://example.test", isLink: true,
                },
                {
                    column: "note", label: "Note",
                    rawValue: "javascript:alert(1)", isLink: true,
                },
            ], {
                homepage: { card_links_clickable: true, card_element: "details_link", data_type: "character varying(200)" },
                note: { card_element: "", data_type: "text" },
            });

            const tiles = container.querySelectorAll(".card_detail_tile");
            const link = tiles[0].querySelector(".card_detail_tile_value_link");
            expect(tiles[0].querySelector(".card_detail_tile_text").dataset.cardLabelPlacement)
                .toBe("inline");
            expect(link?.getAttribute("href")).toBe("https://example.test");
            expect(link?.getAttribute("target")).toBe("_blank");
            expect(link?.getAttribute("rel")).toBe("noopener noreferrer");

            expect(tiles[1].querySelector(".card_detail_tile_text").dataset.cardLabelPlacement)
                .toBe("hidden");
            expect(tiles[1].querySelector(".card_detail_tile_value_link")).toBeNull();
            expect(tiles[1].querySelector(".card_detail_tile_value")?.textContent)
                .toBe("javascript:alert(1)");
        });

        test("a hidden name leaves the field's icon and the tile order in place", () => {
            const container = document.createElement("div");

            renderModernCardDetails(container, [
                { column: "summary", label: "Summary", rawValue: "Long text" },
                { column: "price", label: "Price", rawValue: "129 €" },
            ], {
                summary: {
                    card_element: "description", data_type: "text",
                    card_detail_icon_key: "calendar",
                },
                price: { card_element: "details", data_type: "numeric(10,2)" },
            });

            const tiles = container.querySelectorAll(".card_detail_tile");
            expect(tiles[0].querySelector(".card_detail_tile_icon .card_detail_row_icon_svg")
                ?.dataset.symbolKey).toBe("calendar");
            expect([...tiles].map((tile) =>
                tile.querySelector(".card_detail_tile_value")?.textContent))
                .toEqual(["Long text", "129 €"]);
        });
    });
});
