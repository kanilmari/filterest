// @vitest-environment node
// Verifies the selected default-sort star keeps a dark face and a theme-aware outline.
// Connects sort_dropdown.css with the shared theme tokens in variables.css.
// Exists so a dark menu can show one solid yellow star without an inner outline seam.

import { readFileSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { describe, expect, test } from "vitest";

const directory = dirname(fileURLToPath(import.meta.url));
const sortCss = readFileSync(resolve(directory, "sort_dropdown.css"), "utf8");
const variablesCss = readFileSync(resolve(directory, "../../../styles/variables.css"), "utf8");
const starSvg = readFileSync(resolve(directory, "../../../icons/general/family-star-icon.svg"), "utf8");
const globeSvg = readFileSync(resolve(directory, "../../../icons/general/site-default-globe-icon.svg"), "utf8");

describe("selected default-sort star theme colours", () => {
    test("unselected stars keep currentcolor outline and face", () => {
        expect(sortCss).toMatch(/\.family-star-icon \.family-star-outline,\s*\.family-star-icon \.family-star-face \{\s*fill: currentcolor;/);
        expect(sortCss).toMatch(/\.family-star-icon \.family-star-fill \{\s*fill: transparent;/);
        expect(starSvg).toMatch(/class="family-star-fill" d="M7\.63,6\.4/);
        expect(starSvg).toMatch(/class="family-star-outline"[^>]*d="M7\.63,6\.4/);
    });

    test("selected fill stays yellow and the face stays dark in every row state", () => {
        expect(sortCss).toContain("fill: var(--sort-default-star-selected-fill);");
        expect(sortCss).toMatch(/\.family-star-icon--selected \.family-star-face \{\s*fill: var\(--sort-default-star-selected-ink\);/);
        expect(sortCss).toMatch(/\.vdw-option:hover \.family-star-icon--selected \.family-star-face,\s*\.vdw-option\.vdw-selected \.family-star-icon--selected \.family-star-face \{\s*fill: var\(--sort-default-star-selected-ink\);/);
        expect(sortCss).not.toMatch(/#[0-9a-fA-F]{3,8}/);
    });

    test("selected outline stays dark in light mode and is hidden in dark mode", () => {
        expect(sortCss).toMatch(/\.family-star-icon--selected \.family-star-outline \{\s*fill: var\(--sort-default-star-selected-outline\);/);
        expect(sortCss).toMatch(/\.vdw-option:hover \.family-star-icon--selected \.family-star-outline,\s*\.vdw-option\.vdw-selected \.family-star-icon--selected \.family-star-outline \{\s*fill: var\(--sort-default-star-selected-outline\);/);
        expect(sortCss).toMatch(/body\.dark-mode \.family-star-icon--selected \.family-star-outline[\s\S]*display: none;/);
        expect(sortCss).toMatch(/@media \(prefers-color-scheme: dark\) \{[\s\S]*body:not\(\.light-mode\) \.family-star-icon--selected \.family-star-outline[\s\S]*display: none;/);
        expect(variablesCss).toContain("--sort-default-star-selected-outline: var(--sort-default-star-selected-ink);");
        expect(variablesCss).toMatch(/body\.light-mode \{[^}]*--sort-default-star-selected-outline: var\(--sort-default-star-selected-ink\);/);
    });

    test("Set default is a star-only speech bubble and the active row uses the accent tint", () => {
        expect(sortCss).toMatch(/\.sort-default-pill \{[\s\S]*pointer-events: none;/);
        expect(sortCss).toMatch(/\.sort-default-star:hover \.sort-default-pill,\s*\.sort-default-star:focus-visible \.sort-default-pill,/);
        expect(sortCss).toMatch(/\.sort-default-globe:hover \.sort-default-pill,\s*\.sort-default-globe:focus-visible \.sort-default-pill \{\s*opacity: 1;/);
        expect(sortCss).toContain("fill: var(--sort-default-globe-selected-fill);");
        expect(sortCss).not.toMatch(/\.sort-default-globe \{[\s\S]*opacity: 0\.52;/);
        expect(sortCss).toMatch(/\.vdw-option\.vdw-selected \.sort-default-globe:not\(\.sort-default-globe--current\)[\s\S]*color: var\(--color-brand\);/);
        expect(sortCss).toMatch(/\.site-globe-icon--selected \.site-globe-outline,[\s\S]*stroke: var\(--sort-default-globe-selected-ink\);/);
        expect(sortCss).toMatch(/body\.dark-mode \.site-globe-icon--selected \.site-globe-ring \{[\s\S]*stroke-width: 0\.8;/);
        expect(sortCss).toMatch(/body\.dark-mode \.site-globe-icon--selected \.site-globe-fill--outer \{[\s\S]*fill: var\(--sort-default-globe-selected-fill\);/);
        expect(variablesCss).toContain("--sort-default-globe-selected-fill: #34d399;");
        expect(variablesCss).toContain("--sort-default-globe-selected-ink: #111827;");
        expect(globeSvg).toContain('class="site-globe-ring"');
        expect(globeSvg).toContain('r="9"');
        expect(sortCss).not.toMatch(/\.vdw-option:hover \.sort-default-pill/);
        expect(sortCss).toContain("--sort-dropdown-star-size: calc(1.25rem + 2px);");
        expect(sortCss).toContain("--sort-dropdown-active-row-bg: color-mix(in srgb, var(--color-brand) 22%, transparent);");
        expect(sortCss).toMatch(/\.vdw-option\.vdw-selected \.family-star-outline,[\s\S]*color: var\(--color-brand\);/);
        expect(sortCss).toMatch(/\.sort-dropdown-menu \.vdw-option-label \{[\s\S]*white-space: nowrap;/);
    });
});

test("only sort labels use the arrow font and joined time suffixes remove the gap", () => {
    const face = sortCss.match(/@font-face\s*\{[^}]+\}/)[0];
    expect(face).toContain('font-family: "Filterest Sort Arrow"');
    expect(face).toContain('url("/frontend/fonts/filterest-sort-arrow.woff2")');
    expect(face).toContain("unicode-range: U+2192");
    expect(face).toContain("font-display: swap");
    const direction = ".vdw-dropdown-list.sort-dropdown-menu .sort-option-direction";
    expect(sortCss).toContain(`.sort-dropdown-wrapper .vdw-dropdown-input,
${direction} {
    font-family: "Filterest Sort Arrow", var(--font-body, Arial, sans-serif);`);
    const base = sortCss.indexOf(`${direction} {\n    flex: 0 0 auto;`);
    const joined = sortCss.indexOf(`${direction}.sort-option-direction--joined {`);
    expect(base).toBeGreaterThan(-1);
    expect(joined).toBeGreaterThan(base);
    expect(sortCss.slice(base, joined)).toContain("margin-inline-start: 0.35rem");
    expect(sortCss.slice(joined).split("}")[0]).toContain("margin-inline-start: 0;");
    const shared = resolve(directory, "../../../reusable_components/vanilla_dropdown/vanilla_dropdown.css");
    expect(readFileSync(shared, "utf8")).not.toContain("Filterest Sort Arrow");
});
