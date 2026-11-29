// table_component_range_selection.js
// Selects a rectangular range of list or comparison cells with the mouse and shows the copy menu for it.
// Connects TableComponent mouse events with the shared range-selection math and the rendered cell elements.
// Keeps selection state handling out of table_component_builder.js, which delegates to these functions.

import {
    enumerateSelectedCells,
    normalizeGridCoordinate,
    normalizeRangeBounds,
    normalizeRangeSelection,
} from './grid_interactions/range_selection_builder.js';
import { showViewportContextMenu } from '../../reusable_components/context_menu/viewport_context_menu_positioner.js';

/** @typedef {import('./table_component_builder.js').TableComponent} TableComponent */

/**
 * Mousedown-event solujen valintaa varten.
 * @param {TableComponent} component - The table component that owns the cells and selection state.
 * @param {MouseEvent} e
 * @private
 */
export function onMouseDown(component, e) {
    if (component.currentView === 'ticket') return; // Ei valintaa tiketti-näkymässä
    if (e.button !== 0) return; // Vain vasen hiiren nappi

    // Varmistetaan, että klikkaus kohdistuu soluun
    const cell = e.target.closest?.('.cell');
    if (!cell) {
        // Jos klikataan muualle kuin soluun, nollataan valinta
        if (!component.selectionMenu.contains(e.target)) {
            component.clearSelection();
            component.hideSelectionMenu();
            component.selectionFocusCell = null;
        }
        return;
    }

    // Estetään valinta, jos klikataan raahauskahvaa
    if (e.target.classList.contains('drag-handle')) {
        return;
    }

    if (component.shouldKeepCellEditing(cell, e.target)) {
        e.stopPropagation();
        return;
    }

    const startCoordinate = component.getListSelectionCoordinate(cell);
    if (!startCoordinate) {
        return;
    }

    component.isSelecting = true;
    component.clearSelection();
    component.hideSelectionMenu();

    component.startRow = startCoordinate.rowIndex;
    component.startCol = startCoordinate.columnIndex;
    component.selectionStartCoordinate = startCoordinate;
    component.selectionFocusCell = cell;

    // Korostetaan alkusolu
    component.highlightRegion(component.startRow, component.startCol, component.startRow, component.startCol);
}

/**
 * Mousemove-event solujen valintaa varten.
 * @param {TableComponent} component - The table component that owns the cells and selection state.
 * @param {MouseEvent} e
 * @private
 */
export function onMouseMove(component, e) {
    if (!component.isSelecting) return;
    const cell = e.target.closest?.('.cell');
    if (!cell) return;

    const currentCoordinate = component.getListSelectionCoordinate(cell);
    if (!currentCoordinate || !component.selectionStartCoordinate) {
        return;
    }

    component.clearSelection();
    component.highlightRange(normalizeRangeSelection(component.selectionStartCoordinate, currentCoordinate));
    component.selectionFocusCell = cell;
}

/**
 * Mouseup-event solujen valintaa varten.
 * @param {TableComponent} component - The table component that owns the cells and selection state.
 * @param {MouseEvent}
 * @private
 */
export function onMouseUp(component) {
    if (!component.isSelecting) return;
    component.focusGridCell(component.selectionFocusCell);
    component.isSelecting = false;
    component.selectionStartCoordinate = null;
    component.selectionFocusCell = null;
}

/**
 * Oikeaklikkaus (contextmenu) -> näytetään kopiointivalikko valituille soluille.
 * @param {TableComponent} component - The table component that owns the cells and selection state.
 * @param {MouseEvent} e
 * @private
 */
export function onContextMenu(component, e) {
    // Alt+rightclick → let it bubble to dev lang key editor
    if (e.altKey) return;
    const cell = e.target.closest?.('.cell');
    if (!cell || !cell.classList.contains('selected')) {
        return;
    }

    const menuPayload = component.buildSelectionContextMenuPayload(cell, e);
    if (!menuPayload.shouldOpen) {
        return;
    }

    e.preventDefault();
    const menuPosition = menuPayload.menuPosition || { x: e.pageX, y: e.pageY };
    component.showSelectionMenu(menuPosition.x, menuPosition.y, menuPayload);
}

/**
 * Korostaa (lisää .selected-luokan) solut, jotka ovat annettujen rivi- ja sarakeindeksien välillä.
 * @param {TableComponent} component - The table component that owns the cells and selection state.
 * @param {number} r1 - Alkuperäinen rivinumero
 * @param {number} c1 - Alkuperäinen sarakenumero
 * @param {number} r2 - Nykyinen rivinumero
 * @param {number} c2 - Nykyinen sarakenumero
 * @private
 */
export function highlightRegion(component, r1, c1, r2, c2) {
    component.highlightRange(normalizeRangeSelection(
        { rowIndex: r1, columnIndex: c1 },
        { rowIndex: r2, columnIndex: c2 }
    ));
}

/**
 * Highlights all cells in a normalized grid range.
 * Operates between shared range-selection math and div-table DOM cells.
 * Exists so future table/list selection can share the same range model.
 *
 * @param {TableComponent} component - The table component that owns the cells and selection state.
 * @param {Object|null} rawRange - Range accepted by normalizeRangeBounds.
 * @private
 */
