// table_chat_account_binding.test.js
// Verifies that the tab's copy of an AI chat belongs to one verified account (V4b, K114).
// Connects the real chat module to a session service that confirms or changes the account.
// Protects the next account in the same browser from seeing or saving the previous one's chat.
// @vitest-environment jsdom
import { beforeEach, describe, expect, test, vi } from "vitest";
import {
    confirmChatViewer,
    endpointRouterMock,
    failChatViewerCheck,
    finishChatViewerChecks,
    loadModule,
    resetTableChatPrinterTest,
    unverifyChatViewer,
} from "./table_chat_printer_test_setup.js";

const DATASET = "app_service_catalog";
const KEY = `gptChatConversation_${DATASET}`;
const A_MESSAGES = [
    { role: "user", content: "A secret question" },
    { role: "assistant", content: "A private answer" },
];
const B_MESSAGES = [
    { role: "user", content: "B own question" },
    { role: "assistant", content: "B own answer" },
];

// The server answers for the account whose session cookie the browser sends.
let sessionAccount = 7;
const serverRows = new Map();

function chatText() {
    return document.getElementById(`${DATASET}_chat_container`)?.textContent || "";
}

function sentConversations() {
    return endpointRouterMock.mock.calls
        .filter(([route, options]) => route === "aiChatConversation" && options?.method === "PUT")
        .map(([, options]) => JSON.stringify(options.body_data.messages));
}

function storedCopy() {
    return JSON.parse(sessionStorage.getItem(KEY));
}

beforeEach(() => {
    resetTableChatPrinterTest();
    sessionAccount = 7;
    serverRows.clear();
    serverRows.set(5, { messages: A_MESSAGES, updated_at: "2026-12-01T10:00:00Z" });
    serverRows.set(7, { messages: B_MESSAGES, updated_at: "2026-11-30T10:00:00Z" });
    endpointRouterMock.mockImplementation((route, options = {}) => {
        if (route === "aiChatConversation" && !options.method) {
            const row = serverRows.get(sessionAccount) || { messages: [], updated_at: null };
            return Promise.resolve({ dataset: DATASET, preview: "", ...row });
        }
        if (route === "aiChatConversation" && options.method === "PUT") {
            return Promise.resolve({ dataset: DATASET, ...options.body_data });
        }
        if (route === "aiChatQuery") {
            return Promise.resolve({ answer: "Reply to the question" });
        }
        return Promise.resolve({});
    });
});

