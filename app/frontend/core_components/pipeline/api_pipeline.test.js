// @vitest-environment jsdom
// api_pipeline.test.js
// Verifies shared API-pipeline recovery behavior and the one notice each failed request gets.
// Bridges cached CSRF bootstrap, retry-once recovery, the manifest-backed route pipeline and its notices.
// Exists to keep admin saves working after session/token churn and failures reported once, translated.

import { beforeEach, describe, expect, test, vi } from 'vitest';

const requestLoginRedirectMock = vi.fn();
const requestSessionAccessPromptMock = vi.fn();
const showErrorToastMock = vi.fn();
const showAccessDeniedToastMock = vi.fn();
const showWarningToastMock = vi.fn();
const showToastMock = vi.fn();

async function loadModule() {
    vi.resetModules();
    vi.doMock('../auth/login_redirect_handler.js', () => ({
        requestLoginRedirect: requestLoginRedirectMock,
    }));
    vi.doMock('../auth/session_access_prompt.js', () => ({
        requestSessionAccessPrompt: requestSessionAccessPromptMock,
    }));
    vi.doMock('../../reusable_components/notifications/toast_notification_printer.js', () => ({
        showErrorToast: showErrorToastMock,
        showAccessDeniedToast: showAccessDeniedToastMock,
        showWarningToast: showWarningToastMock,
        showToast: showToastMock,
    }));
    return import('./api_pipeline.js');
}

/** The failure notices shown, as { langKey, text, level, duration }. */
function shownNotices() {
    return showToastMock.mock.calls.map(([options]) => ({
        langKey: options.content.querySelector('[data-lang-key]')?.dataset.langKey,
        text: options.content.textContent,
        level: options.level,
        duration: options.duration,
    }));
}

function buildResponse(body, {
    ok = true,
    status = 200,
    statusText = 'OK',
    contentType = 'application/json',
    redirected = false,
    url = 'https://example.test/api/get-results',
} = {}) {
    const payload = typeof body === 'string' ? body : body == null ? '' : JSON.stringify(body);
    return {
        ok,
        status,
        statusText,
        redirected,
        url,
        clone() {
            return buildResponse(payload, { ok, status, statusText, contentType, redirected, url });
        },
        text: async () => payload,
        json: async () => (payload ? JSON.parse(payload) : null),
        headers: {
            get(name) {
                return name === 'Content-Type' ? contentType : null;
            },
        },
    };
}

/** The application shell a followed redirect to the login page hands back. */
const LOGIN_PAGE_DOCUMENT = '<!DOCTYPE html><html lang="en"><head><title>Sign in</title></head><body></body></html>';

