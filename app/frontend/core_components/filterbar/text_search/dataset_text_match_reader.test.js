// dataset_text_match_reader.test.js
// Proves that another dataset's matches are read as an ordinary, silent, unsorted listing.
// Keeps the request free of every AI route, filter and sort that belongs to the current dataset.
// @vitest-environment jsdom
import { beforeEach, expect, test, vi } from "vitest";

const transport = vi.hoisted(() => vi.fn());
vi.mock("../../endpoints/endpoint_router.js", () => ({ endpoint_router: transport }));

import { readDatasetTextMatches, TEXT_MATCH_ROW_LIMIT } from "./dataset_text_match_reader.js";

beforeEach(() => { transport.mockReset().mockResolvedValue({ data: [] }); localStorage.setItem("chosen_language", "fi"); });

test("asks the dataset's own listing for its first matches with the fields a card shows", async () => {
    const { signal } = new AbortController();
    await readDatasetTextMatches("travel & deals", "meri #1", { signal });
    expect(transport).toHaveBeenCalledOnce();
    const [route, options] = transport.mock.calls[0];
    expect(route).toBe("getResults");
    expect(Object.fromEntries(new URLSearchParams(options.url_params))).toEqual({
        dataset: "travel & deals", search: "meri #1", limit: String(TEXT_MATCH_ROW_LIMIT),
        view_key: "card", include_card_support: "1", lang: "fi",
    });
    expect(options).toMatchObject({ signal, suppressAuthRedirect: true, suppressErrorToast: true });
});

// The server splits a search at Go's unicode.IsSpace, the White_Space property.
test.each(["", " ", "\u0085", " \u0085\u2003\u00a0\u3000\t"])("a search of white space only (%j) asks for nothing and matches nothing", async query => {
    expect(await readDatasetTextMatches("travel_deals", query, {})).toEqual({ data: [] });
    expect(transport).not.toHaveBeenCalled();
});

test.each(["#", "!!!", "\ufeff", "\u0085meri"])("a search with any other character (%j) is the server's to judge", async query => {
    await readDatasetTextMatches("travel_deals", query, {});
    expect(new URLSearchParams(transport.mock.calls[0][1].url_params).get("search")).toBe(query);
});
