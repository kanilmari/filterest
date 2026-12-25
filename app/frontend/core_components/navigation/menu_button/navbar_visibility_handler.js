// navbar_visibility_handler.js
// Initialises the navbar show/hide toggle and repositions the floating show-button on resize.
// Bridges NAVBAR_WIDTH_THRESHOLD from ui_config with DOM event listeners and localStorage state.
// Exists to isolate all navbar collapse/expand logic from the main navigation entry point.
import { bindDrawerSwipe } from "../../../reusable_components/dark_overlay/drawer_swipe.js";
import { registerDrawer, updateOverlayState, isPlainPrimaryActivation } from "../../../reusable_components/dark_overlay/drawer_backdrop.js";
import { NAVBAR_WIDTH_THRESHOLD } from "../../../ui_config.js";
import { setupScrollPassthrough } from "../../../reusable_components/scroll_passthrough.js";

export const NAVBAR_VISIBILITY_CHANGED_EVENT = "navbar-visibility-changed";
const NAVBAR_COLLAPSE_COMPLETE_CLASS = 'navbar-collapse-complete';
const NAVBAR_OPENING_CLASS = 'navbar-opening';
let navbarCollapseCompletionCleanup = null;
let navbarOpeningCleanup = null;

// Home borrows the hidden-menu opener; focus follows its visible counterpart.
function isHomeMenuButton(button) {
  return Boolean(button.closest('.front-page-top-row, .front-page-phone-topbar'));
}

// Home and listings without a shared toolbar use the native panel closer.
function setHideButtonAccessibility(hideButton, isVisible) {
  if (!hideButton) return;
  const shouldShow = isVisible && !document.getElementById("showMenuButton")?.__sharedTopbarMenuOwner;
  hideButton.setAttribute('aria-hidden', shouldShow ? 'false' : 'true');
  hideButton.setAttribute('aria-expanded', isVisible ? 'true' : 'false');
  hideButton.tabIndex = shouldShow ? 0 : -1;
}

function restoreHomeMenuFocus(showButton, hideButton, focusedButton, isVisible) {
  if (!isHomeMenuButton(showButton) || ![showButton, hideButton].includes(focusedButton)) return;
  const target = isVisible ? hideButton : showButton;
  if (target?.getAttribute('aria-hidden') === 'false') target.focus({ preventScroll: true });
}

// Päivittää piilotetun navigaatiopalkin palauttavan napin paikan niin,
// että se pysyy saman app-kuoren vasemmassa yläkulmassa kuin itse navbar.
export function updateShowMenuButtonPosition() {
  const showButton = document.getElementById('showMenuButton');
  const bodyContent = document.querySelector('.body_content');
  if (!showButton || !bodyContent) return;

  const rootStyle = document.documentElement.style;
  // Reset inline styles to let CSS handle the size (44px)
  showButton.style.width = '';
  showButton.style.height = '';
  showButton.style.left = '';

  if (
    !navVisible &&
    !showButton.classList.contains('shared-topbar-menu-source-hidden')
  ) {
    rootStyle.setProperty('--menu-button-search-offset', '68px');
  } else {
    rootStyle.setProperty('--menu-button-search-offset', '0px');
  }
}

function parseCssTimeToMs(value) {
  const rawValue = String(value || '').trim();
  if (!rawValue) return null;
  if (rawValue.endsWith('ms')) {
    const ms = Number.parseFloat(rawValue);
    return Number.isFinite(ms) ? ms : null;
  }
  if (rawValue.endsWith('s')) {
    const seconds = Number.parseFloat(rawValue);
    return Number.isFinite(seconds) ? seconds * 1000 : null;
  }
  const numberValue = Number.parseFloat(rawValue);
  return Number.isFinite(numberValue) ? numberValue : null;
}

function getNavbarTransformTransitionDurationMs(navbar) {
  const styles = window.getComputedStyle(navbar);
  const properties = styles.transitionProperty.split(',').map((item) => item.trim());
  const durations = styles.transitionDuration.split(',').map((item) => item.trim());
  const transformIndex = properties.findIndex((property) => property === 'transform' || property === 'all');
  const duration = durations[transformIndex >= 0 ? transformIndex : 0] || durations[0];
  return parseCssTimeToMs(duration) ?? 700;
}

