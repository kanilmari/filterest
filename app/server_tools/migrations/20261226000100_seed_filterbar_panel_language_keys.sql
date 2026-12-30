-- Seed compact filter-panel hide, clear-range, and from/to labels.
-- VERSION_DB: 9.13.25
-- VERSION_DB_OWNER: 20261226000109_record_database_release_filterbar_panel.sql
-- COMPLETION_MARKER: filterbar_panel_language_keys

WITH copy(lang_key, fi, en, zh_cn, zh_tw, zh_hk, ja) AS (VALUES
    ('filterbar_hide_panel',
     'Piilota suodatuspalkki',
     'Hide filter bar',
     '隐藏筛选栏',
     '隱藏篩選列',
     '隱藏篩選列',
     'フィルターバーを隠す'),
    ('filter_range_from',
     'Alkaen',
     'From',
     '开始',
     '開始',
     '開始',
     '開始'),
    ('filter_range_to',
     'Päättyen',
     'To',
     '结束',
     '結束',
     '結束',
     '終了')
), written AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, creation_spec)
    SELECT lang_key, fi, en, 'Compact filterbar hide control and date-range field labels.' FROM copy
    ON CONFLICT (lang_key) DO UPDATE
    SET fi = CASE WHEN NULLIF(btrim(existing.fi), '') IS NULL THEN EXCLUDED.fi ELSE existing.fi END,
        en = CASE WHEN NULLIF(btrim(existing.en), '') IS NULL THEN EXCLUDED.en ELSE existing.en END
    WHERE NULLIF(btrim(existing.fi), '') IS NULL OR NULLIF(btrim(existing.en), '') IS NULL
    RETURNING id, lang_key, fi, en
), served AS (
    SELECT * FROM written UNION ALL
    SELECT k.id, k.lang_key, k.fi, k.en FROM public.system_lang_keys k JOIN copy USING (lang_key)
    WHERE k.id NOT IN (SELECT id FROM written)
)
INSERT INTO public.system_lang_key_translations AS existing
    (lang_key_id, language_code, translation, source_kind, review_status)
SELECT s.id, translated.language_code, translated.translation, 'manual',
       CASE WHEN translated.language_code IN ('fi', 'en') THEN 'approved' ELSE 'needs_review' END
FROM served s
JOIN copy USING (lang_key)
CROSS JOIN LATERAL (VALUES
    ('fi', s.fi),
    ('en', s.en),
    ('zh-CN', copy.zh_cn),
    ('zh-TW', copy.zh_tw),
    ('zh-HK', copy.zh_hk),
    ('ja', copy.ja)
) AS translated(language_code, translation)
JOIN public.system_languages language ON language.language_code = translated.language_code
WHERE NULLIF(btrim(translated.translation), '') IS NOT NULL
ON CONFLICT (lang_key_id, language_code) DO UPDATE
SET translation = EXCLUDED.translation, source_kind = EXCLUDED.source_kind, review_status = EXCLUDED.review_status
WHERE NULLIF(btrim(existing.translation), '') IS NULL;

INSERT INTO public.system_lang_key_sources
    (lang_key_id, source_type, source_high, source_low, usage_explanation, last_seen)
SELECT keys.id, 'code', source.source_high, '', source.explanation, CURRENT_DATE
FROM public.system_lang_keys keys
JOIN (VALUES
    ('filterbar_hide_panel',
     'frontend/core_components/filterbar/filter_bar_builder.js',
     'Accessible name of the sidebar hide button that collapses the filter bar.'),
    ('filter_range_from',
     'frontend/core_components/filterbar/filter_list/filter_column_input_builder.js',
     'Visible label above the start value of a date or numeric range filter.'),
    ('filter_range_to',
     'frontend/core_components/filterbar/filter_list/filter_column_input_builder.js',
     'Visible label above the end value of a date or numeric range filter.')
) AS source(lang_key, source_high, explanation) ON source.lang_key = keys.lang_key
ON CONFLICT (lang_key_id, source_type, source_high) DO NOTHING;

INSERT INTO public.system_data_repair_records (migration, action, detail)
SELECT 'filterbar_panel_language_keys', 'completed', '{"file":"20261226000100_seed_filterbar_panel_language_keys.sql"}'::jsonb
WHERE NOT EXISTS (SELECT 1 FROM public.system_data_repair_records
    WHERE migration = 'filterbar_panel_language_keys' AND action = 'completed');