describe('api_pipeline', () => {
    beforeEach(() => {
        localStorage.clear();
        requestLoginRedirectMock.mockReset();
        showAccessDeniedToastMock.mockReset();
        requestSessionAccessPromptMock.mockReset();
        showErrorToastMock.mockReset();
        showWarningToastMock.mockReset();
        showToastMock.mockReset();
        vi.restoreAllMocks();
        vi.spyOn(console, 'error').mockImplementation(() => {});
        vi.spyOn(console, 'warn').mockImplementation(() => {});
        document.documentElement.lang = 'en';
    });

    test('preserves the exact JSON error body for Home unavailable recovery without a toast', async () => {
        const mod = await loadModule();
        const body = JSON.stringify({ error: 'front page unavailable', code: 404 }) + '\n';
        globalThis.fetch = vi.fn().mockResolvedValue(buildResponse(body, { ok: false, status: 404 }));
        await expect(mod.runApiPipeline({ routeName: 'frontPage', suppressErrorToast: true }))
            .rejects.toMatchObject({ status: 404, responseBody: body });
        expect(shownNotices()).toEqual([]);
    });

    test('keeps private endpoint registration available beside manifest-backed routes', async () => {
        const mod = await loadModule();

        mod.registerEndpointRoute('privateToolExample', '/api/private-tools/example');

        expect(mod.getEndpointUrl('privateToolExample')).toBe('/api/private-tools/example');
        expect(() => {
            mod.registerEndpointRoute('privateToolExample', '/api/private-tools/other-example');
        }).toThrow('endpoint route "privateToolExample" is already registered');
    });

    test('requests the new shape on snapshot reads and leaves other routes alone', async () => {
        const fetchMock = vi.fn(async () => buildResponse({ ok: true }));
        vi.stubGlobal('fetch', fetchMock);
        const mod = await loadModule();
        for (const routeName of ['sitePresentationSettings', 'getResults', 'fetchDynamicChildren', 'frontPage', 'fetchUserPermissions']) {
            await mod.runApiPipeline({routeName, method: 'GET'});
            const headers = fetchMock.mock.lastCall[1].headers;
            expect(headers['X-Filterest-Appearance']).toBe(routeName === 'fetchUserPermissions' ? undefined : 'card-links-clickable');
        }
    });

    test('refreshes the CSRF token and retries once after a CSRF-specific 403', async () => {
        const recordedCalls = [];
        const responses = [
            buildResponse({ csrf_token: 'stale-token' }),
            buildResponse({ error: 'missing CSRF token' }, { ok: false, status: 403, statusText: 'Forbidden' }),
            buildResponse({ csrf_token: 'fresh-token' }),
            buildResponse({ ok: true }),
        ];
        const fetchMock = vi.fn(async (url, options) => {
            recordedCalls.push([url, JSON.parse(JSON.stringify(options || {}))]);
            return responses.shift();
        });
        vi.stubGlobal('fetch', fetchMock);
        const mod = await loadModule();

        const result = await mod.runApiPipeline({
            routeName: 'updateRow',
            method: 'POST',
            bodyData: { id: 7, column: 'title', value: 'Updated' },
        });

        expect(result.parsedData).toEqual({ ok: true });
        expect(recordedCalls).toEqual([
            ['/api/csrf-token', { credentials: 'include' }],
            ['/api/update-row', {
                method: 'POST',
                credentials: 'include',
                headers: {
                    'Content-Type': 'application/json',
                    'X-Filterest-Appearance': 'card-links-clickable',
                    'X-CSRF-Token': 'stale-token',
                },
                body: JSON.stringify({ id: 7, column: 'title', value: 'Updated' }),
            }],
            ['/api/csrf-token', { credentials: 'include' }],
            ['/api/update-row', {
                method: 'POST',
                credentials: 'include',
                headers: {
                    'Content-Type': 'application/json',
                    'X-Filterest-Appearance': 'card-links-clickable',
                    'X-CSRF-Token': 'fresh-token',
                },
                body: JSON.stringify({ id: 7, column: 'title', value: 'Updated' }),
            }],
        ]);
        expect(showErrorToastMock).not.toHaveBeenCalled();
    });

    test('does not retry non-CSRF 403 responses', async () => {
        const recordedCalls = [];
        const responses = [
            buildResponse({ csrf_token: 'stale-token' }),
            buildResponse('403 - Forbidden (single table)', { ok: false, status: 403, statusText: 'Forbidden', contentType: 'text/plain' }),
        ];
        const fetchMock = vi.fn(async (url, options) => {
            recordedCalls.push([url, JSON.parse(JSON.stringify(options || {}))]);
            return responses.shift();
        });
        vi.stubGlobal('fetch', fetchMock);
        const mod = await loadModule();

        await expect(mod.runApiPipeline({
            routeName: 'updateRow',
            method: 'POST',
            bodyData: { id: 7, column: 'title', value: 'Updated' },
        })).rejects.toThrow('Virhe pyynnössä (updateRow): 403 - Forbidden (single table)');

        expect(recordedCalls).toEqual([
            ['/api/csrf-token', { credentials: 'include' }],
            ['/api/update-row', {
                method: 'POST',
                credentials: 'include',
                headers: {
                    'Content-Type': 'application/json',
                    'X-Filterest-Appearance': 'card-links-clickable',
                    'X-CSRF-Token': 'stale-token',
                },
                body: JSON.stringify({ id: 7, column: 'title', value: 'Updated' }),
            }],
        ]);
        expect(showAccessDeniedToastMock).toHaveBeenCalledWith('updateRow', expect.any(String));
        expect(showErrorToastMock).not.toHaveBeenCalled();
    });

    // The reported failure: a request for the person's rights was answered with a
    // redirect the browser followed to the application shell, so the caller got a
    // web page with a success status, read no rights out of it, and left the
    // person looking at an interface with nothing in it and no explanation.
    test('treats a data request answered with a page as an ended sign-in', async () => {
        vi.stubGlobal('fetch', vi.fn().mockResolvedValue(buildResponse(LOGIN_PAGE_DOCUMENT, {
            contentType: 'text/html; charset=utf-8',
            redirected: true,
            url: 'https://example.test/',
        })));
        const mod = await loadModule();

        const result = await mod.runApiPipeline({ routeName: 'fetchUserPermissions' });

        expect(result).toMatchObject({ abort: true, reason: 'auth_redirect' });
        expect(requestLoginRedirectMock).toHaveBeenCalledWith({ authenticationFailure: true });
        expect(showAccessDeniedToastMock).not.toHaveBeenCalled();
    });

    test('leaves a page answer to its caller when the caller asked for the raw response', async () => {
        vi.stubGlobal('fetch', vi.fn().mockResolvedValue(buildResponse(LOGIN_PAGE_DOCUMENT, {
            contentType: 'text/html; charset=utf-8',
            redirected: true,
            url: 'https://example.test/',
        })));
        const mod = await loadModule();

        const result = await mod.runApiPipeline({ routeName: 'logout', returnResponse: true });

        expect(result.abort).toBeUndefined();
        expect(requestLoginRedirectMock).not.toHaveBeenCalled();
    });

    test('leaves an ordinary redirect that stayed on an API address alone', async () => {
        vi.stubGlobal('fetch', vi.fn().mockResolvedValue(buildResponse({ datasets: [] }, {
            redirected: true,
            url: 'https://example.test/api/datasets',
        })));
        const mod = await loadModule();

        const result = await mod.runApiPipeline({ routeName: 'datasetNames' });

        expect(result.abort).toBeUndefined();
        expect(requestLoginRedirectMock).not.toHaveBeenCalled();
    });

    test.each(['login', 'logout'])('keeps a %s shell on the public page after a permission-only 403', async (buttonState) => {
        localStorage.setItem('button_state', buttonState);
        vi.stubGlobal('fetch', vi.fn().mockResolvedValue(buildResponse(
            { error: '403 - Forbidden (function-level)', code: 403 },
            { ok: false, status: 403, statusText: 'Forbidden' }
        )));
        const mod = await loadModule();

        await expect(mod.runApiPipeline({ routeName: 'datasetNames' })).rejects.toMatchObject({ status: 403 });

        expect(requestSessionAccessPromptMock).not.toHaveBeenCalled();
        expect(requestLoginRedirectMock).not.toHaveBeenCalled();
        expect(showAccessDeniedToastMock).toHaveBeenCalledWith('datasetNames', expect.any(String));
        expect(showErrorToastMock).not.toHaveBeenCalled();
        expect(localStorage.getItem('button_state')).toBe(buttonState);
    });

    test.each(['login', 'logout'])('keeps optional catalogue denials silent in the %s shell', async (buttonState) => {
        localStorage.setItem('button_state', buttonState);
        vi.stubGlobal('fetch', vi.fn().mockResolvedValue(buildResponse(
            { error: '403 - Forbidden (function-level)', code: 403 },
            { ok: false, status: 403 }
        )));
        const mod = await loadModule();
        await expect(mod.runApiPipeline({ routeName: 'fetchContentTables', suppressAuthRedirect: true, suppressErrorToast: true }))
            .rejects.toMatchObject({ status: 403 });
        expect(requestSessionAccessPromptMock).not.toHaveBeenCalled();
        expect(requestLoginRedirectMock).not.toHaveBeenCalled();
        expect(showErrorToastMock).not.toHaveBeenCalled();
        expect(showAccessDeniedToastMock).not.toHaveBeenCalled();
    });

    test.each([
        [401, { error: 'Unauthorized' }],
        [403, { error: 'Session ended', auth_failure: true }],
    ])('reports only an explicit HTTP %s auth failure to login recovery', async (status, body) => {
        vi.stubGlobal('fetch', vi.fn().mockResolvedValue(buildResponse(body, { ok: false, status })));
        const mod = await loadModule();
        const result = await mod.runApiPipeline({ routeName: 'getResults' });
        expect(result).toMatchObject({ abort: true, reason: 'auth_redirect', error: { status } });
        expect(requestLoginRedirectMock).toHaveBeenCalledWith({ authenticationFailure: true });
        expect(requestSessionAccessPromptMock).not.toHaveBeenCalled();
        expect(showErrorToastMock).not.toHaveBeenCalled();
        expect(showAccessDeniedToastMock).not.toHaveBeenCalled();
    });

    test.each([
        [401, { error: 'Unauthorized' }],
        [403, { error: 'Session ended', auth_failure: true }],
    ])('leaves optional HTTP %s auth failure recovery to its caller', async (status, body) => {
        vi.stubGlobal('fetch', vi.fn().mockResolvedValue(buildResponse(body, { ok: false, status })));
        const mod = await loadModule();
        const result = await mod.runApiPipeline({ routeName: 'fetchContentTables', suppressAuthRedirect: true, suppressErrorToast: true });
        expect(result).toMatchObject({ abort: true, reason: 'auth_redirect', error: { status } });
        expect(requestLoginRedirectMock).not.toHaveBeenCalled();
        expect(requestSessionAccessPromptMock).not.toHaveBeenCalled();
        expect(showErrorToastMock).not.toHaveBeenCalled();
    });

    test('turns a 503 into a retryable typed error without exposing the raw response', async () => {
        document.documentElement.lang = 'en';
        vi.stubGlobal('fetch', vi.fn().mockResolvedValue(buildResponse(
            'upstream filterest-com-app-2 failed: private runtime detail',
            { ok: false, status: 503, statusText: 'Service Unavailable', contentType: 'text/plain' }
        )));
        const mod = await loadModule();

        await expect(mod.runApiPipeline({ routeName: 'datasetNames' })).rejects.toMatchObject({
            status: 503,
            isServiceUnavailable: true,
            isRetryable: true,
        });

        expect(shownNotices()).toEqual([{
            langKey: 'service_unavailable_notice',
            text: 'The service is temporarily under maintenance. Please retry shortly.',
            level: 'warning',
            duration: 7000,
        }]);
        expect(showErrorToastMock).not.toHaveBeenCalled();
        expect(showWarningToastMock).not.toHaveBeenCalled();
    });
    test.each([
        ['en', 'Another permission change is still being saved. Try again in a moment.'],
        ['fi', 'Toista oikeusmuutosta tallennetaan vielä. Yritä hetken kuluttua uudelleen.'],
        ['zh-CN', '另一个权限更改仍在保存中。请稍后再试。'],
        ['zh-TW', '另一項權限變更仍在儲存中。請稍後再試。'],
        ['zh-HK', '另一項權限更改仍在儲存中。請稍後再試。'],
        ['ch', '另一个权限更改仍在保存中。请稍后再试。'],
        ['yue', '另一項權限更改仲儲存緊。請稍後再試。'],
    ])('a policy wait refusal shows translated copy and keeps its key in %s', async (language, text) => {
        document.documentElement.lang = language;
        vi.stubGlobal('fetch', vi.fn(async () => buildResponse({
            error_lang_key: 'error_runtime_grant_policy_busy',
            error: 'Another permission change is still being saved. Try again in a moment.',
        }, { ok: false, status: 503 })));
        const mod = await loadModule();
        await expect(mod.runApiPipeline({ routeName: 'datasetNames' })).rejects.toMatchObject({
            status: 503, isRetryable: true,
            failureNotice: { langKey: 'error_runtime_grant_policy_busy' },
        });
        expect(shownNotices()).toMatchObject([{ langKey: 'error_runtime_grant_policy_busy', text, level: 'warning', duration: 7000 }]);
        expect(shownNotices()).toHaveLength(1);
        expect(showErrorToastMock).not.toHaveBeenCalled();
    });

    test('a quiet policy wait refusal carries its reason without a toast', async () => {
        vi.stubGlobal('fetch', vi.fn(async () => buildResponse({
            error_lang_key: 'error_runtime_grant_policy_busy',
        }, { ok: false, status: 503 })));
        const mod = await loadModule();
        await expect(mod.runApiPipeline({ routeName: 'datasetNames', suppressErrorToast: true })).rejects.toMatchObject({
            status: 503, failureNotice: { langKey: 'error_runtime_grant_policy_busy' },
        });
        expect(shownNotices()).toEqual([]);
    });

    test.each([400, 403, 429, 503])('quiet requests still fail for HTTP %s without error or warning toasts', async (status) => {
        localStorage.setItem('button_state', 'logout');
        vi.stubGlobal('fetch', vi.fn(async () => buildResponse({ error: 'Provider unavailable' }, { ok: false, status })));
        const mod = await loadModule();
        await expect(mod.runApiPipeline({ routeName: 'imageSourcePickerProviders', suppressErrorToast: true })).rejects.toThrow();
        expect(showToastMock).not.toHaveBeenCalled();
        expect(showErrorToastMock).not.toHaveBeenCalled();
        expect(showWarningToastMock).not.toHaveBeenCalled();
        expect(showAccessDeniedToastMock).not.toHaveBeenCalled();
        expect(requestLoginRedirectMock).not.toHaveBeenCalled();
    });

    test.each([
        [400, 'request_failed_notice', 'The request could not be completed. (400)', 'error'],
        [429, 'rate_limit_notice', 'Too many requests. Wait a moment and try again.', 'warning'],
        [500, 'server_error_notice', 'The service ran into an error. Please try again in a moment. (500)', 'error'],
        [503, 'service_unavailable_notice', 'The service is temporarily under maintenance. Please retry shortly.', 'warning'],
    ])('an ordinary HTTP %s gets one translated notice without route or server text', async (status, langKey, text, level) => {
        localStorage.setItem('button_state', 'logout');
        vi.stubGlobal('fetch', vi.fn(async () => buildResponse({ error: 'Provider unavailable' }, { ok: false, status })));
        const mod = await loadModule();
        await expect(mod.runApiPipeline({ routeName: 'imageSourcePickerProviders' })).rejects.toMatchObject({ status });
        expect(shownNotices()).toMatchObject([{ langKey, text, level }]);
        expect(text).not.toMatch(/imageSourcePickerProviders|Provider unavailable/);
        expect(showErrorToastMock).not.toHaveBeenCalled();
        expect(showWarningToastMock).not.toHaveBeenCalled();
    });

    test('the thrown error carries its notice, so a caller can show the same sentence', async () => {
        vi.stubGlobal('fetch', vi.fn(async () => buildResponse({ error: 'invalid coding agent request' }, { ok: false, status: 400 })));
        const mod = await loadModule();
        await expect(mod.runApiPipeline({ routeName: 'aiChatCodexQuery', suppressErrorToast: true }))
            .rejects.toMatchObject({ status: 400, failureNotice: { langKey: 'request_failed_notice', status: 400 } });
        expect(shownNotices()).toEqual([]);
    });

    test('a notice starts in the page language before runtime translations replace it', async () => {
        document.documentElement.lang = 'fi';
        vi.stubGlobal('fetch', vi.fn(async () => buildResponse('internal server error', {
            ok: false, status: 500, contentType: 'text/plain',
        })));
        const mod = await loadModule();
        await expect(mod.runApiPipeline({ routeName: 'getResults' })).rejects.toMatchObject({ status: 500 });
        expect(shownNotices()).toMatchObject([{
            langKey: 'server_error_notice',
            text: 'Palvelussa tapahtui virhe. Yritä hetken kuluttua uudelleen. (500)',
        }]);
        // The route and the server's text are technical detail for the console.
        expect(console.error.mock.calls.flat().join(' ')).toContain('getResults');
        expect(console.error.mock.calls.flat().join(' ')).toContain('internal server error');
    });

    test('a refusal that names its reason by language key shows that reason', async () => {
        vi.stubGlobal('fetch', vi.fn(async () => buildResponse({
            error_lang_key: 'error_table_creation_missing_primary_key',
            error_message: 'missing primary key',
        }, { ok: false, status: 400 })));
        const mod = await loadModule();
        await expect(mod.runApiPipeline({ routeName: 'getResults' })).rejects.toMatchObject({ status: 400 });
        expect(shownNotices()).toMatchObject([{ langKey: 'error_table_creation_missing_primary_key', level: 'error' }]);
        expect(shownNotices()[0].text).not.toContain('missing primary key');
    });

    test('marks every request so the global fetch monitor adds no second notice', async () => {
        const fetchMock = vi.fn(async () => buildResponse({ ok: true }));
        vi.stubGlobal('fetch', fetchMock);
        const mod = await loadModule();
        const { callerOwnsFailureNotice } = await import('../error_and_status_handling/error_monitor_handler_helpers.js');
        await mod.runApiPipeline({ routeName: 'getResults' });
        await mod.runApiPipeline({ routeName: 'getResults', suppressErrorToast: true });
        expect(fetchMock.mock.calls.map(([, options]) => callerOwnsFailureNotice(options))).toEqual([true, true]);
    });

    test('a request that never reaches the service gets the translated network notice', async () => {
        const failure = new TypeError('Failed to fetch https://localhost:8082/api/get-results');
        vi.stubGlobal('fetch', vi.fn(async () => { throw failure; }));
        const mod = await loadModule();
        await expect(mod.runApiPipeline({ routeName: 'getResults' })).rejects.toBe(failure);
        expect(shownNotices()).toEqual([{
            langKey: 'network_error_notice',
            text: 'The service could not be reached. Check your connection and try again.',
            level: 'error',
            duration: undefined,
        }]);
        expect(console.error.mock.calls.flat()).toContain(failure);
    });

    test('a new-row save whose connection is lost is sent once: the product never resends it (#194)', async () => {
        // A browser's own network stack may resend a request whose connection closed
        // without an answer (testing/browser/submission_resend_origin_probe.cjs). The
        // product sends one request per press of Add and leaves the resend to the person.
        const failure = new TypeError('Failed to fetch');
        const fetchMock = vi.fn(async (url) => {
            if (String(url).includes('/api/add-row-multipart')) throw failure;
            return buildResponse({ csrf_token: 'token' });
        });
        vi.stubGlobal('fetch', fetchMock);
        const mod = await loadModule();
        const form = new FormData();
        form.append('jsonPayload', '{}');
        form.append('submission_attempt_id', '6f0c1e52-6d0b-4d55-9a3e-2f3c5b8a7d11');
        await expect(mod.runApiPipeline({
            routeName: 'addRowMultipart', method: 'POST', bodyData: form, urlParams: '?dataset=tiketit',
        })).rejects.toBe(failure);
        const saves = fetchMock.mock.calls.filter(([url]) => String(url).includes('/api/add-row-multipart'));
        expect(saves).toHaveLength(1);
        expect(saves[0][1].method).toBe('POST');
        expect(saves[0][1].body).toBe(form);
    });

    test('a cancelled or quiet request that never reaches the service gets no notice', async () => {
        const controller = new AbortController();
        controller.abort();
        vi.stubGlobal('fetch', vi.fn(async () => { throw new DOMException('Cancelled', 'AbortError'); }));
        const mod = await loadModule();
        await expect(mod.runApiPipeline({ routeName: 'getResults', signal: controller.signal }))
            .rejects.toMatchObject({ name: 'AbortError' });
        vi.stubGlobal('fetch', vi.fn(async () => { throw new TypeError('Failed to fetch'); }));
        await expect(mod.runApiPipeline({ routeName: 'getResults', suppressErrorToast: true })).rejects.toThrow('Failed to fetch');
        expect(showToastMock).not.toHaveBeenCalled();
    });

    test.each([429, 503])('only ordinary HTTP %s refusals reach the printer and use the same group key', async (status) => {
        localStorage.setItem('button_state', 'logout');
        vi.stubGlobal('fetch', vi.fn(async () => buildResponse({ error: 'Busy' }, { ok: false, status })));
        const mod = await loadModule();
        await expect(mod.runApiPipeline({ routeName: 'imageSourcePickerProviders', suppressErrorToast: true })).rejects.toThrow();
        await expect(mod.runApiPipeline({ routeName: 'imageSourcePickerProviders' })).rejects.toThrow();
        await expect(mod.runApiPipeline({ routeName: 'datasetNames' })).rejects.toThrow();
        expect(showToastMock).toHaveBeenCalledTimes(2);
        const [first, second] = showToastMock.mock.calls;
        expect(first[0].groupKey).toEqual(expect.any(String));
        expect(second[0].groupKey).toBe(first[0].groupKey);
    });

    test.each([
        [401, { error: 'Unauthorized' }],
        [403, { error: 'Unauthorized', auth_failure: true }],
    ])('quiet error toasts do not suppress HTTP %s authentication redirects', async (status, body) => {
        vi.stubGlobal('fetch', vi.fn(async () => buildResponse(body, { ok: false, status })));
        const mod = await loadModule();
        const result = await mod.runApiPipeline({ routeName: 'imageSourcePickerProviders', suppressErrorToast: true });
        expect(result.abort).toBe(true);
        expect(requestLoginRedirectMock).toHaveBeenCalledOnce();
        expect(showErrorToastMock).not.toHaveBeenCalled();
    });

    test('quiet error toasts retain CSRF retry and request credentials', async () => {
        const responses = [
            buildResponse({ csrf_token: 'old-csrf' }),
            buildResponse({ error: 'missing CSRF token' }, { ok: false, status: 403 }),
            buildResponse({ csrf_token: 'new-csrf' }),
            buildResponse({ selection: { provider: 'pexels' } }),
        ];
        const fetchMock = vi.fn(async () => responses.shift());
        vi.stubGlobal('fetch', fetchMock);
        const mod = await loadModule();
        const result = await mod.runApiPipeline({
            routeName: 'imageSourcePickerResolve', method: 'POST',
            bodyData: { source_url: 'https://www.pexels.com/photo/example-123/' }, suppressErrorToast: true,
        });
        expect(result.parsedData.selection.provider).toBe('pexels');
        expect(fetchMock).toHaveBeenCalledTimes(4);
        expect(fetchMock.mock.calls[3][1]).toEqual(expect.objectContaining({
            credentials: 'include', headers: expect.objectContaining({ 'X-CSRF-Token': 'new-csrf' }),
        }));
        expect(showErrorToastMock).not.toHaveBeenCalled();
    });

});


