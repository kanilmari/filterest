// card_row_builder.js
// Builds the existing standard data card from row and column metadata.
// Bridges existing card assembly with shared selection and presentation contracts.
// Exists to keep one card implementation within the source size limit.
import { bindCardHeading } from './card_heading_fitter.js';
import { resolveRecordTitle } from '../record_title_resolver.js';
import { datasetAppearanceState } from '../dataset_appearance_state.js';
import { readAppearanceAttribute } from '../../../reusable_components/appearance_scope_reader.js';
import { update_card_selection } from "../table_view/row_selection_handler.js";
import { create_seeded_avatar } from "./card_avatar_builder.js";
import { canActivateRow, rowArticleLinkAddress } from "./default_row_affordance.js";
import { addKeywordsSection } from "./card_keyword_builder.js";
import { addCardResourceListener, disposeCardResources } from './card_resource_lifecycle.js';
import { createConsentGatedMap, renderConsentGate } from "../../cookie_consent/external_content_gate.js";
import { generateGoogleMapsEmbedSrcFromRow, addHeaderElement, addUsernameElement, addImageOrAvatar, addDescriptionSection, bindCardDetailsActivation, createShowMoreLink } from "./card_element_builder.js";
import { parseRoleString, createKeyValueElement, format_column_name, createTicketStatusBadge } from "./card_field_formatter.js";
import { isTicketStatusField, resolveCardFieldDisplayValue } from "./card_field_formatter_helpers.js";
import { expandForeignKeyDetailEntries } from "./relation_detail_helpers.js";
import { cardLinkPolicy, isEmptyCardFieldValue, mountCardFieldGroup, selectCardFieldEntries } from "./card_field_presentation.js";
import { makeColumnClass } from "../../filterbar/filter_list/column_visibility_handler.js";
import { always_show_empty_fields_on_cards, show_more_button_on_cards } from "../../../ui_config.js";
import { getLanguageWithBrowserFallback } from "../../state_stores/lang_preference_reader.js";
import { hasFallbackCardImageColumn, resolveFallbackCardImageCandidate } from "./card_element_builder_helpers.js";
import { buildCardImageRenderOptions, CARD_IMAGE_RENDER_SLOTS } from "./card_image_render_options.js";
import { formatCardDetailEntriesForCardDisplay } from "./card_detail_value_formatter.js";
import { CARD_STYLE_VARIANT_VALUES, normalizeCardDetailColumnOverride, resolveClientCardStyleVariant } from "./card_detail_layout_options.js";
import { isDatasetRowSelected } from "../dataset_row_selection_store.js";
import { hasLocalizedCardValue, getTableMetaFromStorage, getCardDetailsLayout, getMetadataCardStyleVariant, isTaskTodoStatusField, createTaskTodoStatusChip, renderCardDetailsSection, getCardPostEntranceDelay, appendSmallCardSummary } from './card_row_presentation.js';
import { deferCardReading, markCardReadingPair } from './card_reading_language.js';
import { resolveCardRenderContext, updateMassDeleteBar } from './card_selection_action_bar.js';

