// table_component_builder.js
// Defines TableComponent, a DOM-backed class for multi-view table rendering and state management.
// Bridges tabular row and header data and the DOM with normal, transposed, and ticket layout modes.
// Exists to encapsulate sort, filter, selection, and view-switching state in a single reusable object.
// Selection, inline editing and copying live in table_component_range_selection.js,
// table_component_cell_editing.js and table_component_selection_copy.js; the class delegates to them.
/**
 * table_component_builder.js
 *
 * Tässä moduulissa määritellään TableComponent-luokka, joka
 * mahdollistaa dynaamisen taulun luomisen ja erilaiset näkymätilat
 * (esim. normaali / käänteinen / tiketti).
 *
 * Käyttö:
 *  - Luo TableComponent-olio halutulla datalla ja otsikoilla
 *  - Upota olio DOM:iin esim. container.appendChild(table.getElement())
 *  - Aseta filttereitä (setFilter), vaihda näkymiä (setView), jne.
 */

import { discardInlineEditors } from '../general_tables/gt_1_row_crud/gt_1_3_row_update/inline_editor_state.js';
import {
    generateNormalTable,
    generateTransposedTable,
    generateTicketView
} from './table_layout_builder.js';
import { count_this_function } from '../dev_tools/function_counter.js';
import { makeColumnClass } from '../filterbar/filter_list/column_visibility_handler.js';
import { getTranslationForKey } from '../lang/translation_handler.js';
import { setLocalizedDatasetText } from './dataset_value_localizer.js';
import { initializeTableComponentTeardown } from './table_component_teardown.js';
import * as cellEditing from './table_component_cell_editing.js';
import * as rangeSelection from './table_component_range_selection.js';
import * as selectionCopy from './table_component_selection_copy.js';

export class TableComponent {
    /**
     * Luo uuden TableComponent-olion.
     *
     * @param {Object} params - Olion konfiguraatio.
     * @param {Array<Object>} params.data - Taulukon data taulukkona objekteja.
     * @param {Array<Object>} params.headers - Sarakkeiden määrittely taulukkona.
     * @param {string} [params.initialView='normal'] - Alustava näkymä (normal, transposed tai ticket).
     */
    constructor({
        data,
        headers,
        table_name,                  // ★ uusi parametri
        initialView = 'normal',
        dataTypes = {},
    }) {
        this.data        = data    || [];
        this.headers     = headers || [];
        this.dataTypes   = dataTypes || {};
        this.table_name  = table_name || '';   // ★ tallennetaan
        this.currentView = initialView;
    
        /* --- lajittelu- & filtteri-tilat ----------------------------- */
        this.sortDirections = {};
        this.headers.forEach(h => { this.sortDirections[h.key] = 'asc'; });
    
        this.filterCriteria = {};
        this.headers.forEach(h => { this.filterCriteria[h.key] = ''; });
    
        /* --- valinta- ja DOM-rakenteet (alkuperäinen koodi) ---------- */
        this.isSelecting = false;
        this.startRow    = null;
        this.startCol    = null;
        this.selectionStartCoordinate = null;
        this.selectionMenuPayload = null;
        this.lastClickedListCell = null;
        this.lastClickedListCellAt = 0;
        this.selectionFocusCell = null;
    
        this.rootElement = document.createElement('div');
        this.rootElement.classList.add('table-component-root');
        this.rootElement.tableComponentInstance = this;
    
        /* --- valikon rakentaminen (kopio-napit jne.) ---------------- */
        this.selectionMenu           = document.createElement('div');
        this.selectionMenu.className = 'selection-menu';
        this.selectionMenu.style.display  = 'none';
    
        const copyHeadersBtn = document.createElement('button');
        copyHeadersBtn.dataset.action = 'copy-headers';
        copyHeadersBtn.textContent    = getTranslationForKey('copy_headers_and_cells') || 'Kopioi otsikot + solut';
    
        const copyNoHeadersBtn = document.createElement('button');
        copyNoHeadersBtn.dataset.action = 'copy-no-headers';
        copyNoHeadersBtn.textContent    = getTranslationForKey('copy_cells_only') || 'Kopioi vain solut';
    
        this.selectionMenu.appendChild(copyHeadersBtn);
        this.selectionMenu.appendChild(copyNoHeadersBtn);
        this.rootElement.appendChild(this.selectionMenu);
    
        /* --- ensimmäinen renderointi + event-kuuntelut --------------- */
        this.render();
        this.disposeResources = initializeTableComponentTeardown(this);
    }

