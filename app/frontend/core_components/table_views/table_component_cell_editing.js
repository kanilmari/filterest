// table_component_cell_editing.js
// Opens inline editing for list-view cells and moves the keyboard selection in list and comparison views.
// Connects TableComponent cell events with the shared edit-session checks, cell editor and grid navigation.
// Keeps the editing and keyboard rules out of table_component_builder.js, which delegates to these functions.

import { editCell } from '../general_tables/gt_1_row_crud/gt_1_3_row_update/cell_editor.js';
import { getCellCoordinateFromElement } from './grid_interactions/cell_coordinate_reader.js';
import { EDIT_SESSION_CLICK_ACTIONS, createEditSessionState } from './grid_interactions/edit_session_checker.js';
import { decideEditSessionClickFromTarget } from './grid_interactions/edit_session_dom_checker.js';
import { getAdjacentGridCoordinate, isGridNavigationKey } from './grid_interactions/grid_keyboard_navigation.js';

/** @typedef {import('./table_component_builder.js').TableComponent} TableComponent */

/**
 * @param {TableComponent} component - The table component that owns the cells and selection state.
 * @param {MouseEvent} event
 */
export function onCellClick(component, event) {
    if (component.currentView !== 'normal' || event.button !== 0) {
        return;
    }

    const cell = event.target.closest?.('.cell');
    if (!component.canEditListCell(cell) || event.target.classList.contains('drag-handle')) {
        return;
    }

    if (component.shouldKeepCellEditing(cell, event.target)) {
        event.stopPropagation();
        return;
    }

    const now = performance.now();
    const shouldEditSelectedCell = (
        cell.classList.contains('selected')
        && component.lastClickedListCell === cell
        && now - component.lastClickedListCellAt < 900
    );

    component.lastClickedListCell = cell;
    component.lastClickedListCellAt = now;

    if (shouldEditSelectedCell) {
        event.preventDefault();
        event.stopPropagation();
        component.startListCellEditing(cell);
    }
}

/**
 * @param {TableComponent} component - The table component that owns the cells and selection state.
 * @param {MouseEvent} event
 */
export function onCellDoubleClick(component, event) {
    if (component.currentView !== 'normal') {
        return;
    }

    const cell = event.target.closest?.('.cell');
    if (!component.canEditListCell(cell)) {
        return;
    }

    event.preventDefault();
    event.stopPropagation();
    component.startListCellEditing(cell);
}

/**
 * @param {TableComponent} component - The table component that owns the cells and selection state.
 * @param {KeyboardEvent} event
 */
export function onCellKeyDown(component, event) {
    if (component.currentView === 'transposed') {
        component.onTransposedCellKeyDown(event);
        return;
    }

    if (
        component.currentView !== 'normal'
        || component.isListEditorControlKeyEvent(event)
    ) {
        return;
    }

    const cell = event.target.closest?.('.cell');
    if (!component.canEditListCell(cell)) {
        return;
    }

    if (event.key === 'F2' || event.key === 'Enter') {
        event.preventDefault();
        component.startListCellEditing(cell);
        return;
    }

    if (!isGridNavigationKey(event.key)) {
        return;
    }

    const nextCoordinate = getAdjacentGridCoordinate({
        coordinate: component.getListCellEditCoordinate(cell),
        key: event.key,
        maxRowIndex: component.getFilteredData().length - 1,
        maxColumnIndex: component.headers.length - 1,
    });
    const nextCell = component.getListCellByCoordinate(nextCoordinate);
    if (nextCell) {
        event.preventDefault();
        component.clearSelection();
        nextCell.classList.add('selected');
        component.focusGridCell(nextCell);
        component.lastClickedListCell = nextCell;
        component.lastClickedListCellAt = performance.now();
    }
}

/**
 * @param {TableComponent} component - The table component that owns the cells and selection state.
 * @param {KeyboardEvent} event
 */
export function onTransposedCellKeyDown(component, event) {
    if (component.isListEditorControlKeyEvent(event) || !isGridNavigationKey(event.key)) {
        return;
    }

    const cell = event.target.closest?.('.cell') || component.getOnlySelectedCell();
    if (!(cell instanceof HTMLElement)) {
        return;
    }

    const nextCoordinate = getAdjacentGridCoordinate({
        coordinate: component.getListSelectionCoordinate(cell),
        key: event.key,
        maxRowIndex: component.headers.length - 1,
        maxColumnIndex: component.getFilteredData().length,
    });
    const nextCell = component.getTransposedCellByCoordinate(nextCoordinate);
    if (nextCell) {
        event.preventDefault();
        component.clearSelection();
        nextCell.classList.add('selected');
        component.focusGridCell(nextCell);
    }
}

/**
 * Focuses a selected grid cell without letting browser scroll steal the interaction.
 * Operates between mouse range-selection and keyboard navigation.
 * Exists so transposed/list arrow-key navigation has a stable focused cell after drag selection.
 *
 * @param {TableComponent} component - The table component that owns the cells and selection state.
 * @param {HTMLElement|null} cell
 * @private
 */
