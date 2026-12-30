// @vitest-environment node
// filter_column_symbol.test.js
// Verifies filter-bar column symbols prefer metadata and fall back by field type.
// Bridges card-detail icon keys and the shared filter kind resolver.
// Exists to keep accordion headers marked without inventing a second icon map.

import { describe, expect, test } from "vitest";
import { resolveFilterColumnSymbolKey } from "./filter_column_symbol.js";

describe("resolveFilterColumnSymbolKey", () => {
    test("uses a configured card-detail icon before name or type fallbacks", () => {
        expect(resolveFilterColumnSymbolKey("created", {
            data_type: "date",
            card_detail_icon_key: "tag",
        })).toBe("tag");
    });

    test("uses semantic column names when no icon is configured", () => {
        expect(resolveFilterColumnSymbolKey("website", { data_type: "text" })).toBe("link");
        expect(resolveFilterColumnSymbolKey("created_at", { data_type: "timestamp" })).toBe("calendar");
        expect(resolveFilterColumnSymbolKey("status", { data_type: "text" })).toBe("check-circle");
    });

    test("falls back to field-type symbols from the shared library", () => {
        expect(resolveFilterColumnSymbolKey("plain_value", { data_type: "integer" })).toBe("hash");
        expect(resolveFilterColumnSymbolKey("notes", { data_type: "text" })).toBe("file-text");
        expect(resolveFilterColumnSymbolKey("owner", {
            data_type: "integer",
            foreign_table: "users",
        })).toBe("user");
        expect(resolveFilterColumnSymbolKey("related_rows", {
            data_type: "integer",
            foreign_table: "rows",
        })).toBe("layers");
    });
});