    /**
     * Palauttaa pääelementin, jonka voi liittää DOM:iin.
     * @returns {HTMLElement} TableComponentin rootElement.
     */
    getElement() {
        return this.rootElement;
    }

    /**
     * Asettaa uuden datan ja piirtää komponentin uudelleen.
     * @param {Array<Object>} newData - Uusi data taulukkona objekteja
     */
    setData(newData) {
        this.data = newData;
        this.render();
    }

    /**
     * Liittää uutta dataa olemassa olevaan dataan ja päivittää näkymän.
     * @param {Array<Object>} newData - Uusi data liitettäväksi
     */
    appendData(newData) {
        if (!Array.isArray(newData)) {
            console.warn('appendData: newData ei ole taulukko');
            return;
        }
        this.data = this.data.concat(newData);
        this.updateViewWithNewData(newData);
    }

    /**
     * Päivittää näkymän uudella datalla riippuen siitä, mikä näkymä on valittuna.
     * @param {Array<Object>} newData - Uusi data liitettäväksi
     * @private
     */
    updateViewWithNewData(newData) {
        if (this.currentView === 'normal') {
            this.appendToNormalView(newData);
        } else if (this.currentView === 'transposed') {
            this.appendToTransposedView(newData);
        } else if (this.currentView === 'ticket') {
            this.appendToTicketView(newData);
        }
    }

    /**
     * Liittää uutta dataa normal-näkymään.
     * @param {Array<Object>} newData - Uusi data liitettäväksi
     * @private
     */

    appendToNormalView(newData) {
        count_this_function?.('TableComponent_appendToNormalView');
    
        const tableDiv = this.rootElement.querySelector('.table');
        if (!tableDiv) {
            console.warn('Div-based table (".table") not found');
            return;
        }
    
        const existingRows   = tableDiv.querySelectorAll('.row:not(.header)');
        const currentRowCnt  = existingRows.length;
    
        newData.forEach((rowData, idx) => {
            const row = document.createElement('div');
            row.classList.add('row');
    
            this.headers.forEach((header, colIndex) => {
                const colClass   = makeColumnClass(this.table_name, header.key);   // ★
                const cell       = document.createElement('div');
                cell.classList.add('cell', colClass);                             // ★
                cell.tabIndex = 0;
                cell.dataset.row = (currentRowCnt + idx + 1).toString();
                cell.dataset.col = colIndex.toString();
                cell.dataset.rowIndex = (currentRowCnt + idx).toString();
                cell.dataset.colIndex = colIndex.toString();
                cell.dataset.column = header.key;
                cell.dataset.testid = `list-cell-${header.key}`;
    
                const cellContent = document.createElement('div');
                cellContent.className = 'cell-content';
                cellContent.classList.add(colClass);                               // ★
                setLocalizedDatasetText(
                    cellContent,
                    rowData[header.key],
                    this.dataTypes[header.key]
                );
                cellContent.style.whiteSpace = 'pre-wrap';
    
                cell.appendChild(cellContent);
                row.appendChild(cell);
            });
    
            tableDiv.appendChild(row);
        });
    }
    
    /**
     * Liittää uutta dataa transposed-näkymään.
     * @param {Array<Object>} newData - Uusi data liitettäväksi
     * @private
     */
    appendToTransposedView() {
        // Transposed-näkymässä uudet rivit lisätään sarakkeina, joten piirretään koko taulu uudelleen yksinkertaisuuden vuoksi
        this.render();
    }

    /**
     * Liittää uutta dataa ticket-näkymään.
     * @param {Array<Object>} newData - Uusi data liitettäväksi
     * @private
     */
    appendToTicketView(newData) {
        const ticketContainer = this.rootElement.querySelector('.ticket-container');
        if (!ticketContainer) {
            console.warn('Ticket container not found');
            return;
        }
        newData.forEach(rowData => {
            const ticket = document.createElement('div');
            ticket.classList.add('ticket');
            this.headers.forEach(header => {
                const p = document.createElement('p');
                setLocalizedDatasetText(
                    p,
                    rowData[header.key],
                    this.dataTypes[header.key],
                    { prefix: `${header.label}: ` }
                );
                ticket.appendChild(p);
            });
            ticketContainer.appendChild(ticket);
        });
    }

    /**
     * Asettaa filtterin tietylle sarakkeelle ja piirtää komponentin uudelleen.
     * @param {string} key - Sarakkeen avain (header.key)
     * @param {string} value - Filtteröintimerkintä
     */
    setFilter(key, value) {
        this.filterCriteria[key] = value.trim();
        this.render();
    }