export function highlightRange(component, rawRange) {
    const range = normalizeRangeBounds(rawRange);
    if (!range) {
        return;
    }

    enumerateSelectedCells(range).forEach(({ rowIndex, columnIndex }) => {
        const cell = component.currentView === 'transposed'
            ? component.getTransposedCellByCoordinate({ rowIndex, columnIndex })
            : component.getListCellByCoordinate({ rowIndex, columnIndex });
        if (cell) {
            cell.classList.add('selected');
        }
    });
}

/**
 * Poistaa valinnan (poistaa .selected-luokan kaikilta soluilta).
 * @param {TableComponent} component - The table component that owns the cells and selection state.
 * @private
 */
export function clearSelection(component) {
    component.rootElement.querySelectorAll('.cell.selected').forEach(cell => {
        cell.classList.remove('selected');
    });
}

/**
 * Asettaa valikkonäyn annettuihin koordinaatteihin.
 * @param {TableComponent} component - The table component that owns the cells and selection state.
 * @param {number} x
 * @param {number} y
 * @private
 */
export function showSelectionMenu(component, x, y, menuPayload = null) {
    component.selectionMenuPayload = menuPayload;
    component.selectionMenu.style.display = 'block';
    showViewportContextMenu(component.selectionMenu, { x, y });
}

/**
 * Piilottaa valikkonäyn.
 * @param {TableComponent} component - The table component that owns the cells and selection state.
 * @private
 */
export function hideSelectionMenu(component) {
    component.selectionMenuPayload = null;
    component.selectionMenu.style.display = 'none';
}

/**
 * Selvittää valittujen solujen pienimmän ja suurimman (rivi, sarake) -arvon.
 * @param {TableComponent} component - The table component that owns the cells and selection state.
 * @private
 * @returns {{ minRow: number, maxRow: number, minCol: number, maxCol: number } | null}
 *   null, jos ei valittuja soluja.
 */
export function getSelectedRange(component) {
    const selectedCells = component.rootElement.querySelectorAll('.cell.selected');
    if (!selectedCells.length) return null;

    const selectedCoordinates = Array.from(selectedCells)
        .map((cell) => component.getListSelectionCoordinate(cell))
        .filter(Boolean);
    if (!selectedCoordinates.length) return null;

    const rowIndexes = selectedCoordinates.map((coordinate) => coordinate.rowIndex);
    const columnIndexes = selectedCoordinates.map((coordinate) => coordinate.columnIndex);
    const range = normalizeRangeBounds({
        minRowIndex: Math.min(...rowIndexes),
        maxRowIndex: Math.max(...rowIndexes),
        minColumnIndex: Math.min(...columnIndexes),
        maxColumnIndex: Math.max(...columnIndexes),
    });

    if (!range) return null;

    return {
        ...range,
        minRow: range.minRowIndex,
        maxRow: range.maxRowIndex,
        minCol: range.minColumnIndex,
        maxCol: range.maxColumnIndex,
    };
}

/**
 * Reads list selection coordinates without using edit-only data-row-index metadata.
 * @param {TableComponent} component - The table component that owns the cells and selection state.
 */
export function getListSelectionCoordinate(component, cell) {
    if (!(cell instanceof HTMLElement)) {
        return null;
    }
    if (component.currentView === 'transposed') {
        return normalizeGridCoordinate({
            row: cell.dataset.row,
            col: cell.dataset.col,
        });
    }

    return component.getListCellEditCoordinate(cell);
}

/**
 * Finds one normal div-list cell by zero-based shared grid coordinates.
 * Operates between shared keyboard/range helpers and list DOM attributes.
 * Exists so list selection and keyboard movement use the same coordinate model.
 *
 * @param {TableComponent} component - The table component that owns the cells and selection state.
 * @param {{rowIndex: number, columnIndex: number}|null} coordinate
 * @returns {HTMLElement|null}
 * @private
 */
export function getListCellByCoordinate(component, coordinate) {
    const normalizedCoordinate = normalizeGridCoordinate(coordinate);
    if (!normalizedCoordinate) {
        return null;
    }

    const cell = component.rootElement.querySelector(
        `.cell[data-row-index='${normalizedCoordinate.rowIndex}'][data-col-index='${normalizedCoordinate.columnIndex}']`
    );
    return cell instanceof HTMLElement ? cell : null;
}

/**
 * Finds one transposed div cell by its historical row/column coordinates.
 * Operates between legacy transposed selection and DOM attributes.
 * Exists to keep transposed copy behavior stable while normal list cells become zero-based.
 *
 * @param {TableComponent} component - The table component that owns the cells and selection state.
 * @param {{rowIndex: number, columnIndex: number}|null} coordinate
 * @returns {HTMLElement|null}
 * @private
 */
export function getTransposedCellByCoordinate(component, coordinate) {
    const normalizedCoordinate = normalizeGridCoordinate(coordinate);
    if (!normalizedCoordinate) {
        return null;
    }

    const cell = component.rootElement.querySelector(
        `.cell[data-row='${normalizedCoordinate.rowIndex}'][data-col='${normalizedCoordinate.columnIndex}']`
    );
    return cell instanceof HTMLElement ? cell : null;
}
