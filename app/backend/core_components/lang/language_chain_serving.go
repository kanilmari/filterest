// language_chain_serving.go
// Serves a language without a column of its own: its own translations first, then what its fallback languages are served.
// Between the language registry (system_languages) and the translation readers of lang.go and page_language_registry.go.
// Exists so a finished language a site has switched off is not served, and so a fallback to English reads English where it is kept.
package lang

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	backend "easelect/backend/core_components"

	"github.com/lib/pq"
)

// languageChainLink is one language on a requested language's fallback chain.
// withheld marks a language that is ready to publish but switched off.
type languageChainLink struct {
	code     string
	enabled  bool
	withheld bool
}

// languageChainQuery walks a language's fallback chain in the order its copy
// wins, with the same depth limit and cycle guard as canonicalTranslationsQuery.
const languageChainQuery = `
	WITH RECURSIVE chain AS (
		SELECT language_code,
		       fallback_language_code,
		       is_enabled,
		       coverage_status,
		       review_status,
		       0 AS fallback_depth,
		       ARRAY[language_code]::TEXT[] AS visited
		FROM system_languages
		WHERE language_code = $1

		UNION ALL

		SELECT fallback.language_code,
		       fallback.fallback_language_code,
		       fallback.is_enabled,
		       fallback.coverage_status,
		       fallback.review_status,
		       chain.fallback_depth + 1,
		       chain.visited || fallback.language_code
		FROM chain
		JOIN system_languages AS fallback
		  ON fallback.language_code = chain.fallback_language_code
		WHERE chain.fallback_depth < 8
		  AND NOT fallback.language_code = ANY(chain.visited)
	)
	SELECT language_code, is_enabled, coverage_status, review_status
	FROM chain
	ORDER BY fallback_depth
`

const ownTranslationsQuery = `
	SELECT keys.lang_key, translations.translation
	FROM system_lang_key_translations AS translations
	JOIN system_lang_keys AS keys ON keys.id = translations.lang_key_id
	WHERE translations.language_code = $1
`

const ownTranslationQuery = `
	SELECT translations.translation
	FROM system_lang_key_translations AS translations
	JOIN system_lang_keys AS keys ON keys.id = translations.lang_key_id
	WHERE translations.language_code = $1
	  AND keys.lang_key = $2
`

func readLanguageChain(ctx context.Context, queryer uiLanguageQueryer, languageCode string) ([]languageChainLink, error) {
	if queryer == nil {
		return nil, errors.New("language registry is unavailable")
	}
	rows, err := queryer.QueryContext(ctx, languageChainQuery, languageCode)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	chain := make([]languageChainLink, 0, 2)
	for rows.Next() {
		var link languageChainLink
		var setting uiLanguageSetting
		if err := rows.Scan(&link.code, &link.enabled, &setting.CoverageStatus, &setting.ReviewStatus); err != nil {
			return nil, err
		}
		link.withheld = !link.enabled && languageCopyPublishable(setting)
		chain = append(chain, link)
	}
	return chain, rows.Err()
}

// servingLanguages returns the languages whose copy serves the first language of
// chain, in the order their copy wins. A language that is ready to publish but
// switched off is withheld: asked for directly, the answer is empty, exactly as
// for a language the site does not know, and as a fallback it is skipped.
// Japanese is in every registry, complete, but on only where a site turned it
// on, so a Japanese browser elsewhere keeps what it was shown before Japanese
// existed. An unfinished language (the Chinese variants) keeps being served its
// partial copy whether or not it is switched on, as before.
func servingLanguages(chain []languageChainLink) []string {
	if len(chain) == 0 || chain[0].withheld {
		return nil
	}
	codes := make([]string, 0, len(chain))
	for _, link := range chain {
		if !link.withheld {
			codes = append(codes, link.code)
		}
	}
	return codes
}

// readChainServedTranslationMap returns the copy a language without a column of
// its own is served: for each serving language in chain order, that language's
// own copy fills the keys still missing. A language with a column of its own
// (English, Finnish) offers its column first and then its own row of the
// normalized table, exactly as readServedKey does for one key, so the English a
// site keeps in its column reaches a Japanese reader and the bulk map and a
// single key always agree.
func readChainServedTranslationMap(ctx context.Context, languageCode string) (map[string]string, error) {
	chain, err := readLanguageChain(ctx, backend.Db, languageCode)
	if err != nil {
		return nil, err
	}
	served := make(map[string]string)
	for _, code := range servingLanguages(chain) {
		if _, ownColumn := legacyLanguageColumns[code]; ownColumn {
			column, err := readLegacyTranslationMap(code)
			if err != nil {
				return nil, err
			}
			served = fillGapsFromAuthoredTranslations(served, column)
		}
		own, err := readOwnTranslationMap(ctx, code)
		if err != nil {
			return nil, err
		}
		served = fillGapsFromAuthoredTranslations(served, own)
	}
	return served, nil
}

func readOwnTranslationMap(ctx context.Context, languageCode string) (map[string]string, error) {
	rows, err := backend.Db.QueryContext(ctx, ownTranslationsQuery, languageCode)
	if err != nil {
		return nil, err
	}
	return translationMapFromRows(rows)
}

// readChainServedTranslation is readChainServedTranslationMap for one key. It
// answers "" when no serving language has copy for the key.
func readChainServedTranslation(ctx context.Context, languageCode string, langKey string) (string, error) {
	chain, err := readLanguageChain(ctx, backend.Db, languageCode)
	if err != nil {
		return "", err
	}
	for _, code := range servingLanguages(chain) {
		value, err := readServedKey(ctx, code, langKey)
		if err != nil {
			return "", err
		}
		if value != "" {
			return value, nil
		}
	}
	return "", nil
}

// readServedKey reads one key in one language without fallbacks: the language's
// own column first where it has one, then its row of the normalized table.
func readServedKey(ctx context.Context, languageCode string, langKey string) (string, error) {
	if column, ownColumn := legacyLanguageColumns[languageCode]; ownColumn {
		var value sql.NullString
		err := backend.Db.QueryRowContext(ctx,
			`SELECT `+pq.QuoteIdentifier(column)+` FROM system_lang_keys WHERE lang_key = $1`, langKey).Scan(&value)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return "", err
		}
		if text := strings.TrimSpace(value.String); text != "" {
			return text, nil
		}
	}
	var value sql.NullString
	err := backend.Db.QueryRowContext(ctx, ownTranslationQuery, languageCode, langKey).Scan(&value)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	return strings.TrimSpace(value.String), nil
}
