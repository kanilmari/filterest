<!-- Card_Field_Presentation.md -->
<!-- Describes the site-wide card field visibility choice and its compatibility contract. -->
<!-- Connects Appearance settings, the existing settings API, and client card rendering. -->
<!-- Keeps stored data, article views and retained card history independent of presentation. -->

# Card field presentation

Administrators choose **Appearance settings → Card layout → Card fields**. The choice is shared by the site's light and dark themes:

| Choice | Explanation |
| --- | --- |
| Show only fields with values | Saves space and looks cleaner, but field positions may vary and labels need to be checked more carefully. |
| Show all fields (Recommended) | Uses more space, but keeps fields in consistent positions, making cards easier to scan and compare. (Recommended) |

Finnish choices are **Näytä kaikki kentät (suositus)** and **Näytä vain kentät, joilla on arvo**. Their explanations are “Vie enemmän tilaa, mutta pitää kentät samoissa kohdissa, jolloin kortteja on helpompi silmäillä ja vertailla. (Suositus)” and “Säästää tilaa ja selkeyttää näkymää, mutta kenttien paikat voivat vaihdella ja kenttänimiä on luettava tarkemmin.” Language changes preserve the selected draft.

All palette sections start closed. Opening or closing a section through its summary is remembered in that browser across palette remounts and datasets; changing the language or theme retains the choice. Initial or programmatic openings do not overwrite this user preference.

The bordered card-fields group lists **Show only fields with values** first; the default remains **Show all fields (Recommended)**. The radio buttons preview the setting immediately. **Save appearance** persists it with the other palette settings. Saving, success and failure feedback use the application's shared toast notifications, outside the panel. Their text follows the current application language. **Reset** discards the draft; closing the panel retains the existing palette preview behavior.

## Setting and older clients

The single persisted setting is `dataset_cover_theme.shared.card_show_all_fields`, a boolean whose default is `true`. Missing stored or cached values load as `true`; an explicit `false` remains `false`. The root document attribute used by card rendering is only a projection of these effective settings, not a second stored preference.

The existing site-presentation API accepts an explicit JSON boolean. A present `null`, string, number, array or object is rejected. An older POST that omits the field preserves its currently stored boolean in the same database transaction, including a concurrent update. If no stored boolean exists, omission uses `true`. The response reports the actual persisted value. No schema change is needed.

## Rendering scope

When the value is `false`, ordinary cards filter empty entries before their field DOM is built, including each entry's label, icon and layout position. An entirely empty details group creates no details container. This is part of client rendering, rather than hiding a completed field with CSS or removing data from API responses.

Emptiness uses the existing locale-resolved value: null, undefined and whitespace-only text are empty. A metadata-marked multilingual map with no translations is also empty. Explicit `0`, `false`, literal `N/A` and dash text remain values. Ordinary JSON objects and malformed JSON are visible data. Existing language fallback remains in force: a missing requested translation may fall back, while an explicit empty translation stays empty.

Column visibility, `show_key_on_card`, and explicit existing hide-false/null rules still apply. The setting does not change stored rows or metadata, classic articles, Image first article view (IFAV), their compact navigation cards, compact card summaries, or experimental free-layout cards.

Previewing or resetting rebuilds only ordinary card field groups. It preserves the outer card and wrapper, selection checkbox, image, summary and retained history anchor, including cards in a connected but hidden history surface. Newly mounted cards resynchronize after asynchronous construction. Article navigation checkboxes have distinct IDs, and a language refresh selects the card within its own article list.

## Reading hyphenation

Filterest hyphenates Finnish and English with its own patterns, so a narrow card breaks a long word the same way in every browser. The site's per-language choice under **Site languages** switches it on or off for the whole site; there is no separate choice for a dataset.

Every card value names the language its shown text is stored in, apart from keyword tags, which are short and stay unmarked. The language, also that of an English or other fallback translation, is written as `data-reading-language` (`card_reading_language.js`, `setReadingLanguage`). A column that stores one language has no known language: its value is marked with an empty `data-reading-language` and is never hyphenated, whatever language the page uses. A field's name, and a value whose text is a translation key, are interface copy and follow the page language through `reading-hyphenate`. The attribute is used instead of `lang`, so fonts and screen readers keep the page's own language.

A card shows only the start of its text, so `data-reading-limit` ends the work there: 1,200 characters in a description and 300 in any other value, counted over the whole value and cut inside a long paragraph. No break is placed after the limit.

A result card states the element its list scrolls in (`data-reading-near`) and waits until it is within 800 pixels of that element's visible part, so a long list costs little when it opens. During its first three seconds on the page a card may be taken up while it is visible. After that it is taken up only outside the visible area, and not while it holds an end of the selection: lines that are being read do not move, and the browser's own find highlight stays. One exception follows from the asynchronous load of the patterns: a card taken up before they have arrived is hyphenated when they do, also if it is on screen by then, and a selection or find highlight in it can be lost. A browser without scroll anchoring also leaves the cards above the screen alone, so what is being read never moves. A card that a jump brings straight onto the screen keeps ordinary wrapping until it has been more than 800 pixels away and comes near again. A card that has been hyphenated stays so, and edits, redraws and language changes inside it are handled at once. Cards that were never near print with ordinary wrapping. Without `IntersectionObserver`, or outside the stated element, nothing waits.

The breaks are empty markers painted by CSS. They add no character to the text, so copying, searching and editing see the authored words. Links, code, addresses and editors are excluded. Card titles and product-card details stay on one line, so they are not marked; a product card's title, the short excerpts of search results and the map's list of rows without coordinates follow the same language rule. Calendar titles are never hyphenated.

See [Card image presentation](Card_Image_Presentation.md) for the separate image setting and [Image First Article](Image_First_Article.md) for article behavior.
