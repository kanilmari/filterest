// @vitest-environment jsdom
// navigation_fit_controller.test.js
// Proves prefix fitting and remeasurement when space and translated copy change.
// Uses measured button widths with real hiding, focus and lifetime behaviour.
import { afterEach, expect, test, vi } from 'vitest';
import { countFittingNavigationButtons, createNavigationFitController } from './navigation_fit_controller.js';
import { mountFrontPagePhoneLayout } from '../../front_page/front_page_phone_layout.js';
afterEach(() => { vi.restoreAllMocks(); vi.useRealTimers(); document.body.replaceChildren(); });

// Owner 14.10.2026: Home focus follows the visible closer or opener, as on dataset pages.
test.each([
    { owner: 'Home hidden menu', closeHidden: 'true', target: 'showMenuButton' },
    { owner: 'Home open menu', closeHidden: 'false', target: 'hideMenuButton' },
    { owner: 'dataset', closeHidden: 'false', target: 'hideMenuButton' },
    { owner: 'dataset shared topbar', closeHidden: 'false', target: 'sharedMenuButton' },
])('$owner hands focus to $target before hiding a trailing destination', async ({ owner, closeHidden, target }) => {
    vi.useFakeTimers();
    const homeOwnsMenu = owner.startsWith('Home');
    document.body.innerHTML = `
        ${target === 'sharedMenuButton' ? '<button id="sharedMenuButton" data-navbar-menu-button="true" aria-hidden="false">Menu</button>' : ''}
        <div id="navbar"><button id="hideMenuButton" aria-hidden="${closeHidden}">Close</button></div>
        <div class="${homeOwnsMenu ? 'front-page-top-row' : 'dataset-hero'}">
            <button id="showMenuButton" aria-hidden="${target === 'showMenuButton' ? 'false' : 'true'}">Menu</button>
            <nav><button>Matkainfo</button><button>Matkatarjoukset</button><button>Blogit</button></nav>
        </div>`;
    const element = document.querySelector('nav');
    const close = document.getElementById('hideMenuButton');
    const closeFocus = vi.spyOn(close, 'focus');
    if (closeHidden === 'true') close.style.display = 'none';
    if (target !== 'showMenuButton') document.getElementById('showMenuButton').style.display = 'none';
    const row = element.parentElement;
    const scroller = document.createElement('div');
    if (homeOwnsMenu) {
        scroller.className = 'front-page-scroller';
        document.body.append(scroller);
        scroller.append(row);
    }
    let availableWidth = 400;
    vi.spyOn(element, 'clientWidth', 'get').mockImplementation(() => availableWidth);
    const buttons = [...element.children];
    buttons.forEach(button => vi.spyOn(button, 'getBoundingClientRect').mockReturnValue({ width: 100 }));
    const fit = createNavigationFitController(element);
    try {
        fit.sync(); await vi.advanceTimersByTimeAsync(20);
        expect(buttons.map(button => button.hidden)).toEqual([false, false, false]);
        buttons[2].focus();
        expect(document.activeElement).toBe(buttons[2]);
        scroller.classList.remove('front-page-scroller'); availableWidth = 250;
        window.dispatchEvent(new Event('resize')); await vi.advanceTimersByTimeAsync(20);
        expect(buttons.map(button => button.hidden)).toEqual([false, false, true]);
        expect(document.activeElement).toBe(document.getElementById(target));
        expect(window.getComputedStyle(document.activeElement).display).not.toBe('none');
        if (homeOwnsMenu) {
            expect(closeFocus).toHaveBeenCalledTimes(target === 'hideMenuButton' ? 1 : 0);
            scroller.classList.add('front-page-scroller');
            window.dispatchEvent(new Event('resize')); await vi.advanceTimersByTimeAsync(20);
            expect(buttons.map(button => button.hidden)).toEqual([false, false, false]);
        }
    } finally { fit.destroy(); }
});