test('passes opt-in AbortSignal to fetch and propagates cancellation', async () => {
    const controller = new AbortController();
    const fetchMock = vi.fn((_url, options) => new Promise((_resolve, reject) => {
        options.signal.addEventListener('abort', () => reject(new DOMException('Cancelled', 'AbortError')));
    }));
    vi.stubGlobal('fetch', fetchMock);
    const mod = await loadModule();
    const pending = mod.runApiPipeline({
        routeName: 'getIntelligentResultsStream', method: 'GET', stream: true,
        signal: controller.signal, suppressAuthRedirect: true, suppressErrorToast: true,
    });
    await vi.waitFor(() => expect(fetchMock).toHaveBeenCalled());
    expect(fetchMock.mock.calls[0][1].signal).toBe(controller.signal);
    controller.abort();
    await expect(pending).rejects.toMatchObject({ name: 'AbortError' });
});

test.each([401, 403])('expiry invalidates session-owned content even with auth redirect suppressed (HTTP %s)', async status => {
    const mod = await loadModule();
    const session = await import('../auth/session_generation_store.js');
    const clear = vi.fn();
    const unsubscribe = session.subscribeToSessionGeneration(clear);
    const generation = session.getSessionGeneration();
    vi.stubGlobal('fetch', vi.fn(async () => buildResponse({ auth_failure: true }, { ok: false, status })));
    const result = await mod.runApiPipeline({ routeName: 'frontPage', suppressAuthRedirect: true });
    expect(result.abort).toBe(true);
    expect(session.getSessionGeneration()).toBeGreaterThan(generation);
    expect(clear).toHaveBeenCalledExactlyOnceWith('expiry');
    unsubscribe();
});

