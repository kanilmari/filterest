// @vitest-environment jsdom
// navbar_favorites_section.test.js
// Keeps the empty quick-list shell stable between tabs and administrator tools.
// Connects shell renewal with account binding and decorated tree controls.
// Prevents old star icons or saved shortcuts surviving the next bootstrap.
import { expect, test, vi } from 'vitest';
import { ensureNavbarFavoritesSection } from './navbar_favorites_section.js';
import { ensureNavbarAdminToolsSection } from '../database_tree/navbar_admin_tools_section.js';

vi.mock('../../user_tools/current_user_profile_fetcher.js', () => ({ fetchCurrentUserProfile: vi.fn(async () => ({ user_id: 42 })) }));

test('creates one hidden favorites section and keeps admin tools after it, inside the scrolling region', () => {
    document.body.innerHTML = '<div id="navbar"><div class="top-button-bar"></div>'
        + '<div id="navbarScroll"><div class="navtabs_relative"></div></div></div>';
    const navbar = document.getElementById('navbar');
    const region = document.getElementById('navbarScroll');
    const tabs = region.firstElementChild;
    for (let i = 0; i < 2; i++) {
        const favorites = ensureNavbarFavoritesSection(region, tabs);
        ensureNavbarAdminToolsSection(region, favorites);
    }
    expect([...region.children].map((el) => el.id || el.className)).toEqual(['navtabs_relative', 'navbarFavoritesSection', 'navbarAdminToolsSection']);
    // The controls row stays the menu's only other part: nothing is inserted beside it.
    expect([...navbar.children].map((el) => el.id || el.className)).toEqual(['top-button-bar', 'navbarScroll']);
    expect(document.getElementById('navbarFavoritesSection').hidden).toBe(true);
});

test("both sections join their anchor's own parent even when handed the outer menu", () => {
    document.body.innerHTML = '<div id="navbar"><div class="top-button-bar"></div>'
        + '<div id="navbarScroll"><div class="navtabs_relative"></div></div></div>';
    const navbar = document.getElementById('navbar');
    const favorites = ensureNavbarFavoritesSection(navbar, document.querySelector('.navtabs_relative'));
    ensureNavbarAdminToolsSection(navbar, favorites);
    expect(favorites.parentElement.id).toBe('navbarScroll');
    expect(document.getElementById('navbarAdminToolsSection').previousElementSibling).toBe(favorites);
});

test('renewing the shell removes whole star controls including their inner icons', () => {
    document.body.innerHTML = `<div id="navbar"><div class="navtabs_relative"></div>
        <section id="navbarFavoritesSection"><ul><li>
            <button class="navigation_buttons general_button_admin">Käyttöoikeudet</button>
            <button class="favorite-star"><span class="favorite-star-icon" aria-hidden="true"></span></button>
        </li></ul></section><div id="admin_tools_tree"><div class="node"><div class="node-row">
            <button class="general_button_admin favorite-tool-label">Käyttöoikeudet</button>
            <button class="favorite-star"><span class="favorite-star-icon" aria-hidden="true"></span></button>
        </div></div></div></div>`;
    const originalSection = document.getElementById('navbarFavoritesSection');
    const treeLabel = document.querySelector('#admin_tools_tree .favorite-tool-label');
    const nextSection = ensureNavbarFavoritesSection(document.getElementById('navbar'), document.querySelector('.navtabs_relative'));
    expect(nextSection).toBe(originalSection);
    expect(nextSection.hidden).toBe(true);
    expect(nextSection.childElementCount).toBe(0);
    expect(document.querySelectorAll('.favorite-star, .favorite-star-icon')).toHaveLength(0);
    expect(treeLabel.isConnected).toBe(true);
    expect(treeLabel.textContent).toBe('Käyttöoikeudet');
});
