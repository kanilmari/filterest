-- Shorten the formula-mode filter label so the three-mode switch stays on one line.
-- VERSION_DB: 9.13.25
-- VERSION_DB_OWNER: 20261226000109_record_database_release_filterbar_panel.sql
-- COMPLETION_MARKER: filter_query_mode_label

UPDATE public.system_lang_keys
SET fi = 'Kaava',
    en = 'Query',
    creation_spec = 'Tooltip and accessible name for the filter mode that accepts a query.'
WHERE lang_key = 'filter_mode_condition_expression';

UPDATE public.system_lang_key_translations AS translations
SET translation = copy.translation,
    source_kind = 'manual',
    review_status = CASE WHEN copy.language_code IN ('fi', 'en') THEN 'approved' ELSE 'needs_review' END
FROM public.system_lang_keys keys
JOIN (VALUES
    ('fi', 'Kaava'),
    ('en', 'Query'),
    ('zh-CN', '查询'),
    ('zh-TW', '查詢'),
    ('zh-HK', '查詢'),
    ('ja', 'クエリ')
) AS copy(language_code, translation) ON TRUE
WHERE translations.lang_key_id = keys.id
  AND keys.lang_key = 'filter_mode_condition_expression'
  AND translations.language_code = copy.language_code;

INSERT INTO public.system_data_repair_records (migration, action, detail)
SELECT 'filter_query_mode_label', 'completed', '{"file":"20261226000101_shorten_filter_query_mode_label.sql"}'::jsonb
WHERE NOT EXISTS (SELECT 1 FROM public.system_data_repair_records
    WHERE migration = 'filter_query_mode_label' AND action = 'completed');
