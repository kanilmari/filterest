// vanilla_dropdown_builder.js
// Builds the reusable vanilla dropdown component used across the frontend.
// Bridges option data, search/filter behavior, and selection callbacks into one dropdown widget.
// Exists to provide a framework-free dropdown abstraction shared by multiple feature areas.

import { createMaskIconSpan } from '../../icons/icon_mask_builder.js';

export const SELECTION_CLOSE_FADE_MS = 150;

function isReducedMotionPreferred() {
	return window.matchMedia?.('(prefers-reduced-motion: reduce)')?.matches === true;
}

/** Stable option suffix shared with browser specs; underscores become hyphens. */
export function sanitizeTestIdPart(value) {
	const normalized = String(value ?? '')
		.trim()
		.toLowerCase()
		.replace(/[^a-z0-9]+/g, '-')
		.replace(/^-+|-+$/g, '');

	return normalized || 'empty';
}

function buildDerivedTestId(baseTestId, suffix) {
	return baseTestId ? `${baseTestId}-${suffix}` : '';
}

function getDropdownTestIdBase(containerElement) {
	const explicitTestId = containerElement.dataset.testid?.trim() || '';
	if (explicitTestId) {
		return explicitTestId;
	}

	return containerElement.id?.trim() || '';
}

function attachStableOptionTestIds(options, baseTestId) {
	if (!Array.isArray(options) || options.length === 0) {
		return [];
	}

	if (!baseTestId) {
		return options;
	}

	const seenSanitizedValues = new Map();

	return options.map((option) => {
		const sanitizedValue = sanitizeTestIdPart(option.value);
		const seenCount = (seenSanitizedValues.get(sanitizedValue) || 0) + 1;
		seenSanitizedValues.set(sanitizedValue, seenCount);

		const optionSuffix =
			seenCount === 1 ? sanitizedValue : `${sanitizedValue}-${seenCount}`;

		return {
			...option,
			__dropdownOptionTestId: buildDerivedTestId(
				baseTestId,
				`option-${optionSuffix}`
			),
		};
	});
}

// The open list is a fixed-position layer, so it lives outside the dropdown's
// own box. On a page it hangs from the body. Inside a dialog it hangs from that
// dialog's overlay instead: the body layer sits below every dialog, which hid
// the options behind the dialog. Not inside the dialog frame itself, whose
// backdrop-filter would re-anchor a fixed-position child to the frame.
function resolveDropdownListHost(containerElement) {
	return containerElement.closest('.modal_overlay') || document.body;
}

function resolveDropdownOptionLabel(option, translate) {
	if (!option) return "";
	const translated = option.langKey ? translate(option.langKey) : "";
	if (typeof translated === "string" && translated.trim()) {
		return translated;
	}
	return option.label || "";
}

/**
 * Pieni, hakutoiminnolla varustettu vanilla-dropdown-komponentti.
 *
 * Return owned focus before change callbacks can rebuild the list. While
 * fading, inert rows retain temporary click feedback independently of the
 * committed selection. Even destruction lets the visible fade finish.
 *
 * @param {Object} config
 * @param {HTMLElement} config.containerElement - HTML-elementti, johon dropdown sijoitetaan
 * @param {Array<Object>} config.options - Alkuperäiset valintavaihtoehdot [{ value, label, ... }]
 * @param {string} [config.placeholder="Valitse..."] - Vihjeteksti, kun ei ole valintaa
 * @param {string} [config.searchPlaceholder="Hae..."] - Hakukentän vihjeteksti
 * @param {boolean} [config.showClearButton=true] - Näytetäänkö "tyhjennä valinta" -painike
 * @param {boolean} [config.useSearch=true] - Näytetäänkö hakukenttä
 * @param {function} [config.onChange] - Kutsutaan, kun valinta muuttuu (parametrina valittu arvo)
 * @param {function} [config.translate] - Optional translation function (key) => string
 * @param {function} [config.renderOptionTrailingAction] - Optional opt-in action renderer for each option
 * @param {function} [config.renderOptionLeadingIcon] - Optional opt-in picture renderer
 *   shown before each option's name. It returns one element per option, or
 *   nothing. The element is part of the option, not a control of its own: a
 *   click on it chooses the option like a click on the name does.
 * @param {function} [config.renderOptionLabel] - Optional opt-in label painter.
 *   Receives the label element and the option. Callers that omit it keep the
 *   ordinary text label.
 * @param {boolean} [config.showSelectedCheck=false] - Reserve a right-side mark
 *   on every option and show ✓ on the current selection.
 * @param {boolean} [config.groupOptions=false] - Insert a thin divider when
 *   neighbouring options change `option.group`.
 * @param {string} [config.menuClassName=""] - Extra class on the open list.
 * @param {function} [config.shouldKeepOpenOnOutsideClick] - Optional opt-in
 *   predicate; a matching outside click leaves the list open.
 * @param {number|null} [config.menuMaxWidth=null] - Optional viewport-bounded menu width in pixels
 */