function clearNavbarCollapseCompletion(navbar) {
  if (navbarCollapseCompletionCleanup) {
    navbarCollapseCompletionCleanup();
    navbarCollapseCompletionCleanup = null;
  }
  navbar?.classList.remove(NAVBAR_COLLAPSE_COMPLETE_CLASS);
}

function finishNavbarCollapseAfterTransition(navbar, { immediate = false } = {}) {
  clearNavbarCollapseCompletion(navbar);

  if (!navbar.classList.contains('collapsed')) {
    return;
  }

  if (immediate) {
    navbar.classList.add(NAVBAR_COLLAPSE_COMPLETE_CLASS);
    return;
  }

  const completeCollapse = () => {
    if (navbarCollapseCompletionCleanup) {
      navbarCollapseCompletionCleanup();
      navbarCollapseCompletionCleanup = null;
    }
    if (navbar.classList.contains('collapsed')) {
      navbar.classList.add(NAVBAR_COLLAPSE_COMPLETE_CLASS);
    }
  };

  const handleTransitionEnd = (event) => {
    if (event.target === navbar && event.propertyName === 'transform') {
      completeCollapse();
    }
  };

  const fallbackTimer = window.setTimeout(
    completeCollapse,
    getNavbarTransformTransitionDurationMs(navbar) + 50
  );

  navbar.addEventListener('transitionend', handleTransitionEnd);
  navbarCollapseCompletionCleanup = () => {
    window.clearTimeout(fallbackTimer);
    navbar.removeEventListener('transitionend', handleTransitionEnd);
  };
}

function clearNavbarOpening(navbar) {
  if (navbarOpeningCleanup) {
    navbarOpeningCleanup();
    navbarOpeningCleanup = null;
  }
  navbar?.classList.remove(NAVBAR_OPENING_CLASS);
}

/**
 * Keeps the top-row cursor visually stable only while the navbar slides in.
 * This class is cosmetic: it never changes disabled state or pointer events.
 */
function markNavbarOpeningUntilTransitionEnds(navbar, { immediate = false } = {}) {
  clearNavbarOpening(navbar);
  if (immediate) {
    return;
  }

  const transitionDurationMs = getNavbarTransformTransitionDurationMs(navbar);
  if (transitionDurationMs <= 0) {
    return;
  }

  navbar.classList.add(NAVBAR_OPENING_CLASS);

  const finishOpening = () => {
    clearNavbarOpening(navbar);
  };
  const handleTransitionStop = (event) => {
    if (event.target === navbar && event.propertyName === 'transform') {
      finishOpening();
    }
  };
  const fallbackTimer = window.setTimeout(
    finishOpening,
    transitionDurationMs + 50
  );

  navbar.addEventListener('transitionend', handleTransitionStop);
  navbar.addEventListener('transitioncancel', handleTransitionStop);
  navbarOpeningCleanup = () => {
    window.clearTimeout(fallbackTimer);
    navbar.removeEventListener('transitionend', handleTransitionStop);
    navbar.removeEventListener('transitioncancel', handleTransitionStop);
  };
}

function setShowButtonVisibility(showButton, shouldShow) {
  showButton.setAttribute('aria-hidden', shouldShow ? 'false' : 'true');
  showButton.tabIndex = shouldShow ? 0 : -1;
  // Begin the owner's existing opacity transition in the ownership task.
  // A deferred zero-delay reveal announces a static, invisible control.
  showButton.classList.toggle('menu-toggle-visible', shouldShow);
}

function animateInitialNavbarEntrance(
  navbar,
  tabsContainer,
  showButton,
  hideButton,
  bodyContent
) {
  setHideButtonAccessibility(hideButton, true);
  setShowButtonVisibility(showButton, false);
  showButton.setAttribute('aria-expanded', 'true');
  // Home's slot follows the mounted state, including the frames before entrance.
  if (isHomeMenuButton(showButton)) syncNavbarMenuButtonAccessibility();
  bodyContent?.classList.add('navbar-transitions-ready');

  requestAnimationFrame(() => {
    requestAnimationFrame(() => {
      applyNavbarVisibility(navbar, tabsContainer, showButton, hideButton, bodyContent, true);
      if (bodyContent) {
        delete bodyContent.dataset.navbarInitialOpen;
      }
    });
  });
}

