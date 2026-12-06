// @vitest-environment jsdom
// card_image_modal.test.js
// Verifies that the shared card image preview uses edge-free media and transient controls.
// Bridges the card image opener with the reusable modal DOM contract.
// Exists to prevent image outlines and permanently opaque controls from returning.

import { beforeEach, describe, expect, test, vi } from "vitest";

vi.mock("../../../icons/icon_loader.js", () => ({
    setElementSvgContent: vi.fn(),
}));

describe("card image modal", () => {
    beforeEach(() => {
        document.body.innerHTML = "";
        document.head.innerHTML = '<meta name="app-env" content="prod">';
        vi.useFakeTimers();
    });

    test.each(["settled", "interrupted"])("removes foreground ratios when a record handoff is %s and closed", async (handoff) => {
        const { openImageModalContent, transitionImageFirstModalContent } = await import("./card_image_modal.js");
        const { buildRowArticleImageFirstStage } = await import("./row_article_image_first_stage.js");
        const property = "--row-article-image-first-photo-ratio";
        const makeView = filename => {
            const row = { id: 1, filename };
            const stage = buildRowArticleImageFirstStage({
                imageEntries: [{ row }], getActiveRow: () => row,
                onSelectRow: () => {}, resolvePath: name => `/storage/${name}`,
                resolveAlt: () => "Photo",
            });
            const view = document.createElement("div");
            view.className = "image_first_view";
            view.appendChild(stage.element);
            const image = view.querySelector("img");
            Object.defineProperties(image, {
                naturalWidth: { configurable: true, value: 400 },
                naturalHeight: { configurable: true, value: 400 },
            });
            image.dispatchEvent(new Event("load"));
            expect(image.style.getPropertyValue(property)).toBe("1");
            return { view, image };
        };
        const outgoing = makeView("old.jpg");
        openImageModalContent({
            contentElement: outgoing.view, classNames: ["image_first_view_modal"],
            overlayClassNames: ["image_first_view_overlay"],
        });
        const incoming = makeView("new.jpg");
        const result = transitionImageFirstModalContent({ contentElement: incoming.view });
        if (handoff === "settled") {
            vi.advanceTimersByTime(300);
            expect(outgoing.image.style.getPropertyValue(property)).toBe("");
            expect(incoming.image.style.getPropertyValue(property)).toBe("1");
        }
        result.close();
        vi.advanceTimersByTime(300);
        for (const { image } of [outgoing, incoming]) {
            image.dispatchEvent(new Event("load"));
            expect(image.style.getPropertyValue(property)).toBe("");
        }
    });

    test("shows controls on pointer movement and fades them after inactivity", async () => {
        const { openImageModalContent } = await import("./card_image_modal.js");
        const picture = document.createElement("img");
        picture.src = "/storage/104/example.jpg";

        const modalResult = openImageModalContent({ contentElement: picture });

        const overlay = document.querySelector("#custom_modal_overlay");
        const modal = document.querySelector("#custom_modal");
        const image = modal.querySelector("img");
        const closeButton = modal.querySelector(".modal_close_button");
        const topControls = modal.querySelector(".image_modal_top_controls");

        expect(modal.classList.contains("image_modal")).toBe(true);
        expect(overlay.classList.contains("modal_overlay_blur")).toBe(true);
        expect(overlay.classList.contains("image-modal-controls-active")).toBe(true);
        expect(image.getAttribute("src")).toBe("/storage/104/example.jpg");
        expect(closeButton).not.toBeNull();
        expect(topControls?.lastElementChild).toBe(closeButton);
        expect(modalResult.close).toEqual(expect.any(Function));

        vi.advanceTimersByTime(1200);
        expect(overlay.classList.contains("image-modal-controls-active")).toBe(false);

        overlay.dispatchEvent(new PointerEvent("pointermove"));
        expect(overlay.classList.contains("image-modal-controls-active")).toBe(true);

        overlay.dispatchEvent(new PointerEvent("pointerleave"));
        vi.advanceTimersByTime(1199);
        expect(overlay.classList.contains("image-modal-controls-active")).toBe(true);

        vi.advanceTimersByTime(1);
        expect(overlay.classList.contains("image-modal-controls-active")).toBe(false);

        overlay.dispatchEvent(new PointerEvent("pointermove"));
        vi.advanceTimersByTime(1200);
        expect(overlay.classList.contains("image-modal-controls-active")).toBe(false);

        closeButton.dispatchEvent(new PointerEvent("pointermove", { bubbles: true }));
        vi.advanceTimersByTime(2400);
        expect(overlay.classList.contains("image-modal-controls-active")).toBe(true);

        closeButton.dispatchEvent(new PointerEvent("pointerout", {
            bubbles: true,
            relatedTarget: overlay,
        }));
        vi.advanceTimersByTime(1200);
        expect(overlay.classList.contains("image-modal-controls-active")).toBe(false);

        closeButton.dispatchEvent(new FocusEvent("focusin", { bubbles: true }));
        expect(overlay.classList.contains("image-modal-controls-active")).toBe(true);

        modalResult.close();
        expect(overlay.style.display).toBe("none");
    });

    test("fades the article cue with the controls and hides it after scrolling", async () => {
        const { openImageModalContent } = await import("./card_image_modal.js");
        const content = document.createElement("div");
        content.className = "image_first_view";
        const hint = document.createElement("button");
        hint.className = "row_article_image_first_scroll_hint";
        content.appendChild(hint);

        openImageModalContent({
            contentElement: content,
            classNames: ["image_first_view_modal"],
            overlayClassNames: ["image_first_view_overlay"],
        });

        const overlay = document.querySelector("#custom_modal_overlay");
        expect(overlay.classList.contains("image_first_view_overlay")).toBe(true);
        const scrollContainer = document.querySelector(
            ".image_modal.image_first_view_modal .modal_body",
        );
        vi.advanceTimersByTime(1200);
        expect(overlay.classList.contains("image-modal-controls-active")).toBe(false);

        hint.dispatchEvent(new PointerEvent("pointermove", { bubbles: true }));
        vi.advanceTimersByTime(2400);
        expect(overlay.classList.contains("image-modal-controls-active")).toBe(true);

        scrollContainer.scrollTop = 71;
        scrollContainer.dispatchEvent(new Event("scroll"));
        expect(overlay.classList.contains("image-modal-content-scrolled")).toBe(true);

        scrollContainer.scrollTop = 70;
        scrollContainer.dispatchEvent(new Event("scroll"));
        expect(overlay.classList.contains("image-modal-content-scrolled")).toBe(false);
    });

    test("tears down image listeners, timers, and classes before an ordinary modal", async () => {
        const clearTimeoutSpy = vi.spyOn(window, "clearTimeout");
        const { openImageModalContent } = await import("./card_image_modal.js");
        const { createModal } = await import(
            "../../../reusable_components/modal/modal_builder.js"
        );
        const content = document.createElement("div");
        content.className = "image_first_view";

        const imageModal = openImageModalContent({
            contentElement: content,
            classNames: ["image_first_view_modal"],
            overlayClassNames: ["image_first_view_overlay"],
        });
        const overlay = imageModal.modalOverlay;
        const oldScrollContainer = imageModal.modal.querySelector(".modal_body");
        expect(vi.getTimerCount()).toBeGreaterThan(0);

        imageModal.close();
        expect(overlay.classList.contains("image-first-view-closing")).toBe(true);
        expect(overlay.style.display).toBe("flex");
        vi.advanceTimersByTime(300);
        expect(clearTimeoutSpy).toHaveBeenCalled();
        expect(overlay.onpointermove).toBeNull();
        expect(overlay.onpointerover).toBeNull();
        expect(overlay.onpointerout).toBeNull();
        expect(overlay.onpointerleave).toBeNull();
        expect(overlay.classList.contains("image_first_view_overlay")).toBe(false);

        overlay.dispatchEvent(new PointerEvent("pointermove"));
        oldScrollContainer.scrollTop = 100;
        oldScrollContainer.dispatchEvent(new Event("scroll"));
        expect(overlay.classList.contains("image-modal-controls-active")).toBe(false);
        expect(overlay.classList.contains("image-modal-content-scrolled")).toBe(false);
        vi.runAllTimers();
        expect(overlay.classList.contains("image-modal-controls-active")).toBe(false);

        const ordinary = createModal({
            titlePlainText: "Ordinary dialog",
            contentElements: [document.createElement("p")],
        });
        expect(ordinary.modal.classList.contains("image_modal")).toBe(false);
        expect(ordinary.modal.classList.contains("image_first_view_modal")).toBe(false);
        expect(ordinary.modal_overlay.classList.contains("modal_overlay_blur")).toBe(false);
        clearTimeoutSpy.mockRestore();
    });

    test("places record navigation beside Close outside the scrolling image content", async () => {
        const { openImageModalContent } = await import("./card_image_modal.js");
        const content = document.createElement("div");
        content.className = "image_first_view";
        const stage = document.createElement("div");
        stage.className = "row_article_image_first_stage";
        content.appendChild(stage);

        const navigation = document.createElement("nav");
        navigation.className = "row_article_row_navigation";
        openImageModalContent({
            contentElement: content,
            classNames: ["image_first_view_modal"],
            topControlElements: [navigation],
        });

        const modal = document.querySelector("#custom_modal");
        const topControls = modal.querySelector(
            ":scope > .modal_header > .image_modal_top_controls",
        );
        const closeButton = modal.querySelector(".modal_close_button");

        expect(Array.from(topControls.children)).toEqual([navigation, closeButton]);
        expect(navigation.nextElementSibling).toBe(closeButton);
        expect(navigation.closest(".modal_body")).toBeNull();
        expect(navigation.closest(".image_first_view")).toBeNull();
        expect(stage.querySelector(".row_article_row_navigation")).toBeNull();
    });

    test("hands off between records without closing the image-first modal", async () => {
        const {
            openImageModalContent,
            transitionImageFirstModalContent,
        } = await import("./card_image_modal.js");
        const outgoingView = document.createElement("div");
        outgoingView.className = "image_first_view";
        const outgoingStage = document.createElement("div");
        outgoingStage.className = "row_article_image_first_stage";
        outgoingStage.style.setProperty(
            "--row-article-image-first-backdrop",
            "url(old.png)",
        );
        outgoingView.appendChild(outgoingStage);

        openImageModalContent({
            contentElement: outgoingView,
            classNames: ["image_first_view_modal"],
            overlayClassNames: ["image_first_view_overlay"],
        });

        const incomingView = document.createElement("div");
        incomingView.className = "image_first_view";
        const incomingStage = document.createElement("div");
        incomingStage.className = "row_article_image_first_stage";
        incomingStage.style.setProperty(
            "--row-article-image-first-backdrop",
            "url(new.png)",
        );
        incomingView.appendChild(incomingStage);
        const navigation = document.createElement("nav");
        const navigationButton = document.createElement("button");
        navigation.appendChild(navigationButton);

        const result = transitionImageFirstModalContent({
            contentElement: incomingView,
            topControlElements: [navigation],
        });
        const body = result.modal.querySelector(":scope > .modal_body");

        expect(result.modalOverlay.classList).toContain(
            "image-first-record-transitioning",
        );
        expect(Array.from(body.children)).toEqual([outgoingView, incomingView]);
        expect(outgoingView.classList).toContain("image_first_view--outgoing");
        expect(incomingView.classList).toContain("image_first_view--incoming");
        expect(navigationButton.disabled).toBe(false);
        expect(navigation.getAttribute("aria-busy")).toBe("true");
        expect(body.getAttribute("aria-busy")).toBe("true");

        vi.advanceTimersByTime(150);
        expect(outgoingStage.style.getPropertyValue(
            "--row-article-image-first-backdrop",
        )).toBe("url(new.png)");

        vi.advanceTimersByTime(150);
        expect(Array.from(body.children)).toEqual([incomingView]);
        expect(incomingView.classList).not.toContain("image_first_view--incoming");
        expect(incomingView.classList).toContain("image_first_view--settled");
        expect(result.modalOverlay.classList).not.toContain(
            "image-first-record-transitioning",
        );
        expect(navigationButton.disabled).toBe(false);
        expect(navigation.hasAttribute("aria-busy")).toBe(false);
        expect(body.hasAttribute("aria-busy")).toBe(false);
    });
});