describe("the tab's chat copy belongs to one verified account", () => {
    test("another account's copy is neither shown nor saved under the next account", async () => {
        // Account 5 left an unsaved copy in this tab; account 7 now uses the browser.
        sessionStorage.setItem(KEY, JSON.stringify({
            viewerID: 5, messages: A_MESSAGES, updated_at: "2026-12-02T10:00:00Z", needs_sync: true,
        }));
        confirmChatViewer(7);
        const { create_chat_ui } = await loadModule();

        create_chat_ui(DATASET, document.getElementById("chat-host"));

        expect(chatText()).not.toContain("A private answer");
        await vi.waitFor(() => expect(chatText()).toContain("B own answer"));
        expect(chatText()).not.toContain("A secret question");
        expect(sentConversations().join()).not.toContain("A secret question");
        expect(storedCopy()).toEqual(expect.objectContaining({ viewerID: 7, messages: B_MESSAGES }));
    });

    test("a copy without an owner, written before this rule, is discarded", async () => {
        sessionStorage.setItem(KEY, JSON.stringify({
            messages: A_MESSAGES, updated_at: "2026-12-02T10:00:00Z", needs_sync: true,
        }));
        const { create_chat_ui } = await loadModule();

        create_chat_ui(DATASET, document.getElementById("chat-host"));

        expect(chatText()).not.toContain("A private answer");
        await vi.waitFor(() => expect(chatText()).toContain("B own answer"));
        expect(sentConversations().join()).not.toContain("A secret question");
    });

    test("the same account's copy is restored and its unsaved change is sent", async () => {
        sessionStorage.setItem(KEY, JSON.stringify({
            viewerID: 7, messages: A_MESSAGES, updated_at: "2026-12-02T10:00:00Z", needs_sync: true,
        }));
        confirmChatViewer(7);
        const { create_chat_ui } = await loadModule();

        create_chat_ui(DATASET, document.getElementById("chat-host"));

        expect(chatText()).toContain("A private answer");
        await vi.waitFor(() => expect(sentConversations().join()).toContain("A secret question"));
        expect(storedCopy()).toEqual(expect.objectContaining({ viewerID: 7, needs_sync: false }));
    });

    test("an unverified page waits for the account before reading the tab's copy", async () => {
        sessionStorage.setItem(KEY, JSON.stringify({
            viewerID: 7, messages: A_MESSAGES, updated_at: "2026-12-02T10:00:00Z", needs_sync: false,
        }));
        unverifyChatViewer();
        const { create_chat_ui } = await loadModule();

        create_chat_ui(DATASET, document.getElementById("chat-host"));

        expect(chatText()).not.toContain("A private answer");
        sessionAccount = 5;
        confirmChatViewer(5);
        await vi.waitFor(() => expect(chatText()).toContain("A private answer"));
        expect(chatText()).not.toContain("B own answer");
        expect(sessionStorage.getItem(KEY)).toContain('"viewerID":5');
    });

    test("a failed account check never reads the tab's copy", async () => {
        sessionStorage.setItem(KEY, JSON.stringify({
            viewerID: 7, messages: A_MESSAGES, updated_at: "2026-12-02T10:00:00Z", needs_sync: true,
        }));
        unverifyChatViewer();
        const { create_chat_ui } = await loadModule();

        create_chat_ui(DATASET, document.getElementById("chat-host"));
        failChatViewerCheck();
        await new Promise((resolve) => setTimeout(resolve, 0));

        expect(chatText()).not.toContain("A private answer");
        expect(sentConversations()).toEqual([]);
    });

    test("another account taking over a running page replaces the conversation", async () => {
        sessionAccount = 5;
        confirmChatViewer(5);
        const { create_chat_ui } = await loadModule();
        create_chat_ui(DATASET, document.getElementById("chat-host"));
        await vi.waitFor(() => expect(chatText()).toContain("A private answer"));

        sessionAccount = 7;
        confirmChatViewer(7);

        expect(chatText()).not.toContain("A private answer");
        await vi.waitFor(() => expect(chatText()).toContain("B own answer"));
        expect(storedCopy()).toEqual(expect.objectContaining({ viewerID: 7, messages: B_MESSAGES }));
        expect(sentConversations().join()).not.toContain("A secret question");
    });

    test("a question waiting for the account check is not sent when the account changed", async () => {
        sessionAccount = 5;
        confirmChatViewer(5);
        const { create_chat_ui } = await loadModule();
        create_chat_ui(DATASET, document.getElementById("chat-host"));
        await vi.waitFor(() => expect(chatText()).toContain("A private answer"));

        // The page loses its verified account (a focus change), then a question is asked.
        unverifyChatViewer();
        const input = document.getElementById(`${DATASET}_chat_input`);
        input.value = "A follow-up";
        document.getElementById(`${DATASET}_chat_sendBtn`).click();

        // The check finds account 7: account 5's session ended meanwhile.
        sessionAccount = 7;
        confirmChatViewer(7);
        await vi.waitFor(() => expect(chatText()).toContain("B own answer"));
        await new Promise((resolve) => setTimeout(resolve, 0));

        // The question typed in the previous account's conversation leaves with it.
        expect(input.value).toBe("");
        expect(input.disabled).toBe(false);
        expect(chatText()).not.toContain("A follow-up");
        expect(endpointRouterMock.mock.calls.some(([route]) => route === "aiChatQuery")).toBe(false);
        expect(sentConversations().join()).not.toContain("A secret question");
    });

    test("a reply that arrives after another account took over is dropped", async () => {
        sessionAccount = 5;
        confirmChatViewer(5);
        let answer;
        endpointRouterMock.mockImplementation((route, options = {}) => {
            if (route === "aiChatConversation" && !options.method) {
                const row = serverRows.get(sessionAccount) || { messages: [], updated_at: null };
                return Promise.resolve({ dataset: DATASET, preview: "", ...row });
            }
            if (route === "aiChatConversation" && options.method === "PUT") {
                return Promise.resolve({ dataset: DATASET, ...options.body_data });
            }
            if (route === "aiChatQuery") return new Promise((resolve) => { answer = resolve; });
            return Promise.resolve({});
        });
        const { create_chat_ui } = await loadModule();
        create_chat_ui(DATASET, document.getElementById("chat-host"));
        await vi.waitFor(() => expect(chatText()).toContain("A private answer"));
        document.getElementById(`${DATASET}_chat_input`).value = "A follow-up";
        document.getElementById(`${DATASET}_chat_sendBtn`).click();
        await vi.waitFor(() => expect(answer).toBeTypeOf("function"));

        sessionAccount = 7;
        confirmChatViewer(7);
        await vi.waitFor(() => expect(chatText()).toContain("B own answer"));
        answer({ answer: "Answer meant for A" });
        await new Promise((resolve) => setTimeout(resolve, 0));

        expect(chatText()).not.toContain("Answer meant for A");
        expect(document.querySelector(".chat-bubble-pending")).toBeNull();
        const sentForB = endpointRouterMock.mock.calls
            .filter(([route, options]) => route === "aiChatConversation" && options?.method === "PUT"
                && options.body_data.owner_id === 7)
            .map(([, options]) => JSON.stringify(options.body_data.messages)).join();
        expect(sentForB).not.toContain("A follow-up");
        expect(sentForB).not.toContain("Answer meant for A");
        expect(sessionStorage.getItem(KEY)).not.toContain("Answer meant for A");
    });

    test("a reply that arrives after the reader's data was cleared leaves no waiting bubble", async () => {
        let answer;
        endpointRouterMock.mockImplementation((route, options = {}) => {
            if (route === "aiChatQuery") return new Promise((resolve) => { answer = resolve; });
            if (route === "aiChatConversation" && !options.method) {
                return Promise.resolve({ dataset: DATASET, preview: "", messages: [], updated_at: null });
            }
            return Promise.resolve({});
        });
        const { create_chat_ui } = await loadModule();
        create_chat_ui(DATASET, document.getElementById("chat-host"));
        document.getElementById(`${DATASET}_chat_input`).value = "A question";
        document.getElementById(`${DATASET}_chat_sendBtn`).click();
        await vi.waitFor(() => expect(answer).toBeTypeOf("function"));
        expect(document.querySelector(".chat-bubble-pending")).not.toBeNull();

        const { clearUserBrowserData } = await import("../../state_stores/browser_data_policy.js");
        await clearUserBrowserData();
        answer({ answer: "Answer to a cleared reader" });
        await new Promise((resolve) => setTimeout(resolve, 0));

        expect(document.querySelector(".chat-bubble-pending")).toBeNull();
        expect(chatText()).not.toContain("Answer to a cleared reader");
    });

    test("a question asked before the check waits for the account's earlier conversation", async () => {
        sessionStorage.setItem(KEY, JSON.stringify({
            viewerID: 7, messages: B_MESSAGES, updated_at: "2026-12-02T10:00:00Z", needs_sync: false,
        }));
        unverifyChatViewer();
        const { create_chat_ui } = await loadModule();
        create_chat_ui(DATASET, document.getElementById("chat-host"));

        // Another feature confirms the account while this page's own check still runs.
        confirmChatViewer(7, { finishChecks: false });
        document.getElementById(`${DATASET}_chat_input`).value = "B next question";
        document.getElementById(`${DATASET}_chat_sendBtn`).click();
        await new Promise((resolve) => setTimeout(resolve, 0));
        expect(endpointRouterMock.mock.calls.some(([route]) => route === "aiChatQuery")).toBe(false);
        finishChatViewerChecks();

        await vi.waitFor(() => expect(chatText()).toContain("Reply to the question"));
        const query = endpointRouterMock.mock.calls.find(([route]) => route === "aiChatQuery");
        expect(JSON.stringify(query)).toContain("B own question");
        const sent = sentConversations();
        expect(sent.at(-1)).toContain("B own question");
        expect(sent.at(-1)).toContain("B next question");
        expect(storedCopy().messages.map((message) => message.content)).toEqual(
            expect.arrayContaining(["B own question", "B own answer", "B next question"]));
    });

    test("a restored page hides its conversation until the account is confirmed", async () => {
        sessionAccount = 5;
        confirmChatViewer(5);
        const { create_chat_ui } = await loadModule();
        create_chat_ui(DATASET, document.getElementById("chat-host"));
        await vi.waitFor(() => expect(chatText()).toContain("A private answer"));
        const container = document.getElementById(`${DATASET}_chat_container`);
        const { invalidateSessionGeneration } = await import("../../auth/session_generation_store.js");

        unverifyChatViewer();
        invalidateSessionGeneration({ reason: "restore" });
        expect(container.style.visibility).toBe("hidden");

        // The same account: the conversation shows again, unchanged.
        confirmChatViewer(5);
        expect(container.style.visibility).toBe("");
        expect(chatText()).toContain("A private answer");

        // Another account: the conversation is replaced before it shows.
        unverifyChatViewer();
        invalidateSessionGeneration({ reason: "resume" });
        expect(container.style.visibility).toBe("hidden");
        sessionAccount = 7;
        confirmChatViewer(7);
        expect(chatText()).not.toContain("A private answer");
        await vi.waitFor(() => expect(chatText()).toContain("B own answer"));
        expect(container.style.visibility).toBe("");
    });

    test("a save names the account it belongs to, so the server can refuse another session's", async () => {
        confirmChatViewer(7);
        const { create_chat_ui } = await loadModule();
        create_chat_ui(DATASET, document.getElementById("chat-host"));
        await vi.waitFor(() => expect(chatText()).toContain("B own answer"));

        document.getElementById(`${DATASET}_chat_input`).value = "B next question";
        document.getElementById(`${DATASET}_chat_sendBtn`).click();

        await vi.waitFor(() => expect(sentConversations().length).toBeGreaterThan(0));
        const owners = endpointRouterMock.mock.calls
            .filter(([route, options]) => route === "aiChatConversation" && options?.method === "PUT")
            .map(([, options]) => options.body_data.owner_id);
        expect(owners.every((owner) => owner === 7)).toBe(true);
    });
    test("a restored page does not recall the previous account's questions", async () => {
        sessionAccount = 5;
        confirmChatViewer(5);
        const { create_chat_ui } = await loadModule();
        create_chat_ui(DATASET, document.getElementById("chat-host"));
        await vi.waitFor(() => expect(chatText()).toContain("A private answer"));
        const { invalidateSessionGeneration } = await import("../../auth/session_generation_store.js");
        const input = document.getElementById(`${DATASET}_chat_input`);

        unverifyChatViewer();
        invalidateSessionGeneration({ reason: "restore" });
        const recall = new KeyboardEvent("keydown", { key: "ArrowUp", bubbles: true, cancelable: true });
        input.dispatchEvent(recall);

        expect(recall.defaultPrevented).toBe(false);
        expect(input.value).toBe("");
        sessionAccount = 7;
        confirmChatViewer(7);
        await vi.waitFor(() => expect(chatText()).toContain("B own answer"));
        input.dispatchEvent(new KeyboardEvent("keydown", { key: "ArrowUp", bubbles: true, cancelable: true }));
        expect(input.value).toBe("B own question");
    });

    test("without a tab copy, a question waits for the server's conversation", async () => {
        confirmChatViewer(7);
        let serverRead;
        endpointRouterMock.mockImplementation((route, options = {}) => {
            if (route === "aiChatConversation" && !options.method) {
                return new Promise((resolve) => { serverRead = resolve; });
            }
            if (route === "aiChatConversation" && options.method === "PUT") {
                return Promise.resolve({ dataset: DATASET, ...options.body_data });
            }
            if (route === "aiChatQuery") return Promise.resolve({ answer: "Reply to the question" });
            return Promise.resolve({});
        });
        const { create_chat_ui } = await loadModule();
        create_chat_ui(DATASET, document.getElementById("chat-host"));
        await vi.waitFor(() => expect(serverRead).toBeTypeOf("function"));

        document.getElementById(`${DATASET}_chat_input`).value = "B next question";
        document.getElementById(`${DATASET}_chat_sendBtn`).click();
        await new Promise((resolve) => setTimeout(resolve, 0));
        expect(endpointRouterMock.mock.calls.some(([route]) => route === "aiChatQuery")).toBe(false);
        expect(sentConversations()).toEqual([]);

        serverRead({ dataset: DATASET, preview: "", ...serverRows.get(7) });
        await vi.waitFor(() => expect(chatText()).toContain("Reply to the question"));
        const sent = sentConversations();
        expect(sent.at(-1)).toContain("B own question");
        expect(sent.at(-1)).toContain("B next question");
    });
    test("a restored page whose account check fails stays hidden and recalls nothing", async () => {
        sessionAccount = 5;
        confirmChatViewer(5);
        const { create_chat_ui } = await loadModule();
        create_chat_ui(DATASET, document.getElementById("chat-host"));
        await vi.waitFor(() => expect(chatText()).toContain("A private answer"));
        const { invalidateSessionGeneration } = await import("../../auth/session_generation_store.js");
        const container = document.getElementById(`${DATASET}_chat_container`);
        const input = document.getElementById(`${DATASET}_chat_input`);

        unverifyChatViewer();
        invalidateSessionGeneration({ reason: "restore" });
        failChatViewerCheck();
        await new Promise((resolve) => setTimeout(resolve, 0));
        input.dispatchEvent(new KeyboardEvent("keydown", { key: "ArrowUp", bubbles: true, cancelable: true }));

        expect(container.style.visibility).toBe("hidden");
        expect(input.value).toBe("");
    });

    test("a page resumed during a slow server read still waits for that read", async () => {
        confirmChatViewer(7);
        let serverRead;
        endpointRouterMock.mockImplementation((route, options = {}) => {
            if (route === "aiChatConversation" && !options.method) {
                return new Promise((resolve) => { serverRead = resolve; });
            }
            if (route === "aiChatConversation" && options.method === "PUT") {
                return Promise.resolve({ dataset: DATASET, ...options.body_data });
            }
            if (route === "aiChatQuery") return Promise.resolve({ answer: "Reply to the question" });
            return Promise.resolve({});
        });
        const { create_chat_ui } = await loadModule();
        create_chat_ui(DATASET, document.getElementById("chat-host"));
        await vi.waitFor(() => expect(serverRead).toBeTypeOf("function"));
        const { invalidateSessionGeneration } = await import("../../auth/session_generation_store.js");

        // The tab is hidden and shown again; the same account is confirmed at once.
        unverifyChatViewer();
        invalidateSessionGeneration({ reason: "resume" });
        confirmChatViewer(7);
        document.getElementById(`${DATASET}_chat_input`).value = "B next question";
        document.getElementById(`${DATASET}_chat_sendBtn`).click();
        await new Promise((resolve) => setTimeout(resolve, 0));
        expect(endpointRouterMock.mock.calls.some(([route]) => route === "aiChatQuery")).toBe(false);

        serverRead({ dataset: DATASET, preview: "", ...serverRows.get(7) });
        await vi.waitFor(() => expect(chatText()).toContain("Reply to the question"));
        expect(sentConversations().at(-1)).toContain("B own question");
    });
    test("a question waiting when another account takes over frees the composer at once", async () => {
        sessionAccount = 5;
        confirmChatViewer(5);
        endpointRouterMock.mockImplementation((route, options = {}) => {
            if (route === "aiChatConversation" && !options.method) {
                // Account 5's server read never finishes; account 7's answers at once.
                if (sessionAccount === 5) return new Promise(() => {});
                return Promise.resolve({ dataset: DATASET, preview: "", ...serverRows.get(7) });
            }
            return Promise.resolve({});
        });
        const { create_chat_ui } = await loadModule();
        create_chat_ui(DATASET, document.getElementById("chat-host"));
        const input = document.getElementById(`${DATASET}_chat_input`);
        input.value = "A question";
        document.getElementById(`${DATASET}_chat_sendBtn`).click();
        await new Promise((resolve) => setTimeout(resolve, 0));
        expect(input.disabled).toBe(true);

        sessionAccount = 7;
        confirmChatViewer(7);
        await vi.waitFor(() => expect(chatText()).toContain("B own answer"));
        await vi.waitFor(() => expect(input.disabled).toBe(false), { timeout: 500 });
        expect(endpointRouterMock.mock.calls.some(([route]) => route === "aiChatQuery")).toBe(false);
    });
});