function applyNavbarVisibility(
  navbar,
  tabsContainer,
  showButton,
  hideButton,
  bodyContent,
  isVisible,
  { immediate = false } = {}
) {
  const wasCollapsed = navbar.classList.contains('collapsed');
  const focusedButton = document.activeElement;
  setHideButtonAccessibility(hideButton, isVisible);
  showButton.setAttribute('aria-expanded', isVisible ? 'true' : 'false');

  if (isVisible) {
    clearNavbarCollapseCompletion(navbar);
    if (wasCollapsed) {
      markNavbarOpeningUntilTransitionEnds(navbar, { immediate });
    } else {
      clearNavbarOpening(navbar);
    }
    navbar.classList.remove('collapsed');
    setShowButtonVisibility(showButton, false);
    tabsContainer.classList.remove('navbar_hidden');
  } else {
    clearNavbarOpening(navbar);
    navbar.classList.add('collapsed');
    finishNavbarCollapseAfterTransition(navbar, { immediate });
    tabsContainer.classList.add('navbar_hidden');
    setShowButtonVisibility(
      showButton,
      !showButton.classList.contains('shared-topbar-menu-source-hidden')
    );
  }

  updateOverlayState();
  updateShowMenuButtonPosition();
  window.dispatchEvent(
    new CustomEvent(NAVBAR_VISIBILITY_CHANGED_EVENT, {
      detail: { isVisible, menuCloserHadFocus: !isVisible && focusedButton === hideButton },
    })
  );
  restoreHomeMenuFocus(showButton, hideButton, focusedButton, isVisible);
}

// Kynnysarvo pikseleinä
let navVisible = true; // Nykyisen leveyden näkyvyystila

function recoverFocusFromClosedNavbar() {
  if (!document.activeElement?.closest('#navbar.collapsed')) return;
  focusNavbarToggle();
}

function focusNavbarToggle() {
  const openers = document.querySelectorAll('button[aria-controls="navbar"][aria-expanded="false"][aria-hidden="false"]');
  const visible = Array.from(openers).find(button => !button.closest('[hidden], [inert], .hidden, [aria-hidden="true"]'));
  visible?.focus({ preventScroll: true });
}

/** Close the shared panel for a destination chosen in the overlay, including on phone Home. */
export function closeOverlayNavbarOnNavigation(event) {
  if (navVisible && window.innerWidth <= NAVBAR_WIDTH_THRESHOLD && isPlainPrimaryActivation(event)) {
    toggleNavbarVisibility();
    // Fast tabs navigate on mousedown, before the browser focuses the pressed button.
    if (event.type === 'mousedown') requestAnimationFrame(recoverFocusFromClosedNavbar);
    else recoverFocusFromClosedNavbar();
  }
}

function storeNavbarVisibility(isVisible) {
  const currentIsWide = window.innerWidth > NAVBAR_WIDTH_THRESHOLD;
  localStorage.setItem(
    currentIsWide ? 'navVisibleWide' : 'navVisibleNarrow',
    String(isVisible)
  );
}

/**
 * Toggles the shared navbar state from any surface-specific menu button.
 * Between persistent navbar/floating/topbar controls and the one navigation panel.
 * Exists so controls never forward clicks through another DOM button.
 */
export function toggleNavbarVisibility() {
  const navbar = document.getElementById('navbar');
  const showButton = document.getElementById('showMenuButton');
  const hideButton = document.getElementById('hideMenuButton');
  const tabsContainer = document.getElementById('tabs_container');
  const bodyContent = document.querySelector('.body_content');

  if (!navbar || !showButton || !hideButton || !tabsContainer) {
    return false;
  }

  navVisible = !navVisible;
  storeNavbarVisibility(navVisible);
  applyNavbarVisibility(
    navbar,
    tabsContainer,
    showButton,
    hideButton,
    bodyContent,
    navVisible
  );
  return navVisible;
}

/**
 * Opens the shared navbar, or leaves it open: a control that asks for the menu
 * from another surface (the Page article's own bar) never closes it by toggling.
 */
export function showNavbarVisibility() {
  return navVisible || toggleNavbarVisibility();
}

