// @vitest-environment jsdom
// Checks the field selector's complete disclosure and the effective fields it applies.
// Uses the normal public layout controller and field-set editor with controlled API replies.
import { afterEach, beforeEach, expect, test, vi } from 'vitest';

const api = vi.hoisted(() => ({ layout: vi.fn(), fields: vi.fn() }));
vi.mock('../../endpoints/endpoint_router.js', () => ({ endpoint_router: api.layout }));
vi.mock('../../endpoints/stable_endpoint_router.js', async importOriginal =>
    ({ ...await importOriginal(), getViewFieldSets: api.fields }));
vi.mock('../../lang/translation_handler.js', () => ({ getTranslationForKey: () => '' }));
// Session end behavior has its own integration tests. Keep these cases focused
// on the field selector and simulate real invalidations explicitly.
vi.mock('../../auth/session_end_reset.js', () => ({ noteAuthModesAnswer: vi.fn() }));

let preferences;
let buildSelector;
let rows;
let listeners;

beforeEach(async () => {
    vi.resetModules();
    vi.stubGlobal('BroadcastChannel', undefined);
    listeners = vi.spyOn(window, 'addEventListener');
    document.body.replaceChildren();
    localStorage.clear();
    api.layout.mockReset();
    api.fields.mockReset();
    preferences = await import('../filterbar_preferences_controller.js');
    ({ buildColumnViewPresetSelector: buildSelector } = await import('./column_view_preset_builder.js'));
    rows = [];
});
afterEach(() => {
    rows.forEach(row => row.destroy());
    for (const [type, listener, options] of listeners.mock.calls) window.removeEventListener(type, listener, options);
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
});

function mount(dataset, view = 'table') {
    const row = buildSelector(dataset, ['name', 'note'], view);
    rows.push(row);
    document.body.append(row);
    return row;
}

function fieldSet(role, visible) {
    return { can_edit_site_default: role === 'admin', can_edit_personal: role !== 'guest',
        effective_scope: role === 'guest' ? 'site' : 'personal',
        available_columns: ['name', 'note'], visible_columns: [visible], field_sets: [] };
}

test.each([
    ['guest', true, true], ['user', true, true], ['admin', true, false],
    ['guest', undefined, false], ['user', false, false], ['admin', false, false],
])('%s with admin-only policy %s keeps effective fields when opening two datasets', async (role, policy, hidden) => {
    if (role !== 'guest') localStorage.setItem('button_state', 'logout');
    const layout = { section_order: ['field_sets'], field_selector_admin_only: policy };
    api.layout.mockImplementation(async name => name === 'getFilterbarSectionLayout' ? layout : {});
    api.fields.mockResolvedValueOnce(fieldSet(role, 'name')).mockResolvedValueOnce(fieldSet(role, 'note'));

    const first = mount('travel');
    expect(first.hidden).toBe(true);
    await vi.waitFor(() => expect(localStorage.getItem('travel_table_hide_columns')).toBe('{"note":true}'));
    expect(first.hidden).toBe(true); // Field data can finish before the shared policy.
    await preferences.loadFilterbarPreferences();
    expect(first.hidden).toBe(hidden);
    expect(first.querySelector('[data-testid="field-set-site-default-mode"]').hidden).toBe(role !== 'admin');

    const next = mount('hotels', 'card');
    if (policy === true) expect(next.hidden).toBe(true); // No role from the previous selector.
    await vi.waitFor(() => expect(localStorage.getItem('hotels_card_hide_columns')).toBe('{"name":true}'));
    expect(next.hidden).toBe(hidden);
    expect(api.fields.mock.calls).toEqual([['travel', 'table'], ['hotels', 'card']]);
});

test.each([[true, true], [false, false]])('field-set failure with policy %s leaves the expected local picker', async (policy, hidden) => {
    api.layout.mockResolvedValue({ field_selector_admin_only: policy });
    api.fields.mockRejectedValue(new Error('field sets unavailable'));
    const warning = vi.spyOn(console, 'warn').mockImplementation(() => {});
    const row = mount('travel');
    await preferences.loadFilterbarPreferences();
    await vi.waitFor(() => expect(warning).toHaveBeenCalledWith(expect.stringContaining('load failed'), expect.any(Error)));
    expect(row.hidden).toBe(hidden);
    expect(row.querySelector('[data-testid="field-set-site-default-mode"]').hidden).toBe(true);
});

