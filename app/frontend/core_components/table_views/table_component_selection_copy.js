// table_component_selection_copy.js
// Builds the copy menu and clipboard text for the selected cells of the list and comparison views.
// Connects TableComponent selections with the shared grid copy and context-menu payload builders.
// Keeps copy behaviour out of table_component_builder.js, which delegates to these functions.

import { showSuccessToast, showErrorToast } from '../../reusable_components/notifications/toast_notification_printer.js';
import { getTranslationForKey } from '../lang/translation_handler.js';
import {
    GRID_COPY_ACTION_IDS,
    buildGridCopyPayload,
    deriveGridContextMenuPayload,
} from './grid_interactions/context_menu_payload_builder.js';
import { getCopyCellResolver } from './grid_interactions/visible_grid_cell_resolver.js';

/** @typedef {import('./table_component_builder.js').TableComponent} TableComponent */

/**
 * Kopioi valitut solut (normal- tai transposed-näkymässä) leikepöydälle.
 * @param {TableComponent} component - The table component that owns the cells and selection state.
 * @param {boolean} withHeaders - Jos true, kopioi myös otsikkorivin/otsikkosolut
 */
export function copySelected(component, withHeaders) {
    const copyPayload = component.getSelectionMenuCopyPayload(withHeaders)
        ?? component.buildCurrentCopyPayload(withHeaders);
    if (!copyPayload || copyPayload.isEmpty) {
        return;
    }

    // Keep edge separators so visible empty cells retain their positions.
    navigator.clipboard.writeText(copyPayload.text)
        .then(() => {
            showSuccessToast(getTranslationForKey('copied_to_clipboard') || 'Kopioitu leikepöydälle!');
        })
        .catch(err => {
            console.warn('Kopiointi epäonnistui:', err);
            showErrorToast(getTranslationForKey('copy_failed') || 'Kopiointi epäonnistui.');
        });

    component.hideSelectionMenu();
}

/**
 * Reads a prepared copy payload from the open shared context-menu payload.
 * Operates between menu button clicks and view-specific copy action descriptors.
 * Exists so list/comparison menus execute the same payload shape as table menus.
 *
 * @param {TableComponent} component - The table component that owns the cells and selection state.
 * @param {boolean} withHeaders - Whether to read the copy-with-headers action.
 * @returns {Object|null}
 * @private
 */
export function getSelectionMenuCopyPayload(component, withHeaders) {
    const actionId = withHeaders
        ? GRID_COPY_ACTION_IDS.COPY_WITH_HEADERS
        : GRID_COPY_ACTION_IDS.COPY_WITHOUT_HEADERS;
    const action = component.selectionMenuPayload?.copyActions?.find(
        (copyAction) => copyAction.id === actionId
    );
    // A field may have been hidden since the menu opened.
    return action ? component.buildCurrentCopyPayload(withHeaders) : null;
}

/**
 * Builds the shared context-menu payload for the current selected cells.
 * Operates between a right-clicked cell and the grid context menu layer.
 * Exists so normal/list table selection no longer owns custom menu math.
 *
 * @param {TableComponent} component - The table component that owns the cells and selection state.
 * @param {HTMLElement} cell - Right-clicked selected cell.
 * @param {MouseEvent} event - Browser context menu event.
 * @returns {Object}
 * @private
 */
export function buildSelectionContextMenuPayload(component, cell, event) {
    if (component.currentView === 'transposed') {
        return component.buildTransposedSelectionContextMenuPayload(cell, event);
    }

    return deriveGridContextMenuPayload({
        range: component.getSelectedRange(),
        triggerCoordinate: component.getListSelectionCoordinate(cell),
        menuPosition: event,
        columns: component.getColumnDescriptors(),
        copyOptions: component.getNormalCopyOptions(),
    });
}

/**
 * Builds a copy payload for the currently active selectable view.
 * Operates between the selection menu and view-specific grid axes.
 * Exists so list and comparison views share copy payload construction.
 *
 * @param {TableComponent} component - The table component that owns the cells and selection state.
 * @param {boolean} withHeaders - Whether copied text should include header context.
 * @returns {Object|null}
 * @private
 */
export function buildCurrentCopyPayload(component, withHeaders) {
    return component.currentView === 'transposed'
        ? component.buildTransposedCopyPayload(withHeaders)
        : component.buildNormalCopyPayload(withHeaders);
}

/**
 * Builds a copy payload for the normal div-list view through the shared layer.
 * Operates between selected DOM cells and clipboard-ready text rows.
 * Exists to keep copy behavior compatible while moving range logic into one module.
 *
 * @param {TableComponent} component - The table component that owns the cells and selection state.
 * @param {boolean} withHeaders - Whether the first copied row should be column labels.
 * @returns {Object}
 * @private
 */
export function buildNormalCopyPayload(component, withHeaders) {
    return buildGridCopyPayload({
        range: component.getSelectedRange(),
        columns: component.getColumnDescriptors(),
        includeHeaders: withHeaders,
        ...component.getNormalCopyOptions(),
    });
}

/**
 * Returns shared copy options for the normal div-list view.
 * Operates between DOM-backed visible cells and pure copy payload building.
 * Exists so the shared copy builder can preserve current visible-cell text output.
 *
 * @param {TableComponent} component - The table component that owns the cells and selection state.
 * @returns {Object}
 * @private
 */
