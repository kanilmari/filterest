// @vitest-environment jsdom
// search_clear_button.test.js
// Proves the one clear control shared by Home and the dataset search fields (K101).
// Connects its label keys, visibility and input-event clearing to a plain field.
// The shared stylesheet's look is measured in the K101 browser proof.
import { afterEach, expect, test, vi } from 'vitest';

vi.mock('../../lang/translation_handler.js', () => ({
    getTranslationForKey: key => ({ clear_text_search: 'Tyhjennä tekstihaku' }[key] || key),
}));
import { bindSearchClearButton, createSearchClearButton } from './search_clear_button.js';

afterEach(() => document.body.replaceChildren());

function mount(options) {
    const input = document.createElement('input');
    const button = createSearchClearButton(options);
    document.body.append(input, button);
    return { input, button };
}

test('builds one labelled control with a CSS-drawn icon and the translator keys', () => {
    const { button } = mount({ testid: 'dataset-search-clear-search-only' });
    expect(button.type).toBe('button');
    expect(button.className).toBe('dataset-search-clear-button');
    expect(button.dataset.testid).toBe('dataset-search-clear-search-only');
    expect(button.dataset.titleLangKey).toBe('clear_text_search');
    expect(button.dataset.ariaLabelLangKey).toBe('clear_text_search');
    expect(button.getAttribute('aria-label')).toBe('Tyhjennä tekstihaku');
    expect(button.title).toBe('Tyhjennä tekstihaku');
    const icon = button.firstElementChild;
    expect(icon.className).toBe('dataset-search-clear-icon');
    expect(icon.getAttribute('aria-hidden')).toBe('true');
    expect(icon.textContent).toBe('');
});

test('shows for typed text or an applied search, and clears through an ordinary input event', () => {
    let applied = false;
    const { input, button } = mount();
    const seen = [];
    input.addEventListener('input', () => seen.push(input.value));
    const control = bindSearchClearButton(button, input, { hasAppliedSearch: () => applied });
    expect(button.hidden).toBe(true);
    input.value = 'he';
    input.dispatchEvent(new Event('input'));
    expect(button.hidden).toBe(false);
    input.value = '';
    applied = true;
    control.sync();
    expect(button.hidden).toBe(false);
    applied = false;
    input.value = 'helsinki';
    button.click();
    expect(input.value).toBe('');
    expect(seen.at(-1)).toBe('');
    expect(button.hidden).toBe(true);
    expect(document.activeElement).toBe(input);
    control.destroy();
    input.value = 'x';
    input.dispatchEvent(new Event('input'));
    expect(button.hidden).toBe(true);
});