test("Escape and close-button cleanup notify the current IFAV history owner exactly once", async () => {
    vi.useFakeTimers();
    document.body.innerHTML = "";
    const { openImageModalContent, transitionImageFirstModalContent } = await import("./card_image_modal.js");
    const first = vi.fn(), current = vi.fn();
    const content = () => {
        const shell = document.createElement("div");
        shell.className = "image_first_view";
        shell.innerHTML = '<div class="row_article_image_first_stage"></div>';
        return shell;
    };
    openImageModalContent({ contentElement: content(), classNames: ["image_first_view_modal"],
        overlayClassNames: ["image_first_view_overlay"], onClose: first });
    transitionImageFirstModalContent({ contentElement: content(), onClose: current });
    await vi.advanceTimersByTimeAsync(350);
    document.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape", bubbles: true }));
    await vi.advanceTimersByTimeAsync(350);
    expect(current).toHaveBeenCalledOnce();
    expect(first).not.toHaveBeenCalled();
    expect(document.getElementById("custom_modal_overlay").style.display).toBe("none");
    const closed = vi.fn();
    openImageModalContent({ contentElement: content(), classNames: ["image_first_view_modal"], onClose: closed });
    document.querySelector("#custom_modal .modal_close_button").click();
    await vi.advanceTimersByTimeAsync(350);
    expect(closed).toHaveBeenCalledOnce();
    vi.useRealTimers();
});