export function getNormalCopyOptions(component) {
    return {
        delimiter: ',',
        cellResolver: getCopyCellResolver(component),
    };
}

/**
 * Converts headers into shared column descriptors.
 * Operates between TableComponent header objects and grid copy metadata.
 * Exists so context-menu copy labels follow the rendered header labels.
 *
 * @param {TableComponent} component - The table component that owns the cells and selection state.
 * @returns {Array<Object>}
 * @private
 */
export function getColumnDescriptors(component) {
    return component.headers.map((header) => ({
        key: header.key,
        label: header.label || header.key,
    }));
}

/**
 * Builds a context-menu payload for comparison/transposed selected cells.
 * Operates between the historical transposed DOM coordinates and shared menu math.
 * Exists so comparison view exposes the same copy actions as table and list adapters.
 *
 * @param {TableComponent} component - The table component that owns the cells and selection state.
 * @param {HTMLElement} cell - Right-clicked selected cell.
 * @param {MouseEvent} event - Browser context menu event.
 * @returns {Object}
 * @private
 */
export function buildTransposedSelectionContextMenuPayload(component, cell, event) {
    const menuPayload = deriveGridContextMenuPayload({
        range: component.getSelectedRange(),
        triggerCoordinate: component.getListSelectionCoordinate(cell),
        menuPosition: event,
        columns: component.getTransposedColumnDescriptors(),
        copyOptions: component.getTransposedCopyOptions(),
    });

    if (!menuPayload.shouldOpen) {
        return menuPayload;
    }

    return {
        ...menuPayload,
        copyActions: menuPayload.copyActions.map((copyAction) => {
            const payload = component.buildTransposedCopyPayload(copyAction.includeHeaders);
            return {
                ...copyAction,
                enabled: !payload.isEmpty,
                payload,
            };
        }),
    };
}

/**
 * Converts visible comparison columns into shared copy descriptors.
 * Operates between transposed data-record columns and generic grid metadata.
 * Exists so comparison copy actions can use the same payload builder as table/list.
 *
 * @param {TableComponent} component - The table component that owns the cells and selection state.
 * @returns {Array<Object>}
 * @private
 */
export function getTransposedColumnDescriptors(component) {
    return [
        {
            key: '__field_label__',
            label: getTranslationForKey('field') || 'Field',
        },
        ...component.getFilteredData().map((row, index) => ({
            key: String(row?.id ?? row?.uuid ?? row?.name ?? row?.title ?? index + 1),
            label: String(row?.name ?? row?.title ?? row?.label ?? row?.id ?? index + 1),
        })),
    ];
}

/**
 * Returns shared copy options for the comparison/transposed view.
 * Operates between DOM-backed transposed cells and pure copy payload building.
 * Exists to preserve visible-cell text while reusing the shared copy payload layer.
 *
 * @param {TableComponent} component - The table component that owns the cells and selection state.
 * @returns {Object}
 * @private
 */
export function getTransposedCopyOptions(component) {
    return {
        delimiter: ',',
        cellResolver: getCopyCellResolver(component),
    };
}

/**
 * @param {TableComponent} component - The table component that owns the cells and selection state.
 * @returns {Array<string>}
 */
export function getColumnKeys(component) {
    return component.headers.map((header) => header.key);
}

/**
 * Reads visible text from one rendered div-table cell.
 * Operates between shared copy coordinates and the DOM that users selected.
 * Exists to preserve rendered text semantics while the copy layer is centralized.
 *
 * @param {TableComponent} component - The table component that owns the cells and selection state.
 * @param {number} rowIndex - Grid row index.
 * @param {number} columnIndex - Grid column index.
 * @returns {string}
 * @private
 */
export function getCellText(component, rowIndex, columnIndex) {
    return getCopyCellResolver(component)({ rowIndex, columnIndex }) ?? '';
}

/**
 * Builds a shared copy payload for comparison/transposed selected cells.
 * Operates between historical row/column DOM coordinates and the shared grid copy layer.
 * Exists to give comparison view the same copy semantics as table and list without copying control chrome.
 *
 * @param {TableComponent} component - The table component that owns the cells and selection state.
 * @param {boolean} withHeaders - Whether row labels should be copied before values.
 * @returns {Object}
 * @private
 */
export function buildTransposedCopyPayload(component, withHeaders) {
    const payload = buildGridCopyPayload({
        range: component.getSelectedRange(),
        columns: component.getTransposedColumnDescriptors(),
        includeHeaders: false,
        ...component.getTransposedCopyOptions(),
    });

    if (!withHeaders || payload.isEmpty) {
        return {
            ...payload,
            includeHeaders: withHeaders,
        };
    }

    const visibleRowIndexes = [...new Set(payload.cells.map(cell => cell.rowIndex))];
    const rowsWithLabels = payload.rows.map((rowValues, rowOffset) => {
        const rowIndex = visibleRowIndexes[rowOffset];
        return [component.getCellText(rowIndex, 0), ...rowValues];
    });

    return {
        ...payload,
        includeHeaders: true,
        headers: [],
        rows: rowsWithLabels,
        text: rowsWithLabels.map((rowValues) => rowValues.join(payload.delimiter)).join(payload.lineBreak),
    };
}