/**
 * Reconciles the fixed fallback after a context topbar takes or releases menu ownership.
 * Between filterbar-owned menu buttons and the navbar's persistent fixed controls.
 * Exists to keep exactly one collapsed-state menu target interactive and reachable.
 */
export function syncNavbarMenuButtonAccessibility() {
  const showButton = document.getElementById('showMenuButton');
  if (!showButton) {
    return;
  }

  const navbar = document.getElementById('navbar');
  const isVisible = navbar ? !navbar.classList.contains('collapsed') : navVisible;
  const hideButton = document.getElementById('hideMenuButton');
  const focusedButton = document.activeElement;
  setHideButtonAccessibility(hideButton, isVisible);
  showButton.setAttribute('aria-expanded', String(isVisible));
  const shouldShowFloatingButton =
    !isVisible &&
    !showButton.classList.contains('shared-topbar-menu-source-hidden');
  setShowButtonVisibility(showButton, shouldShowFloatingButton);
  updateShowMenuButtonPosition();
  restoreHomeMenuFocus(showButton, hideButton, focusedButton, isVisible);
}

export function initNavbar() {
  const navbar = document.getElementById('navbar');
  const showButton = document.getElementById('showMenuButton');
  const hideButton = document.getElementById('hideMenuButton');
  const tabsContainer = document.getElementById('tabs_container');
  const bodyContent = document.querySelector('.body_content');


  // Tarkistetaan, että DOM-elementit löytyvät
  if (!navbar || !showButton || !hideButton || !tabsContainer) {
    console.warn('Navbar-elementtejä ei löydy DOM:sta');
    return;
  }

  bindDrawerSwipe({
    panel: navbar, edge: 'left',
    // The article index opens this menu directly. A modal article must leave its page first.
    openerSelector: '#showMenuButton, [data-navbar-menu-button="true"], .public_articles_host .row_article_page_topbar__menu',
    isHidden: () => !navVisible, toggle: toggleNavbarVisibility,
  });
  registerDrawer(navbar, {
    isOpen: () => window.innerWidth <= NAVBAR_WIDTH_THRESHOLD && !navbar.classList.contains('collapsed'),
    close: toggleNavbarVisibility,
    focusToggle: focusNavbarToggle,
  });

  // Haetaan tilat localStoragesta ja asetetaan alkutila
  const storedNavVisibleWide = localStorage.getItem('navVisibleWide');
  const storedNavVisibleNarrow = localStorage.getItem('navVisibleNarrow');
  const isWide = window.innerWidth > NAVBAR_WIDTH_THRESHOLD;
  if (isWide) {
    navVisible = storedNavVisibleWide !== null ? storedNavVisibleWide === 'true' : true;
  } else {
    navVisible = storedNavVisibleNarrow !== null ? storedNavVisibleNarrow === 'true' : false;
  }

  const shouldAnimateInitialOpen =
    navVisible && bodyContent?.dataset.navbarInitialOpen === 'true';

  if (shouldAnimateInitialOpen) {
    animateInitialNavbarEntrance(
      navbar,
      tabsContainer,
      showButton,
      hideButton,
      bodyContent
    );
  } else {
    applyNavbarVisibility(navbar, tabsContainer, showButton, hideButton, bodyContent, navVisible, {
      immediate: true,
    });

    requestAnimationFrame(() => {
      bodyContent?.classList.add('navbar-transitions-ready');
    });
  }

  // Menu-painikkeiden klikkaukset
  showButton.addEventListener('click', (event) => {
    event.stopPropagation();
    toggleNavbarVisibility();
  });

  hideButton.addEventListener('click', (event) => {
    event.stopPropagation();
    toggleNavbarVisibility();
  });

  // Tree leaves and favorites stop propagation. Capture their destination clicks
  // here. Main tabs notify us from their accepted press or post-drag click.
  navbar.addEventListener('click', (event) => {
    if (event.target.closest?.('#navbarFrontPage a[href], .general_button_nav, .general_button_admin, .navbar-auth-action')) {
      closeOverlayNavbarOnNavigation(event);
    }
  }, { capture: true });

  // The backdrop owns physical outside presses on narrow screens. Keep the
  // earlier outside-click policy for non-pointer activation (keyboard or
  // assistive technology, click detail 0), which targets the underlying
  // element directly instead of the backdrop.
  document.addEventListener('click', (event) => {
    if (event.detail) return;
    // Native link gestures must leave both the current page and its menu alone.
    if (!isPlainPrimaryActivation(event)) return;
    if (event.target === document.getElementById('mobileFilterOverlay')) return;
    const currentIsWide = window.innerWidth > NAVBAR_WIDTH_THRESHOLD;
    if (!currentIsWide && navVisible) {
      if (
        !navbar.contains(event.target) &&
        !event.target.closest?.('[data-navbar-menu-button="true"]') &&
        // A panel toggle changes its own panel. Its host can change during the click.
        !event.composedPath().some(node => node.matches?.('.filterbar-fixed-toggle, .hide_filter_bar_button')) &&
        // Site identity is decorative on Home and datasets, never a menu toggle.
        !event.target.closest?.('.front-page-site-icon, .front-page-site-name, .dataset-shared-topbar__site-identity, .morphing-title__site-name, [data-site-identity="true"]') &&
        !showButton.contains(event.target)
      ) {
        navVisible = false;
        localStorage.setItem('navVisibleNarrow', navVisible);
        applyNavbarVisibility(navbar, tabsContainer, showButton, hideButton, bodyContent, navVisible);
      }
    }
  });

  // Kuunnellaan ikkunan koon muuttumista (debounced 150ms)
  let _navbarResizeTimer = null;
  window.addEventListener('resize', () => {
    clearTimeout(_navbarResizeTimer);
    _navbarResizeTimer = setTimeout(checkWindowWidth, 150);
  });

  // Scroll pass-through: when navbar content fits on screen (no scrollbar),
  // forward wheel events to the main content area. Only the region below the
  // controls row scrolls, and a wheel over that row moves the region.
  setupScrollPassthrough(navbar, {
      scrollHost: document.getElementById('navbarScroll') || navbar,
      getScrollTarget: () =>
          document.querySelector("#tabs_container .scrollable_content:not([style*='display: none'])"),
      isActive: () => !navbar.classList.contains("collapsed") &&
          !document.querySelector('.front-page:not(.hidden) > .front-page-scroller > .front-page-phone-topbar'),
  });

  // Add the user-selected non-production environment badge.
  addEnvironmentBadgeIfNeeded();
}

