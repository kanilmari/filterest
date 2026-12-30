// vanilla_dropdown_builder.test.js
// Verifies the vanilla dropdown renders its chevron as a CSS-mask icon.
// Bridges dropdown DOM construction with compatibility-safe icon assertions in jsdom.
// Exists to keep shared dropdown controls from regressing back to inline SVG markup.
// @vitest-environment jsdom

import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { dirname, resolve } from "node:path";
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";

vi.mock("../../icons/icon_loader.js", () => ({
    setElementSvgContent: vi.fn(async () => undefined),
}));

describe("createVanillaDropdown", () => {
    beforeEach(() => {
        document.body.innerHTML = "";
    });

    test('the alias fixture selector uses the same underscore-to-hyphen option suffix as the builder', async () => {
        const { createVanillaDropdown, sanitizeTestIdPart } = await import('./vanilla_dropdown_builder.js');
        const container = document.createElement('div');
        container.dataset.testid = 'dataset-alias-management-dataset';
        document.body.append(container);
        const datasetName = 'app_e2e_ns_owner_159';
        const dropdown = createVanillaDropdown({ containerElement: container,
            options: [{ value: datasetName, label: datasetName }] });
        dropdown.open();
        const actual = document.querySelector('.vdw-option').dataset.testid;
        expect(actual).toBe(`dataset-alias-management-dataset-option-${sanitizeTestIdPart(datasetName)}`);
        expect(actual).toBe('dataset-alias-management-dataset-option-app-e2e-ns-owner-159');
        expect(document.querySelector(`[data-testid="dataset-alias-management-dataset-option-${datasetName}"]`)).toBeNull();
        dropdown.destroy();
    });

    test("renders the trigger chevron without inline svg markup", async () => {
        const { createVanillaDropdown } = await import("./vanilla_dropdown_builder.js");
        const container = document.createElement("div");
        document.body.appendChild(container);

        createVanillaDropdown({
            containerElement: container,
            options: [{ value: "asc", label: "Ascending" }],
            useSearch: false,
            showClearButton: false,
        });

        const chevron = container.querySelector(".vdw-dropdown-chevron");
        expect(chevron).not.toBeNull();
        expect(chevron?.tagName).toBe("SPAN");
        expect(chevron?.querySelector("svg")).toBeNull();
        expect(chevron?.style.maskImage).toContain("chevron-down-icon.svg");
    });

    test("separates the shrinking selection from the clickable chevron and optional clear button", async () => {
        const { createVanillaDropdown } = await import("./vanilla_dropdown_builder.js");
        const container = document.createElement("div");
        document.body.append(container);
        const dropdown = createVanillaDropdown({
            containerElement: container, showClearButton: true, useSearch: false,
            options: [{ value: "asc", label: "A long translated selection" }],
        });
        dropdown.setValue("asc", false);
        const trigger = container.querySelector(".vdw-input-wrapper");
        const [input, arrow] = trigger.children;
        expect(input.readOnly).toBe(true);
        expect(input.value).toBe("A long translated selection");
        expect(arrow.classList.contains("vdw-dropdown-chevron")).toBe(true);
        expect(trigger.nextElementSibling.classList.contains("vdw-clear-btn")).toBe(true);
        const dropdownCss = readFileSync(resolve(dirname(fileURLToPath(import.meta.url)), "vanilla_dropdown.css"), "utf8");
        expect(dropdownCss).toMatch(/\.vdw-input-wrapper\s*\{[^}]*display: grid;[^}]*grid-template-columns: minmax\(0, 1fr\) auto/);
        expect(dropdownCss).toMatch(/\.vdw-dropdown-input\s*\{[^}]*min-width: 0;[^}]*overflow: hidden;[^}]*text-overflow: ellipsis/);
        expect(dropdownCss).not.toMatch(/\.vdw-dropdown-chevron\s*\{[^}]*position: absolute/);
        const list = document.querySelector(".vdw-dropdown-list");
        arrow.click();
        expect(list.style.display).toBe("block");
        expect(document.activeElement).toBe(input);
        input.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter" }));
        expect(list.style.display).toBe("none");
        input.dispatchEvent(new KeyboardEvent("keydown", { key: " " }));
        expect(list.style.display).toBe("block");
        dropdown.setDisabled(true);
        arrow.click();
        expect(list.style.display).toBe("none");
        dropdown.destroy();
    });

    test("falls back to the option label when a lang-key translation is missing", async () => {
        const { createVanillaDropdown } = await import("./vanilla_dropdown_builder.js");
        const container = document.createElement("div");
        document.body.appendChild(container);

        const dropdown = createVanillaDropdown({
            containerElement: container,
            options: [
                {
                    value: "",
                    label: "Search relevance",
                    langKey: "search_relevance",
                },
            ],
            useSearch: false,
            showClearButton: false,
        });

        dropdown.setValue("");

        const trigger = container.querySelector(".vdw-dropdown-input");
        expect(trigger.value).toBe("Search relevance");
        expect(trigger.value).not.toBe("undefined");
    });

    test("keeps ordinary option markup action-free unless the caller opts in", async () => {
        const { createVanillaDropdown } = await import("./vanilla_dropdown_builder.js");
        const container = document.createElement("div");
        document.body.appendChild(container);

        const dropdown = createVanillaDropdown({
            containerElement: container,
            options: [{ value: "asc", label: "Ascending" }],
            useSearch: false,
            showClearButton: false,
        });
        dropdown.open();

        expect(document.querySelector(".vdw-option-trailing-action")).toBeNull();
        expect(document.querySelector(".vdw-option")?.textContent).toBe("Ascending");
    });

    test("renders an opt-in trailing action without selecting the option", async () => {
        const { createVanillaDropdown } = await import("./vanilla_dropdown_builder.js");
        const onChange = vi.fn();
        const onAction = vi.fn();
        const container = document.createElement("div");
        document.body.appendChild(container);

        const dropdown = createVanillaDropdown({
            containerElement: container,
            options: [{ value: "created:DESC", label: "Newest" }],
            useSearch: false,
            showClearButton: false,
            onChange,
            renderOptionTrailingAction: () => {
                const button = document.createElement("button");
                button.type = "button";
                button.classList.add("vdw-option-trailing-action");
                button.textContent = "Set default";
                button.addEventListener("click", onAction);
                return button;
            },
        });
        dropdown.open();

        document.querySelector(".vdw-option-trailing-action")?.click();

        expect(onAction).toHaveBeenCalledTimes(1);
        expect(onChange).not.toHaveBeenCalled();
        expect(dropdown.getValue()).toBeNull();
    });

    test("keeps an opt-in menu width inside the viewport", async () => {
        const { createVanillaDropdown } = await import("./vanilla_dropdown_builder.js");
        const container = document.createElement("div");
        document.body.appendChild(container);
        Object.defineProperty(window, "innerWidth", { configurable: true, value: 240 });

        const dropdown = createVanillaDropdown({
            containerElement: container,
            options: [{ value: "created:DESC", label: "Newest first" }],
            useSearch: false,
            showClearButton: false,
            menuMaxWidth: 300,
        });
        container.querySelector(".vdw-dropdown-input-row").getBoundingClientRect = () => ({
            bottom: 48,
            height: 40,
            left: 190,
            right: 230,
            top: 8,
            width: 40,
        });

        dropdown.open();

        const list = document.querySelector(".vdw-dropdown-list");
        expect(list.style.width).toBe("224px");
        expect(list.style.left).toBe("8px");
    });

    // A picture before an option's name belongs to the option, unlike a
    // trailing action, which is a control of its own.
    test("shows an opt-in picture before each option's name, and a click on it still chooses the option", async () => {
        const { createVanillaDropdown } = await import("./vanilla_dropdown_builder.js");
        const container = document.createElement("div");
        document.body.appendChild(container);
        const onChange = vi.fn();

        const dropdown = createVanillaDropdown({
            containerElement: container,
            options: [{ value: "star", label: "star" }, { value: "", label: "No symbol" }],
            useSearch: false,
            showClearButton: false,
            onChange,
            renderOptionLeadingIcon: (option) => {
                const icon = document.createElement("span");
                if (option.value) icon.dataset.pictureOf = option.value;
                return icon;
            },
        });
        dropdown.open();

        const rows = document.querySelectorAll(".vdw-option");
        expect(rows[0].classList.contains("vdw-option--with-leading-icon")).toBe(true);
        expect(rows[0].firstElementChild.dataset.pictureOf).toBe("star");
        expect(rows[0].firstElementChild.classList.contains("vdw-option-icon")).toBe(true);
        expect(rows[0].querySelector(".vdw-option-label").textContent).toBe("star");

        rows[0].querySelector(".vdw-option-icon").click();
        expect(onChange).toHaveBeenCalledWith("star");
    });

    test("options without an opt-in picture are drawn exactly as before", async () => {
        const { createVanillaDropdown } = await import("./vanilla_dropdown_builder.js");
        const container = document.createElement("div");
        document.body.appendChild(container);

        createVanillaDropdown({
            containerElement: container,
            options: [{ value: "asc", label: "Ascending" }],
            useSearch: false,
            showClearButton: false,
        });

        const option = document.querySelector(".vdw-option");
        expect(option.classList.contains("vdw-option--with-leading-icon")).toBe(false);
        expect(option.querySelector(".vdw-option-label")).toBeNull();
        expect(option.textContent).toBe("Ascending");
    });

    test("opt-in selected checks and group dividers stay off for ordinary callers", async () => {
        const { createVanillaDropdown } = await import("./vanilla_dropdown_builder.js");
        const container = document.createElement("div");
        document.body.appendChild(container);
        const dropdown = createVanillaDropdown({
            containerElement: container,
            options: [
                { value: "a", label: "A", group: "one" },
                { value: "b", label: "B", group: "two" },
            ],
            useSearch: false,
            showClearButton: false,
        });
        dropdown.open();
        expect(document.querySelector(".vdw-option-check")).toBeNull();
        expect(document.querySelector(".vdw-option-group-divider")).toBeNull();
        dropdown.destroy();
    });

    test("opt-in sort menu reserves a check on every row and keeps the current mark", async () => {
        const { createVanillaDropdown } = await import("./vanilla_dropdown_builder.js");
        const container = document.createElement("div");
        document.body.appendChild(container);
        const dropdown = createVanillaDropdown({
            containerElement: container,
            options: [
                { value: "newest", label: "Newest first", group: "created" },
                { value: "oldest", label: "Oldest first", group: "created" },
                { value: "title:ASC", label: "Title a → z", group: "title" },
            ],
            useSearch: false,
            showClearButton: false,
            showSelectedCheck: true,
            groupOptions: true,
            menuClassName: "sort-dropdown-menu",
        });
        dropdown.setValue("newest", false);
        dropdown.open();
        const checks = [...document.querySelectorAll(".vdw-option-check")];
        expect(checks).toHaveLength(3);
        expect(checks[0].textContent).toBe("✓");
        expect(document.querySelectorAll(".vdw-option-group-divider")).toHaveLength(1);
        expect(document.querySelector(".vdw-dropdown-list").classList.contains("sort-dropdown-menu")).toBe(true);
        dropdown.refreshLabels();
        expect(dropdown.getValue()).toBe("newest");
        dropdown.destroy();
    });

    test("a dropdown that must not be used yet refuses a choice and closes", async () => {
        const { createVanillaDropdown } = await import("./vanilla_dropdown_builder.js");
        const container = document.createElement("div");
        document.body.appendChild(container);

        const dropdown = createVanillaDropdown({
            containerElement: container,
            options: [{ value: "asc", label: "Ascending" }],
            useSearch: false,
            showClearButton: false,
        });
        dropdown.open();
        dropdown.setDisabled(true);

        const trigger = container.querySelector(".vdw-dropdown-input");
        expect(trigger.disabled).toBe(true);
        expect(document.querySelector(".vdw-dropdown-list").style.display).toBe("none");

        dropdown.setDisabled(false);
        expect(trigger.disabled).toBe(false);
    });
});

