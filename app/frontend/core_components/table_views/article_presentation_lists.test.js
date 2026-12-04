// article_presentation_lists.test.js
// Keeps every list of article presentations in the shared contract.
// Parses the browser's own source with the installed ESLint parser and finds view keys grouped by hand.
// Connects the descriptor lookup with each module that would otherwise repeat its facts.
// @vitest-environment node
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { describe, expect, test } from 'vitest';
import { ARTICLE_PRESENTATIONS } from '../../shared/article_presentations/contract_reader.js';
import { requireNodeDependency } from '../../../server_tools/lib/node_dependency_loader.mjs';

const { Linter } = requireNodeDependency('eslint');
const KEYS = ARTICLE_PRESENTATIONS.map(({ key }) => key);
const KEY_WORDS = new RegExp(`(?<![\\w-])(?:${KEYS.join('|')})(?![\\w-])`, 'g');
/** Imported constants that stand for a presentation key. */
const CONSTANTS = { ARTICLE_VIEW_KEY: 'article_view', ROW_ARTICLE_VIEW_KEY: 'article_view', DEFAULT_ROW_PRESENTATION: 'article_view',
    IMAGE_FIRST_VIEW_KEY: 'image_first_view', IMAGE_FIRST_PAGE_VIEW_KEY: 'image_first_page_view' };

/**
 * Reviewed groups that are not lists of presentations, by file and count. A new
 * one is a restated list: ask articlePresentation() or ARTICLE_PRESENTATIONS.
 */
const REVIEWED = {
    // Copy and captions by key; the names are unified separately (workline #188, E1b).
    'core_components/admin_tools/article_presentations_table.js': 1,
    'core_components/admin_tools/disclosure_palette_controls.js': 1,
    'core_components/admin_tools/front_page_article_buttons_copy.js': 1,
    'core_components/admin_tools/view_group_permission_warnings.js': 1,
    // The dataset views' own registry, where Article is a renderer and IFAV is not.
    'core_components/table_views/dataset_view_registry.js': 1,
};

/** Counts the outermost expressions of one module that group two or more presentation keys. */
function restatedLists(source) {
    const linter = new Linter();
    const problems = linter.verify(source, { languageOptions: { ecmaVersion: 'latest', sourceType: 'module' } });
    expect(problems.filter(({ fatal }) => fatal)).toEqual([]);
    const { ast, visitorKeys } = linter.getSourceCode();
    const constants = { ...CONSTANTS };
    const children = node => visitorKeys[node.type].flatMap(name => node[name] ?? []).filter(Boolean);
    const ownKeys = text => String(text).match(KEY_WORDS) ?? [];
    function mentioned(node, found = new Set()) {
        if (/Function/.test(node.type)) return found;
        if (node.type === 'Literal') ownKeys(node.regex?.pattern ?? node.value).forEach(key => found.add(key));
        if (node.type === 'TemplateElement') ownKeys(node.value.cooked).forEach(key => found.add(key));
        if (node.type === 'Identifier' && Object.hasOwn(constants, node.name)) found.add(constants[node.name]);
        if (node.type === 'Property' && !node.computed && KEYS.includes(node.key.name)) found.add(node.key.name);
        children(node).forEach(child => mentioned(child, found));
        return found;
    }
    (function collect(node) {
        if (node.type === 'VariableDeclarator' && node.id.type === 'Identifier' && KEYS.includes(node.init?.value)) {
            constants[node.id.name] = node.init.value;
        }
        if (node.type === 'ImportSpecifier' && Object.hasOwn(CONSTANTS, node.imported.name)) {
            constants[node.local.name] = CONSTANTS[node.imported.name];
        }
        children(node).forEach(collect);
    })(ast);
    const GROUPS = ['ArrayExpression', 'ObjectExpression', 'LogicalExpression', 'ConditionalExpression', 'Literal', 'TemplateLiteral'];
    const tests = node => [node.test, ...(node.alternate?.type === 'IfStatement' ? tests(node.alternate) : [])];
    /** What one node compares or lists together, with the children that make up the comparison. */
    function groups(node) {
        if (node.type === 'SwitchStatement') return [[node.cases.map(({ test: label }) => label).filter(Boolean), children(node)]];
        if (node.type === 'IfStatement') return [[tests(node), children(node)]];
        if (GROUPS.includes(node.type)) return [[[node], children(node)]];
        // Consecutive ifs decide case by case, like an else-if chain.
        const runs = [[]];
        for (const statement of Array.isArray(node.body) ? node.body : []) {
            if (statement.type === 'IfStatement') runs.at(-1).push(statement);
            else runs.push([]);
        }
        return runs.filter(run => run.length > 1).map(run => [run.flatMap(tests), run]);
    }
    let count = 0;
    (function visit(node) {
        const counted = new Set();
        for (const [parts, owned] of groups(node)) {
            const found = new Set();
            parts.forEach(part => mentioned(part, found));
            if (found.size < 2) continue;
            count += 1;
            owned.forEach(child => counted.add(child));
        }
        children(node).filter(child => !counted.has(child)).forEach(visit);
    })(ast);
    return count;
}