test('a failed first layout read keeps the selector hidden while the server fields still apply', async () => {
    api.fields.mockResolvedValue(fieldSet('user', 'note'));
    api.layout.mockRejectedValueOnce(new Error('layout unavailable'));
    const row = mount('travel');
    await expect(preferences.loadFilterbarPreferences()).rejects.toThrow('layout unavailable');
    await vi.waitFor(() => expect(localStorage.getItem('travel_table_hide_columns')).toBe('{"name":true}'));
    expect(row.hidden).toBe(true);
    api.layout.mockResolvedValue({}); // Legacy layout without the setting.
    await preferences.loadFilterbarPreferences();
    expect(row.hidden).toBe(false);
});

// The session service re-verifies the viewer on focus through these two reads.
const viewer = { id: 7, layout: null, layoutFails: false, authFails: 0 };
function signedInLayout(layout) {
    localStorage.setItem('button_state', 'logout');
    Object.assign(viewer, { id: 7, layout, layoutFails: false, authFails: 0 });
    api.layout.mockImplementation(async name => {
        if (name === 'getFilterbarSectionLayout' && viewer.layoutFails) throw new Error('layout unavailable');
        if (name === 'fetchAuthModes' && viewer.authFails > 0) {
            viewer.authFails -= 1;
            throw new Error('auth modes unavailable');
        }
        return ({
            getFilterbarSectionLayout: viewer.layout,
            fetchAuthModes: { needs_button: 'logout' },
            fetchUserProfile: { user_id: viewer.id },
        })[name] ?? {};
    });
}
const profileReads = () => api.layout.mock.calls.filter(([name]) => name === 'fetchUserProfile').length;
const settle = () => new Promise(resolve => setTimeout(resolve, 0));
async function blurAndFocus() {
    const verified = profileReads();
    window.dispatchEvent(new Event('blur'));
    window.dispatchEvent(new Event('focus'));
    await vi.waitFor(() => expect(profileReads()).toBe(verified + 1));
    await settle();
}

test.each([true, false])('an administrator keeps the selector through window blur and focus (admin only: %s)', async policy => {
    signedInLayout({ section_order: ['field_sets'], field_selector_admin_only: policy });
    api.fields.mockResolvedValue(fieldSet('admin', 'name'));
    const row = mount('travel');
    await preferences.loadFilterbarPreferences();
    await vi.waitFor(() => expect(row.hidden).toBe(false));
    const changes = [];
    new MutationObserver(records => changes.push(...records.map(record => record.oldValue)))
        .observe(row, { attributes: true, attributeFilter: ['hidden'], attributeOldValue: true });

    window.dispatchEvent(new Event('blur'));
    expect(row.hidden).toBe(false);
    expect(row.querySelector('.column-preset-content').inert).toBe(true);
    window.dispatchEvent(new Event('focus'));
    expect(row.hidden).toBe(false);
    // After the focus refresh the server is asked again; the section stays meanwhile.
    await vi.waitFor(() => expect(api.fields).toHaveBeenCalledTimes(2));
    await settle();
    expect(row.hidden).toBe(false);
    expect(row.querySelector('.column-preset-content').inert).toBe(false);
    await blurAndFocus();
    await vi.waitFor(() => expect(api.fields).toHaveBeenCalledTimes(3));
    await settle();
    expect(row.hidden).toBe(false);
    expect(row.querySelector('[data-testid="field-set-site-default-mode"]').hidden).toBe(false);
    expect(changes).toEqual([]);
});