export function focusGridCell(component, cell) {
    if (!(cell instanceof HTMLElement) || typeof cell.focus !== 'function') {
        return;
    }

    cell.focus({ preventScroll: true });
}

/**
 * Returns the sole selected div-grid cell when selection is a single keyboard anchor.
 * Operates as a fallback for key events whose target is not itself the selected cell.
 *
 * @param {TableComponent} component - The table component that owns the cells and selection state.
 * @returns {HTMLElement|null}
 * @private
 */
export function getOnlySelectedCell(component) {
    const selectedCells = component.rootElement.querySelectorAll('.cell.selected');
    return selectedCells.length === 1 && selectedCells[0] instanceof HTMLElement
        ? selectedCells[0]
        : null;
}

/**
 * @param {TableComponent} component - The table component that owns the cells and selection state.
 * @param {KeyboardEvent} event
 */
export function isListEditorControlKeyEvent(component, event) {
    const target = event.target;
    if (!(target instanceof HTMLElement)) {
        return false;
    }

    return Boolean(
        target.matches(
            '.table-editor-input, .table-editor-select'
        )
        || target.closest?.('.inline-fk-dropdown')
        || target.closest?.('.cell.editing')
    );
}

/**
 * @param {TableComponent} component - The table component that owns the cells and selection state.
 * @param {Element|null} cell
 */
export function canEditListCell(component, cell) {
    const coordinate = component.getListCellEditCoordinate(cell);
    return Boolean(
        cell instanceof HTMLElement
        && !cell.classList.contains('header')
        && !cell.classList.contains('editing')
        && coordinate
        && coordinate.rowIndex < component.getFilteredData().length
        && coordinate.columnIndex < component.headers.length
    );
}

/**
 * @param {TableComponent} component - The table component that owns the cells and selection state.
 * @param {HTMLElement} cell
 */
export function startListCellEditing(component, cell) {
    const coordinate = component.syncListCellEditMetadata(cell);
    if (!coordinate) {
        return;
    }

    const visibleData = component.getFilteredData();
    if (!visibleData[coordinate.rowIndex]) {
        return;
    }

    component.clearSelection();
    component.hideSelectionMenu();
    editCell(
        cell,
        component.getColumnKeys(),
        visibleData,
        component.dataTypes,
        component.table_name
    );
}

/**
 * Reads the shared list-cell coordinate used for inline editing.
 * Operates between div-list DOM cells and the shared edit-session coordinate adapter.
 * Exists so edit activation does not depend on duplicate data-row-index metadata being pre-rendered.
 *
 * @param {TableComponent} component - The table component that owns the cells and selection state.
 * @param {Element|null} cell
 * @returns {{viewType: string, rowIndex: number, columnIndex: number, columnName: string|null}|null}
 * @private
 */
export function getListCellEditCoordinate(component, cell) {
    const coordinate = getCellCoordinateFromElement(cell);
    if (coordinate?.viewType !== 'list') {
        return null;
    }

    return coordinate;
}

/**
 * Normalizes editCell metadata onto a div-list cell before opening the shared editor.
 * Operates between list selection data-row/data-col and table-editor data-row-index/data-col-index.
 * Exists because range selection and inline editing historically consumed different metadata names.
 *
 * @param {TableComponent} component - The table component that owns the cells and selection state.
 * @param {HTMLElement} cell
 * @returns {{viewType: string, rowIndex: number, columnIndex: number, columnName: string|null}|null}
 * @private
 */
export function syncListCellEditMetadata(component, cell) {
    const coordinate = component.getListCellEditCoordinate(cell);
    if (!coordinate) {
        return null;
    }

    const columnName = coordinate.columnName || component.headers[coordinate.columnIndex]?.key || '';
    cell.dataset.rowIndex = String(coordinate.rowIndex);
    cell.dataset.colIndex = String(coordinate.columnIndex);
    if (columnName) {
        cell.dataset.column = columnName;
    }

    return coordinate;
}

/**
 * Keeps clicks inside the active list editor out of drag-selection startup.
 * @param {TableComponent} component - The table component that owns the cells and selection state.
 */
export function shouldKeepCellEditing(component, cell, eventTarget) {
    if (!(cell instanceof HTMLElement) || !cell.classList.contains('editing')) {
        return false;
    }

    const activeCoordinate = component.getListCellEditCoordinate(cell);
    if (!activeCoordinate) {
        return Boolean(
            eventTarget
            && typeof eventTarget.nodeType === 'number'
            && cell.contains(eventTarget)
        );
    }

    const decision = decideEditSessionClickFromTarget({
        session: createEditSessionState({ activeCoordinate }),
        eventTarget,
        activeEditorElement: cell,
        switchOnDifferentCell: false,
        cancelOnOutsideClick: false,
    });

    return decision.action === EDIT_SESSION_CLICK_ACTIONS.KEEP_EDITING;
}