test.each([401, 403])('expiry on a CSRF retry invalidates with redirects suppressed (HTTP %s)', async status => {
    const mod = await loadModule();
    const session = await import('../auth/session_generation_store.js');
    const generation = session.getSessionGeneration();
    const clear = vi.fn();
    const unsubscribe = session.subscribeToSessionGeneration(clear);
    const responses = [
        new Response(JSON.stringify({ csrf_token: 'old-token' })),
        new Response(JSON.stringify({ error: 'missing CSRF token' }), { status: 403 }),
        new Response(JSON.stringify({ csrf_token: 'fresh-token' })),
        new Response(JSON.stringify({ auth_failure: true }), { status }),
    ];
    const fetchMock = vi.fn(async () => responses.shift());
    vi.stubGlobal('fetch', fetchMock);
    try {
        const result = await mod.runApiPipeline({ routeName: 'updateRow', method: 'POST',
            bodyData: { id: 7 }, suppressAuthRedirect: true });
        expect(fetchMock).toHaveBeenCalledTimes(4);
        expect(fetchMock.mock.calls[3][1].headers['X-CSRF-Token']).toBe('fresh-token');
        expect(result).toMatchObject({ abort: true, reason: 'auth_redirect' });
        expect(session.getSessionGeneration()).toBe(generation + 1);
        expect(clear).toHaveBeenCalledExactlyOnceWith('expiry');
        expect(requestLoginRedirectMock).not.toHaveBeenCalled();
    } finally {
        unsubscribe();
    }
});

