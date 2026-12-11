// @vitest-environment jsdom
import { afterEach, beforeEach, expect, test, vi } from 'vitest';
const f = vi.hoisted(() => ({ send: vi.fn(), identity: 4, generation: 1, listeners: new Set() }));
vi.mock('../../endpoints/endpoint_router.js', () => ({ endpoint_router: f.send }));
vi.mock('../../lang/translation_handler.js', () => ({
    currentChosenLang: 'fi',
    getTranslationForKey: (key) => key,
}));
vi.mock('../../auth/session_generation_store.js', () => ({
    getVerifiedSessionIdentity: () => f.identity,
    getSessionGeneration: () => f.generation,
    revalidateSessionIdentity: async () => {},
    subscribeToSessionGeneration(callback) {
        f.listeners.add(callback);
        return () => f.listeners.delete(callback);
    },
}));
import { mountRowAIConversation } from './row_ai_conversation_view.js';

const empty = { row_token: 'fixture-row-token', revision: 'start', messages: [] };
let panel, dispose;
beforeEach(() => {
    f.send.mockReset();
    f.generation++;
    f.identity = 4;
    panel = document.createElement('section');
    document.body.append(panel);
});
afterEach(() => {
    dispose?.();
    panel.remove();
});
async function open(state = empty) {
    f.send.mockResolvedValueOnce(state);
    dispose = mountRowAIConversation(panel, 'sample', '9007199254740999', 4, () => true);
    await vi.waitFor(() => expect(panel.querySelector('button').disabled).toBe(false));
}
function ask(question) {
    panel.querySelector('textarea').value = question;
    panel.querySelector('form').dispatchEvent(new Event('submit', { cancelable: true }));
}

test('opens, asks and renders in the exact row chat without touching dataset chat or browser storage', async () => {
    await open();
    expect(f.send).toHaveBeenNthCalledWith(1, 'rowAIConversation', expect.objectContaining({
        method: 'POST', body_data: { action: 'open', dataset: 'sample', row_id: '9007199254740999', owner_id: 4 },
    }));
    f.send.mockResolvedValueOnce({ ...empty, revision: 'r2', messages: [{ role: 'assistant', content: '<b>local reply</b>' }] });
    ask('test question');
    await vi.waitFor(() => expect(panel.querySelector('[role=log]').textContent).toContain('<b>local reply</b>'));
    expect(panel.querySelector('[role=log] b')).toBeNull();
    expect(f.send).toHaveBeenNthCalledWith(2, 'rowAIConversation', expect.objectContaining({
        body_data: expect.objectContaining({ action: 'ask', question: 'test question', row_token: empty.row_token, revision: 'start', lang: 'fi' }),
    }));
    expect(window.sessionStorage.length).toBe(0);
});

test('a stale row clears the transcript and never opens a replacement row automatically', async () => {
    await open({ ...empty, messages: [{ role: 'assistant', content: 'old conversation' }] });
    f.send.mockRejectedValueOnce({ status: 409 });
    ask('late question');
    await vi.waitFor(() => expect(panel.querySelector('[role=status]').dataset.langKey).toBe('row_ai_chat_changed'));
    expect(panel.textContent).not.toContain('old conversation');
    expect(panel.querySelector('button').disabled).toBe(true);
    expect(f.send).toHaveBeenCalledTimes(2);
});

test('account changes discard a visible transcript and any late response', async () => {
    await open({ ...empty, messages: [{ role: 'assistant', content: 'private history' }] });
    let finish;
    f.send.mockImplementationOnce(() => new Promise(resolve => { finish = resolve; }));
    ask('test question');
    await vi.waitFor(() => expect(finish).toBeTypeOf('function'));
    f.identity = 99;
    f.generation++;
    for (const listener of f.listeners) listener();
    finish({ ...empty, messages: [{ role: 'assistant', content: 'late message' }] });
    await Promise.resolve();
    await Promise.resolve();
    expect(panel.querySelector('[role=log]').textContent).toBe('');
    expect(panel.querySelector('button').disabled).toBe(true);
});
