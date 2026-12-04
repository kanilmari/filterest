// @vitest-environment jsdom
// row_not_found_notice.test.js
// Proves an old link to a missing row is explained once, above the listing that replaces it.
// Between row-address resolution and the next committed dataset listing.
// Guards the Fintravel finding: a removed article's link only said "Loading failed".
import { expect, test, vi } from 'vitest';

vi.mock('../../lang/translation_handler.js', () => ({
    getTranslationForKey: key => (key === 'row_article_not_found' ? 'Juttua ei löytynyt.' : key),
}));
vi.mock('../../../reusable_components/notifications/toast_notification_printer.js', () => ({ showToast: vi.fn() }));

import { rememberRowNotFoundNotice, showPendingRowNotFoundNotice } from './row_not_found_notice.js';

test('the remembered notice opens the next listing of that dataset, once', () => {
    const surface = document.createElement('div');
    surface.appendChild(document.createElement('section'));
    expect(showPendingRowNotFoundNotice('travel_deals', surface)).toBeNull();

    rememberRowNotFoundNotice('travel_deals');
    expect(showPendingRowNotFoundNotice('blogs', surface)).toBeNull();
    const notice = showPendingRowNotFoundNotice('travel_deals', surface);

    expect(surface.firstElementChild).toBe(notice);
    expect(notice.textContent).toBe('Juttua ei löytynyt.');
    expect(notice.dataset.langKey).toBe('row_article_not_found');
    expect(notice.getAttribute('role')).toBe('status');
    expect(showPendingRowNotFoundNotice('travel_deals', surface)).toBeNull();
});