test.each([
    ['another account and the server answers for an ordinary account', 8, fieldSet('user', 'name'), false],
    ['another account and the field request fails', 8, new Error('fields unavailable'), false],
    ['another account and the layout refresh and field request fail', 8, new Error('fields unavailable'), true],
    ['the same account after it lost its administrator rights', 7, fieldSet('user', 'name'), false],
])('the focus check hides the selector for %s', async (_case, nextViewer, answer, layoutFails) => {
    // A session cookie or permission can change before this tab is notified.
    signedInLayout({ section_order: ['field_sets'], field_selector_admin_only: true });
    api.fields.mockResolvedValue(fieldSet('admin', 'name'));
    vi.spyOn(console, 'warn').mockImplementation(() => {});
    const row = mount('travel');
    await preferences.loadFilterbarPreferences();
    await blurAndFocus(); // The administrator is now the verified viewer of this answer.
    await vi.waitFor(() => expect(api.fields).toHaveBeenCalledTimes(2));
    await settle();
    expect(row.hidden).toBe(false);
    viewer.id = nextViewer;
    viewer.layoutFails = layoutFails; // A failed layout refresh must not keep the section either.
    if (answer instanceof Error) api.fields.mockRejectedValue(answer);
    else api.fields.mockResolvedValue(answer);
    await blurAndFocus();
    if (nextViewer !== 7) expect(row.hidden).toBe(true); // Another verified account: at once.
    await vi.waitFor(() => expect(row.hidden).toBe(true));
    expect(row.querySelector('[data-testid="field-set-site-default-mode"]').hidden).toBe(true);
    await settle();
    expect(row.hidden).toBe(true);
});

test('an unknown viewer whose server check fails does not keep the selector', async () => {
    signedInLayout({ section_order: ['field_sets'], field_selector_admin_only: true });
    api.fields.mockResolvedValueOnce(fieldSet('admin', 'name')).mockRejectedValue(new Error('fields unavailable'));
    vi.spyOn(console, 'warn').mockImplementation(() => {});
    const row = mount('travel');
    await preferences.loadFilterbarPreferences();
    await vi.waitFor(() => expect(row.hidden).toBe(false));
    await blurAndFocus();
    await vi.waitFor(() => expect(row.hidden).toBe(true));
});

test('an answer that arrives after another account was verified grants it nothing', async () => {
    // The administrator's delayed first answer may not belong to the
    // ordinary account the session service verified while it was pending.
    signedInLayout({ section_order: ['field_sets'], field_selector_admin_only: true });
    let finishAdmin;
    api.fields.mockImplementationOnce(() => new Promise(resolve => { finishAdmin = resolve; }))
        .mockResolvedValue(fieldSet('user', 'name'));
    const row = mount('travel');
    await preferences.loadFilterbarPreferences();
    viewer.id = 8;
    const { revalidateSessionIdentity } = await import('../../auth/session_generation_store.js');
    await revalidateSessionIdentity({ requireIdentity: true });
    finishAdmin(fieldSet('admin', 'name'));
    // The delayed administrator answer is discarded at once and the server is asked again
    // for the verified account; nothing is shown while that answer is pending or after it.
    await vi.waitFor(() => expect(api.fields).toHaveBeenCalledTimes(2));
    expect(row.hidden).toBe(true);
    await settle();
    expect(row.hidden).toBe(true);
    await blurAndFocus();
    await settle();
    expect(row.hidden).toBe(true);
});

test('an administrator verified while the first answer is pending still gets the selector', async () => {
    // The re-ask after an identity change must not hide a real administrator for good.
    signedInLayout({ section_order: ['field_sets'], field_selector_admin_only: true });
    let finishFirst;
    api.fields.mockImplementationOnce(() => new Promise(resolve => { finishFirst = resolve; }))
        .mockResolvedValue(fieldSet('admin', 'name'));
    const { revalidateSessionIdentity, getVerifiedSessionIdentity } = await import('../../auth/session_generation_store.js');
    const row = mount('travel');
    await preferences.loadFilterbarPreferences();
    const before = getVerifiedSessionIdentity();
    await revalidateSessionIdentity({ requireIdentity: true });
    finishFirst(fieldSet('admin', 'name'));
    await vi.waitFor(() => expect(row.hidden).toBe(false));
    // When the viewer became known only after asking, the server was asked again for it.
    expect(api.fields).toHaveBeenCalledTimes(before === getVerifiedSessionIdentity() ? 1 : 2);
});

