// Exercises dropdowns with explicit themes opposite the OS preference.
// Supplies read-only visual preferences and local language on the next navigation.
// Keeps the sort and searchable control proofs on the same browser matrix.
import { expect, type Page } from '@playwright/test';

export const dropdownCases = (['light', 'dark'] as const).flatMap(theme =>
  (['fi', 'en'] as const).flatMap(language =>
    [false, true].map(reduced => ({
      name: `${theme} ${language} ${reduced ? 'reduced' : 'normal'} motion`,
      theme, language, reduced,
    })),
  ),
);

export async function prepareDropdownPage(page: Page, { theme, language, reduced }: typeof dropdownCases[number]) {
  await page.emulateMedia({
    colorScheme: theme === 'light' ? 'dark' : 'light',
    reducedMotion: reduced ? 'reduce' : 'no-preference',
  });
  await page.route(url => url.pathname === '/api/user-visual-preference', route => {
    expect(route.request().method()).toBe('GET');
    return route.fulfill({ json: { configured: true, revision: 1, theme_mode: theme } });
  });
  await page.addInitScript(({ theme, language }) => {
    localStorage.setItem('theme', theme);
    localStorage.setItem('chosen_language', language);
  }, { theme, language });
}
