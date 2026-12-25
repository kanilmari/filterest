// card_detail_single_line_helpers.test.js
// Verifies filesystem symbol rendering, legacy SVG rejection, and KV class reuse.
// Bridges metadata-driven icon settings and the conditional-style card detail row DOM.
// Exists so database-held raw SVG cannot return to the card rendering path.
// @vitest-environment jsdom

import { beforeEach, describe, expect, test } from "vitest";

import { renderSingleLineCardDetails } from "./card_detail_single_line_helpers.js";

describe("card_detail_single_line_helpers", () => {
    beforeEach(() => { delete document.documentElement.dataset.labelValueLayout; });
    test.each([1, 2, 3, 4])("limits responsive single-line columns to requested %s and preserves field order", (columns) => {
        const container = document.createElement("div");
        const entries = Array.from({length: 7}, (_, index) => ({
            column: "field_" + index, label: "Field " + index, rawValue: "Value " + index,
        }));
        renderSingleLineCardDetails(container, entries, {}, {columns});
        expect(container.classList.contains("card_details_single_line--responsive")).toBe(true);
        for (const widthLimit of [1, 2, 3, 4]) {
            const count = Math.min(columns, widthLimit);
            expect(container.style.getPropertyValue("--card-single-columns-" + widthLimit)).toBe(String(count));
            expect(container.style.getPropertyValue("--card-single-rows-" + widthLimit)).toBe(String(Math.ceil(7 / count)));
        }
        expect([...container.querySelectorAll(".card_detail_row_value")].map(el => el.textContent))
            .toEqual(entries.map(entry => entry.rawValue));
    });

    test("renderSingleLineCardDetails keeps translated label text for both mode", () => {
        const container = document.createElement("div");

        renderSingleLineCardDetails(container, [{
            column: "status",
            label: "Status",
            labelKey: "status",
            rawValue: "Active",
        }], {
            status: {
                card_detail_label_mode: "both",
                card_detail_icon_svg: '<svg viewBox="0 0 16 16"><path d="M1 1h14v14H1z" /></svg>',
            },
        });

        expect(container.querySelector(".card_detail_row_icon_svg")?.dataset.symbolKey)
            .toBe("check-circle");
        expect(container.querySelector("svg")).toBeNull();
        const labelText = container.querySelector(".card_detail_row_label_text");
        expect(labelText?.textContent).toBe("Status");
        expect(labelText?.getAttribute("data-lang-key")).toBe("status");
    });

    test("renderSingleLineCardDetails prefers icon keys over inline SVG markup", () => {
        const container = document.createElement("div");

        renderSingleLineCardDetails(container, [{
            column: "created_at",
            label: "Created",
            rawValue: "2026-05-07",
        }], {
            created_at: {
                card_detail_label_mode: "both",
                card_detail_icon_key: "calendar",
                card_detail_icon_svg: '<svg viewBox="0 0 16 16"><script /></svg>',
            },
        });

        const icon = container.querySelector(".card_detail_row_icon_svg");
        expect(icon).not.toBeNull();
        expect(icon?.dataset.symbolKey).toBe("calendar");
        expect(icon?.style.getPropertyValue("--metadata-symbol-url"))
            .toContain("/symbol-assets/calendar.svg");
        expect(icon?.querySelector("svg")).toBeNull();
        expect(container.querySelector(".card_detail_row_label_text")?.textContent).toBe("Created");
    });

    test("renderSingleLineCardDetails reuses conditional KV structure with desktop row metadata", () => {
        const container = document.createElement("div");

        renderSingleLineCardDetails(container, [
            { column: "status", label: "Status", rawValue: "Active" },
            { column: "owner", label: "Owner", rawValue: "Alice" },
            { column: "priority", label: "Priority", rawValue: "High" },
            { column: "team", label: "Team", rawValue: "Support" },
            { column: "stage", label: "Stage", rawValue: "Review" },
        ]);

        expect(container.classList.contains("card_details_single_line")).toBe(true);
        expect(container.classList.contains("kv-display")).toBe(true);
        expect(container.classList.contains("kv-conditional")).toBe(true);
        expect(container.style.getPropertyValue("--card-details-single-line-rows")).toBe("3");

        const row = container.querySelector(".card_detail_row_single_line");
        expect(row?.classList.contains("kv-pair-conditional")).toBe(true);
        expect(row?.querySelector(".card_detail_row_label")?.classList.contains("kv-conditional-key")).toBe(true);
        expect(row?.querySelector(".card_detail_row_value")?.classList.contains("kv-conditional-value")).toBe(true);
    });

    test("renderSingleLineCardDetails preserves detail hover text from titleValue", () => {
        const container = document.createElement("div");

        renderSingleLineCardDetails(container, [{
            column: "created",
            label: "Created",
            rawValue: "2026-06-15 21:36",
            titleValue: "2026-06-15 21:36:10",
        }]);

        const value = container.querySelector(".card_detail_row_value");

        expect(value?.textContent).toBe("2026-06-15 21:36");
        expect(value?.title).toBe("2026-06-15 21:36:10");
    });

    test("renderSingleLineCardDetails links safe URLs and leaves unsafe schemes as text", () => {
        const container = document.createElement("div");

        renderSingleLineCardDetails(container, [
            { column: "website", label: "Website", rawValue: "https://example.test", isLink: true },
            { column: "script", label: "Script", rawValue: "javascript:alert(1)", isLink: true },
        ], {}, { linkPolicy: { datasetValue: true } });

        const links = container.querySelectorAll(".card_detail_row_value_link");
        expect(links).toHaveLength(1);
        expect(links[0].getAttribute("href")).toBe("https://example.test");
        expect(links[0].getAttribute("rel")).toBe("noopener noreferrer");
        expect(container.textContent).toContain("javascript:alert(1)");
    });

    test("renderSingleLineCardDetails never renders legacy raw SVG and uses the key fallback", () => {
        const container = document.createElement("div");

        renderSingleLineCardDetails(container, [{
            column: "custom_field",
            label: "Owner",
            rawValue: "Alice",
        }], {
            custom_field: {
                card_detail_label_mode: "icon",
                card_detail_icon_svg: '<svg viewBox="0 0 16 16"><path d="M1 1h14v14H1z" /></svg>',
            },
        });

        const label = container.querySelector(".card_detail_row_label");
        const icon = container.querySelector(".card_detail_row_icon_svg");

        expect(icon).not.toBeNull();
        expect(icon?.dataset.symbolKey).toBe("info");
        expect(container.querySelector("svg")).toBeNull();
        expect(container.innerHTML).not.toContain("M1 1h14v14H1z");
        expect(label?.getAttribute("aria-label")).toBe("Owner");
        expect(container.querySelector(".card_detail_row_label_text")).toBeNull();
    });

    test("renderSingleLineCardDetails keeps icon-mode rows accessible through label metadata", () => {
        const container = document.createElement("div");

        renderSingleLineCardDetails(container, [{
            column: "location",
            label: "Location",
            rawValue: "Helsinki",
        }], {
            location: {
                card_detail_label_mode: "icon",
                card_detail_icon_svg: '<svg viewBox="0 0 16 16"><path d="M2 2h12v12H2z" /></svg>',
            },
        });

        const label = container.querySelector(".card_detail_row_label");
        expect(label?.getAttribute("aria-label")).toBe("Location");
        expect(label?.getAttribute("title")).toBe("Location");
        expect(container.querySelector(".card_detail_row_label_text")).toBeNull();
    });

    test("renderSingleLineCardDetails marks empty rows with shared KV empty state", () => {
        const container = document.createElement("div");

        renderSingleLineCardDetails(container, [{
            column: "assignee",
            label: "Assignee",
            rawValue: "",
        }]);

        expect(container.querySelector(".card_detail_row_label")?.classList.contains("kv-empty")).toBe(true);
        expect(container.querySelector(".card_detail_row_value")?.classList.contains("kv-empty")).toBe(true);
        expect(container.querySelector(".card_detail_row_value")?.textContent).toBe("—");
    });
    test.each([null, "auto", "inline", "stacked"])(
        "ignores source-column layout %s and retains values, links and field order", (layout) => {
            const container = document.createElement("div");
            const entries = [
                { column: "display_name", sourceColumn: "website", label: "Website", rawValue: "https://example.test", isLink: true },
                { column: "note", label: "Note", rawValue: "Unchanged" },
            ];
            const before = JSON.stringify(entries);
            renderSingleLineCardDetails(container, entries, {
                website: { card_links_clickable: true, label_value_layout: layout, card_detail_label_mode: "both" },
            });
            const pairs = container.querySelectorAll(".card_detail_row_single_line");
            expect(pairs[0].dataset.labelValueLayout).toBe("stacked");
            expect(pairs[1].dataset.labelValueLayout).toBe("stacked");
            expect(pairs[0].querySelector("a")?.getAttribute("href")).toBe("https://example.test");
            expect(pairs[0].querySelector("a")?.getAttribute("rel")).toBe("noopener noreferrer");
            expect(pairs[1].textContent).toContain("Unchanged");
            expect(JSON.stringify(entries)).toBe(before);
        },
    );

    describe("where a single-line row puts the field's name", () => {
        test("a long text field prints no name beside its text", () => {
            const container = document.createElement("div");

            renderSingleLineCardDetails(container, [{
                column: "summary",
                label: "Summary",
                rawValue: "A paragraph that would otherwise spend a card line on its own name.",
            }], { summary: { card_element: "description", data_type: "text" } });

            const row = container.querySelector(".card_detail_row_single_line");
            expect(row?.dataset.cardLabelPlacement).toBe("hidden");
            expect(container.querySelector(".card_detail_row_label_text")).toBeNull();
            expect(row?.classList.contains("card_detail_row_single_line--value-only")).toBe(true);
            expect(row?.getAttribute("aria-label")).toBe("Summary");
        });

        test("a column with no role but an unbounded type counts as long text", () => {
            const container = document.createElement("div");

            renderSingleLineCardDetails(container, [{
                column: "notes", label: "Notes", rawValue: "Free text",
            }], { notes: { card_element: "", data_type: "text" } });

            expect(container.querySelector(".card_detail_row_single_line")
                ?.dataset.cardLabelPlacement).toBe("hidden");
            expect(container.querySelector(".card_detail_row_label_text")).toBeNull();
        });

        test("a short value keeps its name visible without punctuation", () => {
            const container = document.createElement("div");

            renderSingleLineCardDetails(container, [{
                column: "price", label: "Price", rawValue: "129 €",
            }], { price: { card_element: "details", data_type: "numeric(10,2)" } });

            const row = container.querySelector(".card_detail_row_single_line");
            const labelText = container.querySelector(".card_detail_row_label_text");
            expect(row?.dataset.cardLabelPlacement).toBe("inline");
            // The field name carries its translation key without added punctuation.
            expect(labelText?.textContent).toBe("Price");
            expect(labelText?.dataset.langKey).toBe("price");
        });

        test("stored column layout cannot restore a hidden name or decide placement", () => {
            const container = document.createElement("div");

            renderSingleLineCardDetails(container, [{
                column: "summary", label: "Summary",
                rawValue: "Long text the column wants headed after all.",
            }], {
                summary: {
                    card_element: "description", data_type: "text",
                    label_value_layout: "stacked",
                },
            });

            const row = container.querySelector(".card_detail_row_single_line");
            expect(row?.dataset.cardLabelPlacement).toBe("hidden");
            expect(container.querySelector(".card_detail_row_label_text")).toBeNull();
        });

        test("a hidden name keeps the field's own icon and the row's accessible name", () => {
            const container = document.createElement("div");

            renderSingleLineCardDetails(container, [{
                column: "summary", label: "Summary", rawValue: "Long text",
            }], {
                summary: {
                    card_element: "description", data_type: "text",
                    card_detail_label_mode: "both", card_detail_icon_key: "calendar",
                },
            });

            const label = container.querySelector(".card_detail_row_label");
            expect(label?.querySelector(".card_detail_row_icon_svg")?.dataset.symbolKey)
                .toBe("calendar");
            expect(container.querySelector(".card_detail_row_label_text")).toBeNull();
            expect(label?.getAttribute("aria-label")).toBe("Summary");
            expect(label?.getAttribute("title")).toBe("Summary");
        });

        test("keeps link handling and its safety rules untouched by the placement", () => {
            const container = document.createElement("div");

            renderSingleLineCardDetails(container, [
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

            const rows = container.querySelectorAll(".card_detail_row_single_line");
            const link = rows[0].querySelector(".card_detail_row_value_link");
            expect(rows[0].dataset.cardLabelPlacement).toBe("inline");
            expect(link?.getAttribute("href")).toBe("https://example.test");
            expect(link?.getAttribute("target")).toBe("_blank");
            expect(link?.getAttribute("rel")).toBe("noopener noreferrer");

            expect(rows[1].dataset.cardLabelPlacement).toBe("hidden");
            expect(rows[1].querySelector(".card_detail_row_value_link")).toBeNull();
            expect(rows[1].textContent).toContain("javascript:alert(1)");
        });
    });
});