test('only the projected Home phone navigation restores destinations hidden by a narrower desktop row', async () => {
    vi.useFakeTimers();
    const home = document.createElement('div');
    home.className = 'front-page-top-row';
    const element = document.createElement('nav');
    element.innerHTML = '<button>Matkainfo</button><button>Matkatarjoukset</button><button>Blogit</button>';
    home.append(element);
    const scroller = document.createElement('div'); scroller.className = 'front-page-scroller';
    document.body.append(home, scroller);
    const buttons = [...element.children];
    vi.spyOn(element, 'clientWidth', 'get').mockReturnValue(120);
    for (const button of buttons) vi.spyOn(button, 'getBoundingClientRect').mockReturnValue({ width: 70 });
    const link = document.createElement('a'); link.className = 'top-nav-home-button';
    const homeMeasurement = vi.spyOn(link, 'getBoundingClientRect').mockImplementation(() =>
        ({ width: link.classList.contains('top-nav-home-button--compact') ? 44 : 100 }));
    element.prepend(link);
    const fit = createNavigationFitController(element);
    try {
        fit.sync(); await vi.advanceTimersByTimeAsync(20);
        expect(buttons.map(button => button.hidden)).toEqual([false, true, true]);
        expect(link.classList.contains('top-nav-home-button--compact')).toBe(true);
        link.classList.remove('top-nav-home-button--compact');
        homeMeasurement.mockClear();
        scroller.append(home);
        fit.sync(); await vi.advanceTimersByTimeAsync(20);
        expect(buttons.map(button => button.hidden)).toEqual([false, false, false]);
        expect(link.classList.contains('top-nav-home-button--compact')).toBe(false);
        expect(homeMeasurement).not.toHaveBeenCalled();
        // A dataset projection still fits horizontally, even inside the scroller.
        home.className = 'dataset-hero';
        fit.sync(); await vi.advanceTimersByTimeAsync(20);
        expect(buttons.map(button => button.hidden)).toEqual([false, true, true]);
        home.className = 'front-page-top-row';
        document.body.append(home);
        fit.sync(); await vi.advanceTimersByTimeAsync(20);
        expect(buttons.map(button => button.hidden)).toEqual([false, true, true]);
    } finally { fit.destroy(); }
});

test('hides only whole trailing buttons with their inter-button gaps', () => {
    expect(countFittingNavigationButtons([100, 130, 150], 396, 8)).toBe(3);
    expect(countFittingNavigationButtons([100, 130, 150], 395, 8)).toBe(2);
    expect(countFittingNavigationButtons([100, 130, 150], 237, 8)).toBe(1);
    expect(countFittingNavigationButtons([100], 99)).toBe(0);
});

test('Home ancestry survives projection into the phone scroller and restores every destination', async () => {
    vi.useFakeTimers();
    const media = { matches: true, addEventListener: vi.fn(), removeEventListener: vi.fn() };
    vi.stubGlobal('matchMedia', () => media);
    document.body.innerHTML = '<div class="front-page"><div class="front-page-top-row">'
        + '<div class="front-page-top-row__identity"><div class="dataset-shared-topbar__menu-slot"></div></div>'
        + '<nav><button>Matkainfo</button><button hidden>Matkatarjoukset</button></nav></div>'
        + '<div class="front-page-scroller"></div></div>';
    const row = document.querySelector('.front-page-top-row');
    const scroller = document.querySelector('.front-page-scroller');
    const projection = mountFrontPagePhoneLayout(row, scroller);
    const nav = row.querySelector('nav');
    const fit = createNavigationFitController(nav);
    try {
        expect(nav.closest('.front-page-scroller')).toBe(scroller);
        expect(scroller.firstElementChild.className).toBe('front-page-phone-topbar');
        expect(nav.closest('.front-page-top-row')).toBe(row);
        fit.sync(); await vi.advanceTimersByTimeAsync(20);
        expect([...nav.children].map(button => button.hidden)).toEqual([false, false]);
    } finally { fit.destroy(); projection.destroy(); vi.unstubAllGlobals(); }
});