test('an unverified answer is replaced by the answer for the viewer verified afterwards', async () => {
    // The answer came before any viewer was verified, and the account the
    // session service then verifies is an ordinary one: its own answer replaces the old one.
    signedInLayout({ section_order: ['field_sets'], field_selector_admin_only: true });
    api.fields.mockResolvedValueOnce(fieldSet('admin', 'name')).mockResolvedValue(fieldSet('user', 'name'));
    const row = mount('travel');
    await preferences.loadFilterbarPreferences();
    await vi.waitFor(() => expect(row.hidden).toBe(false));
    viewer.id = 8;
    const { revalidateSessionIdentity } = await import('../../auth/session_generation_store.js');
    await revalidateSessionIdentity({ requireIdentity: true });
    await vi.waitFor(() => expect(api.fields).toHaveBeenCalledTimes(2));
    await vi.waitFor(() => expect(row.hidden).toBe(true));
    await blurAndFocus();
    await settle();
    expect(row.hidden).toBe(true);
});

test('an interrupted first answer or a failed check is asked for again on a later focus', async () => {
    signedInLayout({ section_order: ['field_sets'], field_selector_admin_only: true });
    let finishFirst;
    api.fields.mockImplementationOnce(() => new Promise(resolve => { finishFirst = resolve; }))
        .mockResolvedValue(fieldSet('admin', 'name'));
    vi.spyOn(console, 'warn').mockImplementation(() => {});
    const row = mount('travel');
    await preferences.loadFilterbarPreferences();
    await blurAndFocus();
    finishFirst(fieldSet('admin', 'name')); // Answered for an ended generation: discarded.
    await vi.waitFor(() => expect(row.hidden).toBe(false));
    // A failed identity check hides it; the next healthy focus asks again.
    viewer.authFails = 1;
    window.dispatchEvent(new Event('blur'));
    window.dispatchEvent(new Event('focus'));
    await vi.waitFor(() => expect(row.hidden).toBe(true));
    const reads = api.fields.mock.calls.length;
    await blurAndFocus();
    await vi.waitFor(() => expect(api.fields.mock.calls.length).toBeGreaterThan(reads));
    await vi.waitFor(() => expect(row.hidden).toBe(false));
});

test('a sign-in in another tab hides the selector at once, and a later focus does not restore it', async () => {
    signedInLayout({ section_order: ['field_sets'], field_selector_admin_only: true });
    let finishUser;
    api.fields.mockResolvedValueOnce(fieldSet('admin', 'name'))
        .mockImplementation(() => new Promise(resolve => { finishUser = resolve; }));
    const row = mount('travel');
    await preferences.loadFilterbarPreferences();
    await vi.waitFor(() => expect(row.hidden).toBe(false));
    // The other tab's mandatory privacy notice (auth_broadcast.js, storage path).
    window.dispatchEvent(new StorageEvent('storage', { key: 'easelect:auth-broadcast',
        newValue: JSON.stringify({ type: 'session-invalidated', detail: {}, tabId: 'other-tab', eventId: 'other-tab:1' }) }));
    await vi.waitFor(() => expect(row.hidden).toBe(true));
    window.dispatchEvent(new Event('blur'));
    window.dispatchEvent(new Event('focus'));
    expect(row.hidden).toBe(true);
    await vi.waitFor(() => expect(api.fields).toHaveBeenCalledTimes(2));
    expect(row.hidden).toBe(true); // Still hidden while the new account's answer is pending.
    finishUser(fieldSet('user', 'name'));
    await settle();
    expect(row.hidden).toBe(true);
});

test('an old administrator response cannot reveal the selector after a session change', async () => {
    api.layout.mockResolvedValue({ field_selector_admin_only: true });
    let finishAdmin;
    api.fields.mockImplementationOnce(() => new Promise(resolve => { finishAdmin = resolve; }));
    const row = mount('travel');
    await preferences.loadFilterbarPreferences();
    const { invalidateSessionGeneration } = await import('../../auth/session_generation_store.js');
    invalidateSessionGeneration({ revalidate: false });
    api.fields.mockResolvedValueOnce(fieldSet('user', 'note'));
    await preferences.loadFilterbarPreferences();
    await vi.waitFor(() => expect(localStorage.getItem('travel_table_hide_columns')).toBe('{"name":true}'));
    finishAdmin(fieldSet('admin', 'name'));
    await Promise.resolve();
    expect(row.hidden).toBe(true);
    expect(row.querySelector('[data-testid="field-set-site-default-mode"]').hidden).toBe(true);
    expect(localStorage.getItem('travel_table_hide_columns')).toBe('{"name":true}');
});
