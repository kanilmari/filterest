import { openArticleDisclosure } from '../helpers/article-disclosures';
/**
 * C10_image_first_article.spec.ts
 *
 * Verifies the always-available image-first view in a real browser.
 * Bridges a throwaway image-enabled dataset, ordinary article upload,
 * card-image activation, and the separate full-viewport image modal.
 */

import { test, expect } from '@playwright/test';
import { login, loadCredentials, type TestCredentials } from '../helpers/auth';
import {
  buildTempDatasetName,
  createTempDataset,
  dropTempDataset,
  openTempDataset,
  openTempDatasetRowArticle,
} from '../helpers/temp-dataset';
import {
  assertImageFirstVisualContract,
  captureImageFirstOverlayReveal,
  closeArticleToCardView,
  configureArticleFieldRoles,
  postJsonWithCsrf,
} from '../helpers/image-first-article';

test.describe('C10 — Standalone Image-first View', () => {
  let credentials: TestCredentials;

  test.beforeAll(() => {
    credentials = loadCredentials();
  });

  test.beforeEach(async ({ page }) => {
    await login(page, credentials);
  });

  test('card image opens a 100dvh image-first article with bounded, ordered content', async ({ page }, testInfo) => {
    test.skip(
      !['desktop-card', 'firefox'].includes(testInfo.project.name),
      'One desktop project per requested browser provides proof without duplicating temp datasets in the normal matrix.',
    );
    test.setTimeout(90_000);

    const datasetName = buildTempDatasetName('e2e_image_first_article');
    await createTempDataset(page, {
      datasetName,
      columns: {
        id: 'SERIAL',
        title: 'TEXT',
        description: 'TEXT',
        detail_note: 'TEXT',
      },
      seedRows: [
        {
          title: 'Image-first browser proof one',
          description: 'Description after the details disclosure',
          detail_note: 'Article details proof',
        },
        {
          title: 'Image-first browser proof two',
          description: 'Second description after the details disclosure',
          detail_note: 'Article details proof',
        },
      ],
    });

    let listUrl: string | undefined;
    try {
      const enableImageResponse = await postJsonWithCsrf(
        page,
        '/api/asset-linking/images/enable',
        {
          parent_table: datasetName,
          max_file_size_mb: 10,
        },
      );
      expect(enableImageResponse.status, enableImageResponse.body).toBe(201);

      await configureArticleFieldRoles(page, datasetName);
      // Open the first seeded row once, from its card, so the real gallery
      // upload path can add its single image. This remains the unchanged
      // ordinary article.
      await openTempDatasetRowArticle(page, datasetName, 1);
      await expect(page.locator('[data-testid="big-card-container"]')).toBeVisible({
        timeout: 15_000,
      });
      await expect(page.locator('[data-testid="row-article-image-first-stage"]')).toHaveCount(0);
      await expect(page.locator('[data-testid="image-first-view"]')).toHaveCount(0);

      await openArticleDisclosure(page, 'images');
      const galleryInput = page.locator('.big_card_image_gallery input[type="file"]').first();
      await galleryInput.setInputFiles({
        name: 'image-first.png',
        mimeType: 'image/png',
        buffer: Buffer.from(
          'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=',
          'base64',
        ),
      });
      await expect(page.locator('[data-testid^="big-card-image-thumb-"]').first()).toBeVisible({
        timeout: 15_000,
      });
      await expect(page.locator('[data-testid="row-article-image-first-stage"]')).toHaveCount(0);
      await expect(page.locator('[data-testid="big-card-container"]')).toHaveAttribute(
        'data-article-presentation',
        'article_view',
      );

      // Opening the same image from article view must retain the bounded
      // result-set context; record navigation is not a card-thumbnail-only
      // capability.
      await page.locator('[data-testid^="big-card-image-thumb-"]').first().click();
      const articleOriginNavigation = page.locator(
        '[data-testid="row-article-row-navigation"]',
      );
      await expect(articleOriginNavigation).toBeVisible({ timeout: 15_000 });
      const articleOriginRecordButtons = articleOriginNavigation.locator('button');
      await expect(articleOriginRecordButtons).toHaveCount(2);
      await expect.poll(
        () => articleOriginRecordButtons.evaluateAll(
          (buttons) => buttons.some((button) => !(button as HTMLButtonElement).disabled),
        ),
      ).toBe(true);
      await page.locator(
        '.image_modal.image_first_view_modal [data-testid="modal-close-button"]',
      ).click();
      await expect(page.locator('[data-testid="image-first-view"]')).toBeHidden({
        timeout: 2_000,
      });
      await expect(page.locator('[data-testid="big-card-container"]')).toBeVisible();

      await closeArticleToCardView(page);
      // Give the neighboring record its own image so row-to-row navigation can
      // prove the in-place outgoing/incoming handoff in the same modal.
      await openTempDatasetRowArticle(page, datasetName, 2);
      await expect(page.locator('[data-testid="big-card-container"]')).toBeVisible({
        timeout: 15_000,
      });
      await openArticleDisclosure(page, 'images');
      const secondGalleryInput = page.locator(
        '.big_card_image_gallery input[type="file"]',
      ).first();
      await secondGalleryInput.setInputFiles({
        name: 'image-first-second.png',
        mimeType: 'image/png',
        buffer: Buffer.from(
          'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=',
          'base64',
        ),
      });
      await expect(page.locator('[data-testid^="big-card-image-thumb-"]').first()).toBeVisible({
        timeout: 15_000,
      });
      await closeArticleToCardView(page);
      // A fresh page opens no row unless its address names one (K139), so the
      // dataset opens as plain cards.
      await openTempDataset(page, datasetName, 'card');

      const cardImageActivator = page
        .locator(
          `#${datasetName}_card_view_container .card_image [data-image-first-src][role="button"]:visible`,
        )
        .first();
      await expect(cardImageActivator).toBeVisible({ timeout: 15_000 });
      await expect(cardImageActivator.locator('img')).toBeVisible();
      listUrl = page.url();
      const overlayReveal = await captureImageFirstOverlayReveal(
        page,
        `#${datasetName}_card_view_container .card_image [data-image-first-src][role="button"]`,
      );
      const startOpacity = overlayReveal[0].opacity;
      const earlyOpacity = overlayReveal[2].opacity;
      const middleOpacity = overlayReveal[3].opacity;
      const finalOpacity = overlayReveal[4].opacity;
      const startViewOpacity = overlayReveal[0].viewOpacity;
      const earlyViewOpacity = overlayReveal[2].viewOpacity;
      const middleViewOpacity = overlayReveal[3].viewOpacity;
      const finalViewOpacity = overlayReveal[4].viewOpacity;
      expect(startOpacity).toBe(0);
      expect(earlyOpacity).toBeGreaterThan(0);
      expect(earlyOpacity).toBeLessThan(finalOpacity * 0.35);
      expect(middleOpacity).toBeGreaterThan(finalOpacity * 0.35);
      expect(middleOpacity).toBeLessThan(finalOpacity * 0.65);
      expect(finalOpacity).toBeGreaterThanOrEqual(0.76);
      expect(finalOpacity).toBeLessThanOrEqual(0.8);
      expect(overlayReveal[4].background).not.toBe('none');
      expect(overlayReveal[0].backdropFilter).toContain('blur(0px)');
      expect(overlayReveal[0].applicationBlurProgress).toBe(0);
      expect(overlayReveal[3].applicationBlurProgress).toBeCloseTo(0.5, 1);
      expect(overlayReveal[4].backdropFilter).toBe('blur(48px)');
      expect(overlayReveal[4].applicationBlurProgress).toBe(1);
      expect(overlayReveal[0].titleOpacity).toBe(1);
      expect(overlayReveal[3].titleOpacity).toBe(1);
      expect(overlayReveal[4].titleOpacity).toBe(0);
      expect(startViewOpacity).toBe(1);
      expect(earlyViewOpacity).toBe(1);
      expect(middleViewOpacity).toBe(1);
      expect(finalViewOpacity).toBe(1);

      const imageFirstView = page.locator('[data-testid="image-first-view"]');
      await expect(imageFirstView).toBeVisible({ timeout: 15_000 });
      await expect(page.locator('[data-testid="big-card-container"]')).toHaveCount(0);
      const stage = imageFirstView.locator('[data-testid="row-article-image-first-stage"]');
      await expect(stage).toBeVisible({ timeout: 15_000 });
      await expect(stage.locator('[data-testid="row-article-image-first-media"]')).toBeVisible();
      await expect(stage.locator('[data-testid="row-article-image-previous"]')).toBeDisabled();
      await expect(stage.locator('[data-testid="row-article-image-next"]')).toBeDisabled();
      await expect(stage.locator('[data-testid="row-article-image-scroll-hint"]')).toBeVisible();
      const rowNavigation = page.locator('[data-testid="row-article-row-navigation"]');
      await expect(rowNavigation.locator('[data-testid="row-article-previous-row"]'))
        .toBeDisabled();
      await expect(rowNavigation.locator('[data-testid="row-article-next-row"]'))
        .toBeEnabled();
      await expect(rowNavigation.locator('[data-testid$="-preview-slot"]')).toHaveCount(2);
      await expect.poll(
        () => stage.evaluate(
          (stageElement) => Math.abs(
            stageElement.getBoundingClientRect().height - window.innerHeight,
          ),
        ),
        { timeout: 5_000 },
      ).toBeLessThanOrEqual(1);

      const layout = await imageFirstView.evaluate((viewElement) => {
        const content = viewElement.querySelector<HTMLElement>(
          ':scope > .image_first_view_article_content',
        );
        const imageStage = viewElement.querySelector<HTMLElement>(
          '[data-testid="row-article-image-first-stage"]',
        );
        const scrollSurface = viewElement.closest<HTMLElement>('.modal_body');
        const details = content?.querySelector<HTMLElement>(
          ':scope > .row_article_details_section',
        );
        const description = content?.querySelector<HTMLElement>(
          ':scope > .big_card_description_container',
        );
        const title = content?.querySelector<HTMLElement>(':scope > .big_card_header');
        if (!content || !imageStage || !scrollSurface || !details || !description || !title) {
          throw new Error(
            'Image-first article is missing its scroll surface, content, stage, title, details, or description.',
          );
        }

        const media = imageStage.querySelector<HTMLElement>(
          '[data-testid="row-article-image-first-media"]',
        );
        const mediaHost = imageStage.querySelector<HTMLElement>(
          '.row_article_image_first_media.wrapper',
        );
        if (!media || !mediaHost) throw new Error('Image-first media missing for geometry proof.');
        const panelStyle = window.getComputedStyle(content);

        return {
          stageToPanelGap:
            content.getBoundingClientRect().top - imageStage.getBoundingClientRect().bottom,
          radiusToken: panelStyle.getPropertyValue('--border_radius').trim(),
          panelRadii: [
            panelStyle.borderTopLeftRadius,
            panelStyle.borderTopRightRadius,
            panelStyle.borderBottomRightRadius,
            panelStyle.borderBottomLeftRadius,
          ],
          mediaRadii: [
            window.getComputedStyle(media).borderRadius,
            window.getComputedStyle(mediaHost).borderRadius,
          ],
          stageHeight: imageStage.getBoundingClientRect().height,
          viewportHeight: window.innerHeight,
          articleWidth: content.getBoundingClientRect().width,
          articleTitleWidth: title.getBoundingClientRect().width,
          articleTitleLeftOffset:
            title.getBoundingClientRect().left - content.getBoundingClientRect().left,
          articleTitleJustification: window.getComputedStyle(title).justifyContent,
          articleTitleTextAlignment: window.getComputedStyle(title).textAlign,
          articleTitleMarginBottom: window.getComputedStyle(title).marginBottom,
          hasAutomaticDatasetIcon: Boolean(
            title.querySelector('.big_card_header_dataset_icon'),
          ),
          detailsImmediatelyAfterDescription: description.nextElementSibling === details,
          scrollRange: scrollSurface.scrollHeight - scrollSurface.clientHeight,
        };
      });

      expect(Math.abs(layout.stageHeight - layout.viewportHeight)).toBeLessThanOrEqual(1);
      expect(layout.articleWidth).toBeGreaterThan(0);
      expect(layout.articleWidth).toBeLessThanOrEqual(801);
      expect(layout.articleTitleWidth).toBeLessThan(layout.articleWidth);
      expect(layout.articleWidth - layout.articleTitleWidth).toBeCloseTo(20, 0);
      expect(layout.articleTitleLeftOffset).toBeCloseTo(10, 0);
      expect(layout.articleTitleJustification).toBe('flex-start');
      expect(layout.articleTitleTextAlignment).toBe('left');
      expect(layout.articleTitleMarginBottom).toBe('30px');
      expect(layout.hasAutomaticDatasetIcon).toBe(false);
      expect(layout.detailsImmediatelyAfterDescription).toBe(true);
      expect(layout.scrollRange).toBeGreaterThan(0);
      expect(layout.stageToPanelGap).toBeGreaterThanOrEqual(40);
      expect(Number.parseFloat(layout.radiusToken)).toBeGreaterThan(0);
      expect(layout.panelRadii).toEqual(Array(4).fill(layout.radiusToken));
      expect(layout.mediaRadii).toEqual(['0px', '0px']);
      await assertImageFirstVisualContract(page, stage, layout.viewportHeight);

      await expect(stage.locator('[data-testid="row-article-image-scroll-hint"]'))
        .not.toHaveAttribute('aria-label', '');

      await page.emulateMedia({ colorScheme: 'dark', reducedMotion: 'reduce' });
      const reducedMotionContract = await stage.evaluate((stageElement) => {
        const view = stageElement.closest<HTMLElement>('.image_first_view');
        const revealCluster = stageElement.querySelector<HTMLElement>(
          '[data-testid="row-article-image-first-reveal-cluster"]',
        );
        const backdropStyle = window.getComputedStyle(stageElement, '::before');
        return {
          foregroundAnimation: revealCluster
            ? window.getComputedStyle(revealCluster).animationName
            : '',
          foregroundOpacity: view ? window.getComputedStyle(view).opacity : '',
          backdropAnimation: backdropStyle.animationName,
          backdropOpacity: backdropStyle.opacity,
          backdropImage: backdropStyle.backgroundImage,
        };
      });
      expect(reducedMotionContract.foregroundAnimation).toBe('none');
      expect(reducedMotionContract.foregroundOpacity).toBe('1');
      expect(reducedMotionContract.backdropAnimation).toBe('none');
      expect(Number.parseFloat(reducedMotionContract.backdropOpacity)).toBeCloseTo(0.78, 2);
      expect(reducedMotionContract.backdropImage).not.toBe('none');
      await page.emulateMedia({ colorScheme: 'dark', reducedMotion: 'no-preference' });
      const closeButton = page.locator(
        '.image_modal.image_first_view_modal [data-testid="modal-close-button"]',
      );
      await closeButton.hover();
      await page.waitForTimeout(1_500);
      await expect(closeButton).toHaveCSS('opacity', '1');
      await expect(rowNavigation.locator('[data-testid="row-article-previous-row"]'))
        .toHaveCSS('opacity', '0.52');
      await expect(rowNavigation.locator('[data-testid="row-article-next-row"]'))
        .toHaveCSS('opacity', '1');
      const disabledNextImageButton = stage.locator(
        '[data-testid="row-article-image-next"]',
      );
      await expect(disabledNextImageButton).toBeDisabled();
      await expect(disabledNextImageButton).toHaveCSS('pointer-events', 'auto');
      const disabledButtonBounds = await disabledNextImageButton.boundingBox();
      if (!disabledButtonBounds) {
        throw new Error('Disabled next-image button has no pointer hit area.');
      }
      await page.mouse.click(
        disabledButtonBounds.x + (disabledButtonBounds.width / 2),
        disabledButtonBounds.y + (disabledButtonBounds.height / 2),
      );
      await expect(imageFirstView).toBeVisible();

      const initialRecordTitle = await imageFirstView
        .locator('.big_card_header')
        .innerText();
      await page.evaluate(() => {
        const button = document.querySelector<HTMLButtonElement>(
          '[data-testid="row-article-next-row"]',
        );
        if (!button) throw new Error('Next-record button missing before transition.');
        const tracker = {
          becameDisabled: button.disabled,
          observer: null as MutationObserver | null,
        };
        tracker.observer = new MutationObserver(() => {
          tracker.becameDisabled ||= button.disabled;
        });
        tracker.observer.observe(button, {
          attributes: true,
          attributeFilter: ['disabled'],
        });
        (window as typeof window & { __imageFirstRecordButtonTracker?: typeof tracker })
          .__imageFirstRecordButtonTracker = tracker;
      });
      const recordTransitionSnapshot = page.evaluate(() => new Promise<{
        viewCount: number;
        outgoingAnimation: string;
        incomingAnimation: string;
        incomingBackdropContent: string;
      }>((resolve, reject) => {
        const overlay = document.querySelector<HTMLElement>(
          '.modal_overlay.image_first_view_overlay',
        );
        if (!overlay) {
          reject(new Error('Image-first overlay missing before record navigation.'));
          return;
        }
        const capture = () => {
          if (!overlay.classList.contains('image-first-record-transitioning')) return false;
          const outgoing = overlay.querySelector<HTMLElement>(
            '.image_first_view--outgoing .row_article_image_first_reveal_cluster',
          );
          const incoming = overlay.querySelector<HTMLElement>(
            '.image_first_view--incoming .row_article_image_first_reveal_cluster',
          );
          const incomingStage = overlay.querySelector<HTMLElement>(
            '.image_first_view--incoming .row_article_image_first_stage',
          );
          if (!outgoing || !incoming || !incomingStage) return false;
          resolve({
            viewCount: overlay.querySelectorAll('.image_first_view').length,
            outgoingAnimation: window.getComputedStyle(outgoing).animationName,
            incomingAnimation: window.getComputedStyle(incoming).animationName,
            incomingBackdropContent: window.getComputedStyle(
              incomingStage,
              '::before',
            ).content,
          });
          return true;
        };
        if (capture()) return;
        const observer = new MutationObserver(() => {
          if (!capture()) return;
          observer.disconnect();
        });
        observer.observe(overlay, {
          attributes: true,
          attributeFilter: ['class'],
          childList: true,
          subtree: true,
        });
        window.setTimeout(() => {
          observer.disconnect();
          reject(new Error('Record handoff did not begin within five seconds.'));
        }, 5_000);
      }));
      await rowNavigation.locator('[data-testid="row-article-next-row"]').click();
      const handoff = await recordTransitionSnapshot;
      const outgoingRecordButtonBecameDisabled = await page.evaluate(() => {
        const tracker = (window as typeof window & {
          __imageFirstRecordButtonTracker?: {
            becameDisabled: boolean;
            observer: MutationObserver | null;
          };
        }).__imageFirstRecordButtonTracker;
        tracker?.observer?.disconnect();
        return tracker?.becameDisabled ?? true;
      });
      expect(outgoingRecordButtonBecameDisabled).toBe(false);
      expect(handoff.viewCount).toBe(2);
      expect(handoff.outgoingAnimation).toBe('image-first-record-media-shrink');
      expect(handoff.incomingAnimation).toBe('image-first-record-media-grow');
      expect(handoff.incomingBackdropContent).toBe('none');
      const imageFirstOverlay = page.locator('.modal_overlay.image_first_view_overlay');
      await expect(imageFirstOverlay).not.toHaveClass(
        /image-first-record-transitioning/,
        { timeout: 2_000 },
      );
      await expect(imageFirstView).toHaveCount(1);
      await expect(imageFirstView.locator('.big_card_header')).not.toHaveText(
        initialRecordTitle,
      );
      await expect(rowNavigation.locator('[data-testid="row-article-previous-row"]'))
        .toBeEnabled();
      await expect(rowNavigation.locator('[data-testid="row-article-next-row"]'))
        .toBeDisabled();

      const modalScrollSurface = page.locator('.image_modal.image_first_view_modal .modal_body');
      const initialScrollTop = await modalScrollSurface.evaluate((element) => element.scrollTop);
      await stage.hover();
      await page.mouse.wheel(0, layout.viewportHeight);
      await expect.poll(
        () => modalScrollSurface.evaluate((element) => element.scrollTop),
      ).toBeGreaterThan(initialScrollTop);

      const articleContent = imageFirstView.locator('.image_first_view_article_content');
      await expect(articleContent).toBeInViewport({ ratio: 0.05 });
      await expect(articleContent.locator('.row_article_details_section')).toContainText(
        'Article details proof',
      );
      await expect(stage.locator('[data-testid="row-article-image-first-media"]'))
        .toHaveCSS('border-radius', layout.radiusToken);
      await expect(stage.locator('.row_article_image_first_media.wrapper'))
        .toHaveCSS('border-radius', layout.radiusToken);

      // The desktop square exercises the height limit. Briefly constrain only
      // its host to cover the width limit without changing fixture or viewport.
      const mediaHost = stage.locator('.row_article_image_first_media.wrapper');
      const mediaHostStyle = await mediaHost.getAttribute('style');
      try {
        for (const maxWidth of [null, `${Math.floor(layout.viewportHeight / 2)}px`]) {
          if (maxWidth) await mediaHost.evaluate((element, width) => {
            element.style.maxWidth = width;
          }, maxWidth);
          const photo = await stage.locator('[data-testid="row-article-image-first-media"]')
            .evaluate(async (element: HTMLImageElement) => {
              await element.decode();
              if (!element.naturalWidth || !element.naturalHeight || !element.parentElement) {
                throw new Error('Image-first photo has no intrinsic geometry.');
              }
              const box = element.getBoundingClientRect();
              const host = element.parentElement.getBoundingClientRect();
              const ratio = element.naturalWidth / element.naturalHeight;
              const width = Math.min(host.width, host.height * ratio);
              const height = width / ratio;
              return {
                radius: window.getComputedStyle(element).borderRadius,
                aspectError: Math.abs(box.height - (box.width / ratio)),
                containError: Math.max(
                  Math.abs(box.width - width), Math.abs(box.height - height),
                  Math.abs(box.left - (host.left + (host.width - width) / 2)),
                  Math.abs(box.top - (host.top + (host.height - height) / 2)),
                ),
                stageHeight: host.height,
              };
            });
          expect(photo.radius).toBe(layout.radiusToken);
          expect(photo.aspectError).toBeLessThanOrEqual(1);
          expect(photo.containError).toBeLessThanOrEqual(1);
          expect(Math.abs(photo.stageHeight - layout.viewportHeight)).toBeLessThanOrEqual(1);
        }
      } finally {
        await mediaHost.evaluate((element, style) => {
          if (style === null) element.removeAttribute('style');
          else element.setAttribute('style', style);
        }, mediaHostStyle);
      }
      // Offscreen rectangles include the trailing margin. Read it in the wheel
      // state: an extra end/back scroll can outlive the check and race teardown.
      const gapAfterPanel = await articleContent.evaluate((panel) => {
        const view = panel.closest<HTMLElement>('[data-testid="image-first-view"]');
        if (!view) throw new Error('Image-first view missing for article-end geometry proof.');
        return view.getBoundingClientRect().bottom - panel.getBoundingClientRect().bottom;
      });
      expect(gapAfterPanel).toBeGreaterThanOrEqual(40);
      await modalScrollSurface.evaluate((element) => element.scrollTo({ top: 0 }));
      await expect(stage.locator('[data-testid="row-article-image-first-media"]'))
        .toHaveCSS('border-radius', '0px');
      const clickPoints = await stage.evaluate((stageElement) => {
        const visibleImage = stageElement.querySelector<HTMLElement>(
          '[data-testid="row-article-image-first-media"]',
        );
        if (!visibleImage) {
          throw new Error('Image-first stage is missing its visible image.');
        }
        const stageRect = stageElement.getBoundingClientRect();
        const imageRect = visibleImage.getBoundingClientRect();
        const leftGap = imageRect.left - stageRect.left;
        if (leftGap < 4) {
          throw new Error('Image-first proof image did not leave a clickable side backdrop.');
        }
        return {
          foreground: {
            x: imageRect.left + (imageRect.width / 2),
            y: imageRect.top + (imageRect.height / 2),
          },
          backdrop: {
            x: stageRect.left + (leftGap / 2),
            y: stageRect.top + (stageRect.height / 2),
          },
        };
      });
      await page.mouse.click(clickPoints.foreground.x, clickPoints.foreground.y);
      await expect(imageFirstView).toBeVisible();
      await page.mouse.click(clickPoints.backdrop.x, clickPoints.backdrop.y);
      await expect(imageFirstOverlay).toHaveClass(/image-first-view-closing/);
      const closingContract = await stage.evaluate((stageElement) => {
        const view = stageElement.closest<HTMLElement>('.image_first_view');
        const revealCluster = stageElement.querySelector<HTMLElement>(
          '[data-testid="row-article-image-first-reveal-cluster"]',
        );
        const backdropStyle = window.getComputedStyle(stageElement, '::before');
        const articleContent = view?.querySelector<HTMLElement>(
          ':scope > .image_first_view_article_content',
        );
        return {
          viewAnimationName: view ? window.getComputedStyle(view).animationName : '',
          articleAnimationName: articleContent
            ? window.getComputedStyle(articleContent).animationName
            : '',
          articleAnimationDuration: articleContent
            ? window.getComputedStyle(articleContent).animationDuration
            : '',
          foregroundAnimationName: revealCluster
            ? window.getComputedStyle(revealCluster).animationName
            : '',
          foregroundAnimationDuration: revealCluster
            ? window.getComputedStyle(revealCluster).animationDuration
            : '',
          backdropAnimationName: backdropStyle.animationName,
          backdropAnimationDuration: backdropStyle.animationDuration,
        };
      });
      // The view is not clipped while closing; the article beside the stage fades.
      expect(closingContract.viewAnimationName).toBe('none');
      expect(closingContract.articleAnimationName).toBe('image-first-view-content-conceal');
      expect(closingContract.articleAnimationDuration).toBe('0.3s');
      expect(closingContract.foregroundAnimationName).toBe('image-first-foreground-shrink');
      expect(closingContract.foregroundAnimationDuration).toBe('0.3s');
      expect(closingContract.backdropAnimationName).toBe('image-first-backdrop-conceal');
      expect(closingContract.backdropAnimationDuration).toBe('0.3s');
      await expect(imageFirstView).toBeHidden({ timeout: 2_000 });
      // Hiding the shell starts history.back(); wait for the source page before
      // deleting the labels its UI can still request. No networkidle: the
      // live-update stream keeps a request open, so it never settles.
      await expect(page).toHaveURL(listUrl);
    } finally {
      if (!page.isClosed()) {
        // Assertions can stop while either article is open. Restore the source
        // list before deletion so a live article cannot request deleted labels.
        // A failure before the list address was captured uses the same opener.
        if (!listUrl) {
          await openTempDataset(page, datasetName, 'card');
          listUrl = page.url();
        } else if (page.url() !== listUrl
          || await page.locator('[data-testid="image-first-view"]').count() > 0
          || await page.locator('[data-testid="big-card-container"]:visible').count() > 0) {
          await page.goto(listUrl, { waitUntil: 'domcontentloaded' });
        }
        await expect(page).toHaveURL(listUrl);
        await expect(page.locator('[data-testid="image-first-view"]')).toHaveCount(0);
        await expect(page.locator(`#${datasetName}_card_view_container`)).toBeVisible();
        // Shared drop records managed children before the parent API removes them.
        await dropTempDataset(page, datasetName);
      }
    }
  });
});
