-- Seed the unset-default interface copy for saved dataset sorting.
-- Bridges the Sort by star tooltip and success notices with reviewed Finnish and English rows.
-- Exists so a new or upgraded installation receives the same wording without overwriting site edits.
-- VERSION_DB: 9.13.26
-- VERSION_DB_OWNER: 20261227000109_record_database_release_sort_default_unset.sql

WITH authored_keys(lang_key, fi, en, creation_spec) AS (
    VALUES
        ('sort_unset_default', 'Poista oletus', 'Unset default', 'Hover action on the saved dataset sorting default star.'),
        ('sort_default_unset_for_me', 'Lajitteluoletus poistettiin.', 'Sorting default was removed.', 'Success notice after removing a personal dataset sorting default.'),
        ('sort_default_unset_for_everyone', 'Lajitteluoletus poistettiin kaikilta.', 'Sorting default was removed for everyone.', 'Success notice after removing a site-wide dataset sorting default.'),
        ('sort_set_my_default', 'Aseta omaksi oletukseksi', 'Set as my default', 'Hover action that saves the reader''s own dataset sorting default.'),
        ('sort_unset_my_default', 'Poista oma oletus', 'Unset my default', 'Hover action that removes the reader''s own dataset sorting default.'),
        ('sort_set_default_for_everyone', 'Aseta kaikkien perusoletukseksi', 'Set default for everyone', 'Hover action that saves the site-wide dataset sorting default.'),
        ('sort_unset_default_for_everyone', 'Poista kaikkien perusoletus', 'Unset default for everyone', 'Hover action that removes the site-wide dataset sorting default.'),
        ('sort_default_for_everyone_indicator', 'Kaikkien perusoletus', 'Default for everyone', 'Passive label on the site-wide dataset sorting default.')
)
INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, creation_spec)
SELECT lang_key, fi, en, creation_spec
FROM authored_keys
ON CONFLICT (lang_key) DO UPDATE
SET fi = CASE WHEN NULLIF(btrim(existing.fi), '') IS NULL THEN EXCLUDED.fi ELSE existing.fi END,
    en = CASE WHEN NULLIF(btrim(existing.en), '') IS NULL THEN EXCLUDED.en ELSE existing.en END,
    creation_spec = CASE WHEN NULLIF(btrim(existing.creation_spec), '') IS NULL
                         THEN EXCLUDED.creation_spec ELSE existing.creation_spec END,
    updated = now()
WHERE NULLIF(btrim(existing.fi), '') IS NULL
   OR NULLIF(btrim(existing.en), '') IS NULL
   OR NULLIF(btrim(existing.creation_spec), '') IS NULL;

WITH authored_translations(lang_key, language_code, translation) AS (
    VALUES
        ('sort_unset_default', 'en', 'Unset default'),
        ('sort_unset_default', 'fi', 'Poista oletus'),
        ('sort_default_unset_for_me', 'en', 'Sorting default was removed.'),
        ('sort_default_unset_for_me', 'fi', 'Lajitteluoletus poistettiin.'),
        ('sort_default_unset_for_everyone', 'en', 'Sorting default was removed for everyone.'),
        ('sort_default_unset_for_everyone', 'fi', 'Lajitteluoletus poistettiin kaikilta.'),
        ('sort_set_my_default', 'en', 'Set as my default'),
        ('sort_set_my_default', 'fi', 'Aseta omaksi oletukseksi'),
        ('sort_set_my_default', 'zh-CN', '设为我的默认'),
        ('sort_set_my_default', 'zh-TW', '設為我的預設'),
        ('sort_set_my_default', 'zh-HK', '設為我嘅預設'),
        ('sort_unset_my_default', 'en', 'Unset my default'),
        ('sort_unset_my_default', 'fi', 'Poista oma oletus'),
        ('sort_unset_my_default', 'zh-CN', '取消我的默认'),
        ('sort_unset_my_default', 'zh-TW', '取消我的預設'),
        ('sort_unset_my_default', 'zh-HK', '取消我嘅預設'),
        ('sort_set_default_for_everyone', 'en', 'Set default for everyone'),
        ('sort_set_default_for_everyone', 'fi', 'Aseta kaikkien perusoletukseksi'),
        ('sort_set_default_for_everyone', 'zh-CN', '设为所有人的默认'),
        ('sort_set_default_for_everyone', 'zh-TW', '設為所有人的預設'),
        ('sort_set_default_for_everyone', 'zh-HK', '設為所有人嘅預設'),
        ('sort_unset_default_for_everyone', 'en', 'Unset default for everyone'),
        ('sort_unset_default_for_everyone', 'fi', 'Poista kaikkien perusoletus'),
        ('sort_unset_default_for_everyone', 'zh-CN', '取消所有人的默认'),
        ('sort_unset_default_for_everyone', 'zh-TW', '取消所有人的預設'),
        ('sort_unset_default_for_everyone', 'zh-HK', '取消所有人嘅預設'),
        ('sort_default_for_everyone_indicator', 'en', 'Default for everyone'),
        ('sort_default_for_everyone_indicator', 'fi', 'Kaikkien perusoletus'),
        ('sort_default_for_everyone_indicator', 'zh-CN', '所有人的默认'),
        ('sort_default_for_everyone_indicator', 'zh-TW', '所有人的預設'),
        ('sort_default_for_everyone_indicator', 'zh-HK', '所有人嘅預設')
)
INSERT INTO public.system_lang_key_translations AS existing (
    lang_key_id, language_code, translation, source_kind, review_status
)
SELECT keys.id, authored.language_code, authored.translation, 'manual', 'approved'
FROM authored_translations AS authored
JOIN public.system_lang_keys AS keys ON keys.lang_key = authored.lang_key
ON CONFLICT (lang_key_id, language_code) DO UPDATE
SET translation = EXCLUDED.translation,
    source_kind = EXCLUDED.source_kind,
    review_status = EXCLUDED.review_status,
    updated = now()
WHERE NULLIF(btrim(existing.translation), '') IS NULL;