describe("createVanillaDropdown list layer", () => {
    beforeEach(() => {
        document.body.innerHTML = "";
    });

    const buildDropdown = async (onChange = vi.fn()) => {
        const { createVanillaDropdown } = await import("./vanilla_dropdown_builder.js");
        const container = document.createElement("div");
        const dropdown = createVanillaDropdown({
            containerElement: container,
            options: [{ value: "orders", label: "orders" }],
            useSearch: false,
            showClearButton: false,
            onChange,
        });
        const list = () => document.querySelector(`.vdw-dropdown-list[style*="block"]`);
        return { container, dropdown, list };
    };

    test("a dropdown on a page opens its list on the page body as before", async () => {
        const { container, dropdown, list } = await buildDropdown();
        document.body.appendChild(container);

        dropdown.open();

        expect(list().parentElement).toBe(document.body);
    });

    test("a dropdown in a dialog opens its list on that dialog's overlay, where options can be picked", async () => {
        const { createModal, showModal } = await import("../modal/modal_builder.js");
        const onChange = vi.fn();
        // Built before it is placed in the dialog, as dialog forms are.
        const { container, dropdown, list } = await buildDropdown(onChange);
        const { modal_overlay: overlay } = createModal({ titlePlainText: "Add", contentElements: [container] });
        showModal();

        dropdown.open();

        expect(list().parentElement).toBe(overlay);
        expect(overlay.querySelector(".modal").contains(list())).toBe(false);
        list().querySelector(".vdw-option").click();
        expect(onChange).toHaveBeenCalledWith("orders");
    });

    test("a dropdown in a stacked dialog opens its list on the stacked overlay", async () => {
        const { createModal, createStackedModal, showModal } = await import("../modal/modal_builder.js");
        const below = await buildDropdown();
        const { modal_overlay: singletonOverlay } = createModal({ titlePlainText: "Manage", contentElements: [below.container] });
        showModal();
        const above = await buildDropdown();
        const stacked = createStackedModal({ titlePlainText: "Pick", contentElements: [above.container] });
        stacked.show();

        above.dropdown.open();

        expect(above.list().parentElement).toBe(stacked.modal_overlay);
        expect(stacked.modal_overlay).not.toBe(singletonOverlay);
        stacked.hide();
    });
});

