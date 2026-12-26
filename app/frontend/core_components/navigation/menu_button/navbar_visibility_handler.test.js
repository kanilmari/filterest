// @vitest-environment jsdom
// navbar_visibility_handler.test.js
// Verifies navbar visibility, shared drawer gestures and keyboard focus in jsdom.
// Bridges navbar show/hide interactions, shared topbar listeners, and content-rect-based offsets.
// Exists to prevent regressions where menu-button state or placement drifts after layout changes.

import { beforeEach, describe, expect, test, vi } from "vitest";

const setupScrollPassthroughMock = vi.fn();

async function loadModule() {
    vi.resetModules();
    vi.doMock("../../../reusable_components/scroll_passthrough.js", () => ({
        setupScrollPassthrough: setupScrollPassthroughMock,
    }));

    return import("./navbar_visibility_handler.js");
}

describe("navbar_visibility_handler", () => {
    beforeEach(() => {
        vi.clearAllMocks();
        localStorage.clear();
        document.body.innerHTML = `
            <div class="body_wrapper">
                <div class="body_content" style="max-width: 2560px;">
                    <button id="showMenuButton" aria-controls="navbar">☰</button>
                    <div id="navbar">
                        <div class="top-button-bar">
                            <button id="hideMenuButton">☰</button>
                            <div class="nav-history-buttons">
                                <button id="navBackBtn" disabled>Back</button>
                                <button id="navForwardBtn" disabled>Forward</button>
                            </div>
                        </div>
                        <div id="navbarScroll"></div>
                    </div>
                    <div id="tabs_container"></div>
                </div>
            </div>
        `;

        Object.defineProperty(window, "innerWidth", {
            configurable: true,
            writable: true,
            value: 2000,
        });
    });

    async function mountDrawers() {
        window.innerWidth = 1024;
        const { initNavbar, toggleNavbarVisibility } = await loadModule();
        const { wireOutsidePanelClose } = await import('../../filterbar/filterbar_outside_panel_close.js');
        const { updateOverlayState } = await import('../../../reusable_components/dark_overlay/drawer_backdrop.js');
        initNavbar();
        const tabs = document.getElementById('tabs_container');
        tabs.insertAdjacentHTML('beforeend', `
            <button class="filterbar-fixed-toggle"></button>
            <aside class="filterbar-panel filterbar-panel--hidden"><input></aside>
            <button class="result"></button>`);
        const panel = tabs.querySelector('aside');
        const toggle = tabs.querySelector('.filterbar-fixed-toggle');
        const hidden = 'filterbar-panel--hidden';
        const controller = new AbortController();
        wireOutsidePanelClose({
            panel, fixedToggleButton: toggle, signal: controller.signal,
            isHidden: () => panel.classList.contains(hidden), isNarrowScreen: () => window.innerWidth < 1100,
            onClose: () => panel.classList.add(hidden),
        });
        toggle.onclick = () => {
            panel.classList.toggle(hidden);
            updateOverlayState();
        };
        const overlay = document.getElementById('mobileFilterOverlay');
        const navbar = document.getElementById('navbar');
        function state() {
            return [!navbar.classList.contains('collapsed'), !panel.classList.contains(hidden),
                overlay.classList.contains('mfo-overlay--visible')];
        }
        return { overlay, panel, toggle, state, controller, toggleNavbarVisibility, updateOverlayState };
    }

    test.each([true, false])('backdrop closes only the last opened drawer (menu first %s)', async menuFirst => {
        const { overlay, toggle, state, controller, toggleNavbarVisibility, updateOverlayState } = await mountDrawers();
        try {
            if (menuFirst) toggleNavbarVisibility();
            toggle.click();
            if (!menuFirst) toggleNavbarVisibility();
            updateOverlayState(); // Reconciliation must preserve open order.
            expect(state()).toEqual([true, true, true]);
            overlay.click();
            expect(state()).toEqual([menuFirst, !menuFirst, true]);
            overlay.click();
            expect(state()).toEqual([false, false, false]);
        } finally { controller.abort(); }
    });

    test('a docked filter bar stays open when Escape closes the overlay menu', async () => {
        const { toggle, state, controller, toggleNavbarVisibility, updateOverlayState } = await mountDrawers();
        try {
            window.innerWidth = 1100;
            toggle.click();
            expect(state()).toEqual([false, true, false]);
            toggleNavbarVisibility();
            expect(state()).toEqual([true, true, true]);
            window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }));
            expect(state()).toEqual([false, true, false]);
            window.innerWidth = 1851;
            toggleNavbarVisibility();
            updateOverlayState();
            window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }));
            expect(state()).toEqual([true, true, false]);
        } finally { controller.abort(); }
    });

    test('only a complete primary gesture dismisses and no press or click bubbles through', async () => {
        const { overlay, toggle, state, controller } = await mountDrawers();
        const leaked = vi.fn();
        const result = document.querySelector('.result');
        toggle.click();
        const dispatch = (type, options = {}) => overlay.dispatchEvent(Object.assign(
            new MouseEvent(type, { bubbles: true, detail: 1, ...options }),
            { pointerId: 7, isPrimary: true, pointerType: 'mouse' }));
        try {
            for (const type of ['pointerdown', 'pointerup', 'mousedown', 'mouseup', 'touchstart', 'touchend', 'click']) {
                document.addEventListener(type, leaked, { signal: controller.signal });
            }
            dispatch('pointerup');
            dispatch('click');
            dispatch('pointerdown');
            dispatch('pointercancel');
            dispatch('click');
            dispatch('pointerdown');
            dispatch('pointerup');
            dispatch('click', { ctrlKey: true });
            expect(state()).toEqual([false, true, true]);
            for (const type of ['pointerdown', 'touchstart', 'mousedown', 'pointerup', 'touchend', 'mouseup', 'click']) dispatch(type);
            expect(state()).toEqual([false, false, false]);
            expect(leaked).not.toHaveBeenCalled();
            result.click();
            expect(leaked).toHaveBeenCalledOnce();
        } finally { controller.abort(); }
    });

    test('Escape respects controls and disappearing popups, then closes in order and restores focus', async () => {
        const { panel, toggle, state, controller, toggleNavbarVisibility } = await mountDrawers();
        const escape = (target = document.body) => target.dispatchEvent(
            new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }));
        try {
            toggle.click();
            toggleNavbarVisibility();
            escape(panel.querySelector('input'));
            panel.addEventListener('keydown', event => event.preventDefault(), { once: true });
            escape(panel);
            for (const markup of ['<div role="dialog"></div>', '<div class="filterbar-calendar"></div>',
                '<div class="modal_overlay"></div>', '<div class="vdw-dropdown-list"></div>', '<div role="menu"></div>']) {
                document.body.insertAdjacentHTML('beforeend', markup);
                const popup = document.body.lastElementChild;
                document.addEventListener('keydown', () => popup.remove(), { once: true });
                escape();
            }
            expect(state()).toEqual([true, true, true]);
            escape();
            expect(state()).toEqual([false, true, true]);
            expect(document.activeElement).toBe(document.getElementById('showMenuButton'));
            escape();
            expect(state()).toEqual([false, false, false]);
            expect(document.activeElement).toBe(toggle);
        } finally { controller.abort(); }
    });

    test.each([390, 1280, 1800, 1850, 2000])('site identity never closes the menu; ordinary outside clicks retain the shared policy at %ipx', async width => {
        window.innerWidth = width;
        localStorage.setItem('navVisibleWide', 'true');
        localStorage.setItem('navVisibleNarrow', 'true');
        const { initNavbar } = await loadModule();
        initNavbar();
        const navbar = document.getElementById('navbar');
        const content = document.getElementById('tabs_container');
        for (const className of ['front-page-site-icon', 'front-page-site-name', 'dataset-shared-topbar__site-identity', 'morphing-title__site-name']) {
            const identity = document.createElement('div');
            identity.className = className;
            const nested = document.createElement('span');
            identity.append(nested); content.append(identity);
            nested.click();
            expect(navbar.classList.contains('collapsed')).toBe(false);
            expect(localStorage.getItem(width > 1850 ? 'navVisibleWide' : 'navVisibleNarrow')).toBe('true');
        }
        for (const className of ['filterbar-fixed-toggle', 'hide_filter_bar_button']) {
            const toggle = document.createElement('button');
            toggle.className = className;
            const icon = document.createElement('span');
            toggle.append(icon);
            content.append(toggle);
            // The filter runtime can move its button before the click reaches document.
            toggle.addEventListener('click', () => document.body.append(toggle));
            icon.click();
            expect(navbar.classList.contains('collapsed')).toBe(false);
        }
        // A dataset title that itself opens with the site name ("Serlog.com – Service catalog").
        const prefixedTitle = document.createElement('span');
        prefixedTitle.className = 'morphing-title__dataset-name';
        prefixedTitle.setAttribute('data-site-identity', 'true');
        prefixedTitle.textContent = 'Serlog.com – Service catalog';
        content.append(prefixedTitle);
        prefixedTitle.click();
        expect(navbar.classList.contains('collapsed')).toBe(false);
        expect(localStorage.getItem(width > 1850 ? 'navVisibleWide' : 'navVisibleNarrow')).toBe('true');
        const backdrop = document.getElementById('mobileFilterOverlay');
        expect(backdrop.classList.contains('mfo-overlay--visible')).toBe(width <= 1850);
        backdrop.click();
        expect(navbar.classList.contains('collapsed')).toBe(width <= 1850);
        expect(localStorage.getItem(width > 1850 ? 'navVisibleWide' : 'navVisibleNarrow')).toBe(String(width > 1850));
    });

    test.each([414, 850, 1850, 1851])('only destinations close an overlay, including tree leaves that stop propagation, at %ipx', async width => {
        window.innerWidth = width;
        localStorage.setItem('navVisibleWide', 'true');
        localStorage.setItem('navVisibleNarrow', 'true');
        const { initNavbar, toggleNavbarVisibility } = await loadModule();
        const navbar = document.getElementById('navbar');
        navbar.insertAdjacentHTML('beforeend', `
            <button id="themeToggleBtn"></button><button class="language-button"></button>
            <button class="navbar-section-heading"></button><button class="favorite-star"></button>
            <button class="general_button_nav"><span>Dataset</span></button>
            <button class="general_button_admin"><span>Tool</span></button>
            <button class="navbar-auth-action"><span>Account</span></button>
        `);
        initNavbar();
        for (const button of navbar.querySelectorAll('button:not(#hideMenuButton)')) {
            button.disabled = false;
            button.addEventListener('click', event => event.stopPropagation());
            const label = button.querySelector('span') || button;
            label.click();
            const closed = Boolean(button.querySelector('span')) && width <= 1850;
            expect(navbar.classList.contains('collapsed')).toBe(closed);
            expect(localStorage.getItem('navVisibleWide')).toBe('true');
            if (closed) toggleNavbarVisibility();
        }
    });

    test.each([390, 2000])("a menu asked for from elsewhere opens the navbar and never closes it at %ipx", async width => {
        window.innerWidth = width;
        localStorage.setItem("navVisibleWide", "false");
        localStorage.setItem("navVisibleNarrow", "false");
        const { initNavbar, showNavbarVisibility } = await loadModule();
        initNavbar();
        const navbar = document.getElementById("navbar");
        expect(navbar.classList.contains("collapsed")).toBe(true);
        expect(showNavbarVisibility()).toBe(true);
        expect(navbar.classList.contains("collapsed")).toBe(false);
        // A second request, such as the Page bar's menu with the navbar already open, keeps it open.
        expect(showNavbarVisibility()).toBe(true);
        expect(navbar.classList.contains("collapsed")).toBe(false);
    });

    test("dispatches navbar visibility change events from each persistent navbar button", async () => {
        localStorage.setItem("navVisibleWide", "true");
        const { initNavbar, NAVBAR_VISIBILITY_CHANGED_EVENT } = await loadModule();
        const events = [];
        window.addEventListener(NAVBAR_VISIBILITY_CHANGED_EVENT, (event) => {
            events.push(event.detail?.isVisible);
        });

        initNavbar();
        document.getElementById("hideMenuButton").click();
        document.getElementById("showMenuButton").click();

        expect(events.slice(-2)).toEqual([false, true]);
        expect(document.getElementById("hideMenuButton").getAttribute("aria-hidden")).toBe("false");
        expect(document.getElementById("hideMenuButton").tabIndex).toBe(0);
    });

    test.each([390, 1280])('Home returns focus after a toggle, Enter or pointer click on its current link at %ipx', async width => {
        window.innerWidth = width;
        const { initNavbar } = await loadModule();
        localStorage.setItem('navVisibleNarrow', 'false');
        const bar = document.createElement('div');
        bar.className = width <= 700 ? 'front-page-phone-topbar' : 'front-page-top-row';
        document.getElementById('tabs_container').append(bar);
        const show = document.getElementById('showMenuButton'); bar.append(show);
        initNavbar(); show.focus(); show.click();
        expect(document.activeElement).toBe(document.getElementById('hideMenuButton'));
        document.getElementById('hideMenuButton').click();
        expect(document.activeElement).toBe(show);

        const navbar = document.getElementById('navbar');
        navbar.insertAdjacentHTML('beforeend', '<nav id="navbarFrontPage"><a href="/" aria-current="page">Home</a></nav>');
        const home = navbar.querySelector('a');
        home.addEventListener('click', event => event.preventDefault());
        for (const detail of [0, 1]) { // Enter and a primary pointer click.
            show.click();
            home.focus();
            home.dispatchEvent(new MouseEvent('click', { bubbles: true, cancelable: true, detail }));
            expect(navbar.classList.contains('collapsed')).toBe(true);
            expect(show.getAttribute('aria-hidden')).toBe('false');
            expect(document.activeElement).toBe(show);
        }
    });

    test('destination close recovers any remaining drawer focus and preserves focus chosen by the view', async () => {
        window.innerWidth = 414;
        const { initNavbar, NAVBAR_VISIBILITY_CHANGED_EVENT } = await loadModule();
        const navbar = document.getElementById('navbar');
        const show = document.getElementById('showMenuButton');
        const destination = document.createElement('button');
        destination.className = 'general_button_nav';
        navbar.append(destination);
        const nextControl = document.createElement('button');
        document.getElementById('tabs_container').append(nextControl);
        initNavbar();

        show.click();
        destination.focus();
        window.addEventListener(NAVBAR_VISIBILITY_CHANGED_EVENT, () => nextControl.focus(), { once: true });
        destination.dispatchEvent(new MouseEvent('click', { bubbles: true, detail: 1 }));
        expect(navbar.classList.contains('collapsed')).toBe(true);
        expect(document.activeElement).toBe(nextControl);

        show.click();
        // The clicked destination may differ from the previously focused menu item.
        const back = document.getElementById('navBackBtn');
        back.disabled = false;
        back.focus();
        destination.dispatchEvent(new MouseEvent('click', { bubbles: true, detail: 1 }));
        expect(navbar.classList.contains('collapsed')).toBe(true);
        expect(document.activeElement).toBe(show);
    });

    test('a fast tab press recovers focus after the browser focuses the pressed button', async () => {
        window.innerWidth = 414;
        const { initNavbar, closeOverlayNavbarOnNavigation } = await loadModule();
        const navbar = document.getElementById('navbar');
        const show = document.getElementById('showMenuButton');
        const tab = document.createElement('button');
        navbar.append(tab);
        tab.addEventListener('mousedown', closeOverlayNavbarOnNavigation);
        initNavbar();
        show.click();
        tab.dispatchEvent(new MouseEvent('mousedown', { bubbles: true, button: 0 }));
        tab.focus(); // The browser's default mousedown action follows the tab handler.
        await new Promise(resolve => requestAnimationFrame(resolve));
        expect(navbar.classList.contains('collapsed')).toBe(true);
        expect(document.activeElement).toBe(show);
    });

    test.each([700, 701])('drawer wheel and Home scroll locking respect the 700px boundary at %ipx', async width => {
        const real = await vi.importActual('../../../reusable_components/scroll_passthrough.js');
        setupScrollPassthroughMock.mockImplementationOnce(real.setupScrollPassthrough);
        window.innerWidth = width;
        const media = new EventTarget(); media.matches = width <= 700;
        vi.stubGlobal('matchMedia', () => media);
        const { initNavbar, toggleNavbarVisibility } = await loadModule();
        const { mountFrontPagePhoneLayout } = await import('../../front_page/front_page_phone_layout.js');
        document.getElementById('tabs_container').innerHTML = '<div class="front-page">'
            + '<div class="front-page-top-row"><div class="front-page-top-row__identity">'
            + '<div class="dataset-shared-topbar__menu-slot"></div><span>Matkailu</span></div><nav></nav></div>'
            + '<div class="front-page-scroller scrollable_content"><p>Story</p></div></div>';
        const row = document.querySelector('.front-page-top-row');
        row.querySelector('.dataset-shared-topbar__menu-slot').append(document.getElementById('showMenuButton'));
        const scroller = document.querySelector('.front-page-scroller');
        scroller.scrollBy = vi.fn(); scroller.scrollTop = 125;
        localStorage.setItem('navVisibleNarrow', 'false');
        initNavbar();
        const layout = mountFrontPagePhoneLayout(row, scroller);
        try {
            toggleNavbarVisibility();
            expect(scroller.classList.contains('front-page-scroller--drawer-open')).toBe(width <= 700);
            expect(scroller.scrollTop).toBe(125);
            const navbar = document.getElementById('navbar');
            const wheel = new WheelEvent('wheel', { deltaY: 100, bubbles: true, cancelable: true });
            navbar.dispatchEvent(wheel);
            expect(wheel.defaultPrevented).toBe(width > 700);
            expect(scroller.scrollBy).toHaveBeenCalledTimes(width > 700 ? 1 : 0);
            // A long drawer always retains native scrolling in its region, including above 700px.
            const region = document.getElementById('navbarScroll');
            Object.defineProperty(region, 'scrollHeight', { value: 1000, configurable: true });
            region.scrollBy = vi.fn();
            const nativeWheel = new WheelEvent('wheel', { deltaY: 100, bubbles: true, cancelable: true });
            region.dispatchEvent(nativeWheel);
            expect(nativeWheel.defaultPrevented).toBe(false);
            // Over the fixed controls row the wheel moves the region, on both sides of 700px.
            const rowWheel = new WheelEvent('wheel', { deltaY: 100, bubbles: true, cancelable: true });
            document.getElementById('hideMenuButton').dispatchEvent(rowWheel);
            expect(rowWheel.defaultPrevented).toBe(true);
            expect(region.scrollBy).toHaveBeenCalledWith({ top: 100 });
            expect(scroller.scrollBy).toHaveBeenCalledTimes(width > 700 ? 1 : 0);
            scroller.scrollTop = 999;
            toggleNavbarVisibility();
            expect(scroller.classList.contains('front-page-scroller--drawer-open')).toBe(false);
            expect(scroller.scrollTop).toBe(width <= 700 ? 125 : 999);
            // Resize or deactivation with an open drawer also releases the lock.
            toggleNavbarVisibility();
            media.matches = false; media.dispatchEvent(new Event('change'));
            expect(scroller.classList.contains('front-page-scroller--drawer-open')).toBe(false);
            media.matches = true; media.dispatchEvent(new Event('change'));
            expect(scroller.classList.contains('front-page-scroller--drawer-open')).toBe(true);
            layout.destroy();
            expect(scroller.classList.contains('front-page-scroller--drawer-open')).toBe(false);
            window.dispatchEvent(new Event('navbar-visibility-changed'));
            expect(scroller.classList.contains('front-page-scroller--drawer-open')).toBe(false);
        } finally { layout.destroy(); vi.unstubAllGlobals(); }
    });

    test("starts the fallback fade in the same task that announces it", async () => {
        localStorage.setItem('navVisibleWide', 'true');
        const { initNavbar } = await loadModule();
        initNavbar();
        document.getElementById('hideMenuButton').click();
        const source = document.getElementById('showMenuButton');
        expect(source.getAttribute('aria-hidden')).toBe('false');
        expect(source.tabIndex).toBe(0);
        expect(source.classList.contains('menu-toggle-visible')).toBe(true);
        expect(document.getElementById('hideMenuButton').getAttribute('aria-hidden')).toBe('true');
        expect(document.getElementById('hideMenuButton').tabIndex).toBe(-1);
    });

    // Owner 14.10.2026: Home uses the panel closer while open and its borrowed opener while hidden.
    test.each([320, 706, 1440, 2000])("Home at %ipx announces exactly one toggle through open, close and reconciliation", async width => {
        window.innerWidth = width;
        const row = document.createElement('div');
        row.className = 'front-page-top-row';
        document.getElementById('tabs_container').append(row);
        const button = document.getElementById('showMenuButton');
        const close = document.getElementById('hideMenuButton');
        row.append(button);
        localStorage.setItem('navVisibleNarrow', 'true');
        localStorage.setItem('navVisibleWide', 'true');
        const { initNavbar, syncNavbarMenuButtonAccessibility } = await loadModule();
        initNavbar();
        expect(close.getAttribute('aria-hidden')).toBe('false');
        expect(close.tabIndex).toBe(0);
        for (const expanded of [true, false, true]) {
            syncNavbarMenuButtonAccessibility();
            expect(button.getAttribute('aria-expanded')).toBe(String(expanded));
            expect(button.getAttribute('aria-hidden')).toBe(String(expanded));
            expect(button.tabIndex).toBe(expanded ? -1 : 0);
            expect(button.classList.contains('menu-toggle-visible')).toBe(!expanded);
            expect(close.getAttribute('aria-hidden')).toBe(String(!expanded));
            expect(close.tabIndex).toBe(expanded ? 0 : -1);
            expect(close.getAttribute('aria-expanded')).toBe(String(expanded));
            const visible = expanded ? close : button;
            visible.focus(); visible.click();
            expect(document.activeElement).toBe(expanded ? button : close);
        }
    });

    // Borrowing must no longer suppress the menu bar's own open-state control.
    test("keeps the open panel closer accessible when Home borrows and returns the toggle", async () => {
        const { initNavbar, syncNavbarMenuButtonAccessibility } = await loadModule();
        const button = document.getElementById('showMenuButton');
        const close = document.getElementById('hideMenuButton');
        const row = document.createElement('div');
        row.className = 'front-page-top-row';
        document.getElementById('tabs_container').append(row);
        initNavbar();
        expect(close.getAttribute('aria-hidden')).toBe('false');
        row.append(button); syncNavbarMenuButtonAccessibility();
        expect(close.getAttribute('aria-hidden')).toBe('false');
        expect(close.tabIndex).toBe(0);
        document.querySelector('.body_content').append(button); syncNavbarMenuButtonAccessibility();
        expect(close.getAttribute('aria-hidden')).toBe('false');
        expect(close.tabIndex).toBe(0);
        expect(button.getAttribute('aria-hidden')).toBe('true');
    });

    // Initial entrance must expose the same closer as any subsequent open state.
    test("keeps Home's panel closer accessible during initial navbar entrance", async () => {
        document.querySelector('.body_content').dataset.navbarInitialOpen = 'true';
        const row = document.createElement('div');
        row.className = 'front-page-top-row';
        document.getElementById('tabs_container').append(row);
        const button = document.getElementById('showMenuButton');
        row.append(button);
        const { initNavbar } = await loadModule();
        initNavbar();
        const close = document.getElementById('hideMenuButton');
        expect(close.getAttribute('aria-hidden')).toBe('false');
        expect(close.tabIndex).toBe(0);
        expect(button.getAttribute('aria-hidden')).toBe('true');
        expect(button.tabIndex).toBe(-1);
    });

    test('Home reconciliation follows the mounted navbar state and preserves unrelated focus', async () => {
        const { syncNavbarMenuButtonAccessibility } = await loadModule();
        const row = document.createElement('div'); row.className = 'front-page-top-row';
        document.getElementById('tabs_container').append(row);
        const button = document.getElementById('showMenuButton'); row.append(button);
        const navbar = document.getElementById('navbar');
        const close = document.getElementById('hideMenuButton');
        const destination = document.createElement('button'); row.append(destination); destination.focus();
        for (const collapsed of [true, false, true]) {
            navbar.classList.toggle('collapsed', collapsed); syncNavbarMenuButtonAccessibility();
            expect(button.getAttribute('aria-hidden')).toBe(String(!collapsed));
            expect(close.getAttribute('aria-hidden')).toBe(String(collapsed));
            expect(document.activeElement).toBe(destination);
        }
    });

    test("keeps only the menu button for the current navbar context reachable", async () => {
        localStorage.setItem("navVisibleWide", "true");
        const { initNavbar } = await loadModule();
        const navbar = document.getElementById("navbar");
        const showButton = document.getElementById("showMenuButton");
        const hideButton = document.getElementById("hideMenuButton");

        initNavbar();

        expect(showButton.classList.contains("menu-toggle-visible")).toBe(false);
        expect(showButton.getAttribute("aria-hidden")).toBe("true");
        expect(showButton.getAttribute("aria-expanded")).toBe("true");
        expect(showButton.tabIndex).toBe(-1);
        expect(hideButton.getAttribute("aria-hidden")).toBe("false");
        expect(hideButton.tabIndex).toBe(0);

        hideButton.click();

        expect(navbar.classList.contains("collapsed")).toBe(true);
        expect(showButton.getAttribute("aria-expanded")).toBe("false");
        expect(showButton.tabIndex).toBe(0);
        expect(hideButton.getAttribute("aria-hidden")).toBe("true");
        expect(hideButton.tabIndex).toBe(-1);

        showButton.click();

        expect(navbar.classList.contains("collapsed")).toBe(false);
        expect(showButton.getAttribute("aria-expanded")).toBe("true");
        expect(showButton.tabIndex).toBe(-1);
        expect(hideButton.getAttribute("aria-hidden")).toBe("false");
        expect(hideButton.tabIndex).toBe(0);
    });

    test("suppresses the floating fallback while a persistent topbar button owns the context", async () => {
        localStorage.setItem("navVisibleWide", "false");
        const {
            initNavbar,
            syncNavbarMenuButtonAccessibility,
        } = await loadModule();
        const showButton = document.getElementById("showMenuButton");

        initNavbar();
        expect(showButton.getAttribute("aria-hidden")).toBe("false");
        expect(showButton.tabIndex).toBe(0);
        expect(document.documentElement.style.getPropertyValue("--menu-button-search-offset"))
            .toBe("68px");

        showButton.classList.add("shared-topbar-menu-source-hidden");
        syncNavbarMenuButtonAccessibility();

        expect(showButton.getAttribute("aria-hidden")).toBe("true");
        expect(showButton.tabIndex).toBe(-1);
        expect(showButton.classList.contains("menu-toggle-visible")).toBe(false);
        expect(document.documentElement.style.getPropertyValue("--menu-button-search-offset"))
            .toBe("0px");
    });

    test("leaves the floating menu button's fixed inset to CSS", async () => {
        const { updateShowMenuButtonPosition } = await loadModule();
        const bodyContent = document.querySelector(".body_content");
        const showButton = document.getElementById("showMenuButton");

        bodyContent.getBoundingClientRect = vi.fn(() => ({
            left: 120,
            width: 1800,
            top: 0,
            right: 1920,
            bottom: 0,
            height: 0,
        }));
        showButton.getBoundingClientRect = vi.fn(() => ({
            width: 44,
            top: 0,
            left: 0,
            right: 44,
            bottom: 44,
            height: 44,
        }));

        updateShowMenuButtonPosition();

        expect(showButton.style.left).toBe("");
        expect(document.documentElement.style.getPropertyValue("--menu-button-search-offset")).toBe("0px");
    });

    test("keeps collapsed navbar marked incomplete until the slide-out transition finishes", async () => {
        Object.defineProperty(window, "innerWidth", {
            configurable: true,
            writable: true,
            value: 1400,
        });
        localStorage.setItem("navVisibleNarrow", "true");

        const { initNavbar } = await loadModule();
        const navbar = document.getElementById("navbar");

        initNavbar();
        document.getElementById("mobileFilterOverlay").click();

        expect(navbar.classList.contains("collapsed")).toBe(true);
        expect(navbar.classList.contains("navbar-collapse-complete")).toBe(false);

        const transitionEndEvent = new Event("transitionend", { bubbles: true });
        Object.defineProperty(transitionEndEvent, "propertyName", { value: "transform" });
        navbar.dispatchEvent(transitionEndEvent);

        expect(navbar.classList.contains("navbar-collapse-complete")).toBe(true);
    });

    test("keeps the opening cursor lock transient without enabling disabled controls", async () => {
        localStorage.setItem("navVisibleWide", "true");
        const { initNavbar } = await loadModule();
        const navbar = document.getElementById("navbar");
        const showButton = document.getElementById("showMenuButton");
        const hideButton = document.getElementById("hideMenuButton");
        const backButton = document.getElementById("navBackBtn");
        const forwardButton = document.getElementById("navForwardBtn");

        initNavbar();
        hideButton.click();
        expect(navbar.classList.contains("navbar-opening")).toBe(false);

        showButton.click();
        expect(navbar.classList.contains("navbar-opening")).toBe(true);
        expect(backButton.disabled).toBe(true);
        expect(forwardButton.disabled).toBe(true);

        const unrelatedTransition = new Event("transitionend", { bubbles: true });
        Object.defineProperty(unrelatedTransition, "propertyName", { value: "opacity" });
        navbar.dispatchEvent(unrelatedTransition);
        expect(navbar.classList.contains("navbar-opening")).toBe(true);

        const transformTransition = new Event("transitionend", { bubbles: true });
        Object.defineProperty(transformTransition, "propertyName", { value: "transform" });
        navbar.dispatchEvent(transformTransition);
        expect(navbar.classList.contains("navbar-opening")).toBe(false);
        expect(backButton.disabled).toBe(true);
        expect(forwardButton.disabled).toBe(true);

        hideButton.click();
        showButton.click();
        expect(navbar.classList.contains("navbar-opening")).toBe(true);
        hideButton.click();
        expect(navbar.classList.contains("navbar-opening")).toBe(false);
    });

    test.each([
        ["dev", "DEV", "environment-badge--dev"],
        ["test", "TEST", "environment-badge--test"],
        ["qa", "QA", "environment-badge--qa"],
    ])("adds the selected %s environment badge once", async (environment, label, modifier) => {
        document.head.innerHTML = `<meta name="installation-environment" content="${environment}">`;
        const { addEnvironmentBadgeIfNeeded } = await loadModule();
        addEnvironmentBadgeIfNeeded();
        addEnvironmentBadgeIfNeeded();
        const topbarButtonHost = document.createElement("div");
        topbarButtonHost.innerHTML = '<button data-navbar-menu-button="true">☰</button>';
        document.body.appendChild(topbarButtonHost);
        addEnvironmentBadgeIfNeeded(topbarButtonHost);
        const badges = document.querySelectorAll(".environment-badge");
        expect(badges).toHaveLength(3);
        expect(badges[0].textContent).toBe(label);
        expect(badges[0].classList.contains(modifier)).toBe(true);
    });

    test("does not add an environment badge in production", async () => {
        document.head.innerHTML = '<meta name="installation-environment" content="prod">';
        const { addEnvironmentBadgeIfNeeded } = await loadModule();
        addEnvironmentBadgeIfNeeded();
        expect(document.querySelector(".environment-badge")).toBeNull();
    });
});
