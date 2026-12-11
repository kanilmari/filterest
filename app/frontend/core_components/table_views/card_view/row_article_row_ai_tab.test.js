// @vitest-environment jsdom
import { expect, test, vi } from 'vitest';
const f = vi.hoisted(() => ({ send: vi.fn(async () => []), mount: vi.fn() }));
vi.mock('../../endpoints/endpoint_router.js', () => ({ endpoint_router: f.send }));
vi.mock('../../route_permission_checker.js', async (importOriginal) => ({
    ...await importOriginal(), hasRoutePermission: (route) => route === '/api/app/ai-chat/query',
}));
vi.mock('../../lang/translation_handler.js', () => ({ getTranslationForKey: (key) => key }));
vi.mock('../../ai_features/table_chat/row_ai_conversation_view.js', async (importOriginal) => ({
    ...await importOriginal(), mountRowAIConversation: f.mount,
}));
import { buildRowArticleRelatedTabs } from './row_article_child_tabs.js';

test('opens the row conversation only by explicit click, never with guest or restored state', async () => {
    const guest = await buildRowArticleRelatedTabs([], 'parent', 42, 1);
    expect(guest?.querySelector('[data-tab-key="__row_ai_chat"]')).toBeNull();
    const tabs = await buildRowArticleRelatedTabs([], 'parent', 42, 7, '__row_ai_chat');
    document.body.append(tabs);
    expect(f.mount).not.toHaveBeenCalled();
    tabs.querySelector('button[data-tab-key="__row_ai_chat"]').click();
    await vi.waitFor(() => expect(f.mount).toHaveBeenCalledWith(
        expect.any(HTMLElement), 'parent', 42, 7, expect.any(Function)));
    tabs.querySelector('button[data-tab-key="__row_ai_chat"]').click();
    expect(f.mount).toHaveBeenCalledTimes(1);
});