export async function createSingleCard(
    row_item,
    columns,
    table_name,
    data_types,
    renderContext = null,
    cardIndex = 0,
    chosenLanguage = null,
    viewKey = "card"
) {
    const appearanceToken = datasetAppearanceState.capture(table_name);
    const chosenLang = chosenLanguage || getLanguageWithBrowserFallback();
    const collectEmptyFields = viewKey === "card" || always_show_empty_fields_on_cards;
    const hideFieldsOnCardsString =
        localStorage.getItem("hide_fields_on_cards") === "true"
            ? "true"
            : "false";
    const setFieldHideAttribute = (el) =>
        (el.dataset.hideFieldOnCard = hideFieldsOnCardsString);

    const resolvedContext = renderContext ||
        await resolveCardRenderContext(
            table_name,
            columns,
            data_types,
            chosenLang
        );
    const {
        hasDeleteRight,
        canManageRowAccess,
        canManageRowGroups,
        tableHasImageRole,
        timestampDisplayOptions,
    } = resolvedContext;
    const fallbackImage = resolveFallbackCardImageCandidate(row_item);
    const fallbackImageValue = fallbackImage?.value || '';
    const usesLargeImageLayout =
        tableHasImageRole ||
        hasFallbackCardImageColumn(columns) ||
        Boolean(fallbackImageValue);
    const card = document.createElement("div");
    try {
    if (!datasetAppearanceState.isCurrent(appearanceToken)) return card;
    card.classList.add("card");
    deferCardReading(card);
    card.classList.toggle("saturate_on_hover", canActivateRow(table_name));
    card.dataset.testid = 'card-item';
    card.dataset.cardPresentationView = viewKey;
    card.dataset.datasetName = table_name;
    if (datasetAppearanceState.isCurrent(appearanceToken)) datasetAppearanceState.bind(card, table_name);
    setFieldHideAttribute(card);
    if (row_item.id != null) card.dataset.id = row_item.id;
    const styleOverride = getMetadataCardStyleVariant(table_name);
    const columnOverride = normalizeCardDetailColumnOverride(getTableMetaFromStorage(table_name)?.card_detail_columns);
    if (columnOverride !== null) card.dataset.cardColumnsOverride = String(columnOverride);
    if (styleOverride !== null) card.dataset.cardStyleOverride = styleOverride;
    const cardStyleVariant = resolveClientCardStyleVariant(styleOverride, readAppearanceAttribute(card, 'cardStyleVariant'));
    const isModernCardStyle = cardStyleVariant === CARD_STYLE_VARIANT_VALUES.MODERN;
    card.dataset.cardStyleVariant = cardStyleVariant;
    if (isModernCardStyle) {
        card.classList.add("card--modern");
    }
    if (hasDeleteRight || canManageRowAccess || canManageRowGroups) {
        const cb = document.createElement("input");
        cb.type = "checkbox";
        cb.classList.add("card_checkbox");
        cb.dataset.testid = 'card-select-checkbox';
        cb.checked = isDatasetRowSelected(table_name, row_item.id);
        card.classList.toggle("selected", cb.checked);

        if (row_item.id != null) {
            const checkboxId = `${table_name}_${viewKey === "article_view" ? "article_view" : "card"}_checkbox_${row_item.id}`;
            cb.id = checkboxId;
        }
        cb.dataset.ariaLabelLangKey = "select";
        cb.dataset.ariaLabelLangContext = String(row_item.id ?? "");
        cb.setAttribute(
            "aria-label",
            row_item.id == null ? "Select row" : `Select row: ${row_item.id}`
        );

        addCardResourceListener(cb, "change", () => {
            update_card_selection(card);
            updateMassDeleteBar();
        });
        setFieldHideAttribute(cb);
        card.appendChild(cb);
    }
    const card_content_div = document.createElement("div");
    card_content_div.classList.add("card_content");
    setFieldHideAttribute(card_content_div);
    card_content_div.classList.add(
        usesLargeImageLayout ? "card_content_large" : "card_content_small"
    );

    const card_body_div = document.createElement("div");
    card_body_div.classList.add("card_body");
    setFieldHideAttribute(card_body_div);

    const card_image_content = document.createElement("div");
    card_image_content.classList.add("card_image_content");
    setFieldHideAttribute(card_image_content);

    const card_text_content = document.createElement("div");
    card_text_content.classList.add("card_text_content");
    setFieldHideAttribute(card_text_content);
    // Field builders must find their card host while still detached, so they
    // wait for the accepted mount rather than measuring an unattached field.
    card_body_div.append(card_image_content, card_text_content);
    card_content_div.appendChild(card_body_div);
    card.appendChild(card_content_div);
    const description_entries = [];
    const details_entries = [];
    const keywords_list = [];
    let hasLocalizedRowData = false;
const recordTitle = resolveRecordTitle({ rowItem: row_item, columns, tableName: table_name,
        dataTypes: data_types, preferredLanguage: chosenLang });
    // The card's links name the row's article by the article's own title, which
    // can come from another field than the card's (each surface hides its own
    // fields). Ownership is not known here, so a field shown only to the row's
    // owner is left out, as the server's address check reads the page as a
    // signed-out visitor does (resolveArticleDocument).
    const articleAddressTitle = row_item?.id == null ? null : resolveRecordTitle({ rowItem: row_item, columns,
        tableName: table_name, dataTypes: data_types, preferredLanguage: chosenLang, surface: 'article' });
    const rowAddress = articleAddressTitle
        ? () => rowArticleLinkAddress(table_name, row_item.id, articleAddressTitle.slugSourceText) : null;
    const header_first_letter = recordTitle.initial;

    let preferred_image_alt_username = "";
    const creationDateColumn = ["created", "created_at", "luontiaika"]
        .find((column) => row_item[column] !== null
            && row_item[column] !== undefined
            && String(row_item[column]).trim() !== "");
    const creation_date_small = creationDateColumn
        ? row_item[creationDateColumn]
        : "";
    const creation_seed =
        String(row_item.id ?? "x") + "_" + creation_date_small;
    const header_text_small = recordTitle.text;
    const header_column_small = recordTitle.column || "";
    let username_text_small = "";
    let image_value_small = "";
    let image_column_small = "cached_image";
columns.forEach((col) => {
        const { baseRoles, hasLangKey } = parseRoleString(
            data_types[col]?.card_element || ""
        );
        const { displayValue } = resolveCardFieldDisplayValue(
            row_item,
            col,
            data_types,
            chosenLang,
            table_name
        );
        const localizedValue = displayValue.trim();

        if (
            baseRoles.includes("username") &&
            !hasLangKey &&
            !preferred_image_alt_username &&
            localizedValue
        ) {
            preferred_image_alt_username = localizedValue;
        }
    });
    const preferred_image_alt_label =
        recordTitle.text || preferred_image_alt_username;
let usernameElement = null;
    const headingBlock = viewKey === 'card' ? document.createElement('div') : card_content_div;
    if (viewKey === 'card') {
        headingBlock.className = 'card_heading_block';
        card_content_div.appendChild(headingBlock);
    }
    let headerElement = null;
    const headings = recordTitle.headers.length ? recordTitle.headers : [recordTitle];
    for (const [index, heading] of headings.entries()) {
        const column = heading.column || '';
        const meta = data_types[column] || {};
        // Only the first title is a link, so a card does not repeat one link.
        headerElement = addHeaderElement(heading.text,
            heading.configured && meta.show_key_on_card === true ? format_column_name(column) : '', column, false,
            row_item, table_name, headingBlock, heading.editValue, meta, heading.sourceText,
            { rowAddress: index === 0 ? rowAddress : null, linkPolicy: cardLinkPolicy(card, viewKey) });
        if (viewKey !== 'card') headerElement.dataset.headingIcon = 'shown';
        if (column) headerElement.classList.add(makeColumnClass(table_name, column));
        else headerElement.querySelectorAll('[data-column]').forEach(element => element.removeAttribute('data-column'));
        headerElement.dataset.headingLanguage = heading.language || '';
        setFieldHideAttribute(headerElement);
    }
    if (viewKey === 'card') bindCardHeading(card, headingBlock);
    let found_image_for_this_row = false;
    let statusBadge = null;
    let statusBadgeValue = "";
    let todoStatusChip = null;
    let todoStatusChipValue = "";
    for (const column of columns) {
        if (!datasetAppearanceState.isCurrent(appearanceToken)) return card;
        const raw_val = row_item[column];
        const {
            rawValue: storedRawValue,
            displayValue: val_str,
            language: valueLanguage,
            aliasColumn,
            isMultilingual,
        } = resolveCardFieldDisplayValue(
            row_item,
            column,
            data_types,
            chosenLang,
            table_name
        );

        if (!statusBadge && isTicketStatusField(table_name, column) && val_str.trim()) {
            statusBadge = createTicketStatusBadge(val_str);
            statusBadgeValue = val_str;
        }

        if (!todoStatusChip && isTaskTodoStatusField(table_name, column) && val_str.trim()) {
            todoStatusChip = createTaskTodoStatusChip(val_str);
            todoStatusChipValue = val_str;
        }

        if (data_types[column]?.show_value_on_card !== true) continue;

        // A foreign key can render through a generated alias such as
        // `queue_name (ln)`. Track that displayed source—not the numeric FK—so
        // changing the page language rebuilds the card when the alias is JSON.
        const localizedSourceValue = aliasColumn
            ? row_item[aliasColumn]
            : raw_val;
        if (
            !hasLocalizedRowData &&
            hasLocalizedCardValue(localizedSourceValue, isMultilingual)
        ) {
            hasLocalizedRowData = true;
        }
    if (data_types[column]?.hide_on_small_card === true) continue;

        const { baseRoles, hasLangKey } = parseRoleString(
            data_types[column]?.card_element || ""
        );
        // A translation key shows UI copy in the page language, not this value.
        const readingLanguage = hasLangKey ? null : valueLanguage;
        const showKey = data_types[column]?.show_key_on_card === true;
        const col_label = showKey ? format_column_name(column) : "";

        if (isTicketStatusField(table_name, column)) {
            continue;
        }

        if (isTaskTodoStatusField(table_name, column)) {
            continue;
        }

        /* Piilota false/null pienellä kortilla */
        if (data_types[column]?.hide_false_null_on_sml_crd === true) {
            if (raw_val === null || raw_val === undefined || raw_val === false || val_str.trim() === '' || val_str.trim() === 'false') {
                continue;
            }
        }
    const columnClass = makeColumnClass(table_name, column);
    if (baseRoles.length === 0) {
            if (!collectEmptyFields && !val_str.trim()) {
                continue;
            }
            mountCardFieldGroup(card, card_text_content, viewKey, (parent, showAll, _style, _columns, linkPolicy) => {
                if (!showAll && isEmptyCardFieldValue(val_str, isMultilingual)) return;
                const wrap = document.createElement("div");
                wrap.classList.add("card_pair", columnClass);
                setFieldHideAttribute(wrap);
                wrap.appendChild(markCardReadingPair(createKeyValueElement(
                    col_label, storedRawValue, column, hasLangKey,
                    "card_value", val_str, data_types[column], linkPolicy
                ), readingLanguage));
                parent.appendChild(wrap);
            }, always_show_empty_fields_on_cards);
            continue;
        }
for (const role of baseRoles) {
            if (/^hidden\d*$/.test(role)) continue; // ohita hidden
    if (
                /^description\d*$/.test(role) &&
                (collectEmptyFields || val_str.trim())
            ) {
                description_entries.push({
                    suffix_number:
                        parseInt(role.replace("description", "")) ||
                        Number.MAX_SAFE_INTEGER,
                    rawValue: val_str,
                    isMultilingual,
                    readingLanguage,
                    label: col_label,
                    hasLangKey,
                    column,
                    columnClass,
                    columnMeta: data_types[column],
                });
                continue;
            }
    if (
                /^details_link\d*$/.test(role) &&
                (collectEmptyFields || val_str.trim())
            ) {
                details_entries.push({
                    suffix_number:
                        parseInt(role.replace("details_link", "")) ||
                        Number.MAX_SAFE_INTEGER,
                    rawValue: val_str,
                    isMultilingual,
                    readingLanguage: valueLanguage,
                    label: col_label,
                    hasLangKey,
                    column,
                    columnClass,
                    isLink: true,
                });
                continue;
            }
    if (
                /^details\d*$/.test(role) &&
                (collectEmptyFields || val_str.trim())
            ) {
                details_entries.push({
                    suffix_number:
                        parseInt(role.replace("details", "")) ||
                        Number.MAX_SAFE_INTEGER,
                    rawValue: val_str,
                    isMultilingual,
                    readingLanguage: valueLanguage,
                    label: col_label,
                    hasLangKey,
                    column,
                    columnClass,
                    isLink: false,
                });
                continue;
            }
    if (role === "keywords" && (collectEmptyFields || val_str.trim())) {
                keywords_list.push({
                    columnMeta: data_types[column],
                    column,
                    rawValue: val_str,
                    isMultilingual,
                    preferredLang: chosenLang,
                    label: col_label,
                    hasLangKey,
                    columnClass,
                });
                continue;
            }
    if (role === "image") {
                found_image_for_this_row = true;
                if (!image_value_small) {
                    image_value_small = val_str;
                    image_column_small = column;
                }
                await addImageOrAvatar(
                    val_str,
                    tableHasImageRole,
                    creation_seed,
                    header_first_letter,
                    card_image_content,
                    table_name,
                    preferred_image_alt_label,
                    buildCardImageRenderOptions(
                        row_item,
                        column,
                        table_name,
                        preferred_image_alt_label,
                        CARD_IMAGE_RENDER_SLOTS.CARD_MEDIA
                    ),
                    row_item,
                    card
                );
                card_image_content.lastElementChild?.classList.add(columnClass);
                continue;
            }
    if (role === "header") continue;
    if (role === "username") {
                usernameElement = addUsernameElement(
                    val_str,
                    col_label,
                    column,
                    hasLangKey
                );
                usernameElement.classList.add(columnClass);
                setFieldHideAttribute(usernameElement);
                if (!username_text_small) username_text_small = val_str;
                continue;
            }
    if (val_str.trim() || collectEmptyFields) {
                mountCardFieldGroup(card, card_text_content, viewKey, (parent, showAll, _style, _columns, linkPolicy) => {
                    if (!showAll && isEmptyCardFieldValue(val_str, isMultilingual)) return;
                    const wrap = document.createElement("div");
                    wrap.classList.add("card_pair", columnClass);
                    setFieldHideAttribute(wrap);
                    wrap.appendChild(markCardReadingPair(createKeyValueElement(
                        col_label, storedRawValue, column, hasLangKey,
                        "card_details", val_str, data_types[column], linkPolicy
                    ), readingLanguage));
                    parent.appendChild(wrap);
                }, always_show_empty_fields_on_cards);
            }
        }
    } // for(column)
    if (table_name.endsWith("locations")) {
        const addressCols = [
            "street",
            "house_number",
            "postal_code",
            "city",
            "country_name",
        ];
        const hasAllAddressCols = addressCols.every((c) => columns.includes(c));

        if (hasAllAddressCols) {
            const embedSrc = generateGoogleMapsEmbedSrcFromRow(row_item);
            if (embedSrc) {
                const wrap = document.createElement("div");
                wrap.classList.add(
                    "card_pair",
                    makeColumnClass(table_name, "gmaps_iframe")
                );
                setFieldHideAttribute(wrap);

                // Google sees the visitor and may set cookies, so the map
                // loads only after the visitor allows external content, and
                // only once the card is on the page, where consent is checked again.
                const mapGate = createConsentGatedMap({ src: embedSrc, height: 400 });
                addCardResourceListener(card, "easelect:card-mounted", () => renderConsentGate(mapGate));
                wrap.appendChild(mapGate);
                card_text_content.appendChild(wrap);
            }
        }
    }
    if (!found_image_for_this_row && fallbackImageValue) {
        found_image_for_this_row = true;
        if (!image_value_small) {
            image_value_small = fallbackImageValue;
            image_column_small = fallbackImage.column;
        }
        await addImageOrAvatar(
            fallbackImageValue,
            usesLargeImageLayout,
            creation_seed,
            header_first_letter,
            card_image_content,
            table_name,
            preferred_image_alt_label,
            buildCardImageRenderOptions(
                row_item,
                fallbackImage.column,
                table_name,
                preferred_image_alt_label,
                CARD_IMAGE_RENDER_SLOTS.CARD_MEDIA
            ),
            row_item,
            card
        );
    }

    if (usesLargeImageLayout && !found_image_for_this_row) {
        const imgDiv = document.createElement("div");
        imgDiv.classList.add("card_image");
        setFieldHideAttribute(imgDiv);
        imgDiv.appendChild(
            await create_seeded_avatar(creation_seed, header_first_letter, true)
        );
        card_image_content.appendChild(imgDiv);
    }
    if (!usesLargeImageLayout) {
        const imgDiv = document.createElement("div");
        imgDiv.classList.add("card_image");
        setFieldHideAttribute(imgDiv);
        imgDiv.appendChild(
            await create_seeded_avatar(
                creation_seed,
                header_first_letter,
                false
            )
        );
        card_image_content.appendChild(imgDiv);
    }
    const deferResponsiveLayoutMs = getCardPostEntranceDelay(cardIndex);
    const cardDetailsLayout = getCardDetailsLayout(table_name);
    mountCardFieldGroup(card, card_text_content, viewKey, (parent, showAll, effectiveStyle, detailColumns, linkPolicy) => {
        const isModernCardStyle = effectiveStyle === CARD_STYLE_VARIANT_VALUES.MODERN;
        const cardInfoSectionContainer = isModernCardStyle
            ? document.createElement("div") : parent;
        if (isModernCardStyle) {
            cardInfoSectionContainer.classList.add("card_modern_info_panel");
            setFieldHideAttribute(cardInfoSectionContainer);
            parent.appendChild(cardInfoSectionContainer);
        }
        addDescriptionSection(
            selectCardFieldEntries(description_entries, showAll, data_types),
            row_item, table_name, cardInfoSectionContainer, { rowAddress, linkPolicy }
        );
        const disposeKeywords = addKeywordsSection(
            selectCardFieldEntries(keywords_list, showAll, data_types),
            row_item, table_name, cardInfoSectionContainer, { deferResponsiveLayoutMs, rowAddress, linkPolicy }
        );
        let disposeDetails;
        try {
            const expandedDetailsEntries = expandForeignKeyDetailEntries(
                details_entries.sort((a, b) => a.suffix_number - b.suffix_number),
                row_item, data_types
            );
            const formattedDetailsEntries = formatCardDetailEntriesForCardDisplay(
                selectCardFieldEntries(expandedDetailsEntries, showAll, data_types),
                data_types, timestampDisplayOptions
            );
            if (formattedDetailsEntries.length) {
                const kvContainerDiv = document.createElement("div");
                kvContainerDiv.classList.add("card_details_kv");
                setFieldHideAttribute(kvContainerDiv);
                bindCardDetailsActivation(kvContainerDiv, row_item, table_name);
                cardInfoSectionContainer.appendChild(kvContainerDiv);
                disposeDetails = renderCardDetailsSection(
                    kvContainerDiv, formattedDetailsEntries, data_types,
                    cardDetailsLayout, effectiveStyle, { deferResponsiveLayoutMs, detailColumns, linkPolicy }
                );
            }
        } catch (err) {
            console.warn("KV-display render failed", err);
        }
        if (isModernCardStyle && cardInfoSectionContainer.childElementCount === 0) {
            cardInfoSectionContainer.remove();
        }
        return () => {
            disposeKeywords?.();
            if (typeof disposeDetails === "function") disposeDetails();
        };
    }, always_show_empty_fields_on_cards);
    const footer_div = document.createElement("div");
    footer_div.classList.add("card_footer");
    setFieldHideAttribute(footer_div);

    if (statusBadge) {
        statusBadge.classList.add("ticket_status_badge--card");
        if (headerElement) {
            headerElement.after(statusBadge);
        } else {
            card_text_content.prepend(statusBadge);
        }
    }

    if (todoStatusChip) {
        todoStatusChip.classList.add("todo_status_chip--card");
        if (headerElement) {
            headerElement.appendChild(todoStatusChip);
        } else {
            card_text_content.prepend(todoStatusChip);
        }
    }

    if (usernameElement) {
        if (headerElement) {
            headerElement.appendChild(usernameElement);
        } else {
            footer_div.appendChild(usernameElement);
        }
    }

    if (show_more_button_on_cards) {
        // A link to the row's article that looks like the card's other buttons
        // (styles/form.css). A reader who cannot open the row gets plain text.
        const moreLink = createShowMoreLink(row_item, table_name, rowAddress, "card_footer_show_more");
        if (moreLink instanceof HTMLAnchorElement) moreLink.classList.add("button-like-link");
        setFieldHideAttribute(moreLink);
        footer_div.appendChild(moreLink);
    }
card_text_content.appendChild(footer_div);
    card_body_div.appendChild(card_image_content);
    card_body_div.appendChild(card_text_content);
    card_content_div.appendChild(card_body_div);
    card.appendChild(card_content_div);

    appendSmallCardSummary({ card, row_item, table_name, setFieldHideAttribute, image_value_small, image_column_small, preferred_image_alt_label, creation_seed, header_first_letter, username_text_small, header_text_small, header_column_small, creation_date_small, creationDateColumn, data_types, timestampDisplayOptions, statusBadgeValue, todoStatusChipValue });

    // Store data for dynamic language refresh
    card._row = row_item;
    card._columns = columns;
    card._table_name = table_name;
    card._data_types = data_types;
    // Generated copy and language-key headings need the same rebuild as locale maps.
    const titleColumns = [recordTitle.column, ...recordTitle.headers.map(heading => heading.column)];
    card._hasLocalizedRowData = hasLocalizedRowData || !recordTitle.column || titleColumns.some(column =>
        /\+lang[_-]key/.test(data_types[column]?.card_element || ''));
    card._renderedLanguage = chosenLang;

    if (datasetAppearanceState.isCurrent(appearanceToken)) datasetAppearanceState.bind(card, table_name);
    return card;
    } catch (error) {
        disposeCardResources(card);
        throw error;
    }
}
