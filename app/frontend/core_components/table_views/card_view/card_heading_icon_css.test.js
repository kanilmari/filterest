// Guard the no-script default as well as both responsive grid definitions.
import { readFileSync } from 'node:fs';
import { URL } from 'node:url';
import { expect, test } from 'vitest';

const css = file => readFileSync(new URL(file, import.meta.url), 'utf8');

test('only explicit opt-in can draw the Glowy title tile and bars', () => {
    const modern = css('./cards_container_and_modern_card.css');
    for (const pseudo of ['before', 'after']) {
        expect(modern).toContain(`.card--modern .card_header[data-heading-icon="shown"]::${pseudo} {`);
        expect(modern).not.toContain(`.card--modern .card_header::${pseudo}`);
    }
    expect(css('./cards.css')).toMatch(/\.card_header:not\(\[data-heading-icon="shown"\]\) > \.card_header_dataset_icon,[^{]+\{\s*display: none;/);
});

test('responsive grids reserve no symbol column until the title can show it', () => {
    const mobile = css('../../../styles/mobile_friendliness.css');
    expect(mobile.match(/\.card--modern \.card_header \{[^}]*grid-template-columns: minmax\(0, 1fr\);[^}]*gap: 0.35rem 0;/g)).toHaveLength(2);
    const fit = css('./card_heading_fit.css');
    expect(fit).toMatch(/& \.card_header \{[^}]*grid-template-columns: minmax\(0, 1fr\);[^}]*gap: 0.35rem 0;/);
    expect(fit).toContain('grid-area: 1 / -2;');
});