export function createVanillaDropdown({
	containerElement,
	options,
	placeholder = "Valitse...",
	searchPlaceholder = "Hae...",
	showClearButton = true,
	useSearch = true,
	onChange,
	translate = () => undefined,
	renderOptionTrailingAction = null,
	renderOptionLeadingIcon = null,
	renderOptionLabel = null,
	showSelectedCheck = false,
	groupOptions = false,
	menuClassName = "",
	shouldKeepOpenOnOutsideClick = null,
    menuMaxWidth = null,
  }) {
	if (!containerElement) {
	  throw new Error("containerElement puuttuu tai on virheellinen.");
	}
  
	let isDestroyed = false;
	let closingTimer = null;
	let chosenValue = null;
	let focusOwnedAtPress = false;
	const optionRowsByValue = new Map();
	const trailingActions = new Set();
	const baseTestId = getDropdownTestIdBase(containerElement);
	let currentOptions = attachStableOptionTestIds(options || [], baseTestId);
  
	const instance = {
	  getValue,
	  setValue,
	  setOptions,
	  setPlaceholders,
	  setDisabled,
	  refreshLabels,
	  open,
	  close,
	  destroy
	};
	containerElement.__dropdown = instance;
  
	containerElement.classList.add("vdw-dropdown");
  
	// Luodaan rivi, jossa input + tyhjennysnappi
	const inputRow = document.createElement('div');
	inputRow.classList.add("vdw-dropdown-input-row");
  
        // Syötekenttä ja nuoli
        const inputWrapper = document.createElement('div');
        inputWrapper.classList.add('vdw-input-wrapper');

        const inputEl = document.createElement('input');
        inputEl.type = 'text';
        inputEl.placeholder = placeholder;
        inputEl.readOnly = true;
        inputEl.classList.add('vdw-dropdown-input');
		if (baseTestId) inputEl.dataset.testid = buildDerivedTestId(baseTestId, 'trigger');
        inputWrapper.appendChild(inputEl);

        const chevronContainer = createMaskIconSpan(
            '/frontend/icons/general/chevron-down-icon.svg',
            ['vdw-dropdown-chevron']
        );
        inputWrapper.appendChild(chevronContainer);

        inputRow.appendChild(inputWrapper);
  
	// Tyhjennä-valinta-painike
	let clearBtn = null;
	if (showClearButton) {
	  clearBtn = document.createElement('button');
	  clearBtn.type = 'button';
	  clearBtn.classList.add('vdw-clear-btn');
	  if (baseTestId) clearBtn.dataset.testid = buildDerivedTestId(baseTestId, 'clear-button');
	  clearBtn.textContent = "×";
	  clearBtn.style.display = "none";
	  inputRow.appendChild(clearBtn);
  
	  clearBtn.addEventListener('click', (e) => {
		e.stopPropagation();
		setValue(null, true);
		close(); // suljetaan heti
	  });
	}
  
	// Lisätään "rivi" containeriin
	containerElement.appendChild(inputRow);
  
	// Dropdown-listan kääre
	const listWrapper = document.createElement('div');
	listWrapper.classList.add('vdw-dropdown-list');
	if (menuClassName) listWrapper.classList.add(menuClassName);
	if (baseTestId) listWrapper.dataset.testid = buildDerivedTestId(baseTestId, 'list');
	listWrapper.style.display = 'none';
  
	// (Mahdollinen) hakukenttä
	let searchInput = null;
	if (useSearch) {
	  const searchContainer = document.createElement('div');
	  searchContainer.classList.add('vdw-dropdown-search');
  
	  searchInput = document.createElement('input');
	  searchInput.type = 'text';
	  searchInput.placeholder = searchPlaceholder;
	  searchInput.classList.add('vdw-dropdown-search-input');
	  if (baseTestId) searchInput.dataset.testid = buildDerivedTestId(baseTestId, 'search-input');
  
	  searchContainer.appendChild(searchInput);
	  listWrapper.appendChild(searchContainer);
  
	  searchInput.addEventListener('input', () => {
		renderList(searchInput.value.trim());
	  });
	}
  
	// Varsinaiset vaihtoehdot
	const optionsList = document.createElement('div');
	optionsList.classList.add('vdw-dropdown-options');
	if (baseTestId) optionsList.dataset.testid = buildDerivedTestId(baseTestId, 'options');
	listWrapper.appendChild(optionsList);
  
	document.body.appendChild(listWrapper);
  
	let selectedValue = null;
  
	const closingClass = 'vdw-dropdown-list--closing';
	const isClosing = () => listWrapper.classList.contains(closingClass);
	const widgetOwnsFocus = () => document.activeElement === inputEl
	  || listWrapper.contains(document.activeElement);

	function setContentsInert(on) {
	  searchInput?.parentElement.toggleAttribute('inert', on);
	  optionsList.toggleAttribute('inert', on);
	}

	function paintSelection() {
	  const closing = isClosing();
	  for (const [value, rows] of optionRowsByValue) {
		const selected = value === selectedValue;
		for (const { item, check } of rows) {
		  item.classList.toggle('vdw-selected', selected);
		  item.classList.toggle('vdw-option--chosen', closing && value === chosenValue);
		  if (check) check.textContent = selected ? '✓' : '';
		}
	  }
	}

	function stopFade() {
	  focusOwnedAtPress = false;
	  chosenValue = null;
	  if (!isClosing()) return;
	  clearTimeout(closingTimer);
	  closingTimer = null;
	  listWrapper.classList.remove(closingClass);
	  setContentsInert(false);
	  paintSelection();
	}

	function finishSelection() {
	  if (isDestroyed || listWrapper.style.display === 'none') {
		chosenValue = null;
		return;
	  }
	  if (isReducedMotionPreferred()) {
		close();
		return;
	  }
	  listWrapper.style.setProperty('--vdw-close-fade-duration', `${SELECTION_CLOSE_FADE_MS}ms`);
	  listWrapper.classList.add(closingClass);
	  setContentsInert(true);
	  paintSelection();
	  closingTimer = setTimeout(close, SELECTION_CLOSE_FADE_MS);
	}

	// Prevent a non-focusable row (or a second press on the fading box)
	// from blurring the widget. Leave action buttons and search alone.
	listWrapper.addEventListener('mousedown', (event) => {
	  if (event.button !== 0) return;
	  if (isClosing()) {
		event.preventDefault();
		return;
	  }
	  const path = event.composedPath();
	  if (path.some(node => trailingActions.has(node))) return;
	  if (!path.some(node => node instanceof Element && node.classList.contains('vdw-option'))) return;
	  focusOwnedAtPress = widgetOwnsFocus();
	  event.preventDefault();
	});

	// The chevron shares the trigger hit area without adding a tab stop.
	inputWrapper.addEventListener('click', (e) => {
	  e.stopPropagation();
	  if (inputEl.disabled) return;
	  inputEl.focus();
	  toggle();
	});
	inputEl.addEventListener('keydown', (event) => {
	  if (event.key === 'Enter' || event.key === ' ') {
		event.preventDefault();
		toggle();
	  }
	});
  
	// Klikkaus muualle sulkee
	const handleOutsideClick = (e) => {
	  if (typeof shouldKeepOpenOnOutsideClick === 'function' && shouldKeepOpenOnOutsideClick(e)) {
		return;
	  }
	  // Synchronous change handlers can detach the clicked row before bubbling ends.
	  const path = e.composedPath();
	  if (path.includes(containerElement) || path.includes(listWrapper)) return;
	  if (!containerElement.contains(e.target) && !listWrapper.contains(e.target)) {
		close();
	  }
	};
	document.addEventListener('click', handleOutsideClick);

	let isTrackingPosition = false;
	let rafHandle = 0;

	function positionListWrapper() {
	  if (listWrapper.style.display === 'none') {
		return;
	  }

	  const anchorRect = inputRow.getBoundingClientRect();
	  const viewportWidth = window.innerWidth || document.documentElement.clientWidth || 0;
	  const viewportHeight = window.innerHeight || document.documentElement.clientHeight || 0;
	  const viewportMargin = 8;
	  const dropdownGap = 4;
	  const preferredDropdownHeight = 400;
	  const viewportBoundedWidth = Math.max(0, viewportWidth - (viewportMargin * 2));
	  const hasConfiguredMenuWidth = menuMaxWidth !== null
		&& Number.isFinite(Number(menuMaxWidth))
		&& Number(menuMaxWidth) > 0;
	  const requestedMenuWidth = hasConfiguredMenuWidth
		? Number(menuMaxWidth)
		: anchorRect.width;
	  const width = Math.min(requestedMenuWidth || viewportBoundedWidth, viewportBoundedWidth);
	  const left = Math.min(
		Math.max(anchorRect.left, viewportMargin),
		Math.max(viewportMargin, viewportWidth - width - viewportMargin)
	  );
	  const spaceBelow = Math.max(0, viewportHeight - anchorRect.bottom - viewportMargin - dropdownGap);
	  const spaceAbove = Math.max(0, anchorRect.top - viewportMargin - dropdownGap);
	  const shouldOpenUpward = spaceBelow < 220 && spaceAbove > spaceBelow;
	  const availableHeight = shouldOpenUpward ? spaceAbove : spaceBelow;
	  const maxHeight = Math.max(0, Math.min(preferredDropdownHeight, availableHeight));

	  listWrapper.classList.toggle('vdw-dropdown-list--open-upward', shouldOpenUpward);
	  listWrapper.style.left = `${left}px`;
	  listWrapper.style.width = `${width}px`;
	  listWrapper.style.maxHeight = `${maxHeight}px`;
	  listWrapper.style.top = shouldOpenUpward ? '' : `${anchorRect.bottom + dropdownGap}px`;
	  listWrapper.style.bottom = shouldOpenUpward
		? `${viewportHeight - anchorRect.top + dropdownGap}px`
		: '';
	}

	function schedulePositionUpdate() {
	  if (listWrapper.style.display === 'none' || rafHandle) {
		return;
	  }
	  rafHandle = window.requestAnimationFrame(() => {
		rafHandle = 0;
		positionListWrapper();
	  });
	}

	function startPositionTracking() {
	  if (isTrackingPosition) {
		return;
	  }
	  isTrackingPosition = true;
	  window.addEventListener('resize', schedulePositionUpdate);
	  window.addEventListener('scroll', schedulePositionUpdate, true);
	}

	function stopPositionTracking() {
	  if (!isTrackingPosition) {
		return;
	  }
	  isTrackingPosition = false;
	  window.removeEventListener('resize', schedulePositionUpdate);
	  window.removeEventListener('scroll', schedulePositionUpdate, true);
	  if (rafHandle) {
		window.cancelAnimationFrame(rafHandle);
		rafHandle = 0;
	  }
	}
  
	function renderList(filterText = "") {
	  optionRowsByValue.clear();
	  trailingActions.clear();
	  optionsList.replaceChildren();
  
	  const filtered = currentOptions.filter(o =>
		o.label.toLowerCase().includes(filterText.toLowerCase())
	  );
  
	  if (filtered.length === 0) {
		const noResults = document.createElement('div');
		noResults.classList.add('vdw-no-results');
		noResults.textContent = "Ei tuloksia";
		optionsList.appendChild(noResults);
		return;
	  }
  
          let previousGroup = null;
          filtered.forEach(opt => {
                if (groupOptions && previousGroup !== null && opt.group !== previousGroup) {
		  const divider = document.createElement('div');
		  divider.classList.add('vdw-option-group-divider');
		  divider.setAttribute('role', 'separator');
		  optionsList.appendChild(divider);
		}
		previousGroup = opt.group;
                const item = document.createElement('div');
                item.classList.add('vdw-option');
					if (opt.__dropdownOptionTestId) {
						item.dataset.testid = opt.__dropdownOptionTestId;
					}
		const trailingAction = typeof renderOptionTrailingAction === 'function'
		  ? renderOptionTrailingAction(opt, { close })
		  : null;
		const leadingIcon = typeof renderOptionLeadingIcon === 'function'
		  ? renderOptionLeadingIcon(opt)
		  : null;
		let check = null;
		const hasTrailingAction = trailingAction instanceof HTMLElement;
		const hasLeadingIcon = leadingIcon instanceof HTMLElement;
		const optionText = resolveDropdownOptionLabel(opt, translate);
		const usesCustomLabel = typeof renderOptionLabel === 'function';
		if (hasTrailingAction || hasLeadingIcon || showSelectedCheck || usesCustomLabel) {
		  const optionLabel = document.createElement('span');
		  optionLabel.classList.add('vdw-option-label');
		  if (usesCustomLabel) {
			renderOptionLabel(opt, optionLabel, optionText);
		  } else {
			optionLabel.textContent = optionText;
		  }
		  if (opt.langKey) optionLabel.dataset.langKey = opt.langKey;
		  if (hasLeadingIcon) {
			leadingIcon.classList.add('vdw-option-icon');
			item.classList.add('vdw-option--with-leading-icon');
			// No click handler of its own: the picture belongs to the option,
			// so clicking it must choose the option like the name does.
			item.appendChild(leadingIcon);
		  }
		  item.appendChild(optionLabel);
		  if (hasTrailingAction) {
			item.classList.add('vdw-option--with-trailing-action');
			trailingActions.add(trailingAction);
			trailingAction.addEventListener('click', (event) => {
			  event.stopPropagation();
			});
			item.appendChild(trailingAction);
		  }
		  if (showSelectedCheck) {
			check = document.createElement('span');
			check.classList.add('vdw-option-check');
			check.setAttribute('aria-hidden', 'true');
			item.appendChild(check);
		  }
		} else {
		  item.textContent = optionText;
		  if (opt.langKey) item.dataset.langKey = opt.langKey;
		}

		if (!optionRowsByValue.has(opt.value)) optionRowsByValue.set(opt.value, []);
		optionRowsByValue.get(opt.value).push({ item, check });

		item.addEventListener('click', () => {
		  if (isDestroyed || isClosing() || inputEl.disabled) return;
		  const returnFocus = focusOwnedAtPress || widgetOwnsFocus();
		  focusOwnedAtPress = false;
		  if (returnFocus && document.activeElement !== inputEl) {
			inputEl.focus({ preventScroll: true });
		  }
		  chosenValue = opt.value;
		  setValue(opt.value, true);
		  finishSelection();
		});

		optionsList.appendChild(item);
	  });
	  paintSelection();
	}

        function setValue(value, triggerChange = false) {
          selectedValue = value;
          paintSelection();
          const found = currentOptions.find(o => o.value === value);

          if (found && found.langKey) {
                inputEl.dataset.langKey = found.langKey;
                inputEl.value = resolveDropdownOptionLabel(found, translate);
          } else {
                delete inputEl.dataset.langKey;
                inputEl.value = found ? found.label : "";
          }

          if (clearBtn) {
                clearBtn.style.display = selectedValue ? "inline-block" : "none";
          }
          if (triggerChange && typeof onChange === 'function') {
                onChange(selectedValue);
          }
        }
  
	function getValue() {
	  return selectedValue;
	}
  
	function setOptions(newOptions) {
	  currentOptions = attachStableOptionTestIds(newOptions || [], baseTestId);
	  setValue(null, false);
	  renderList("");
	}

	// Refresh translated copy without rebuilding the portalled list or its drafts.
	function setPlaceholders({ placeholder, searchPlaceholder }) {
	  if (placeholder !== undefined) inputEl.placeholder = placeholder;
	  if (searchInput && searchPlaceholder !== undefined) searchInput.placeholder = searchPlaceholder;
	}

	// A dropdown that must not be used yet, because what it would offer or what
	// a choice would be compared against is not known. It stops accepting a
	// choice, closes if it was open, and says so to assistive technology.
	function setDisabled(shouldDisable) {
	  const isDisabled = Boolean(shouldDisable);
	  inputEl.disabled = isDisabled;
	  if (clearBtn) clearBtn.disabled = isDisabled;
	  if (isDisabled) close();
	}

	// Rebuild visible copy after a language change without dropping the current
	// selection or firing onChange. An open list is redrawn in place.
	function refreshLabels() {
	  setValue(selectedValue, false);
	  if (listWrapper.style.display !== 'none') {
		renderList(searchInput ? searchInput.value.trim() : "");
	  }
	}

	function open() {
	  if (isDestroyed || inputEl.disabled) return;
	  stopFade();
	  // Checked on every open: a dialog's form is usually built before it is
	  // placed in the dialog.
	  const listHost = resolveDropdownListHost(containerElement);
	  if (listWrapper.parentElement !== listHost) {
		listHost.appendChild(listWrapper);
	  }
	  listWrapper.style.display = 'block';
	  listWrapper.style.visibility = 'hidden';
	  startPositionTracking();
	  positionListWrapper();
	  listWrapper.style.visibility = '';
	  if (searchInput) {
		searchInput.value = "";
		searchInput.focus();
	  }
	  renderList("");
	}
  
	function close() {
	  stopFade();
	  listWrapper.style.display = 'none';
	  listWrapper.style.visibility = '';
	  listWrapper.classList.remove('vdw-dropdown-list--open-upward');
	  listWrapper.style.top = '';
	  listWrapper.style.bottom = '';
	  stopPositionTracking();
	  if (isDestroyed) listWrapper.remove();
	}

	function destroy() {
	  isDestroyed = true;
	  document.removeEventListener('click', handleOutsideClick);
	  if (isClosing()) stopPositionTracking();
	  else close();
	  if (containerElement.__dropdown === instance) {
		delete containerElement.__dropdown;
	  }
	}
  
	function toggle() {
	  if (isClosing() || listWrapper.style.display === 'none') {
		open();
	  } else {
		close();
	  }
	}
  
	renderList("");
  
	return instance;
  }
  
