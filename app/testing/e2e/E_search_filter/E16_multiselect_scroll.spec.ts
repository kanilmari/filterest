// E16_multiselect_scroll.spec.ts
// Proves that plain and rich multiselects have one scrolling option viewport.
// Loads the actual shared library and styles on the native application's page.
// Uses disposable DOM fixtures, all UI languages and opposite OS/application themes.
// With FILTEREST_E2E_CATEGORY_DATASET, it also keeps a native category popup mounted.
import { expect, test } from '@playwright/test';
import { waitForVisiblePageReady } from '../../../server_tools/lib/browser_view_readiness.mjs';

test.use({ storageState: { cookies: [], origins: [] }, hasTouch: true });
const LANGUAGES = ['fi', 'en', 'zh-CN', 'zh-TW', 'zh-HK'];
const CATEGORY_DATASET = process.env.FILTEREST_E2E_CATEGORY_DATASET || '';

for (const language of LANGUAGES) for (const theme of ['light', 'dark'] as const) {
  test(`#900: one option scroller, fixed controls (${language}, ${theme})`, async ({ page }, info) => {
    test.skip(info.project.metadata.cardView === 'big', 'The shared popup does not depend on card presentation.');
    await page.emulateMedia({ colorScheme: theme === 'light' ? 'dark' : 'light' });
    await page.addInitScript(({ language, theme }) => {
      localStorage.setItem('chosen_language', language);
      localStorage.setItem('theme', theme);
    }, { language, theme });
    const address = CATEGORY_DATASET ? `/${encodeURIComponent(CATEGORY_DATASET)}?view=card&lang=${language}` : '/';
    await page.goto(address);
    await expect(page.locator('body')).toHaveClass(new RegExp(`\\b${theme}-mode\\b`));
    const nativePopup = page.locator('body > .msd-dropdown-list--rich');
    let categoryPopupID: string | null = null;
    if (CATEGORY_DATASET) {
      await waitForVisiblePageReady(page);
      const facets = page.locator(`[id=${JSON.stringify(`${CATEGORY_DATASET}_row_group_facets`)}]`);
      const categoryHeading = facets.locator('[data-heading-id]:visible').first();
      await expect(categoryHeading).toBeVisible();
      await categoryHeading.click();
      await expect(categoryHeading).toHaveAttribute('aria-expanded', 'true');
      categoryPopupID = await categoryHeading.getAttribute('aria-controls');
      expect(categoryPopupID).toBeTruthy();
      const opened = nativePopup.and(page.locator(`[id=${JSON.stringify(categoryPopupID)}]`));
      await expect(opened.locator('[role="option"]').first()).toBeVisible();
      await opened.locator('.msd-popup-close').click();
      await expect(opened).toBeAttached();
      await expect(opened).toBeHidden();
    }

    for (const rich of [false, true]) {
      await page.evaluate(async ({ rich, language }) => {
        const path = '/frontend/reusable_components/multiselect_dropdown/multiselect_dropdown_builder.js';
        const { createMultiselectDropdown } = await import(path);
        const owner = document.createElement('div');
        owner.style.cssText = 'position:fixed;top:70px;left:20px;width:240px;z-index:100005;';
        document.body.append(owner);
        const container = document.createElement('div');
        const trigger = document.createElement('button');
        trigger.textContent = 'Filter'; owner.append(container, trigger);
        const portal = document.createElement('div');
        portal.dataset.testid = 'scroll-proof-portal';
        document.body.append(portal);
        const fixed = document.createElement('fieldset');
        fixed.innerHTML = '<legend>Match</legend><label><input type="radio" checked>Any</label><label><input type="radio">All</label>';
        const labels: Record<string, string> = { fi: 'Tarjouksen tyyppi', en: 'Offer type',
          'zh-CN': '优惠类型', 'zh-TW': '優惠類型', 'zh-HK': '優惠類型' };
        const dropdown = createMultiselectDropdown({ containerElement: container, portalElement: portal,
          options: Array.from({ length: 60 }, (_, index) => ({ value: String(index), label: `${labels[language]} ${index}` })),
          // Match the real category caller: its short heading trigger requests a 360 px popup.
          ...(rich ? { triggerElement: trigger, minPopupWidth: 360,
            popupHeader: { title: labels[language], showCloseButton: true },
            beforeSearchElement: fixed, allowExclude: false } : {}),
        });
        (owner as HTMLElement & { cleanup?: () => void }).cleanup = () => {
          dropdown.destroy();
          portal.remove();
          owner.remove();
        };
        owner.dataset.testid = 'scroll-proof-owner';
        dropdown.open();
      }, { rich, language });
      // The app bundle and the source module loaded above can reuse the same IDs.
      const popup = page.getByTestId('scroll-proof-portal').locator('.msd-dropdown-list');
      await expect(popup).toBeVisible();
      if (categoryPopupID) {
        const backgroundPopup = nativePopup.and(page.locator(`[id=${JSON.stringify(categoryPopupID)}]`));
        await expect(backgroundPopup).toBeAttached();
        await expect(backgroundPopup).toBeHidden();
      }
      const options = popup.locator('.msd-dropdown-options');
      const search = popup.locator('.msd-dropdown-search-input');
      await expect(options).toBeVisible();
      expect((await options.boundingBox())!.height).toBeGreaterThan(44);
      const controlsBefore = await popup.evaluate(element => [...element.children]
        .filter(child => !child.classList.contains('msd-dropdown-options'))
        .map(child => ({ top: child.getBoundingClientRect().top, height: child.getBoundingClientRect().height })));
      await options.hover(); await page.mouse.wheel(0, 900);
      await expect.poll(() => options.evaluate(element => element.scrollTop)).toBeGreaterThan(0);
      expect(await popup.evaluate(element => element.scrollTop)).toBe(0);
      expect(await popup.evaluate(element => [...element.children]
        .filter(child => !child.classList.contains('msd-dropdown-options'))
        .map(child => ({ top: child.getBoundingClientRect().top, height: child.getBoundingClientRect().height })))).toEqual(controlsBefore);
      const scrollers = await popup.evaluate(element => [element, ...element.querySelectorAll('*')]
        .filter(child => child.scrollHeight > child.clientHeight + 1 && /auto|scroll/.test(getComputedStyle(child).overflowY))
        .map(child => child.className));
      expect(scrollers).toEqual(['msd-dropdown-options']);
      await expect(search).toBeVisible();
      const box = await popup.boundingBox();
      expect(box!.x).toBeGreaterThanOrEqual(0);
      expect(box!.x + box!.width).toBeLessThanOrEqual(page.viewportSize()!.width);
      await search.focus(); await search.press('ArrowDown'); await page.keyboard.press('End');
      expect(await options.evaluate(element => {
        const focused = document.activeElement!;
        const frame = element.getBoundingClientRect(), target = focused.getBoundingClientRect();
        return element.contains(focused) && target.top >= frame.top - 1 && target.bottom <= frame.bottom + 1;
      })).toBe(true);
      await page.keyboard.press('Escape'); await expect(popup).toBeHidden();
      await page.getByTestId('scroll-proof-owner').evaluate(element =>
        (element as HTMLElement & { cleanup: () => void }).cleanup());
    }
  });
}