// Funktio, joka tarkistaa ruudun leveyden ja päivittää navigaatiopalkin
function checkWindowWidth() {
  const navbar = document.getElementById('navbar');
  const showButton = document.getElementById('showMenuButton');
  const hideButton = document.getElementById('hideMenuButton');
  const tabsContainer = document.getElementById('tabs_container');
  const bodyContent = document.querySelector('.body_content');

  const isWide = window.innerWidth > NAVBAR_WIDTH_THRESHOLD;
  const storedNavVisibleWide = localStorage.getItem('navVisibleWide');
  const storedNavVisibleNarrow = localStorage.getItem('navVisibleNarrow');

  if (isWide) {
    navVisible = storedNavVisibleWide !== null ? storedNavVisibleWide === 'true' : true;
  } else {
    navVisible = storedNavVisibleNarrow !== null ? storedNavVisibleNarrow === 'true' : false;
  }

  applyNavbarVisibility(navbar, tabsContainer, showButton, hideButton, bodyContent, navVisible);

}

/**
 * Adds the user-facing DEV/TEST/QA badge selected during First Run.
 * Uses a display-only meta tag; app-env remains the runtime capability boundary.
 */
export function addEnvironmentBadgeIfNeeded(root = document) {
  const environment = document.querySelector('meta[name="installation-environment"]')?.content;
  const labels = { dev: 'DEV', test: 'TEST', qa: 'QA' };
  const label = labels[environment] || '';
  if (!label) {
    return;
  }

  const buttons = root.querySelectorAll(
    '#showMenuButton, #hideMenuButton, [data-navbar-menu-button="true"]'
  );
  buttons.forEach(button => {
    if (button && !button.querySelector('.environment-badge')) {
      const badge = document.createElement('span');
      badge.className = `environment-badge environment-badge--${environment}`;
      badge.textContent = label;
      button.appendChild(badge);
    }
  });
}
