/**
 * E11_filterbar_persistence_and_article_seam.spec.ts
 *
 * Verifies filterbar state survives reloads and article chrome keeps its intended spacing.
 * Bridges private tab choices with live article-panel browser geometry.
 * Exists to prevent reload regressions, duplicate top seams, and lost content insets.
 */

import { test, expect, type Locator, type Page } from '@playwright/test';
import { login, loadCredentials, type TestCredentials } from '../helpers/auth';
import { navigateToDefaultDataset, waitForDataLoaded } from '../helpers/navigation';
import { switchToView, openBigCard } from '../helpers/view-switch';
import { openArticleDisclosure } from '../helpers/article-disclosures';

const SECTION_KEY = 'field_sets';
const NO_MATCH_SEARCH_QUERY = 'zzqqxx-no-such-row';

type FilterbarLayout = {
  section_order: string[];
};

async function readFilterbarLayout(page: Page): Promise<FilterbarLayout> {
  return page.evaluate(async () => {
    const { endpoint_router } = await import(
      '/frontend/core_components/endpoints/endpoint_router.js'
    );
    return endpoint_router('getFilterbarSectionLayout', { method: 'GET' });
  });
}

async function readActiveDatasetName(page: Page): Promise<string> {
  return page.evaluate(() => {
    const activeParts = Array.from(
      document.querySelectorAll<HTMLElement>('.tab_parts_container'),
    ).find((element) => {
      const style = getComputedStyle(element);
      return style.display !== 'none'
        && style.visibility !== 'hidden'
        && element.getClientRects().length > 0;
    });
    const suffix = '_tab_parts_container';
    if (!activeParts?.id.endsWith(suffix)) {
      throw new Error('Active dataset container is missing.');
    }
    return activeParts.id.slice(0, -suffix.length);
  });
}

async function toggleDisclosureAndWaitForChoice(section: Locator, expanded: boolean) {
  const header = section.locator(':scope > .animated-disclosure-header');
  await header.click();
  await expect(header).toHaveAttribute('aria-expanded', String(expanded));
  // A click is saved in this tab, never by the former shared settings POST.
  await expect.poll(() => section.evaluate(element => {
    const uid = element.closest<HTMLElement>('[data-dataset-appearance-uid]')?.dataset.datasetAppearanceUid;
    const block = (element as HTMLElement).dataset.filterbarSectionKey;
    const state = JSON.parse(sessionStorage.getItem('filterest.disclosure-choices.v1') || 'null');
    return state?.choices?.[`${state.viewerID}:${uid}:filterbar:${block}`];
  })).toBe(expanded);
}