test("an image-first view, also after a record handoff, tells when its close has begun", async () => {
    vi.useFakeTimers();
    document.body.innerHTML = "";
    const { openImageModalContent, transitionImageFirstModalContent } = await import("./card_image_modal.js");
    const content = () => {
        const shell = document.createElement("div");
        shell.className = "image_first_view";
        shell.innerHTML = '<div class="row_article_image_first_stage"></div>';
        return shell;
    };
    const opened = openImageModalContent({ contentElement: content(), classNames: ["image_first_view_modal"],
        overlayClassNames: ["image_first_view_overlay"] });
    const handedOver = transitionImageFirstModalContent({ contentElement: content() });
    await vi.advanceTimersByTimeAsync(350);
    expect(opened.isClosing()).toBe(false);
    expect(handedOver.isClosing()).toBe(false);
    // Escape starts the exit; the view stays on screen until it ends.
    document.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape", bubbles: true }));
    expect(document.getElementById("custom_modal_overlay").style.display).toBe("flex");
    expect(opened.isClosing()).toBe(true);
    expect(handedOver.isClosing()).toBe(true);
    await vi.advanceTimersByTimeAsync(350);
    expect(document.getElementById("custom_modal_overlay").style.display).toBe("none");
    expect(handedOver.isClosing()).toBe(false);
    vi.useRealTimers();
});

