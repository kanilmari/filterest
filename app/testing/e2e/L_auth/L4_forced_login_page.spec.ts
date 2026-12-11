/**
 * L4_forced_login_page.spec.ts
 *
 * Verifies the forced-login landing page when login_to_browse=true.
 * Skips in environments where guest browsing is still allowed.
 */

import { test, expect } from '@playwright/test';
import { translationDictionary } from '../helpers/translation-dictionary';

test.describe('L4 — Forced Login Landing', () => {
  test.use({ storageState: { cookies: [], origins: [] } });

  for (const language of ['fi', 'en']) {
    test(`keeps all visible pre-login translation keys in ${language}`, async ({ page }) => {
      await page.addInitScript((chosen) => localStorage.setItem('chosen_language', chosen), language);
      await page.goto(`/login?lang=${language}`, { waitUntil: 'domcontentloaded' });
      await expect(page.locator('[data-testid="login-form"]')).toBeVisible();
      const response = await page.request.get(`/api/translations?lang=${language}`);
      expect(response.ok()).toBe(true);
      expect(response.headers()['cache-control']).toContain('private');
      const payload = await response.json();
      const translations = translationDictionary(payload);
      const keys = await page.locator('[data-lang-key]:visible, [data-html-lang-key]:visible').evaluateAll((elements) =>
        [...new Set(elements.map((element) =>
          (element.getAttribute('data-lang-key') || element.getAttribute('data-html-lang-key') || '').split('+')[0]
        ).filter(Boolean))]
      );
      expect(keys.length).toBeGreaterThan(3);
      for (const key of keys) {
        expect(translations[key]?.trim(), `missing pre-login key ${key} (${language})`).toBeTruthy();
      }
      const submit = page.locator('[data-testid="login-submit"]');
      const submitKey = await submit.getAttribute('data-lang-key');
      expect(submitKey).toBeTruthy();
      await expect(submit).toHaveValue(translations[submitKey!]);
    });
  }

  // Desktop: the tabs sit left of the controls on one header row. Phone: the controls keep the
  // first row and the tabs take a full-width row below them (K56).
  async function expectHeaderRowLayout(page: import('@playwright/test').Page, layout: 'one-row' | 'tabs-below') {
    const tablist = page.locator('[data-testid="login-page-tablist"]');
    const controls = page.locator('[data-testid="login-page-controls"]');

    await expect(tablist).toBeVisible();
    await expect(controls).toBeVisible();

    const metrics = await page.evaluate(() => {
      const box = (testId: string) => document.querySelector(`[data-testid="${testId}"]`)?.getBoundingClientRect() ?? null;
      const tablistRect = box('login-page-tablist');
      const controlsRect = box('login-page-controls');
      const rowRect = box('login-page-header-row');
      if (!tablistRect || !controlsRect || !rowRect) {
        return null;
      }
      return {
        centerDelta: Math.abs((tablistRect.top + tablistRect.height / 2) - (controlsRect.top + controlsRect.height / 2)),
        tablist: { left: tablistRect.left, right: tablistRect.right, top: tablistRect.top },
        controls: { left: controlsRect.left, right: controlsRect.right, bottom: controlsRect.bottom },
        row: { left: rowRect.left, right: rowRect.right },
        tablistInRow: document.querySelector('[data-testid="login-page-header-row"] [data-testid="login-page-tablist"]') !== null,
      };
    });

    expect(metrics).not.toBeNull();
    expect(metrics!.tablistInRow).toBe(true);

    // Keyboard focus follows what is seen: tabs before the controls on one row, after them on phones.
    await page.locator('body').focus();
    const focused: string[] = [];
    for (let step = 0; step < 12; step += 1) {
      await page.keyboard.press('Tab');
      focused.push(await page.evaluate(() => document.activeElement?.closest('[data-testid]')?.getAttribute('data-testid') ?? ''));
    }
    const loginTab = focused.indexOf('login-page-tab-login');
    const theme = focused.indexOf('login-theme-toggle');
    expect(loginTab, focused.join(' > ')).toBeGreaterThanOrEqual(0);
    expect(theme, focused.join(' > ')).toBeGreaterThanOrEqual(0);
    expect(layout === 'one-row' ? loginTab < theme : theme < loginTab, focused.join(' > ')).toBe(true);
    expect(metrics!.controls.right).toBeCloseTo(metrics!.row.right, 0);
    if (layout === 'one-row') {
      expect(metrics!.centerDelta).toBeLessThan(8);
      expect(metrics!.tablist.right).toBeLessThanOrEqual(metrics!.controls.left);
      expect(metrics!.tablist.left).toBeCloseTo(metrics!.row.left, 0);
    } else {
      expect(metrics!.tablist.top).toBeGreaterThanOrEqual(metrics!.controls.bottom);
      expect(metrics!.tablist.left).toBeCloseTo(metrics!.row.left, 0);
      expect(metrics!.tablist.right).toBeCloseTo(metrics!.row.right, 0);
    }
  }

  test('renders the standalone Login/Tour page instead of the SPA modal shell', async ({ page, request }) => {
    const authModesResponse = await request.get('/api/auth-modes', {
      headers: {
        'X-Bypass-Ratelimit': 'test-mode',
      },
    });

    const authModes = await authModesResponse.json();
    test.skip(!authModes?.login_required_for_browse, 'Forced-login landing page is only expected when login_to_browse=true.');

    await page.goto('/login', { waitUntil: 'domcontentloaded' });

    await expect(page.locator('[data-testid="login-page-shell"]')).toBeVisible();
    await expect(page.locator('[data-testid="login-theme-toggle"]')).toBeVisible();
    await expect(page.locator('[data-testid="login-language-selection"]')).toBeVisible();
    await expect(page.locator('[data-testid="login-page-tab-login"]')).toHaveAttribute('aria-selected', 'true');
    await expect(page.locator('[data-testid="login-form"]')).toBeVisible();

    await page.locator('[data-testid="login-page-tab-tour"]').click();

    await expect(page.locator('[data-testid="login-page-tab-tour"]')).toHaveAttribute('aria-selected', 'true');
    await expect(page.locator('[data-testid="login-page-panel-tour"]')).toBeVisible();
    await expect(page.locator('[data-testid="login-tour-gallery"]')).toHaveCount(0);
    await expect(page.locator('[data-testid^="login-tour-shot-"]')).toHaveCount(0);
    await expect(page.locator('[data-testid="login-form"]')).toBeHidden();
  });

  test('keeps tabs beside the controls on desktop and below them on phones', async ({ page, request }) => {
    const authModesResponse = await request.get('/api/auth-modes', {
      headers: {
        'X-Bypass-Ratelimit': 'test-mode',
      },
    });

    const authModes = await authModesResponse.json();
    test.skip(!authModes?.login_required_for_browse, 'Forced-login landing page is only expected when login_to_browse=true.');

    await page.setViewportSize({ width: 1440, height: 900 });
    await page.goto('/login', { waitUntil: 'domcontentloaded' });
    await expectHeaderRowLayout(page, 'one-row');

    await page.setViewportSize({ width: 768, height: 1024 });
    await page.goto('/login', { waitUntil: 'domcontentloaded' });
    await expectHeaderRowLayout(page, 'one-row');

    await page.setViewportSize({ width: 430, height: 932 });
    await page.goto('/login', { waitUntil: 'domcontentloaded' });
    await expectHeaderRowLayout(page, 'tabs-below');
  });

  async function mountStandaloneLoginFixture(page: import('@playwright/test').Page) {
    await page.setContent(`
      <!doctype html>
      <html>
        <body class="login-page standalone-login-page">
          <div class="auth-page-shell" data-testid="login-page-shell">
            <div class="auth-page-content-card">
              <div class="auth-page-header-row" data-testid="login-page-header-row">
                <div class="auth-page-tablist" role="tablist" data-testid="login-page-tablist">
                  <button type="button" class="auth-page-tab is-active" aria-selected="true">Login</button>
                  <button type="button" class="auth-page-tab" aria-selected="false">Tour</button>
                </div>
                <div class="auth-top-controls" data-testid="login-page-controls">
                  <button type="button" id="themeToggleBtn" class="button auth-toolbar-button"></button>
                  <div class="language-selection menu-language-selection auth-language-selection">
                    <button type="button" class="language-button">EN</button>
                  </div>
                </div>
              </div>
              <section class="auth-page-tab-panel auth-page-login-panel">
                <div class="auth-login-stack">
                  <div class="auth-hero">
                    <h1 class="site_name">filterest.com</h1>
                    <div class="auth-intro-box">
                      <p>Welcome to <strong>filterest.com</strong>. Sign in to continue to this multilingual workspace.</p>
                    </div>
                  </div>
                  <form method="POST" action="/api/login" class="auth-form form_with_border" data-testid="login-form">
                    <h2>Login</h2>
                    <label for="username">Username or email</label>
                    <input type="text" id="username" name="username" data-testid="login-username">
                    <label for="password">Password</label>
                    <div class="password-wrapper">
                      <input type="password" id="password" name="password" data-testid="login-password">
                      <button type="button" id="toggle-password" aria-label="Show password"></button>
                    </div>
                    <div class="auth-secondary-actions">
                      <a href="#">Forgot password?</a>
                    </div>
                    <div class="privacy-notice-link">
                      <a href="#" id="privacy-notice-link">Read the privacy notice</a>
                    </div>
                    <div id="submit">
                      <input type="submit" value="Login">
                    </div>
                  </form>
                </div>
              </section>
            </div>
          </div>
        </body>
      </html>
    `);
    await page.addStyleTag({ path: 'frontend/styles/variables.css' });
    await page.addStyleTag({ path: 'frontend/styles/base.css' });
    await page.addStyleTag({ path: 'frontend/styles/form.css' });
    await page.addStyleTag({ path: 'frontend/core_components/lang/lang_panel.css' });
    await page.addStyleTag({ path: 'frontend/core_components/auth/auth.css' });
  }

  async function expectTablistShellRemoved(page: import('@playwright/test').Page) {
    await expect(page.locator('[data-testid="login-page-shell"]')).toBeVisible();
    await expect(page.locator('[data-testid="login-page-tablist"]')).toBeVisible();
    const metrics = await page.evaluate(() => {
      const rectFor = (selector: string) => {
        const element = document.querySelector(selector);
        if (!element) {
          return null;
        }
        const rect = element.getBoundingClientRect();
        return {
          left: rect.left,
          right: rect.right,
          width: rect.width,
        };
      };

      const tablist = document.querySelector('[data-testid="login-page-tablist"]');
      const tablistStyle = tablist ? getComputedStyle(tablist) : null;
      const tabs = Array.from(document.querySelectorAll('.auth-page-tab')).map((tab) => {
        const rect = tab.getBoundingClientRect();
        return { top: rect.top, height: rect.height };
      });

      return {
        viewportWidth: window.innerWidth,
        tablist: rectFor('[data-testid="login-page-tablist"]'),
        form: rectFor('[data-testid="login-form"]'),
        username: rectFor('[data-testid="login-username"]'),
        password: rectFor('[data-testid="login-password"]'),
        tablistBackground: tablistStyle?.backgroundColor ?? null,
        tablistBorderTopWidth: tablistStyle?.borderTopWidth ?? null,
        tabs,
      };
    });

    expect(metrics.tablist).not.toBeNull();
    expect(metrics.tablistBackground).toBe('rgba(0, 0, 0, 0)');
    expect(metrics.tablistBorderTopWidth).toBe('0px');
    expect(metrics.tabs[1].top).toBeGreaterThan(metrics.tabs[0].top + 4);

    expect(metrics.tablist!.left).toBeGreaterThanOrEqual(0);
    expect(metrics.tablist!.right).toBeLessThanOrEqual(metrics.viewportWidth + 0.5);
    return metrics;
  }

  test('removes the standalone Login/Tour shell when tabs wrap', async ({ page }) => {
    await page.setViewportSize({ width: 472, height: 720 });
    await mountStandaloneLoginFixture(page);

    await expectTablistShellRemoved(page);
  });

  test('keeps the standalone login form usable below 420px', async ({ page }) => {
    await page.setViewportSize({ width: 320, height: 720 });
    await mountStandaloneLoginFixture(page);

    await expect(page.locator('[data-testid="login-form"]')).toBeVisible();
    await expect(page.locator('[data-testid="login-username"]')).toBeVisible();
    await expect(page.locator('[data-testid="login-password"]')).toBeVisible();

    const metrics = await expectTablistShellRemoved(page);

    expect(metrics.form!.width).toBeGreaterThanOrEqual(metrics.viewportWidth - 24);

    for (const input of [metrics.username!, metrics.password!]) {
      expect(input.left).toBeGreaterThanOrEqual(metrics.form!.left + 14);
      expect(input.right).toBeLessThanOrEqual(metrics.form!.right - 14);
      expect(input.width).toBeGreaterThanOrEqual(metrics.form!.width - 40);
    }
  });
});
