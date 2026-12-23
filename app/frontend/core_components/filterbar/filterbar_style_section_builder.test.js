// filterbar_style_section_builder.test.js
// Exercises the real disclosure across viewer changes.
// Keeps the style slot mounted while its contents are hidden.
// Destroying the section must release its preference subscription.
import { expect, test, vi } from 'vitest';
import { buildFilterbarStyleSection } from './filterbar_style_section_builder.js';

const state = vi.hoisted(() => ({ shared: {}, listeners: new Set() }));
vi.mock('./filterbar_preferences_controller.js', () => ({
    getFilterbarPreferences: () => state,
    subscribeFilterbarPreferences: listener => {
        state.listeners.add(listener);
        return () => state.listeners.delete(listener);
    },
}));
vi.mock('./filterbar_preferences_controls.js', () => ({ buildFilterbarPreferenceControls: () => document.createElement('fieldset') }));
vi.mock('../theme.js', () => ({ initializeThemeToggle: vi.fn() }));
vi.mock('../lang/lang_panel_printer.js', () => ({ initializeLanguageSelector: vi.fn() }));
vi.mock('../admin_tools/dataset_header_config_modal.js', () => ({ createDatasetHeaderConfigHeroButton: () => null }));

test('only server confirmation reveals Display settings and resetting the session hides it again', () => {
    const { section } = buildFilterbarStyleSection('example');
    const container = document.createElement('div');
    container.append(section);
    expect(section.hidden).toBe(true);
    expect(section.dataset.filterbarSectionKey).toBe('style');
    expect(state.listeners.size).toBe(1);
    for (const visible of [null, false, 'true', true, null, true, undefined]) {
        for (const listener of state.listeners) listener({ shared: { display_settings_visible: visible } });
        expect(section.hidden).toBe(visible !== true);
        expect(container.firstElementChild).toBe(section);
    }
    section.destroy();
    expect(state.listeners.size).toBe(0);
});