    /**
     * Asettaa näkymätilan (normal, transposed tai ticket) ja piirtää uudelleen.
     * @param {string} viewMode - 'normal', 'transposed' tai 'ticket'
     */
    setView(viewMode) {
        this.currentView = viewMode;
        this.render();
    }

    /**
     * Piirtää komponentin uudelleen nykyisten data-, filtteri- ja näkymäasetusten perusteella.
     */
    render() {
        count_this_function?.('TableComponent_render');
    
        const menuRef = this.selectionMenu;
        discardInlineEditors(this.rootElement);
        this.rootElement.replaceChildren();
    
        const filteredData = this.getFilteredData();
    
        let tableElement;
        if (this.currentView === 'normal') {
            tableElement = generateNormalTable(
                filteredData,
                this.headers,
                this.table_name,                           // ★ välitetään ensin
                (key)           => this.sortData(key),
                (fromCol, toCol) => this.reorderColumns(fromCol, toCol),
                this.dataTypes
            );
        } else if (this.currentView === 'transposed') {
            tableElement = generateTransposedTable(
                filteredData,
                this.headers,
                this.table_name,                           // ★
                (key)           => this.sortData(key),
                (fromRow, toRow) => this.reorderColumnsTransposed(fromRow, toRow),
                this.dataTypes
            );
        } else { /* 'ticket' */
            tableElement = generateTicketView(
                filteredData,
                this.headers,
                this.table_name,                           // ★
                (key) => this.sortData(key),
                this.dataTypes
            );
        }
    
        this.rootElement.appendChild(tableElement);
        this.rootElement.appendChild(menuRef);
    
        this.clearSelection();
        this.hideSelectionMenu();
    }
    /**
     * Palauttaa tällä hetkellä asetetun filtterin perusteella suodatetun datan.
     * @private
     * @returns {Array<Object>} Filtteröity data
     */
    getFilteredData() {
        return this.data.filter(item => {
            for (const key in this.filterCriteria) {
                const filterVal = this.filterCriteria[key];
                if (!filterVal) continue;
                const itemVal = String(item[key] || '').toLowerCase();
                if (!itemVal.includes(filterVal.toLowerCase())) {
                    return false;
                }
            }
            return true;
        });
    }

    /**
     * Lajittelee dataa annetun avaimen (key) perusteella (asc/desc vaihtuu).
     * @param {string} key - Sarakkeen avain, jonka mukaan lajitellaan
     */
    sortData(key) {
        this.sortDirections[key] = (this.sortDirections[key] === 'asc') ? 'desc' : 'asc';
        const direction = this.sortDirections[key];

        this.data.sort((a, b) => {
            const valA = a[key];
            const valB = b[key];
            if (typeof valA === 'number' && typeof valB === 'number') {
                return (direction === 'asc') ? valA - valB : valB - valA;
            } else {
                // Merkkijonovertailu
                return (direction === 'asc')
                    ? String(valA).localeCompare(String(valB))
                    : String(valB).localeCompare(String(valA));
            }
        });
        this.render();
    }

    /**
     * SARAKKEIDEN uudelleensijoittaminen normal-näkymässä.
     * @param {number} fromIndex - Sarakkeen alkuperäinen indeksi (headers-taulukossa)
     * @param {number} toIndex   - Sarakkeen uusi indeksi (headers-taulukossa)
     */
    reorderColumns(fromIndex, toIndex) {
        if (fromIndex === toIndex) return;
        const movedHeader = this.headers[fromIndex];
        this.headers.splice(fromIndex, 1);
        this.headers.splice(toIndex, 0, movedHeader);

        // Tallennetaan uusi järjestys localStorageen
        localStorage.setItem('columnsOrder', JSON.stringify(this.headers));

        this.render();
    }

    /**
     * RIVIEN uudelleensijoittaminen transposed-näkymässä.
     * (transposed-näkymä = header = rivi)
     * @param {number} fromIndex - Sarakkeen (rivin) alkuperäinen indeksi
     * @param {number} toIndex   - Sarakkeen (rivin) uusi indeksi
     */
    reorderColumnsTransposed(fromIndex, toIndex) {
        if (fromIndex === toIndex) return;
        const movedHeader = this.headers[fromIndex];
        this.headers.splice(fromIndex, 1);
        this.headers.splice(toIndex, 0, movedHeader);

        localStorage.setItem('columnsOrder', JSON.stringify(this.headers));
        this.render();
    }

    // Mouse range selection, the selection menu and cell lookup: table_component_range_selection.js.
    onMouseDown(e) {
        return rangeSelection.onMouseDown(this, e);
    }