const frontend = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../..');

test('browser modules ask the descriptor instead of restating a list of presentations', () => {
    const found = {};
    for (const entry of fs.readdirSync(frontend, { recursive: true })) {
        const file = entry.split(path.sep).join('/');
        if (!/\.m?js$/.test(file) || /(?:^|\/)dist\/|\.test\.m?js$|_test_\w+\.js$/.test(file)) continue;
        const source = fs.readFileSync(path.join(frontend, file), 'utf8');
        // Two spellings are the least a list needs; skip parsing every other module.
        if (new Set(source.match(new RegExp(`${KEY_WORDS.source}|\\b(?:${Object.keys(CONSTANTS).join('|')})\\b`, 'g'))).size < 2) continue;
        const count = restatedLists(source);
        if (count) found[file] = count;
    }
    expect(found).toEqual(REVIEWED);
});

describe('the guard recognizes a restated list', () => {
    test.each([
        ["const views = ['article_view', 'image_first_view'];"],
        ["if ([IMAGE_FIRST_VIEW_KEY, 'image_first_page_view'].includes(view)) open();"],
        ["const PAGE = 'image_first_page_view'; const views = new Set(['image_first_view', PAGE]);"],
        ["const views = Object.freeze([{ viewKey: ARTICLE_VIEW_KEY }, { viewKey: IMAGE_FIRST_VIEW_KEY }]);"],
        ["const routes = { article_view: 1, image_first_page_view: 2 };"],
        ["const routes = { [ARTICLE_VIEW_KEY]: 1, [IMAGE_FIRST_PAGE_VIEW_KEY]: 2 };"],
        ["export const isPage = view => view === 'image_first_view' || view === 'image_first_page_view';"],
        ["const key = layout === 'page' ? 'image_first_page_view' : 'image_first_view';"],
        ["switch (view) { case 'article_view': a(); break; case 'image_first_view': b(); break; }"],
        ["function f() { if (view === 'article_view') a(); else if (view === 'image_first_view') b(); }"],
        ["function f() { if (view === 'article_view') return a(); if (view === 'image_first_view') return b(); }"],
        ["import { ARTICLE_VIEW_KEY as A, IMAGE_FIRST_VIEW_KEY as I } from './registry.js'; const views = [A, I];"],
        ["import * as registry from './registry.js'; const views = [registry.ARTICLE_VIEW_KEY, registry.IMAGE_FIRST_VIEW_KEY];"],
        ["const test = /^(?:article_view|image_first_view)$/;"],
        ["const views = 'article_view,image_first_view'.split(',');"],
    ])('%s', source => expect(restatedLists(source)).toBe(1));

    test.each([
        ["if (view === 'article_view') a(); b('image_first_view');"],
        ["const route = '/ui/view/article_view'; const css = 'image_first_view_overlay';"],
        ["list(() => open('article_view'), () => open('image_first_view'));"],
    ])('but not single uses: %s', source => expect(restatedLists(source)).toBe(0));
});