describe("selection feedback", () => {
    const options = [{ value: "", label: "Osuvuus" }, { value: "new", label: "Uusimmat" }];
    let dropdown, list, trigger, search, outside, duration, change;
    const row = () => list.querySelector(".vdw-option");
    const press = target => {
        const event = new MouseEvent("mousedown", { bubbles: true, cancelable: true });
        target.dispatchEvent(event);
        return event.defaultPrevented;
    };

    beforeEach(async () => {
        const { createVanillaDropdown, SELECTION_CLOSE_FADE_MS } = await import("./vanilla_dropdown_builder.js");
        duration = SELECTION_CLOSE_FADE_MS;
        change = vi.fn();
        vi.useFakeTimers();
        const containerElement = document.createElement("div");
        outside = document.createElement("input");
        document.body.replaceChildren(containerElement, outside);
        dropdown = createVanillaDropdown({
            containerElement, options, showSelectedCheck: true,
            onChange: change,
            renderOptionTrailingAction: () => document.createElement("button"),
            shouldKeepOpenOnOutsideClick: event => event.target === outside && outside.readOnly,
        });
        dropdown.open();
        trigger = containerElement.querySelector("input");
        list = document.querySelector(".vdw-dropdown-list");
        search = list.querySelector("input");
    });

    afterEach(() => {
        dropdown.destroy();
        vi.runOnlyPendingTimers();
        vi.useRealTimers();
        vi.unstubAllGlobals();
        document.body.replaceChildren();
    });

    function expectClean() {
        vi.advanceTimersByTime(0); // Flush jsdom focus and selection events.
        expect(list.classList.contains("vdw-dropdown-list--closing")).toBe(false);
        expect(list.querySelector("[inert], .vdw-option--chosen")).toBeNull();
        expect(vi.getTimerCount()).toBe(0);
    }

    test("a bubbling selection survives a synchronous rebuild for exactly 250 ms", () => {
        change.mockImplementation(value => {
            dropdown.setOptions(options);
            dropdown.setValue(value);
        });
        const original = row();
        original.click();
        expect(original.isConnected).toBe(false);
        expect(change).toHaveBeenCalledTimes(1);
        expect(list.classList.contains("vdw-dropdown-list--closing")).toBe(true);
        expect(list.hasAttribute("inert")).toBe(false);
        expect(search.parentElement.hasAttribute("inert")).toBe(true);
        expect(row().querySelector("button").closest("[inert]")).toBe(row().parentElement);
        expect(list.querySelector(".vdw-selected.vdw-option--chosen .vdw-option-check").textContent).toBe("✓");
        expect(duration).toBe(250);
        vi.advanceTimersByTime(duration - 1);
        expect(list.style.display).toBe("block");
        vi.advanceTimersByTime(1);
        expect(list.style.display).toBe("none");
        expectClean();
        expect(list.querySelector(".vdw-selected .vdw-option-check").textContent).toBe("✓");
    });

    test.each([true, false])("restores focus before callbacks, reduced motion %s", reduced => {
        vi.stubGlobal("matchMedia", query => ({ matches: reduced && query === "(prefers-reduced-motion: reduce)" }));
        change.mockImplementation(() => expect(document.activeElement).toBe(trigger));
        expect(press(row())).toBe(true);
        expect(document.activeElement).toBe(search);
        row().click();
        expect(change).toHaveBeenCalledTimes(1);
        expect(document.activeElement).toBe(trigger);
        expect(list.style.display).toBe(reduced ? "none" : "block");
        if (reduced) expectClean();
    });

    test.each(["caller", "script"])("respects focus elsewhere (%s)", source => {
        if (source === "caller") change.mockImplementation(() => outside.focus());
        else outside.focus();
        row().click();
        expect(document.activeElement).toBe(outside);
        vi.advanceTimersByTime(duration);
        expect(document.activeElement).toBe(outside);
    });

    test("trailing actions retain native focus and do not select", () => {
        const button = row().querySelector("button");
        expect(press(button)).toBe(false);
        button.focus();
        button.click();
        expect(document.activeElement).toBe(button);
        expect(change).not.toHaveBeenCalled();
        expect(list.style.display).toBe("block");
        expectClean();
    });

    test("a second press is absorbed, and only a genuine outside click ends the fade", () => {
        row().click();
        expect(press(list)).toBe(true);
        list.click();
        row().nextElementSibling.click();
        expect(change).toHaveBeenCalledTimes(1);
        expect(document.activeElement).toBe(trigger);
        outside.readOnly = true;
        outside.click();
        expect(list.style.display).toBe("block");
        outside.readOnly = false;
        outside.click();
        expect(list.style.display).toBe("none");
        expectClean();
        dropdown.open();
        outside.click();
        expect(list.style.display).toBe("none");
    });

    test.each(["click", "Enter", " "])("reopening with %s cancels the old timer", key => {
        row().click();
        if (key === "click") trigger.click();
        else trigger.dispatchEvent(new KeyboardEvent("keydown", { key }));
        expectClean();
        vi.advanceTimersByTime(duration);
        expect(list.style.display).toBe("block");
        expect(document.activeElement).toBe(search);
    });

    test.each(["close", "setDisabled"])("%s clears temporary feedback immediately", action => {
        row().click();
        dropdown[action](true);
        expect(list.style.display).toBe("none");
        expectClean();
    });

    test.each(["close", "destroy"])("%s in the callback prevents fading", action => {
        change.mockImplementation(() => dropdown[action]());
        row().click();
        expect(list.style.display).toBe("none");
        expectClean();
    });

    test("destroy detaches outside handling but keeps the inert box until the timer ends", () => {
        row().click();
        dropdown.destroy();
        outside.click();
        vi.advanceTimersByTime(duration - 1);
        expect(list.isConnected).toBe(true);
        expect(list.style.display).toBe("block");
        vi.advanceTimersByTime(1);
        expect(list.isConnected).toBe(false);
        expectClean();
    });

    test("rebuilding during the fade keeps the effective selection separate from click feedback", () => {
        change.mockImplementation(() => dropdown.setValue("new"));
        row().click();
        dropdown.refreshLabels();
        expect(row().classList.contains("vdw-option--chosen")).toBe(true);
        expect(row().querySelector(".vdw-option-check").textContent).toBe("");
        expect(list.querySelector(".vdw-selected")).toBe(row().nextElementSibling);
        expect(trigger.value).toBe("Uusimmat");
        vi.advanceTimersByTime(duration);
        expectClean();
        expect(list.querySelector(".vdw-selected .vdw-option-check").textContent).toBe("✓");
        expect(dropdown.getValue()).toBe("new");
    });

    test("only the trigger hides its caret and the list transitions only on closing", () => {
        const directory = dirname(fileURLToPath(import.meta.url));
        const css = readFileSync(resolve(directory, "vanilla_dropdown.css"), "utf8");
        const sort = readFileSync(resolve(directory, "../../core_components/filterbar/top_row_buttons/sort_dropdown.css"), "utf8");
        expect(css).toMatch(/\.vdw-dropdown-input \{[^}]*caret-color: transparent/);
        expect(css.match(/caret-color/g)).toHaveLength(1);
        expect(css).toMatch(/\.vdw-dropdown-input:focus \{[^}]*outline: none !important;\s*box-shadow: none;\s*transform: none/);
        expect(css).toMatch(/\.vdw-input-wrapper:has\(> .vdw-dropdown-input:focus-visible\) \{[^}]*var\(--interaction-focus-ring\)/);
        expect(css).not.toMatch(/\.vdw-dropdown-list \{[^}]*transition:/);
        expect(css).toMatch(/--closing \{[^}]*transition: opacity var\(--vdw-close-fade-duration, 250ms\) ease-out/);
        expect(css).toMatch(/prefers-reduced-motion: reduce[^}]*--closing \{\s*transition: none/);
        for (const sheet of [css, sort]) expect(sheet).toMatch(/\.vdw-option:hover,[^{]*\.vdw-option\.vdw-option--chosen \{/);
    });
});
