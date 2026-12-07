-- 20261207019401_seed_row_submission_language_keys.sql
-- Seeds the two refusals of a resent new-row save in Finnish and English (#194).
-- Connects the add-row receipt refusals with the request pipeline's reason key.
-- Preserve previously authored nonblank translations on update and replay.
-- VERSION_DB: 9.13.18
-- VERSION_DB_OWNER: 20261207019409_record_database_release_row_submission_receipts.sql
WITH copy(lang_key, fi, en) AS (VALUES
    ('row_submission_attempt_conflict',
     'Tämä lomake on jo tallennettu toisenlaisella sisällöllä. Sulje lomake ja tarkista rivi taulukosta.',
     'This form was already saved with different content. Close the form and check the row in the table.'),
    ('row_submission_attempt_in_progress',
     'Lomakkeen edellinen tallennus on vielä kesken. Odota hetki ja tallenna uudelleen.',
     'The previous save of this form is still in progress. Wait a moment and save again.')
), written AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, creation_spec)
    SELECT lang_key, fi, en, 'Add-row form: refusal of a resent save (#194).' FROM copy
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
SELECT s.id, translated.language_code, translated.translation, 'manual', 'approved'
FROM served s
CROSS JOIN LATERAL (VALUES ('fi', s.fi), ('en', s.en)) AS translated(language_code, translation)
JOIN public.system_languages language ON language.language_code = translated.language_code
WHERE NULLIF(btrim(translated.translation), '') IS NOT NULL
ON CONFLICT (lang_key_id, language_code) DO UPDATE
SET translation = EXCLUDED.translation, source_kind = EXCLUDED.source_kind, review_status = EXCLUDED.review_status
WHERE NULLIF(btrim(existing.translation), '') IS NULL;

INSERT INTO public.system_lang_key_sources
    (lang_key_id, source_type, source_high, source_low, usage_explanation, last_seen)
SELECT keys.id, 'code', 'backend/core_components/dynamic_table_tools/dtt_1_row_crud/dtt_1_row_create/add_row_submission_receipt.go', '', source.explanation, CURRENT_DATE
FROM public.system_lang_keys keys
JOIN (VALUES
    ('row_submission_attempt_conflict', 'Refusal when a resent add-row save carries the attempt id of an earlier save with other content.'),
    ('row_submission_attempt_in_progress', 'Refusal when a resent add-row save gives up waiting for the first attempt with the same id.')
) AS source(lang_key, explanation) ON source.lang_key = keys.lang_key
ON CONFLICT (lang_key_id, source_type, source_high) DO NOTHING;
