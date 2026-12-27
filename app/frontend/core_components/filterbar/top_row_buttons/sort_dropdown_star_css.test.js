// @vitest-environment node
// Verifies the selected default-sort star keeps a theme-aware outline and a dark face.
// Connects sort_dropdown.css with the shared theme tokens in variables.css.
// Exists so a dark menu can blend the yellow star without losing the face contrast.

import { readFileSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { describe, expect, test } from "vitest";

const directory = dirname(fileURLToPath(import.meta.url));
const sortCss = readFileSync(resolve(directory, "sort_dropdown.css"), "utf8");
const variablesCss = readFileSync(resolve(directory, "../../../styles/variables.css"), "utf8");

describe("selected default-sort star theme colours", () => {
    test("unselected stars keep currentcolor outline and face", () => {
        expect(sortCss).toMatch(/\.family-star-icon \.family-star-outline,\s*\.family-star-icon \.family-star-face \{\s*fill: currentcolor;/);
        expect(sortCss).toMatch(/\.family-star-icon \.family-star-fill \{\s*fill: transparent;/);
    });

    test("selected fill stays yellow and the face stays dark in every row state", () => {
        expect(sortCss).toContain("fill: var(--sort-default-star-selected-fill);");
        expect(sortCss).toMatch(/\.family-star-icon--selected \.family-star-face \{\s*fill: var\(--sort-default-star-selected-ink\);/);
        expect(sortCss).toMatch(/\.vdw-option:hover \.family-star-icon--selected \.family-star-face,\s*\.vdw-option\.vdw-selected \.family-star-icon--selected \.family-star-face \{\s*fill: var\(--sort-default-star-selected-ink\);/);
        expect(sortCss).not.toMatch(/#[0-9a-fA-F]{3,8}/);
    });

    test("selected outline uses the theme token, yellow in dark mode and dark in light mode", () => {
        expect(sortCss).toMatch(/\.family-star-icon--selected \.family-star-outline \{\s*fill: var\(--sort-default-star-selected-outline\);/);
        expect(sortCss).toMatch(/\.vdw-option:hover \.family-star-icon--selected \.family-star-outline,\s*\.vdw-option\.vdw-selected \.family-star-icon--selected \.family-star-outline \{\s*fill: var\(--sort-default-star-selected-outline\);/);
        expect(variablesCss).toContain("--sort-default-star-selected-outline: var(--sort-default-star-selected-ink);");
        expect(variablesCss).toMatch(/body\.dark-mode \{[^}]*--sort-default-star-selected-outline: var\(--sort-default-star-selected-fill\);/);
        expect(variablesCss).toMatch(/body\.light-mode \{[^}]*--sort-default-star-selected-outline: var\(--sort-default-star-selected-ink\);/);
    });
});
