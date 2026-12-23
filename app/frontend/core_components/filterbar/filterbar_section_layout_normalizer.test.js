// filterbar_section_layout_normalizer.test.js
// Checks public layout responses from current and previous servers.
// Only explicit viewer flags may reveal the section or its audience control.
// A missing response stays distinguishable from a loaded legacy layout.
import { expect, test } from 'vitest';
import { normalizeFilterbarSectionLayout as normalize } from './filterbar_section_layout_normalizer.js';

test.each([undefined, null])('unloaded layout %s has no viewer decision', input => {
    expect(normalize(input)).toMatchObject({
        display_settings_visible: null, display_settings_editable: false, display_settings_audience: 'admins',
    });
});

test.each([{}, { display_settings_audience: 'everyone ', display_settings_visible: 1, display_settings_editable: 'true' }])(
    'legacy or invalid layout fails closed', input => {
        expect(normalize(input)).toMatchObject({
            display_settings_visible: false, display_settings_editable: false, display_settings_audience: 'admins',
        });
    });

test('audience alone cannot grant visibility', () => {
    expect(normalize({ display_settings_audience: 'everyone' })).toMatchObject({
        display_settings_audience: 'everyone', display_settings_visible: false, display_settings_editable: false,
    });
});