test('reserves the Home link before dataset fitting and restores space when it moves away', async () => {
    vi.useFakeTimers();
    const element = document.createElement('nav');
    element.innerHTML = '<button>First</button><button>Second</button>';
    document.body.append(element);
    vi.spyOn(element, 'clientWidth', 'get').mockReturnValue(220);
    const buttons = [...element.children];
    buttons.forEach(button => vi.spyOn(button, 'getBoundingClientRect').mockReturnValue({ width: 100 }));
    const home = document.createElement('a'); home.className = 'top-nav-home-button'; home.href = '/';
    vi.spyOn(home, 'getBoundingClientRect').mockReturnValue({ width: 44 });
    const fit = createNavigationFitController(element);
    try {
        element.prepend(home); await vi.advanceTimersByTimeAsync(30);
        expect(buttons.map(button => button.hidden)).toEqual([false, true]);
        expect(home.hidden).toBe(false);
        home.remove(); await vi.advanceTimersByTimeAsync(30);
        expect(buttons.map(button => button.hidden)).toEqual([false, false]);
    } finally { fit.destroy(); }
});

test('remeasures hidden buttons after translation, restores on grow, and gives focus to menu', async () => {
    vi.useFakeTimers();
    const element = document.createElement('nav');
    element.style.columnGap = '8px';
    element.innerHTML = '<button>Matkainfo</button><button>Matkatarjoukset</button><button>Blogit</button>';
    document.body.innerHTML = '<button id="showMenuButton">Menu</button>';
    document.body.append(element);
    let availableWidth = 400;
    let widths = [100, 130, 150];
    Object.defineProperty(element, 'clientWidth', { get: () => availableWidth });
    const buttons = [...element.children];
    buttons.forEach((button, index) => vi.spyOn(button, 'getBoundingClientRect').mockImplementation(() => ({ width: widths[index] })));
    const fit = createNavigationFitController(element);
    fit.sync(); await vi.advanceTimersByTimeAsync(20);
    expect(buttons.map(button => button.hidden)).toEqual([false, false, false]);
    buttons[2].focus(); availableWidth = 250;
    window.dispatchEvent(new Event('resize')); await vi.advanceTimersByTimeAsync(20);
    expect(buttons.map(button => button.hidden)).toEqual([false, false, true]);
    expect(document.activeElement.id).toBe('showMenuButton');
    widths = [160, 180, 200]; fit.sync(); await vi.advanceTimersByTimeAsync(20);
    expect(buttons.map(button => button.hidden)).toEqual([false, true, true]);
    availableWidth = 600; fit.sync(); await vi.advanceTimersByTimeAsync(20);
    expect(buttons.every(button => !button.hidden)).toBe(true);
    expect(buttons.every(button => !button.hasAttribute('style'))).toBe(true);
    fit.destroy(); availableWidth = 100;
    window.dispatchEvent(new Event('resize')); await vi.advanceTimersByTimeAsync(20);
    expect(buttons.every(button => !button.hidden)).toBe(true);
});

test('restores caller styles through CSSOM when CSP rejects style-attribute writes', async () => {
    vi.useFakeTimers();
    const element = document.createElement('nav');
    element.innerHTML = '<button>First</button><button>Second</button>';
    document.body.append(element);
    Object.defineProperty(element, 'clientWidth', { value: 250 });
    const buttons = [...element.children];
    buttons[0].style.setProperty('color', 'red', 'important');
    buttons[0].style.padding = '6px';
    const originalStyle = buttons[0].style.cssText;
    buttons.forEach(button => {
        vi.spyOn(button, 'getBoundingClientRect').mockReturnValue({ width: 100 });
        const setAttribute = button.setAttribute.bind(button);
        vi.spyOn(button, 'setAttribute').mockImplementation((name, value) => {
            if (name === 'style') throw new Error('CSP rejects a style attribute');
            setAttribute(name, value);
        });
    });
    const fit = createNavigationFitController(element);
    try {
        fit.sync(); await vi.advanceTimersByTimeAsync(20);
        expect(buttons[0].style.cssText).toBe(originalStyle);
        expect(buttons[1].hasAttribute('style')).toBe(false);
        expect(buttons.every(button => !button.hidden && button.style.visibility !== 'hidden')).toBe(true);
    } finally { fit.destroy(); }
});

