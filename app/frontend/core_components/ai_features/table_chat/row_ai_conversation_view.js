// row_ai_conversation_view.js
// Mounts one private row chat on demand without browser storage or dataset-chat fallback.
import { endpoint_router } from '../../endpoints/endpoint_router.js';
import { currentChosenLang, getTranslationForKey } from '../../lang/translation_handler.js';
import {
    getSessionGeneration, getVerifiedSessionIdentity, revalidateSessionIdentity, subscribeToSessionGeneration,
} from '../../auth/session_generation_store.js';

export function rowChatText(node, key, fallback) {
    node.dataset.langKey = key;
    const translated = getTranslationForKey(key);
    node.textContent = translated && translated !== key ? translated : fallback;
    return node;
}

export function mountRowAIConversation(panel, dataset, rowID, ownerID, isCurrent) {
    const generation = getSessionGeneration();
    const unchanged = () => panel.isConnected && isCurrent() && getSessionGeneration() === generation;
    const form = document.createElement('form');
    form.className = 'comment_form row_ai_conversation_form';
    const transcript = document.createElement('div');
    transcript.className = 'comment_list row_ai_conversation_transcript';
    transcript.setAttribute('role', 'log');
    const status = document.createElement('div');
    status.setAttribute('role', 'status');
    const label = document.createElement('label');
    const input = document.createElement('textarea');
    input.className = 'comment_input';
    input.rows = 3;
    input.maxLength = 4000;
    // Keep the text element separate so a language change does not replace the input.
    const caption = rowChatText(document.createElement('span'), 'row_ai_chat_question', 'Question about this row');
    label.replaceChildren(caption, input);
    const send = rowChatText(document.createElement('button'), 'send', 'Send');
    send.type = 'submit';
    send.className = 'comment_submit';
    const notice = rowChatText(document.createElement('p'), 'row_ai_chat_data_notice',
        'Only what you type and this conversation are sent to the AI service. Do not enter personal or confidential information.');
    form.append(label, send);
    panel.replaceChildren(notice, transcript, status, form);
    let state, busy = false;

    const clear = () => {
        transcript.replaceChildren();
        input.value = '';
        state = undefined;
    };
    const enable = (enabled) => {
        input.disabled = send.disabled = !enabled;
    };
    const render = (next) => {
        if (!Array.isArray(next?.messages) || !next?.row_token || !next?.revision) throw new Error('incomplete row conversation');
        state = next;
        transcript.replaceChildren(...next.messages.flatMap(({ role, content }) => {
            if (role !== 'user' && role !== 'assistant') return [];
            const message = document.createElement('div');
            message.className = 'comment_item';
            const name = role === 'user'
                ? rowChatText(document.createElement('strong'), 'row_ai_chat_you', 'You')
                : rowChatText(document.createElement('strong'), 'row_ai_chat_assistant', 'AI assistant');
            const body = document.createElement('p');
            body.className = 'comment_body';
            body.textContent = content;
            message.append(name, body);
            return [message];
        }));
        status.replaceChildren();
        delete status.dataset.langKey;
    };
    const request = async (payload) => {
        await revalidateSessionIdentity({ requireIdentity: true });
        if (!unchanged() || getVerifiedSessionIdentity() !== ownerID) {
            clear();
            throw new DOMException('Session changed', 'AbortError');
        }
        const next = await endpoint_router('rowAIConversation', {
            method: 'POST', suppressErrorToast: true,
            body_data: { dataset, row_id: String(rowID), owner_id: ownerID, ...payload },
        });
        if (!unchanged() || getVerifiedSessionIdentity() !== ownerID) {
            clear();
            throw new DOMException('Session changed', 'AbortError');
        }
        render(next);
    };
    // Clear visible and suspended tabs at sign-out, then release the listener.
    const unsubscribe = subscribeToSessionGeneration(() => {
        clear();
        enable(false);
        dispose();
    });
    const mountObserver = new MutationObserver(() => {
        if (!panel.isConnected) dispose();
    });
    mountObserver.observe(document.body, { childList: true, subtree: true });
    function dispose() {
        unsubscribe();
        mountObserver.disconnect();
    }
    const handleError = (error) => {
        if (!unchanged() || error?.name === 'AbortError') return;
        if ([401, 403, 404, 409].includes(error?.status)) {
            clear();
            rowChatText(status, 'row_ai_chat_changed', 'This row or conversation changed. Reopen the row before trying again.');
        } else {
            rowChatText(status, 'row_ai_chat_unavailable', 'The AI conversation is unavailable. Try again later.');
        }
    };
    enable(false);
    rowChatText(status, 'loading', 'Loading…');
    void request({ action: 'open' }).catch(handleError).finally(() => enable(Boolean(state)));

    form.addEventListener('submit', async (event) => {
        event.preventDefault();
        const question = input.value.trim();
        if (!question || !state || busy || !unchanged()) return;
        busy = true;
        enable(false);
        rowChatText(status, 'loading', 'Loading…');
        try {
            await request({
                action: 'ask', question, lang: currentChosenLang || document.documentElement.lang || 'en',
                row_token: state.row_token, revision: state.revision,
            });
            input.value = '';
        } catch (error) {
            handleError(error);
        } finally {
            busy = false;
            enable(Boolean(state));
            if (state && unchanged()) input.focus();
        }
    });
    return () => { clear(); dispose(); };
}