test.describe('E11 — Filterbar persistence and article seam', () => {
  let credentials: TestCredentials;

  test.beforeAll(() => {
    credentials = loadCredentials();
  });

  test.beforeEach(async ({ page }) => {
    await login(page, credentials);
  });

  test('keeps a committed table search across F5 while the admin session remains active', async ({ page }, testInfo) => {
    test.skip(
      testInfo.project.metadata?.screenWidth !== 'desktop'
        || testInfo.project.metadata?.cardView !== 'normal',
      'This persistence proof only needs one desktop project.',
    );

    await navigateToDefaultDataset(page);
    await waitForDataLoaded(page);
    const searchInput = page.locator(
      '.tab_parts_container:visible [data-dataset-search-input]:visible',
    ).first();
    await expect(searchInput).toBeVisible();
    await searchInput.fill('title');
    await searchInput.press('Enter');
    await expect(page).toHaveURL(/(?:\?|&)search=title(?:&|$)/);

    await page.reload({ waitUntil: 'domcontentloaded' });
    await waitForDataLoaded(page);
    await expect(page.locator(
      '.tab_parts_container:visible [data-dataset-search-input]:visible',
    ).first()).toHaveValue('title');
    await expect(page).toHaveURL(/(?:\?|&)search=title(?:&|$)/);
  });

  test('restores the visible panel and an opened section across F5 and viewport classes', async ({ page }, testInfo) => {
    test.skip(
      testInfo.project.metadata?.screenWidth !== 'desktop'
        || testInfo.project.metadata?.cardView !== 'normal',
      'This persistence proof drives both viewport classes and only needs one project.',
    );

    await page.setViewportSize({ width: 1440, height: 900 });
    await navigateToDefaultDataset(page);
    await waitForDataLoaded(page);
    const datasetName = await readActiveDatasetName(page);
    const originalLayout = await readFilterbarLayout(page);
    const writes: string[] = [];
    page.on('request', request => {
      if (['POST', 'PATCH', 'PUT', 'DELETE'].includes(request.method())
        && /filterbar-section-layout|dataset-appearance/.test(request.url())) {
        writes.push(`${request.method()} ${new URL(request.url()).pathname}`);
      }
    });

    try {
      await page.evaluate((datasetName) => {
        localStorage.setItem(`${datasetName}_filterbar_visible`, 'true');
        localStorage.removeItem(`${datasetName}_filterbar_visible_wide`);
        localStorage.removeItem(`${datasetName}_filterbar_visible_narrow`);
      }, datasetName);
      await page.reload({ waitUntil: 'domcontentloaded' });
      await navigateToDefaultDataset(page);
      await waitForDataLoaded(page);

      const panel = page.locator('.tab_parts_container:visible .filterbar-panel').first();
      const section = panel.locator(`[data-filterbar-section-key="${SECTION_KEY}"]`);
      const header = section.locator(':scope > .animated-disclosure-header');
      await expect(panel).not.toHaveClass(/filterbar-panel--hidden/);
      await expect(header).toBeVisible();

      await expect(section).toHaveAttribute('data-disclosure-state', /^(expanded|collapsed)$/);
      if (await section.getAttribute('data-disclosure-state') === 'expanded') {
        await toggleDisclosureAndWaitForChoice(section, false);
      }
      await toggleDisclosureAndWaitForChoice(section, true);
      await expect(header).toHaveAttribute('aria-expanded', 'true');

      await page.reload({ waitUntil: 'domcontentloaded' });
      await navigateToDefaultDataset(page);
      await waitForDataLoaded(page);
      await expect(
        page.locator('.tab_parts_container:visible .filterbar-panel').first(),
      ).not.toHaveClass(/filterbar-panel--hidden/);
      await expect(
        page.locator(
          `.tab_parts_container:visible [data-filterbar-section-key="${SECTION_KEY}"] > .animated-disclosure-header`,
        ).first(),
      ).toHaveAttribute('aria-expanded', 'true');

      await page.setViewportSize({ width: 800, height: 900 });
      await page.reload({ waitUntil: 'domcontentloaded' });
      await waitForDataLoaded(page);
      await expect(
        page.locator('.tab_parts_container:visible .filterbar-panel').first(),
      ).not.toHaveClass(/filterbar-panel--hidden/);
      await expect(page.locator(
        `.tab_parts_container:visible [data-filterbar-section-key="${SECTION_KEY}"] > .animated-disclosure-header`,
      ).first()).toHaveAttribute('aria-expanded', 'true');
    } finally {
      expect(writes, 'A disclosure click must not write shared settings').toEqual([]);
      expect(await readFilterbarLayout(page)).toEqual(originalLayout);
    }
  });

  test('joins both article panes directly to the shared top bar', async ({ page }, testInfo) => {
    test.skip(
      testInfo.project.metadata?.screenWidth !== 'desktop'
        || testInfo.project.metadata?.cardView !== 'normal',
      'This geometry proof drives its own wide viewport and only needs one project.',
    );

    await page.setViewportSize({ width: 1920, height: 1080 });
    await page.evaluate(() => localStorage.setItem('navVisibleWide', 'true'));
    await page.reload({ waitUntil: 'domcontentloaded' });
    await navigateToDefaultDataset(page);
    await switchToView(page, 'card');
    expect(await openBigCard(page)).toBe(true);

    const geometry = await page.evaluate(() => {
      const topbar = document.querySelector<HTMLElement>(
        '.content_div:not(.hidden) .dataset-shared-topbar--visible',
      );
      const sidebar = document.querySelector<HTMLElement>(
        '.content_div:not(.hidden) .card_view_wrapper.big-card-open .card_sidebar_panel',
      );
      const article = document.querySelector<HTMLElement>(
        '.content_div:not(.hidden) .card_view_wrapper.big-card-open .big_card_container',
      );
      if (!topbar || !sidebar || !article) {
        throw new Error('Missing shared top bar, selector rail, or article panel.');
      }

      const topbarRect = topbar.getBoundingClientRect();
      const sidebarRect = sidebar.getBoundingClientRect();
      const articleRect = article.getBoundingClientRect();
      const contentBody = topbar.parentElement?.querySelector<HTMLElement>('.tab-content-body');
      const scrollable = sidebar.closest<HTMLElement>('.scrollable_content');
      const wrapper = sidebar.closest<HTMLElement>('.card_view_wrapper.big-card-open');
      const controls = scrollable?.querySelector<HTMLElement>(':scope > .card_top_controls');
      return {
        topbarTop: topbarRect.top,
        topbarBottom: topbarRect.bottom,
        contentBodyTop: contentBody?.getBoundingClientRect().top ?? -1,
        scrollableTop: scrollable?.getBoundingClientRect().top ?? -1,
        wrapperTop: wrapper?.getBoundingClientRect().top ?? -1,
        controlsDisplay: controls ? getComputedStyle(controls).display : '',
        controlsHeight: controls?.getBoundingClientRect().height ?? -1,
        sidebarGap: sidebarRect.top - topbarRect.bottom,
        articleGap: articleRect.top - topbarRect.bottom,
        sidebarBorderTop: getComputedStyle(sidebar).borderTopWidth,
        articleBorderTop: getComputedStyle(article).borderTopWidth,
      };
    });

    // cards_detail_rows_and_status_badges.css deliberately overlaps the top bar's divider by one pixel
    // (margin-block-start: -1px); both panes must share that same seam.
    expect(Math.abs(geometry.sidebarGap + 1)).toBeLessThanOrEqual(0.5);
    expect(Math.abs(geometry.articleGap + 1)).toBeLessThanOrEqual(0.5);
    expect(geometry.sidebarBorderTop).toBe('0px');
    expect(geometry.articleBorderTop).toBe('0px');
  });

  test('draws article toolbars full-width while keeping text safely inset', async ({ page }, testInfo) => {
    test.skip(
      testInfo.project.metadata?.screenWidth !== 'desktop'
        || testInfo.project.metadata?.cardView !== 'normal',
      'This article-width proof drives one wide normal-card project.',
    );

    await page.setViewportSize({ width: 1920, height: 1080 });
    await navigateToDefaultDataset(page);
    await switchToView(page, 'card');
    expect(await openBigCard(page)).toBe(true);
    await expect(page.locator(
      '.content_div:not(.hidden) .row_article_related_items_section '
        + '.row_article_disclosure_content',
    ).first()).toBeAttached({ timeout: 10000 });
    // #986 starts this optional tool closed; measure its intentionally opened contents.
    const related = await openArticleDisclosure(page, 'related_rows');
    await expect.poll(() => related.locator(':scope > .animated-disclosure-content-shell')
      .evaluate(element => (element as HTMLElement).style.height)).toBe('auto');
    await expect(page.locator(
      '.content_div:not(.hidden) .row_article_related_items_section .child_tabs_bar',
    ).first()).toBeVisible();

    const geometry = await page.evaluate(() => {
      const article = document.querySelector<HTMLElement>(
        '.content_div:not(.hidden) .row_article_container.active_row_article',
      );
      const content = article?.querySelector<HTMLElement>(':scope > .row_article_content');
      const toolbar = content?.querySelector<HTMLElement>('.row_article_disclosure_header');
      const text = content?.querySelector<HTMLElement>(':scope > .big_card_header');
      const actionBar = article?.querySelector<HTMLElement>(':scope > .big_card_action_bar');
      if (!article || !content || !toolbar || !text || !actionBar) {
        throw new Error('Missing article content, toolbar, text, or action bar.');
      }

      const contentRect = content.getBoundingClientRect();
      const toolbarRect = toolbar.getBoundingClientRect();
      const textRect = text.getBoundingClientRect();
      const titleValue = text.querySelector<HTMLElement>('.big_card_header_value');
      const titleValueRect = titleValue?.getBoundingClientRect();
      // b356's record bar opens the content; the title keeps its reviewed inset below the bar.
      const recordBarRect = content.querySelector<HTMLElement>(
        ':scope > [data-testid="row-article-record-bar"]',
      )?.getBoundingClientRect();
      // Measure the title field, rather than an optional dataset icon.
      const textInnerRect = text.querySelector<HTMLElement>(
        '.two_line_field, .big_card_header_value',
      )?.getBoundingClientRect();
      const actionBarRect = actionBar.getBoundingClientRect();
      const imageContent = content.querySelector<HTMLElement>(
        '.row_article_image_gallery_section .row_article_disclosure_content',
      );
      const relatedContent = content.querySelector<HTMLElement>(
        '.row_article_related_items_section .row_article_disclosure_content',
      );
      const relatedSection = relatedContent?.closest<HTMLElement>(
        '.row_article_related_items_section',
      );
      const relatedHeader = relatedSection?.querySelector<HTMLElement>(
        ':scope > .row_article_disclosure_header',
      );
      const relatedTabBar = relatedContent?.querySelector<HTMLElement>(
        ':scope > .child_tabs_bar',
      );
      const activeRelatedTab = relatedTabBar?.querySelector<HTMLElement>(
        ':scope > .child_tab_button.active',
      );
      const commentsPanel = relatedContent?.querySelector<HTMLElement>('.comments_tab_panel');
      if (!relatedContent || !relatedHeader || !relatedTabBar || !activeRelatedTab || !commentsPanel) {
        throw new Error('Missing related-row disclosure header, tab bar, active tab, or comments panel.');
      }

      const relatedContentRect = relatedContent.getBoundingClientRect();
      const relatedHeaderRect = relatedHeader.getBoundingClientRect();
      const relatedTabBarRect = relatedTabBar.getBoundingClientRect();
      const relatedContentStyle = getComputedStyle(relatedContent);
      const activeRelatedTabStyle = getComputedStyle(activeRelatedTab);
      const commentsPanelStyle = getComputedStyle(commentsPanel);
      const relatedContentPaddingLeft = Number.parseFloat(relatedContentStyle.paddingLeft);
      const relatedContentPaddingRight = Number.parseFloat(relatedContentStyle.paddingRight);
      return {
        toolbarLeftGap: toolbarRect.left - contentRect.left,
        toolbarRightGap: contentRect.right - toolbarRect.right,
        actionLeftGap: actionBarRect.left - contentRect.left,
        actionRightGap: contentRect.right - actionBarRect.right,
        textLeftGap: textRect.left - contentRect.left,
        textInnerLeftGap: (textInnerRect?.left ?? textRect.left) - contentRect.left,
        recordBarTopGap: recordBarRect ? recordBarRect.top - contentRect.top : null,
        titleTopGap: (titleValueRect?.top ?? textRect.top) - (recordBarRect?.bottom ?? contentRect.top),
        textPaddingTop: Number.parseFloat(getComputedStyle(text).paddingTop),
        textPaddingLeft: Number.parseFloat(getComputedStyle(text).paddingLeft),
        imageContentPaddingLeft: imageContent
          ? Number.parseFloat(getComputedStyle(imageContent).paddingLeft)
          : null,
        relatedContentPaddingLeft,
        relatedTabsTopGap: relatedTabBarRect.top - relatedHeaderRect.bottom,
        relatedTabsLeftGap:
          relatedTabBarRect.left - relatedContentRect.left - relatedContentPaddingLeft,
        relatedTabsRightGap:
          relatedContentRect.right - relatedContentPaddingRight - relatedTabBarRect.right,
        relatedContentPaddingTop: Number.parseFloat(relatedContentStyle.paddingTop),
        relatedContentBorderTop: relatedContentStyle.borderTopWidth,
        relatedContentMarginTop: relatedContentStyle.marginTop,
        activeRelatedTabBorderRadius: activeRelatedTabStyle.borderRadius,
        activeRelatedTabBorderBottom: activeRelatedTabStyle.borderBottomWidth,
        activeRelatedTabBackground: activeRelatedTabStyle.backgroundColor,
        activeRelatedTabFontWeight: activeRelatedTabStyle.fontWeight,
        commentsPanelPaddingBottom: Number.parseFloat(commentsPanelStyle.paddingBottom),
        commentsPanelOverflow: commentsPanelStyle.overflow,
        actionBorderTop: getComputedStyle(actionBar).borderTopWidth,
      };
    });

    expect(Math.abs(geometry.toolbarLeftGap)).toBeLessThanOrEqual(0.5);
    expect(Math.abs(geometry.toolbarRightGap)).toBeLessThanOrEqual(0.5);
    expect(Math.abs(geometry.actionLeftGap)).toBeLessThanOrEqual(0.5);
    expect(Math.abs(geometry.actionRightGap)).toBeLessThanOrEqual(0.5);
    // cards_big.css gives the title a reviewed 10px margin on each side,
    // in addition to its 16px inner padding. Toolbars remain edge-to-edge.
    expect(Math.abs(geometry.textLeftGap - 10)).toBeLessThanOrEqual(0.5);
    expect(geometry.textPaddingTop).toBe(19);
    expect(geometry.textPaddingLeft).toBe(16);
    expect(geometry.textInnerLeftGap - geometry.textLeftGap).toBeGreaterThanOrEqual(15.5);
    // The bar sits flush at the content's top edge, and the title's inset is measured from the bar's bottom.
    expect(geometry.recordBarTopGap).not.toBeNull();
    expect(Math.abs(geometry.recordBarTopGap ?? Number.NaN)).toBeLessThanOrEqual(0.5);
    expect(geometry.titleTopGap).toBeGreaterThanOrEqual(18.5);
    expect(geometry.titleTopGap).toBeLessThanOrEqual(19.5);
    expect(geometry.relatedContentPaddingLeft).toBe(16);
    expect(Math.abs(geometry.relatedTabsTopGap)).toBeLessThanOrEqual(0.5);
    expect(Math.abs(geometry.relatedTabsLeftGap)).toBeLessThanOrEqual(0.5);
    expect(Math.abs(geometry.relatedTabsRightGap)).toBeLessThanOrEqual(0.5);
    expect(geometry.relatedContentPaddingTop).toBe(0);
    expect(geometry.relatedContentBorderTop).toBe('0px');
    expect(geometry.relatedContentMarginTop).toBe('0px');
    expect(geometry.activeRelatedTabBorderRadius).toBe('0px');
    expect(geometry.activeRelatedTabBorderBottom).toBe('2px');
    expect(geometry.activeRelatedTabBackground).not.toBe('rgba(0, 0, 0, 0)');
    expect(Number.parseInt(geometry.activeRelatedTabFontWeight, 10)).toBeGreaterThanOrEqual(700);
    // big_card_related_records.css:69 sets .comments_tab_panel to 0.75rem with visible overflow.
    expect(Math.abs(geometry.commentsPanelPaddingBottom - 12)).toBeLessThanOrEqual(0.5);
    expect(geometry.commentsPanelOverflow).toBe('visible');
    if (geometry.imageContentPaddingLeft !== null) {
      expect(geometry.imageContentPaddingLeft).toBe(16);
    }
    expect(geometry.actionBorderTop).toBe('1px');
  });
  test('keeps the article view header when the search matches no rows', async ({ page }, testInfo) => {
    test.skip(
      testInfo.project.metadata?.screenWidth !== 'desktop'
        || testInfo.project.metadata?.cardView !== 'normal',
      'This empty-article proof drives its own wide viewport and only needs one project.',
    );

    // With both sidebars visible the shared bar used to need an article-open
    // event. A search that matches nothing can never open a row, so the whole
    // header — dataset title, search field and close control — disappeared.
    await page.setViewportSize({ width: 1920, height: 1080 });
    await page.evaluate(() => localStorage.setItem('navVisibleWide', 'true'));
    await page.reload({ waitUntil: 'domcontentloaded' });
    await navigateToDefaultDataset(page);
    await waitForDataLoaded(page);
    await switchToView(page, 'table');

    const searchInput = page.locator(
      '.tab_parts_container:visible [data-dataset-search-input]:visible',
    ).first();
    await expect(searchInput).toBeVisible();
    await searchInput.fill(NO_MATCH_SEARCH_QUERY);
    await searchInput.press('Enter');
    await expect(page).toHaveURL(new RegExp(`(?:\\?|&)search=${NO_MATCH_SEARCH_QUERY}(?:&|$)`));

    await switchToView(page, 'article_view');

    const datasetName = await readActiveDatasetName(page);
    const sharedTopBar = page.locator(
      `.dataset-shared-topbar[data-filterbar-shared-topbar-for="${datasetName}"]`,
    ).first();
    await expect(sharedTopBar).toBeVisible({ timeout: 15000 });
    await expect(sharedTopBar).toHaveAttribute('aria-hidden', 'false');
    await expect(
      sharedTopBar.locator('.dataset-shared-topbar__dataset-title'),
    ).not.toBeEmpty();
    await expect(
      sharedTopBar.locator('[data-testid="dataset-search-input-search-only"]'),
    ).toBeVisible();
    await expect(
      sharedTopBar.locator('[data-testid="shared-topbar-article-close"]'),
    ).toBeVisible();

    const emptyState = await page.evaluate((name) => {
      const container = document.getElementById(`${name}_container`);
      return {
        renderedCards: container?.querySelectorAll('.card[data-id]').length ?? -1,
        openArticles: container?.querySelectorAll('.active_row_article, .active_big_card').length ?? -1,
        navbarVisible: !document.getElementById('navbar')?.classList.contains('collapsed'),
        filterbarVisible: !document.getElementById(`${name}_filterBar_panel`)
          ?.classList.contains('filterbar-panel--hidden'),
      };
    }, datasetName);

    expect(emptyState.renderedCards).toBe(0);
    expect(emptyState.openArticles).toBe(0);
    expect(emptyState.navbarVisible).toBe(true);
    expect(emptyState.filterbarVisible).toBe(true);
  });
});