test('Home hides only its visual label when the first translated dataset would not fit, then restores it', async () => {
    vi.useFakeTimers();
    document.body.innerHTML = '<nav><a href="/" class="top-nav-home-button" aria-label="Site name">Site name</a><button>Dataset</button></nav>';
    const row = document.querySelector('nav');
    const home = row.querySelector('a');
    let available = 150;
    vi.spyOn(row, 'clientWidth', 'get').mockImplementation(() => available);
    vi.spyOn(home, 'getBoundingClientRect').mockImplementation(() => ({
        width: home.classList.contains('top-nav-home-button--compact') ? 36 : 100,
    }));
    vi.spyOn(row.querySelector('button'), 'getBoundingClientRect').mockReturnValue({ width: 100 });
    const fit = createNavigationFitController(row);
    try {
        fit.sync(); await vi.advanceTimersByTimeAsync(30);
        expect(home.classList.contains('top-nav-home-button--compact')).toBe(true);
        expect(row.querySelector('button').hidden).toBe(false);
        expect(home.getAttribute('aria-label')).toBe('Site name');
        available = 300; fit.sync(); await vi.advanceTimersByTimeAsync(30);
        expect(home.classList.contains('top-nav-home-button--compact')).toBe(false);
        expect(row.querySelector('button').hidden).toBe(false);
    } finally { fit.destroy(); }
});

test('a live Home site-name change refits the existing row without waiting for a resize', async () => {
    vi.useFakeTimers();
    document.body.innerHTML = '<nav><a href="/" class="top-nav-home-button">Home</a><button>Dataset</button></nav>';
    const row = document.querySelector('nav'); const home = row.querySelector('a');
    vi.spyOn(row, 'clientWidth', 'get').mockReturnValue(150);
    vi.spyOn(row.querySelector('button'), 'getBoundingClientRect').mockReturnValue({ width: 100 });
    vi.spyOn(home, 'getBoundingClientRect').mockImplementation(() => ({ width:
        home.textContent === 'Home' || home.classList.contains('top-nav-home-button--compact') ? 40 : 100,
    }));
    const fit = createNavigationFitController(row);
    try {
        fit.sync(); await vi.advanceTimersByTimeAsync(30);
        expect(home.classList.contains('top-nav-home-button--compact')).toBe(false);
        home.textContent = 'Long current site name';
        await vi.advanceTimersByTimeAsync(30);
        expect(home.classList.contains('top-nav-home-button--compact')).toBe(true);
        expect(row.querySelector('button').hidden).toBe(false);
    } finally { fit.destroy(); }
});