    onMouseMove(e) {
        return rangeSelection.onMouseMove(this, e);
    }

    onMouseUp() {
        return rangeSelection.onMouseUp(this);
    }

    onContextMenu(e) {
        return rangeSelection.onContextMenu(this, e);
    }

    highlightRegion(r1, c1, r2, c2) {
        return rangeSelection.highlightRegion(this, r1, c1, r2, c2);
    }

    highlightRange(rawRange) {
        return rangeSelection.highlightRange(this, rawRange);
    }

    clearSelection() {
        return rangeSelection.clearSelection(this);
    }

    showSelectionMenu(x, y, menuPayload = null) {
        return rangeSelection.showSelectionMenu(this, x, y, menuPayload);
    }

    hideSelectionMenu() {
        return rangeSelection.hideSelectionMenu(this);
    }

    getSelectedRange() {
        return rangeSelection.getSelectedRange(this);
    }

    getListSelectionCoordinate(cell) {
        return rangeSelection.getListSelectionCoordinate(this, cell);
    }

    getListCellByCoordinate(coordinate) {
        return rangeSelection.getListCellByCoordinate(this, coordinate);
    }

    getTransposedCellByCoordinate(coordinate) {
        return rangeSelection.getTransposedCellByCoordinate(this, coordinate);
    }

    // Inline editing and keyboard movement: table_component_cell_editing.js.
    onCellClick(event) {
        return cellEditing.onCellClick(this, event);
    }

    onCellDoubleClick(event) {
        return cellEditing.onCellDoubleClick(this, event);
    }

    onCellKeyDown(event) {
        return cellEditing.onCellKeyDown(this, event);
    }

    onTransposedCellKeyDown(event) {
        return cellEditing.onTransposedCellKeyDown(this, event);
    }

    focusGridCell(cell) {
        return cellEditing.focusGridCell(this, cell);
    }

    getOnlySelectedCell() {
        return cellEditing.getOnlySelectedCell(this);
    }

    isListEditorControlKeyEvent(event) {
        return cellEditing.isListEditorControlKeyEvent(this, event);
    }

    canEditListCell(cell) {
        return cellEditing.canEditListCell(this, cell);
    }

    startListCellEditing(cell) {
        return cellEditing.startListCellEditing(this, cell);
    }

    getListCellEditCoordinate(cell) {
        return cellEditing.getListCellEditCoordinate(this, cell);
    }

    syncListCellEditMetadata(cell) {
        return cellEditing.syncListCellEditMetadata(this, cell);
    }

    shouldKeepCellEditing(cell, eventTarget) {
        return cellEditing.shouldKeepCellEditing(this, cell, eventTarget);
    }

    // The copy menu and clipboard text: table_component_selection_copy.js.
    copySelected(withHeaders) {
        return selectionCopy.copySelected(this, withHeaders);
    }

    getSelectionMenuCopyPayload(withHeaders) {
        return selectionCopy.getSelectionMenuCopyPayload(this, withHeaders);
    }

    buildSelectionContextMenuPayload(cell, event) {
        return selectionCopy.buildSelectionContextMenuPayload(this, cell, event);
    }

    buildCurrentCopyPayload(withHeaders) {
        return selectionCopy.buildCurrentCopyPayload(this, withHeaders);
    }

    buildNormalCopyPayload(withHeaders) {
        return selectionCopy.buildNormalCopyPayload(this, withHeaders);
    }

    getNormalCopyOptions() {
        return selectionCopy.getNormalCopyOptions(this);
    }

    getColumnDescriptors() {
        return selectionCopy.getColumnDescriptors(this);
    }

    buildTransposedSelectionContextMenuPayload(cell, event) {
        return selectionCopy.buildTransposedSelectionContextMenuPayload(this, cell, event);
    }

    getTransposedColumnDescriptors() {
        return selectionCopy.getTransposedColumnDescriptors(this);
    }

    getTransposedCopyOptions() {
        return selectionCopy.getTransposedCopyOptions(this);
    }

    getColumnKeys() {
        return selectionCopy.getColumnKeys(this);
    }

    getCellText(rowIndex, columnIndex) {
        return selectionCopy.getCellText(this, rowIndex, columnIndex);
    }

    buildTransposedCopyPayload(withHeaders) {
        return selectionCopy.buildTransposedCopyPayload(this, withHeaders);
    }

    /**
     * Releases the component's menu and listeners before removing its root.
     * @public
     */
    destroy() {
        this.disposeResources();
        discardInlineEditors(this.rootElement);
        this.rootElement.remove();
    }
}