test('sign-out invalidates synchronously before a pending CSRF bootstrap or network response', async () => {
    const mod = await loadModule();
    const session = await import('../auth/session_generation_store.js');
    const generation = session.getSessionGeneration();
    let finishToken;
    vi.stubGlobal('fetch', vi.fn(() => new Promise(resolve => { finishToken = resolve; })));
    const pending = mod.runApiPipeline({ routeName: 'logout', method: 'POST' });
    expect(session.getSessionGeneration()).toBeGreaterThan(generation);
    await vi.waitFor(() => expect(finishToken).toBeTypeOf('function'));
    finishToken(buildResponse({ csrf_token: null }));
    await vi.waitFor(() => expect(fetch).toHaveBeenCalledTimes(2));
    finishToken(buildResponse({ success: true }));
    await pending;
});

test.each([{}, { user_id: 1 }, { user_id: '42' }, { user_id: 2.5 }])(
    'an existing profile confirms only an integer signed-in identity: %j', async profile => {
        const mod = await loadModule();
        const session = await import('../auth/session_generation_store.js');
        session.invalidateSessionGeneration({ reason: 'bootstrap', revalidate: false });
        const fetch = vi.fn(async () => buildResponse(profile));
        vi.stubGlobal('fetch', fetch);
        await mod.runApiPipeline({ routeName: 'fetchUserProfile' });
        expect(session.getVerifiedSessionIdentity()).toBeNull();
        expect(fetch).toHaveBeenCalledTimes(1);
    },
);