test("a closing image-first view takes no record in; a new view opens over its exit instead", async () => {
    vi.useFakeTimers();
    document.body.innerHTML = "";
    const { openImageModalContent, transitionImageFirstModalContent, isImageFirstModalOpen } = await import("./card_image_modal.js");
    const content = () => {
        const shell = document.createElement("div");
        shell.className = "image_first_view";
        shell.innerHTML = '<div class="row_article_image_first_stage"></div>';
        return shell;
    };
    const leavingClosed = vi.fn();
    const leavingView = content();
    openImageModalContent({ contentElement: leavingView, classNames: ["image_first_view_modal"],
        overlayClassNames: ["image_first_view_overlay"], onClose: leavingClosed });
    await vi.advanceTimersByTimeAsync(350);
    expect(isImageFirstModalOpen()).toBe(true);
    document.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape", bubbles: true }));
    expect(isImageFirstModalOpen()).toBe(false);
    const incoming = content();
    expect(transitionImageFirstModalContent({ contentElement: incoming })).toBeNull();
    expect(incoming.isConnected).toBe(false);
    const overlay = document.getElementById("custom_modal_overlay");
    expect(overlay.classList.contains("image-first-record-transitioning")).toBe(false);
    // Back to an earlier article: it opens as a new view, and the exit ends at once.
    const reopened = openImageModalContent({ contentElement: incoming, classNames: ["image_first_view_modal"],
        overlayClassNames: ["image_first_view_overlay"] });
    expect(leavingClosed).toHaveBeenCalledOnce();
    expect(leavingView.isConnected).toBe(false);
    expect(reopened.isClosing()).toBe(false);
    await vi.advanceTimersByTimeAsync(350);
    expect(overlay.style.display).toBe("flex");
    expect(incoming.isConnected).toBe(true);
    vi.useRealTimers();
});