// Owner 21.11.2026: Home's buttons flicked sideways for one frame whenever the menu
// slot appeared or disappeared, because the refit waited for the next frame.
test('a resize refits Home before paint and watches newly found edges only from the next frame', async () => {
    vi.useFakeTimers();
    const observers = [];
    vi.stubGlobal('ResizeObserver', class {
        constructor(callback) { this.callback = callback; this.targets = []; observers.push(this); }
        observe(target) { this.targets.push(target); }
        unobserve(target) { this.targets = this.targets.filter(observed => observed !== target); }
        disconnect() { this.targets = []; }
    });
    document.body.innerHTML = '<div class="front-page"><div class="front-page-top-row">'
        + '<div class="front-page-top-row__identity"></div>'
        + '<nav class="hero-dataset-tabs"><a href="/info">Matkainfo</a><a href="/blogs">Blogit</a></nav>'
        + '<div class="filterbar-inline-hero__actions"></div></div></div>';
    const row = document.querySelector('.front-page-top-row');
    const [identity, nav, actions] = row.children;
    // The identity grows by the 44px menu slot and its 8px gap; the nav box gives way.
    let identityWidth = 100;
    const box = (left, right) => ({ left, right, width: right - left, top: 0, bottom: 40 });
    vi.spyOn(row, 'getBoundingClientRect').mockImplementation(() => box(0, 1000));
    vi.spyOn(identity, 'getBoundingClientRect').mockImplementation(() => box(0, identityWidth));
    vi.spyOn(actions, 'getBoundingClientRect').mockImplementation(() => box(1000, 1000));
    vi.spyOn(nav, 'getBoundingClientRect').mockImplementation(() => box(identityWidth + 8, 1000));
    vi.spyOn(nav, 'clientWidth', 'get').mockImplementation(() => 1000 - identityWidth - 8);
    for (const link of nav.children) vi.spyOn(link, 'getBoundingClientRect').mockReturnValue(box(0, 100));
    const fit = createNavigationFitController(nav);
    const [observer] = observers;
    try {
        observer.callback([]);
        // Centred in the 1000px row: 400px, while the nav box alone would centre at 454px.
        expect(nav.style.getPropertyValue('--dataset-navigation-offset')).toBe('-54px');
        expect(observer.targets).toEqual([nav]);
        await vi.advanceTimersByTimeAsync(20);
        expect(observer.targets).toEqual([nav, row, identity, actions]);
        identityWidth = 152;
        observer.callback([]);
        expect(nav.style.getPropertyValue('--dataset-navigation-offset')).toBe('-80px');
        expect(nav.classList.contains('hero-dataset-tabs--centered')).toBe(true);
        await vi.advanceTimersByTimeAsync(20);
        expect(observer.targets).toHaveLength(4);
    } finally { fit.destroy(); vi.unstubAllGlobals(); }
});

// Codex review 21.11.2026: hiding the last visible destination inside the resize
// callback changes the row's own height, which the browser reports as a loop error.
test('a refit that changes the row itself observes the row afresh from the next frame', async () => {
    vi.useFakeTimers();
    const observers = [];
    vi.stubGlobal('ResizeObserver', class {
        constructor(callback) { this.callback = callback; this.targets = []; observers.push(this); }
        observe(target) { this.targets.push(target); }
        unobserve(target) { this.targets = this.targets.filter(observed => observed !== target); }
        disconnect() { this.targets = []; }
    });
    document.body.innerHTML = '<nav><a href="/info">Matkainfo</a></nav>';
    const nav = document.querySelector('nav');
    const [link] = nav.children;
    let available = 150;
    vi.spyOn(nav, 'clientWidth', 'get').mockImplementation(() => available);
    // Without a visible destination the row has no height.
    vi.spyOn(nav, 'getBoundingClientRect').mockImplementation(() => ({ width: available, height: link.hidden ? 0 : 36 }));
    vi.spyOn(link, 'getBoundingClientRect').mockReturnValue({ width: 100 });
    const fit = createNavigationFitController(nav);
    const [observer] = observers;
    try {
        observer.callback([]);
        expect(link.hidden).toBe(false);
        expect(observer.targets).toEqual([nav]);
        available = 90;
        observer.callback([]);
        expect(link.hidden).toBe(true);
        expect(observer.targets).toEqual([]);
        await vi.advanceTimersByTimeAsync(20);
        expect(observer.targets).toEqual([nav]);
        available = 150;
        observer.callback([]);
        expect(link.hidden).toBe(false);
        expect(observer.targets).toEqual([]);
        await vi.advanceTimersByTimeAsync(20);
        expect(observer.targets).toEqual([nav]);
        fit.destroy();
        available = 90; observer.callback([]);
        await vi.advanceTimersByTimeAsync(20);
        expect(link.hidden).toBe(false);
    } finally { fit.destroy(); vi.unstubAllGlobals(); }
});

