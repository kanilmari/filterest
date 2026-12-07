// auth_mode_handler.test.js
// Verifies frontend auth mode loading, permission caching, and button-state reads.
// Bridges auth endpoints, local/session storage, and route-permission exports under test control.
// Exists to keep login/logout mode wiring stable across startup flows.
// @vitest-environment jsdom

import { describe, test, expect, beforeEach, vi } from 'vitest';

const fetchAuthModesMock = vi.fn();
const fetchUserPermissionsMock = vi.fn();
const hasRoutePermissionMock = vi.fn();
const synchronizeThemePreferenceForAuthStateMock = vi.fn();

async function loadModule() {
  vi.resetModules();
  vi.doMock('../endpoints/stable_endpoint_router.js', () => ({
    fetchAuthModes: fetchAuthModesMock,
    fetchUserPermissions: fetchUserPermissionsMock,
  }));
  vi.doMock('../route_permission_checker.js', () => ({
    hasRoutePermission: hasRoutePermissionMock,
  }));
  vi.doMock('../theme.js', () => ({
    synchronizeThemePreferenceForAuthState: synchronizeThemePreferenceForAuthStateMock,
  }));
  return import('./auth_mode_handler.js');
}

describe('auth_mode_handler', () => {
  beforeEach(() => {
    localStorage.clear();
    sessionStorage.clear();
    fetchAuthModesMock.mockReset();
    fetchUserPermissionsMock.mockReset();
    hasRoutePermissionMock.mockReset();
    synchronizeThemePreferenceForAuthStateMock.mockReset();
    synchronizeThemePreferenceForAuthStateMock.mockResolvedValue('system');
    vi.restoreAllMocks();
  });

  test('announces fresh Home policy for both transitions before theme and permission work', async () => {
    const { HOME_AVAILABILITY_CHANGED_EVENT } = await import('../front_page/front_page_availability.js');
    const snapshots = [];
    const listener = event => { if (event.detail?.confirmed === false) return; snapshots.push({
      enabled: localStorage.getItem('separate_front_page'),
      mode: localStorage.getItem('button_state'),
      browse: localStorage.getItem('login_required_for_browse'),
    }); };
    window.addEventListener(HOME_AVAILABILITY_CHANGED_EVENT, listener);
    const mod = await loadModule();
    // A failed later theme request must not leave the mounted Home link stale.
    synchronizeThemePreferenceForAuthStateMock.mockRejectedValue(new Error('theme unavailable'));
    const warning = vi.spyOn(console, 'warn').mockImplementation(() => {});
    try {
      for (const enabled of [true, false, true]) {
        fetchAuthModesMock.mockResolvedValue({ needs_button: 'logout', separate_front_page: enabled,
          login_required_for_browse: true });
        await mod.setAuthModes();
      }
      expect(snapshots).toEqual([true, false, true].map(enabled => ({
        enabled: String(enabled), mode: 'logout', browse: 'true',
      })));
    } finally {
      window.removeEventListener(HOME_AVAILABILITY_CHANGED_EVENT, listener);
      warning.mockRestore();
    }
  });

  test('invalidates the session generation before awaiting delayed auth modes', async () => {
    const mod = await loadModule();
    const session = await import('../auth/session_generation_store.js');
    const generation = session.getSessionGeneration();
    let finishModes;
    fetchAuthModesMock.mockReturnValueOnce(new Promise(resolve => { finishModes = resolve; }));
    const pending = mod.setAuthModes();
    expect(session.getSessionGeneration()).toBeGreaterThan(generation);
    finishModes({ needs_button: 'login' });
    await pending;
  });

  test('only server responses establish the preference owner, including guest and failed verification', async () => {
    const mod = await loadModule();
    const session = await import('../auth/session_generation_store.js');
    const { runApiPipeline } = await import('../pipeline/api_pipeline.js');
    const profileResponse = () => new Response(JSON.stringify({ user_id: 42 }), {
      headers: { 'Content-Type': 'application/json' },
    });
    const fetch = vi.spyOn(globalThis, 'fetch').mockImplementation(async () => profileResponse());
    localStorage.setItem('user_id', '999');
    fetchAuthModesMock.mockResolvedValue({ needs_button: 'logout' });
    await mod.setAuthModes();
    expect(fetch).not.toHaveBeenCalled();
    expect(session.getVerifiedSessionIdentity()).toBeNull();
    // Another startup feature requests the profile; boot itself issues no read.
    await runApiPipeline({ routeName: 'fetchUserProfile' });
    expect(fetch).toHaveBeenCalledTimes(1);
    expect(session.getVerifiedSessionIdentity()).toBe(42);
    await mod.setAuthModes();
    fetch.mockRejectedValueOnce(new TypeError('unavailable'));
    await expect(runApiPipeline({ routeName: 'fetchUserProfile', suppressErrorToast: true })).rejects.toThrow('unavailable');
    expect(session.getVerifiedSessionIdentity()).toBeNull();
    fetchAuthModesMock.mockResolvedValue({ needs_button: 'login' });
    await mod.setAuthModes();
    expect(session.getVerifiedSessionIdentity()).toBe(1);
  });

  test('a superseded profile response cannot establish the previous account identity', async () => {
    const mod = await loadModule();
    const session = await import('../auth/session_generation_store.js');
    const { runApiPipeline } = await import('../pipeline/api_pipeline.js');
    fetchAuthModesMock.mockResolvedValue({ needs_button: 'logout' });
    await mod.setAuthModes();
    synchronizeThemePreferenceForAuthStateMock.mockClear();
    let finishProfile;
    vi.spyOn(globalThis, 'fetch').mockImplementationOnce(() => new Promise(resolve => { finishProfile = resolve; }));
    const pending = runApiPipeline({ routeName: 'fetchUserProfile' });
    await vi.waitFor(() => expect(finishProfile).toBeTypeOf('function'));
    session.invalidateSessionGeneration({ reason: 'logout' });
    finishProfile(new Response(JSON.stringify({ user_id: 42 }), { headers: { 'Content-Type': 'application/json' } }));
    await pending;
    expect(session.getVerifiedSessionIdentity()).toBeNull();
    expect(synchronizeThemePreferenceForAuthStateMock).not.toHaveBeenCalled();
  });

  test('stores logout state, registration flag, and user permissions for logged-in users', async () => {
    fetchAuthModesMock.mockResolvedValue({
      needs_button: 'logout',
      registration_enabled: true,
      login_required_for_browse: true,
      show_login_button: false,
      only_admin_can_login: true,
    });
    fetchUserPermissionsMock.mockResolvedValue({ endpoints: ['/ui/view/table', '/ui/admin/permissions'] });
    const mod = await loadModule();

    await mod.setAuthModes();

    expect(fetchAuthModesMock).toHaveBeenCalledWith();
    expect(fetchUserPermissionsMock).toHaveBeenCalledWith();
    expect(synchronizeThemePreferenceForAuthStateMock).toHaveBeenCalledWith(true);
    expect(localStorage.getItem('button_state')).toBe('logout');
    expect(localStorage.getItem('registration_enabled')).toBe('true');
    expect(localStorage.getItem('login_required_for_browse')).toBe('true');
    expect(localStorage.getItem('show_login_button')).toBe('false');
    expect(localStorage.getItem('only_admin_can_login')).toBe('true');
    expect(sessionStorage.getItem('user_permissions')).toBe(
      JSON.stringify(['/ui/view/table', '/ui/admin/permissions'])
    );
  });

  test('clears cached permissions when an older bootstrap lacks guest grants', async () => {
    sessionStorage.setItem('user_permissions', JSON.stringify(['/ui/view/table']));
    localStorage.setItem('login_required_for_browse', 'true');
    localStorage.setItem('show_login_button', 'false');
    localStorage.setItem('only_admin_can_login', 'true');
    fetchAuthModesMock.mockResolvedValue({ needs_button: 'login', registration_enabled: false });
    const mod = await loadModule();

    await mod.setAuthModes();

    expect(localStorage.getItem('button_state')).toBe('login');
    expect(localStorage.getItem('registration_enabled')).toBe('false');
    expect(localStorage.getItem('login_required_for_browse')).toBe(null);
    expect(localStorage.getItem('show_login_button')).toBe('true');
    expect(localStorage.getItem('only_admin_can_login')).toBe('false');
    expect(sessionStorage.getItem('user_permissions')).toBe(null);
    expect(synchronizeThemePreferenceForAuthStateMock).toHaveBeenCalledWith(false);
  });

  test('guest, sign-in and sign-out replace their route sets without merging', async () => {
    const mod = await loadModule();
    fetchAuthModesMock.mockResolvedValue({ needs_button: 'login', guest_ui_endpoints: ['/ui/article/section/details'] });
    await mod.setAuthModes();
    expect(JSON.parse(sessionStorage.getItem('user_permissions'))).toEqual(['/ui/article/section/details']);
    fetchAuthModesMock.mockResolvedValue({ needs_button: 'logout', guest_ui_endpoints: ['/ui/article/section/details'] });
    fetchUserPermissionsMock.mockResolvedValue({ endpoints: ['/ui/article/section/attachments'] });
    await mod.setAuthModes();
    expect(JSON.parse(sessionStorage.getItem('user_permissions'))).toEqual(['/ui/article/section/attachments']);
    fetchAuthModesMock.mockResolvedValue({ needs_button: 'login', guest_ui_endpoints: ['/ui/article/section/details'] });
    await mod.setAuthModes();
    expect(JSON.parse(sessionStorage.getItem('user_permissions'))).toEqual(['/ui/article/section/details']);
    expect(fetchUserPermissionsMock).toHaveBeenCalledTimes(1);
  });

  test.each(['guest', 'user'])('discards a delayed %s response after a newer bootstrap', async identity => {
    const mod = await loadModule();
    let finish;
    if (identity === 'guest') {
      fetchAuthModesMock.mockReturnValueOnce(new Promise(resolve => { finish = resolve; }));
    } else {
      fetchAuthModesMock.mockResolvedValueOnce({ needs_button: 'logout' });
      fetchUserPermissionsMock.mockReturnValueOnce(new Promise(resolve => { finish = resolve; }));
    }
    const pending = mod.setAuthModes();
    await vi.waitFor(() => expect(identity === 'guest' ? fetchAuthModesMock : fetchUserPermissionsMock).toHaveBeenCalled());
    fetchAuthModesMock.mockResolvedValueOnce({ needs_button: 'login', guest_ui_endpoints: ['/ui/current'] });
    await mod.setAuthModes();
    finish(identity === 'guest' ? { needs_button: 'login', guest_ui_endpoints: ['/ui/stale'] } : { endpoints: ['/ui/stale'] });
    await pending;
    expect(JSON.parse(sessionStorage.getItem('user_permissions'))).toEqual(['/ui/current']);
    expect(localStorage.getItem('button_state')).toBe('login');
  });

  test('session invalidation clears grants and rejects an in-flight bootstrap', async () => {
    const mod = await loadModule();
    const session = await import('../auth/session_generation_store.js');
    fetchAuthModesMock.mockResolvedValueOnce({ needs_button: 'login', guest_ui_endpoints: ['/ui/old'] });
    await mod.setAuthModes();
    let finish;
    fetchAuthModesMock.mockReturnValueOnce(new Promise(resolve => { finish = resolve; }));
    const pending = mod.setAuthModes();
    expect(sessionStorage.getItem('user_permissions')).toBeNull();
    session.invalidateSessionGeneration({ reason: 'logout' });
    finish({ needs_button: 'login', guest_ui_endpoints: ['/ui/stale'] });
    await pending;
    expect(sessionStorage.getItem('user_permissions')).toBeNull();
  });

  test('stores the two Home presentation fields and resets stale values from an older server', async () => {
    fetchAuthModesMock.mockResolvedValue({ needs_button: 'login', separate_front_page: true, display_index_html_at_startup: true,
      front_page_button_site_name: 'Configured site' });
    const mod = await loadModule();
    await mod.setAuthModes();
    expect(localStorage.getItem('separate_front_page')).toBe('true');
    const customRoot = await import('../front_page/custom_root_navigation.js');
    expect(customRoot.isCustomRootEnabled()).toBe(true);
    expect(localStorage.getItem('front_page_button_site_name')).toBe('Configured site');
    fetchAuthModesMock.mockResolvedValue({ needs_button: 'login' });
    await mod.setAuthModes();
    expect(localStorage.getItem('separate_front_page')).toBe('false');
    expect(customRoot.isCustomRootEnabled()).toBe(false);
    expect(localStorage.getItem('front_page_button_site_name')).toBe('');
  });

  test('removes cached permissions when permission fetch is malformed', async () => {
    sessionStorage.setItem('user_permissions', JSON.stringify(['/ui/view/table']));
    fetchAuthModesMock.mockResolvedValue({ needs_button: 'logout' });
    fetchUserPermissionsMock.mockResolvedValue({ endpoints: 'not-an-array' });
    const warnSpy = vi.spyOn(console, 'warn').mockImplementation(() => {});
    const mod = await loadModule();

    await mod.setAuthModes();

    expect(sessionStorage.getItem('user_permissions')).toBe(null);
    expect(warnSpy).toHaveBeenCalled();
  });

  test.each(['reader-failure', 'reader-malformed', 'guest-missing', 'guest-malformed', 'reader', 'guest'])(
    'signals verified permission refresh only for a complete snapshot: %s', async scenario => {
      const guest = scenario.startsWith('guest');
      fetchAuthModesMock.mockResolvedValue({ needs_button: guest ? 'login' : 'logout',
        ...(scenario === 'guest' ? { guest_ui_endpoints: [] } : {}),
        ...(scenario === 'guest-malformed' ? { guest_ui_endpoints: ['/api/invalid'] } : {}),
      });
      if (scenario === 'reader-failure') fetchUserPermissionsMock.mockRejectedValue(new Error('offline'));
      else fetchUserPermissionsMock.mockResolvedValue({ endpoints: scenario === 'reader-malformed' ? [null] : [] });
      vi.spyOn(console, 'warn').mockImplementation(() => {});
      const refreshed = vi.fn(); window.addEventListener('routePermissionsRefreshed', refreshed);
      try {
        const mod = await loadModule(); await mod.setAuthModes();
        expect(refreshed).toHaveBeenCalledTimes(['reader', 'guest'].includes(scenario) ? 1 : 0);
      } finally { window.removeEventListener('routePermissionsRefreshed', refreshed); }
    },
  );

  test('warns when needs_button is missing or invalid', async () => {
    fetchAuthModesMock.mockResolvedValue({ needs_button: null });
    const warnSpy = vi.spyOn(console, 'warn').mockImplementation(() => {});
    const mod = await loadModule();

    await mod.setAuthModes();

    expect(localStorage.getItem('button_state')).toBe(null);
    expect(warnSpy).toHaveBeenCalled();
  });

  test('re-exports hasRoutePermission from route_permission_checker', async () => {
    hasRoutePermissionMock.mockReturnValue(true);
    const mod = await loadModule();

    expect(mod.hasRoutePermission('/ui/view/table')).toBe(true);
    expect(hasRoutePermissionMock).toHaveBeenCalledWith('/ui/view/table');
  });

  test('getButtonState returns the cached value or throws when absent', async () => {
    const mod = await loadModule();
    localStorage.setItem('button_state', 'logout');
    expect(mod.getButtonState()).toBe('logout');

    localStorage.removeItem('button_state');
    expect(() => mod.getButtonState()).toThrow('button_state not found in localStorage');
  });

  // K114: a session that ended while the reader was away leaves no more behind than sign-out.
  describe('session ended since the last visit', () => {
    const DAY = 24 * 60 * 60 * 1000;
    function seedReaderData(buttonState) {
      localStorage.setItem('button_state', buttonState);
      localStorage.setItem('recently_viewed_tabs', '["app_travel"]');
      localStorage.setItem('theme', 'dark');
      sessionStorage.setItem('int_search_history_app_travel', '["nikko"]');
    }

    test('a sign-in the server no longer knows clears the reader and keeps device settings', async () => {
      seedReaderData('logout');
      fetchAuthModesMock.mockResolvedValue({ needs_button: 'login' });
      const mod = await loadModule();
      await mod.setAuthModes();
      expect(localStorage.getItem('recently_viewed_tabs')).toBeNull();
      expect(sessionStorage.getItem('int_search_history_app_travel')).toBeNull();
      expect(localStorage.getItem('theme')).toBe('dark');
      expect(localStorage.getItem('button_state')).toBe('login');
      expect(Number(localStorage.getItem('filterest_session_used_at'))).toBeGreaterThan(0);
    });

    test.each([
      ['a guest back after the session lifetime', 'login', 'login', 8 * DAY, true],
      ['a guest back within the session lifetime', 'login', 'login', 6 * DAY, false],
      ['a reader still signed in', 'logout', 'logout', 30 * DAY, false],
      ['a guest who signs in', 'login', 'logout', DAY, false],
    ])('%s', async (_label, stored, answered, away, cleared) => {
      seedReaderData(stored);
      localStorage.setItem('filterest_session_used_at', String(Date.now() - away));
      fetchAuthModesMock.mockResolvedValue({ needs_button: answered });
      fetchUserPermissionsMock.mockResolvedValue({ endpoints: [] });
      const mod = await loadModule();
      await mod.setAuthModes();
      expect(localStorage.getItem('recently_viewed_tabs') === null).toBe(cleared);
      expect(localStorage.getItem('theme')).toBe('dark');
      expect(Date.now() - Number(localStorage.getItem('filterest_session_used_at'))).toBeLessThan(DAY);
    });

    test('leftovers of tab-only values and the retired call counter are removed from local storage', async () => {
      localStorage.setItem('int_search_history_app_travel', '["old"]');
      localStorage.setItem('int_search_gps_app_travel', '60.1,24.9');
      localStorage.setItem('gptChatConversation_app_travel', '{"messages":[]}');
      localStorage.setItem('function_counts', '{"openNavTab":3}');
      localStorage.setItem('app_travel_tableMeta', '{}');
      fetchAuthModesMock.mockResolvedValue({ needs_button: 'login' });
      const mod = await loadModule();
      await mod.setAuthModes();
      for (const key of ['int_search_history_app_travel', 'int_search_gps_app_travel',
        'gptChatConversation_app_travel', 'function_counts']) {
        expect(localStorage.getItem(key)).toBeNull();
      }
      expect(localStorage.getItem('app_travel_tableMeta')).toBe('{}');
    });
  });
});
