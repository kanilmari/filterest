-- 20261207011100_replace_login_privacy_acceptance_with_link.sql
-- Replaces the sign-in page's required privacy acceptance with a plain link that opens the notice (owner decision K111).
-- Signing in never needed the acceptance: the notices rely on legitimate interest or legal obligation, and the server
-- never stored the tick. Adds the link text in every shipped language. The four acceptance keys stay in existing
-- databases, because automatic language-key retirement is paused (lang_key_lifecycle.md, retirement records); a new
-- installation no longer seeds them. A new installation runs this file after its language sources.
-- VERSION_DB: 9.13.17
-- VERSION_DB_OWNER: 20261207011199_record_database_release_privacy_retention.sql

WITH authored_keys(lang_key, fi, en, ch, yue, creation_spec) AS (
    VALUES (
        'privacy_notice_login_read_link',
        'Lue tietosuojaseloste',
        'Read the privacy notice',
        '阅读隐私声明',
        '閱讀私隱聲明',
        'Sign-in page link that opens the privacy notice; reading it is not required to sign in (K111).'
    )
)
INSERT INTO public.system_lang_keys (lang_key, fi, en, ch, yue, creation_spec)
SELECT authored.lang_key, authored.fi, authored.en, authored.ch, authored.yue, authored.creation_spec
FROM authored_keys AS authored
WHERE NOT EXISTS (
    SELECT 1 FROM public.system_lang_keys AS existing WHERE existing.lang_key = authored.lang_key
);

-- Translations already present (an earlier run, or a site's own edit) keep their text and status.
WITH authored_translations(lang_key, language_code, translation, review_status) AS (
    VALUES
        ('privacy_notice_login_read_link', 'fi', 'Lue tietosuojaseloste', 'approved'),
        ('privacy_notice_login_read_link', 'en', 'Read the privacy notice', 'approved'),
        ('privacy_notice_login_read_link', 'zh-CN', '阅读隐私声明', 'needs_review'),
        ('privacy_notice_login_read_link', 'zh-TW', '閱讀隱私權聲明', 'needs_review'),
        ('privacy_notice_login_read_link', 'zh-HK', '閱讀私隱聲明', 'needs_review')
), resolved AS (
    SELECT keys.id AS lang_key_id, authored.language_code, authored.translation, authored.review_status
    FROM authored_translations AS authored
    JOIN public.system_lang_keys AS keys ON keys.lang_key = authored.lang_key
    JOIN public.system_languages AS languages ON languages.language_code = authored.language_code
)
INSERT INTO public.system_lang_key_translations (lang_key_id, language_code, translation, source_kind, review_status)
SELECT resolved.lang_key_id, resolved.language_code, resolved.translation, 'manual', resolved.review_status
FROM resolved
WHERE NOT EXISTS (
    SELECT 1 FROM public.system_lang_key_translations AS existing
    WHERE existing.lang_key_id = resolved.lang_key_id
      AND existing.language_code = resolved.language_code
);