test('an existing profile cannot turn an auth-modes-confirmed guest into a signed-in viewer', async () => {
    const mod = await loadModule();
    const session = await import('../auth/session_generation_store.js');
    session.invalidateSessionGeneration({ reason: 'bootstrap', revalidate: false });
    const generation = session.getSessionGeneration();
    session.acceptSessionIdentity(1, generation);
    const fetch = vi.fn(async () => buildResponse({ user_id: 42 }));
    vi.stubGlobal('fetch', fetch);
    await mod.runApiPipeline({ routeName: 'fetchUserProfile' });
    expect(session.getVerifiedSessionIdentity()).toBe(1);
    expect(session.getSessionGeneration()).toBe(generation);
    expect(fetch).toHaveBeenCalledTimes(1);
});

test.each(['session-change', 'abort'])('profile parsing cannot confirm identity after %s', async reason => {
    const mod = await loadModule();
    const session = await import('../auth/session_generation_store.js');
    session.invalidateSessionGeneration({ reason: 'bootstrap', revalidate: false });
    const controller = new AbortController();
    let finishProfile;
    const response = buildResponse({});
    response.json = () => new Promise(resolve => { finishProfile = resolve; });
    vi.stubGlobal('fetch', vi.fn(async () => response));
    const pending = mod.runApiPipeline({ routeName: 'fetchUserProfile', signal: controller.signal });
    await vi.waitFor(() => expect(finishProfile).toBeTypeOf('function'));
    if (reason === 'session-change') session.invalidateSessionGeneration({ reason: 'logout' });
    else controller.abort();
    finishProfile({ user_id: 42 });
    await pending;
    expect(session.getVerifiedSessionIdentity()).toBeNull();
    expect(fetch).toHaveBeenCalledTimes(1);
});