// #176: the dataset bar sizes the tabs' column from full widths, hidden destinations included.
test('reports every natural width, hidden ones too, before fitting', async () => {
    vi.useFakeTimers();
    const element = document.createElement('nav');
    element.innerHTML = '<a>First</a><a>Second</a><a>Third</a>';
    document.body.append(element);
    vi.spyOn(element, 'clientWidth', 'get').mockReturnValue(150);
    const links = [...element.children];
    links.forEach(link => vi.spyOn(link, 'getBoundingClientRect').mockReturnValue({ width: 70 }));
    const measured = [];
    const fit = createNavigationFitController(element, { onMeasure: (widths, gap) => measured.push([widths, gap]) });
    try {
        fit.sync(); await vi.advanceTimersByTimeAsync(20);
        expect(links.map(link => link.hidden)).toEqual([false, false, true]);
        fit.sync(); await vi.advanceTimersByTimeAsync(20);
        expect(measured.at(-1)).toEqual([[70, 70, 70], 0]);
    } finally { fit.destroy(); }
});

// #176: centred dataset tabs stop short of the site's article buttons that share the bar's row.
test('dataset bar centring keeps the tabs left of visible article buttons', async () => {
    vi.useFakeTimers();
    document.body.innerHTML = `
        <div class="dataset-shared-topbar" data-topbar-mode="hero"><div class="dataset-shared-topbar__inner">
            <div class="dataset-shared-topbar__slot dataset-shared-topbar__slot--start"></div>
            <div class="dataset-shared-topbar__center"><div class="filterbar-inline-hero__top-row">
                <nav class="hero-dataset-tabs"><a>News</a></nav>
                <div class="site-article-buttons"><div class="front-page-article-buttons"><a>Privacy</a></div></div>
            </div></div>
            <div class="dataset-shared-topbar__slot dataset-shared-topbar__slot--end"></div>
        </div></div>`;
    const box = (left, width) => ({ left, right: left + width, width, top: 0, bottom: 40, height: 40 });
    const element = document.querySelector('.hero-dataset-tabs');
    vi.spyOn(element, 'clientWidth', 'get').mockReturnValue(300);
    vi.spyOn(element, 'getBoundingClientRect').mockReturnValue(box(60, 300));
    vi.spyOn(element.querySelector('a'), 'getBoundingClientRect').mockReturnValue(box(60, 200));
    vi.spyOn(document.querySelector('.dataset-shared-topbar__inner'), 'getBoundingClientRect').mockReturnValue(box(0, 1000));
    vi.spyOn(document.querySelector('.dataset-shared-topbar__slot--start'), 'getBoundingClientRect').mockReturnValue(box(0, 40));
    vi.spyOn(document.querySelector('.dataset-shared-topbar__slot--end'), 'getBoundingClientRect').mockReturnValue(box(1000, 0));
    const articles = document.querySelector('.site-article-buttons');
    vi.spyOn(articles, 'getBoundingClientRect').mockReturnValue(box(380, 600));
    const fit = createNavigationFitController(element);
    try {
        fit.sync(); await vi.advanceTimersByTimeAsync(20);
        // Bar centre 500 would put the 200px group at 400–600, over the buttons from 380.
        // The right limit 380 - 20 leaves 360 - 200 = 160: offset 160 - (60 + 50) = 50px.
        expect(element.style.getPropertyValue('--dataset-navigation-offset')).toBe('50px');
        articles.hidden = true;
        fit.sync(); await vi.advanceTimersByTimeAsync(20);
        expect(element.style.getPropertyValue('--dataset-navigation-offset')).toBe('290px');
    } finally { fit.destroy(); }
});
