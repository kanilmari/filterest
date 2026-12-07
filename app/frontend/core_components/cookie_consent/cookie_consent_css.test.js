// cookie_consent_css.test.js
// Verifies that the banner's brand-derived colours keep WCAG AA contrast for any brand colour.
// Connects the colour mix in cookie_consent.css with the theme's text and panel colours.
// Keeps a later change of the mix from silently failing yellow, white or black brands.
import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { describe, expect, test } from 'vitest';

const css = readFileSync(resolve(__dirname, 'cookie_consent.css'), 'utf8');

function share(token) {
    const match = css.match(new RegExp(`--${token}: color-mix\\(in srgb, var\\(--color-brand\\) (\\d+)%, var\\(--text-main\\) (\\d+)%\\)`));
    expect(match, token).not.toBeNull();
    expect(Number(match[1]) + Number(match[2])).toBe(100);
    return Number(match[1]) / 100;
}

function hsl(h, s, l) {
    s /= 100; l /= 100;
    const k = n => (n + h / 30) % 12;
    const a = s * Math.min(l, 1 - l);
    return [0, 8, 4].map(n => 255 * (l - a * Math.max(-1, Math.min(k(n) - 3, 9 - k(n), 1))));
}
const luminance = rgb => {
    const [r, g, b] = rgb.map(v => { v /= 255; return v <= 0.04045 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4; });
    return 0.2126 * r + 0.7152 * g + 0.0722 * b;
};
const contrast = (a, b) => { const [x, y] = [luminance(a), luminance(b)].sort((p, q) => q - p); return (x + 0.05) / (y + 0.05); };
const mix = (brand, text, part) => brand.map((v, i) => v * part + text[i] * (1 - part));

// Theme colours from styles/variables.css at the canonical hue 207.
const THEMES = {
    light: { text: hsl(207, 30, 15), panel: hsl(207, 8, 100) },
    dark: { text: hsl(207, 0, 99), panel: hsl(207, 20, 12) },
};
const BRANDS = {
    white: [255, 255, 255], black: [0, 0, 0], yellow: [255, 255, 0], cyan: [0, 255, 255],
    green: [0, 255, 0], blue: [26, 143, 230], red: [255, 0, 0], magenta: [255, 0, 255],
};

describe('cookie banner colours', () => {
    for (const token of ['cookie-consent-accent', 'cookie-consent-accent-hover']) {
        test.each(Object.keys(THEMES))(`${token} keeps 4.5:1 against the panel in the %s theme for every brand`, theme => {
            const part = share(token);
            for (const [name, brand] of Object.entries(BRANDS)) {
                const accent = mix(brand, THEMES[theme].text, part);
                // The accent is both the button background (panel-coloured text) and the link colour on the panel.
                expect(contrast(accent, THEMES[theme].panel), `${name} in ${theme}`).toBeGreaterThanOrEqual(4.5);
            }
        });
    }

    test('hover moves toward the text colour, so it never lowers the contrast', () => {
        expect(share('cookie-consent-accent-hover')).toBeLessThan(share('cookie-consent-accent'));
        expect(css).not.toMatch(/brightness\(/);
    });
});
