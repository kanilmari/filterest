-- Generated dummy seed data for the testing fixture bundle.
-- The rows below are harmless placeholders, not production data.

INSERT INTO public.system_user_groups (id, name, created, updated, creation_spec) VALUES
  (1, 'admins', '2026-03-29 00:00:00+00', '2026-05-21 00:00:00+00', 'public fixture seed'),
  (2, 'users', '2026-03-29 00:00:00+00', '2026-05-21 00:00:00+00', 'public fixture seed'),
  (3, 'guests', '2026-03-29 00:00:00+00', '2026-05-21 00:00:00+00', 'public fixture seed');

INSERT INTO public.system_users (id, username, full_name, created, updated, enabled, privileged, main_group_id, creation_spec, bio_social_medias, website, admin_access_allowed) VALUES
  (1, 'system_guest', 'System Guest', '2026-03-29 00:00:00+00', '2026-08-04 00:00:00+00', TRUE, FALSE, 3, 'Anonymous browsing identity required by the Filterest runtime', '', '', FALSE);

INSERT INTO public.system_user_group_memberships (user_id, group_id, created, updated, id, creation_spec) VALUES
  (1, 3, '2026-03-29 00:00:00', '2026-08-04 00:00:00', 1001, 'public fixture seed');

INSERT INTO public.system_table_folders (id, folder_name, folder_description, created, updated, parent_id, creation_spec, is_current_project, admin_user_id, tab_order_json) VALUES
  (1, 'database', 'Curated public Filterest fixtures', '2026-03-29', '2026-08-04', NULL, 'public fixture seed', TRUE, NULL, '[{"tab_id":"palvelukatalogi","sort_order":1},{"tab_id":"riskienhallinta","sort_order":2},{"tab_id":"dokumentaatio","sort_order":3},{"tab_id":"tiketit","sort_order":4}]'::jsonb);

INSERT INTO public.system_db_tables (id, table_name, description, table_uid, cached_oid, folder_id, created, updated, creation_spec, default_view_id, schema_name, multi_lang_embeddings, is_default, filterbar_visible_by_default, is_removable, is_main_table, is_about_table, fk_display_column, icon_key) VALUES
  (101, 'system_users', 'Filterest users', 101, NULL, 1, '2026-03-29 00:00:00', '2026-08-04 00:00:00', 'public fixture seed', NULL, 'public', FALSE, FALSE, TRUE, FALSE, TRUE, FALSE, 'full_name', 'users'),
  (102, 'system_config', 'Fixture config', 102, NULL, 1, '2026-03-29 00:00:00', '2026-03-29 00:00:00', 'public fixture seed', NULL, 'public', FALSE, FALSE, TRUE, FALSE, TRUE, FALSE, 'key', 'settings');


INSERT INTO public.system_config (id, key, json_value, created, updated, creation_spec, boolean_value, text_value, int_value, value_type) VALUES
  (3001, 'login_to_browse', '{"value": false}'::jsonb, '2026-03-29 00:00:00', '2026-03-29 00:00:00', 'public fixture seed', FALSE, 'false', NULL, 2),
  (3002, 'site_name', '{"value": ""}'::jsonb, '2026-03-29 00:00:00', '2026-08-04 00:00:00', 'Administrator-owned browser-facing identity selected during First Run.', NULL, '', NULL, 6);









INSERT INTO public.system_config (id, key, json_value, created, updated, creation_spec, boolean_value, text_value, int_value, value_type) VALUES
  (3003, 'results_load_amount', '{"value": 50}'::jsonb, '2026-03-29 00:00:00', '2026-03-29 00:00:00', 'public fixture seed', NULL, '50', 50, 1),
  (3004, 'instance_kind', '{"value": "filterest_sibling"}'::jsonb, '2026-05-21 00:00:00', '2026-05-21 00:00:00', 'public fixture seed', NULL, 'filterest_sibling', NULL, 6),
  (3005, 'overwrite_possible', '{"value": true}'::jsonb, '2026-05-21 00:00:00', '2026-05-21 00:00:00', 'public fixture seed', TRUE, 'true', NULL, 2),
  (3006, 'dev_rate_limiting_off', '{"value": true}'::jsonb, '2026-05-21 00:00:00', '2026-05-21 00:00:00', 'public fixture seed', TRUE, 'true', NULL, 2),
  (3007, 'use_minified_js_css_in_dev_env', '{"value": false}'::jsonb, '2026-05-21 00:00:00', '2026-05-21 00:00:00', 'public fixture seed', FALSE, 'false', NULL, 2),
  (3008, 'first_run', '{"value": true}'::jsonb, '2026-08-03 00:00:00', '2026-08-03 00:00:00', 'Controls the one-time browser form for creating the first login-ready administrator. It is closed atomically after successful account creation.', TRUE, 'true', NULL, 2),
  (3009, 'installation_environment', '{"value": ""}'::jsonb, '2026-08-04 00:00:00', '2026-08-04 00:00:00', 'User-facing installation purpose selected during First Run. Empty preserves the deployment-defined fallback until First Run saves an explicit choice.', NULL, '', NULL, 6),
  (3010, 'registration_enabled', '{"value": true}'::jsonb, '2026-08-19 00:00:00', '2026-08-19 00:00:00', 'Administrator-owned self-registration availability setting.', TRUE, 'true', NULL, 2),
  (3011, 'view_admin_cover_image_test_palette', '{"value": true}'::jsonb, '2026-08-20 00:00:00', '2026-08-20 00:00:00', 'Temporary administrator-only dataset cover-image test palette switch.', TRUE, 'true', NULL, 2),
  (3012, 'favicon', '{"value": ""}'::jsonb, '2026-08-22 00:00:00', '2026-08-22 00:00:00', 'Optional favicon PNG filename from frontend/icons/site_favicons; empty uses site-name initials and then Filterest F.', NULL, '', NULL, 6);

-- K205 preserves ordinary accounts' existing name policy on every fresh site.
INSERT INTO public.system_config (key, boolean_value, json_value, text_value, value_type, creation_spec)
VALUES ('display_name_may_equal_login_name', true, '{"value":true}', 'true', 2,
    'Ordinary accounts may use the same display and login name; administrators must use different names.')
ON CONFLICT (key) DO NOTHING;

INSERT INTO public.system_functions (
  id, name, disabled, created, updated, "package", specific_table_related,
  creation_spec, rate_limit_amount, rate_limit_minutes, url_route_endpoint, ui_only
) VALUES
  (4001, 'system_table_tools.GetGroupedTables', FALSE, '2026-05-21 00:00:00', '2026-05-21 00:00:00', 'system_table_tools', FALSE, 'public fixture seed', 200, 20, '/api/datasets', FALSE),
  (4002, 'router.GetDatasetAliasesHandler', TRUE, '2026-05-21 00:00:00', '2026-05-21 00:00:00', 'router', FALSE, 'public fixture seed', 200, 20, '/api/dataset-aliases', FALSE),
  (4003, 'system_table_tools.GetFilterbarSectionLayoutHandler', FALSE, '2026-05-21 00:00:00', '2026-05-21 00:00:00', 'system_table_tools', FALSE, 'public fixture seed', 200, 20, '/api/filterbar-section-layout', FALSE),
  (4010, 'dtt_1_row_read.GetResultsHandlerWrapper', FALSE, '2026-05-21 00:00:00', '2026-05-21 00:00:00', 'dtt_1_row_read', TRUE, 'public fixture seed', 200, 20, '/api/get-results', FALSE),
  (4011, 'dtt_1_row_read.GetRowCountHandlerWrapper', FALSE, '2026-05-21 00:00:00', '2026-05-21 00:00:00', 'dtt_1_row_read', TRUE, 'public fixture seed', 200, 20, '/api/get-row-count', FALSE),
  (4012, 'dtt_1_row_read.GetFilterOptionsHandler', FALSE, '2026-05-21 00:00:00', '2026-05-21 00:00:00', 'dtt_1_row_read', TRUE, 'public fixture seed', 200, 20, '/api/get-filter-options', FALSE),
  (4013, 'dtt_1_row_read.GetIntelligentResultsHandlerWrapper', FALSE, '2026-05-21 00:00:00', '2026-05-21 00:00:00', 'dtt_1_row_read', TRUE, 'public fixture seed', 200, 20, '/api/get-intelligent-results', FALSE),
  (4014, 'dtt_1_row_read.GetResultsVector', FALSE, '2026-05-21 00:00:00', '2026-05-21 00:00:00', 'dtt_1_row_read', TRUE, 'public fixture seed', 200, 20, '/api/get-results-vector', FALSE),
  (4015, 'dtt_3_table_read.GetTableViewHandlerWrapper', FALSE, '2026-05-21 00:00:00', '2026-05-21 00:00:00', 'dtt_3_table_read', TRUE, 'public fixture seed', 200, 20, '/api/get-metadata', FALSE),
  (4016, 'dtt_2_column_crud.GetTableColumnsHandler', FALSE, '2026-05-21 00:00:00', '2026-05-21 00:00:00', 'dtt_2_column_crud', TRUE, 'public fixture seed', 200, 20, '/api/dataset-columns/', FALSE),
  (4017, 'dtt_1_row_read.GetDynamicChildItemsHandler', FALSE, '2026-05-21 00:00:00', '2026-05-21 00:00:00', 'dtt_1_row_read', TRUE, 'public fixture seed', 200, 20, '/api/fetch-dynamic-children', FALSE),
  (4020, 'dtt_crud_workflows.CreateTableHandler', FALSE, '2026-08-17 00:00:00', '2026-08-17 00:00:00', 'dtt_crud_workflows', FALSE, 'public fixture seed', 200, 20, '/api/create_dataset', FALSE),
  (4021, 'dtt_crud_workflows.ModifyColumnsHandler', FALSE, '2026-08-17 00:00:00', '2026-08-17 00:00:00', 'dtt_crud_workflows', TRUE, 'public fixture seed', 200, 20, '/api/modify-columns', FALSE),
  (4022, 'dtt_3_table_delete.DropTableHandler', FALSE, '2026-08-17 00:00:00', '2026-08-17 00:00:00', 'dtt_3_table_delete', TRUE, 'public fixture seed', 200, 20, '/api/drop-dataset', FALSE),
  (4023, 'system_table_tools.GetCardVisibilityHandler', FALSE, '2026-08-17 00:00:00', '2026-08-17 00:00:00', 'system_table_tools', FALSE, 'public fixture seed', 200, 20, '/api/card-visibility/', FALSE),
  (4024, 'system_table_tools.UpdateCardVisibilityHandler', FALSE, '2026-08-17 00:00:00', '2026-08-17 00:00:00', 'system_table_tools', FALSE, 'public fixture seed', 200, 20, '/api/card-visibility/update', FALSE),
  (4025, 'lang.GetPublicUILanguagesHandler', FALSE, '2026-08-17 00:00:00', '2026-08-17 00:00:00', 'lang', FALSE, 'public fixture seed', 200, 20, '/api/ui-languages', FALSE),
  (4026, 'lang.AdminUILanguagesHandler', FALSE, '2026-08-17 00:00:00', '2026-08-17 00:00:00', 'lang', FALSE, 'public fixture seed', 200, 20, '/api/admin/ui-languages', FALSE),
  (4027, 'system_table_tools.GetDatasetSortDefaultHandler', FALSE, '2026-08-18 00:00:00', '2026-08-18 00:00:00', 'system_table_tools', FALSE, 'public fixture seed', 300, 20, '/api/dataset-sort-default', FALSE),
  (4028, 'system_table_tools.SaveDatasetSortDefaultHandler', FALSE, '2026-08-18 00:00:00', '2026-08-18 00:00:00', 'system_table_tools', FALSE, 'public fixture seed', 300, 20, '/api/admin/dataset-sort-default', FALSE),
  (4029, 'system_table_tools.GetAdminUIFeatureFlagsHandler', FALSE, '2026-08-20 00:00:00', '2026-08-20 00:00:00', 'system_table_tools', FALSE, 'public fixture seed', 200, 20, '/api/admin/ui-feature-flags', FALSE);

INSERT INTO public.system_group_table_func_rights (
  user_group_id, function_id, target_schema_name, creation_spec, target_table_uid
)
SELECT group_ids.user_group_id, functions.id, 'public', 'public fixture seed', NULL
FROM (VALUES (1), (2), (3)) AS group_ids(user_group_id)
JOIN public.system_functions functions
  ON functions.name IN (
    'system_table_tools.GetGroupedTables',
    'system_table_tools.GetFilterbarSectionLayoutHandler'
  );

INSERT INTO public.system_group_table_func_rights (
  user_group_id, function_id, target_schema_name, creation_spec, target_table_uid
)
SELECT 1, functions.id, 'public', 'public fixture seed', NULL
FROM public.system_functions functions
WHERE functions.name IN (
  'dtt_crud_workflows.CreateTableHandler',
  'system_table_tools.GetCardVisibilityHandler',
  'system_table_tools.UpdateCardVisibilityHandler',
  'lang.AdminUILanguagesHandler',
  'system_table_tools.SaveDatasetSortDefaultHandler',
  'system_table_tools.GetAdminUIFeatureFlagsHandler'
);

INSERT INTO public.system_group_table_func_rights (
  user_group_id, function_id, target_schema_name, creation_spec, target_table_uid
)
SELECT 1, functions.id, 'public', 'public fixture seed', 102
FROM public.system_functions functions
WHERE functions.disabled IS FALSE
  AND COALESCE(functions.specific_table_related, TRUE) IS TRUE;

INSERT INTO public.system_lang_keys (lang_key, fi, en, ch, creation_spec) VALUES
  ('select_menu_language', 'Valitse kieli', 'Select language', '选择语言', 'public fixture seed'),
  ('login', 'Kirjaudu', 'Login', '登录', 'public fixture seed'),
  ('forgot_password', 'Unohtuiko salasana?', 'Forgot password?', 'Forgot password?', 'public fixture seed'),
  ('back_to_login', 'Takaisin kirjautumiseen', 'Back to login', 'Back to login', 'public fixture seed'),
  ('resend_code', 'Lähetä koodi uudelleen', 'Resend code', 'Resend code', 'public fixture seed'),
  ('search', 'Haku', 'Search', 'Search', 'public fixture seed'),
  ('sort_by', 'Järjestä', 'Sort by', 'Sort by', 'public fixture seed'),
  ('search_relevance', 'Hakurelevanssi', 'Search relevance', 'Search relevance', 'public fixture seed'),
  ('reset_search', 'Tyhjennä haku', 'Reset search', 'Reset search', 'public fixture seed'),
  ('filters', 'Suodattimet', 'Filters', 'Filters', 'public fixture seed'),
  ('filterbar_filter_results', 'Suodata tuloksia', 'Filter results', '筛选结果', 'public fixture seed'),
  ('filterbar_view_content_as', 'Näytä sisältö muodossa…', 'View content as…', '内容显示方式…', 'public fixture seed'),
  ('filterbar_add_manage_content', 'Lisää ja hallitse sisältöä', 'Add & manage content', '添加和管理内容', 'public fixture seed'),
  ('filterbar_select_visible_fields', 'Valitse näkyvät kentät', 'Select visible fields', '选择可见字段', 'public fixture seed'),
  ('text_search', 'Tekstihaku', 'Text search', 'Text search', 'public fixture seed'),
  ('created', 'Luotu', 'Created', 'Created', 'public fixture seed'),
  ('updated', 'Päivitetty', 'Updated', 'Updated', 'public fixture seed'),
  ('header', 'Otsikko', 'Header', 'Header', 'public fixture seed'),
  ('search_for_header', 'Hae otsikosta', 'Search for header', 'Search for header', 'public fixture seed'),
  ('description', 'Kuvaus', 'Description', 'Description', 'public fixture seed'),
  ('search_for_description', 'Hae kuvauksesta', 'Search for description', 'Search for description', 'public fixture seed'),
  ('id', 'Id', 'Id', 'Id', 'public fixture seed'),
  ('user_id', 'Käyttäjän id', 'User id', 'User id', 'public fixture seed'),
  ('cached_image', 'Kuva', 'Image', 'Image', 'public fixture seed'),
  ('search_for_cached_image', 'Hae kuvasta', 'Search for image', 'Search for image', 'public fixture seed'),
  ('openai_embedding', 'OpenAI-upotus', 'OpenAI embedding', 'OpenAI embedding', 'public fixture seed'),
  ('search_for_openai_embedding', 'Hae OpenAI-upotuksesta', 'Search for OpenAI embedding', 'Search for OpenAI embedding', 'public fixture seed'),
  ('keywords_static', 'Avainsanat', 'Keywords', 'Keywords', 'public fixture seed'),
  ('search_for_keywords_static', 'Hae avainsanoista', 'Search for keywords', 'Search for keywords', 'public fixture seed'),
  ('type_of_operation', 'Toiminnan tyyppi', 'Type of operation', 'Type of operation', 'public fixture seed'),
  ('search_for_type_of_operation', 'Hae toiminnan tyypistä', 'Search for type of operation', 'Search for type of operation', 'public fixture seed'),
  ('website', 'Verkkosivusto', 'Website', 'Website', 'public fixture seed'),
  ('search_for_website', 'Hae verkkosivustosta', 'Search for website', 'Search for website', 'public fixture seed'),
  ('contact_details', 'Yhteystiedot', 'Contact details', 'Contact details', 'public fixture seed'),
  ('search_for_contact_details', 'Hae yhteystiedoista', 'Search for contact details', 'Search for contact details', 'public fixture seed'),
  ('association_type_id', 'Yhdistystyypin id', 'Association type id', 'Association type id', 'public fixture seed'),
  ('assoc_t_name_cached', 'Yhdistystyypin nimi', 'Association type name', 'Association type name', 'public fixture seed'),
  ('search_for_assoc_t_name_cached', 'Hae yhdistystyypin nimestä', 'Search for association type name', 'Search for association type name', 'public fixture seed'),
  ('cached_username', 'Käyttäjänimi', 'Username', 'Username', 'public fixture seed'),
  ('search_for_cached_username', 'Hae käyttäjänimestä', 'Search for username', 'Search for username', 'public fixture seed'),
  ('locality', 'Paikkakunta', 'Locality', 'Locality', 'public fixture seed'),
  ('search_for_locality', 'Hae paikkakunnasta', 'Search for locality', 'Search for locality', 'public fixture seed'),
  ('national_corporation_identifier', 'Y-tunnus', 'National corporation identifier', 'National corporation identifier', 'public fixture seed'),
  ('search_for_national_corporation_identifier', 'Hae y-tunnuksesta', 'Search for national corporation identifier', 'Search for national corporation identifier', 'public fixture seed'),
  ('view_count', 'Näyttökerrat', 'View count', 'View count', 'public fixture seed'),
  ('paid_views_left', 'Maksettuja näyttökertoja jäljellä', 'Paid views left', 'Paid views left', 'public fixture seed'),
  ('tools', 'Työkalut', 'Tools', 'Tools', 'public fixture seed'),
  ('delete_selected', 'Poista valitut', 'Delete selected', 'Delete selected', 'public fixture seed'),
  ('manage_table_short', 'Hallinnoi', 'Manage', 'Manage', 'public fixture seed'),
  ('show_more', 'Näytä lisää', 'Show more', 'Show more', 'public fixture seed'),
  ('picture_of_target', 'Kuva', 'Picture', 'Picture', 'public fixture seed'),
  ('picture_missing', 'Kuva puuttuu', 'Picture missing', 'Picture missing', 'public fixture seed'),
  ('sort_newest', 'Uusimmat ensin', 'Newest first', 'Newest first', 'public fixture seed'),
  ('sort_oldest', 'Vanhimmat ensin', 'Oldest first', 'Oldest first', 'public fixture seed'),
  ('sort_updated_newest', 'Viimeksi päivitetyt ensin', 'Recently updated first', 'Recently updated first', 'public fixture seed'),
  ('sort_updated_oldest', 'Vanhimmin päivitetyt ensin', 'Least recently updated first', 'Least recently updated first', 'public fixture seed'),
  ('field_sets', 'Kenttäjoukot', 'Field sets', 'Field sets', 'public fixture seed'),
  ('field_set_fields_placeholder', 'Valitse kentät', 'Select fields', 'Select fields', 'public fixture seed'),
  ('search_fields', 'Hae kenttiä', 'Search fields', 'Search fields', 'public fixture seed'),
  ('fields_selected', 'Kenttiä valittu', 'Fields selected', 'Fields selected', 'public fixture seed'),
  ('save_field_set', 'Tallenna kenttäjoukko', 'Save field set', 'Save field set', 'public fixture seed'),
  ('update_field_set', 'Päivitä kenttäjoukko', 'Update field set', 'Update field set', 'public fixture seed'),
  ('clear_selections', 'Tyhjennä valinnat', 'Clear selections', 'Clear selections', 'public fixture seed'),
  ('more_actions', 'Lisätoiminnot', 'More actions', 'More actions', 'public fixture seed'),
  ('save_as_new_field_set', 'Tallenna uutena kenttäjoukkona', 'Save as new field set', 'Save as new field set', 'public fixture seed'),
  ('delete_field_set', 'Poista kenttäjoukko', 'Delete field set', 'Delete field set', 'public fixture seed'),
  ('select_field_set', 'Valitse kenttäjoukko', 'Select field set', 'Select field set', 'public fixture seed'),
  ('select_field_set_first', 'Valitse ensin kenttäjoukko', 'Select a field set first', 'Select a field set first', 'public fixture seed'),
  ('show_hide_column', 'Näytä tai piilota sarake', 'Show or hide column', 'Show or hide column', 'public fixture seed')
ON CONFLICT (lang_key) DO UPDATE
SET fi = EXCLUDED.fi,
    en = EXCLUDED.en,
    ch = EXCLUDED.ch,
    updated = now(),
    creation_spec = EXCLUDED.creation_spec;

UPDATE public.system_lang_keys
SET yue = CASE lang_key
    WHEN 'select_menu_language' THEN '選擇語言'
    WHEN 'login' THEN '登入'
    WHEN 'forgot_password' THEN '唔記得密碼？'
    WHEN 'back_to_login' THEN '返回登入'
    WHEN 'resend_code' THEN '重新傳送驗證碼'
    WHEN 'search' THEN '搜尋'
    WHEN 'sort_by' THEN '排序方式'
    WHEN 'search_relevance' THEN '搜尋相關度'
    WHEN 'reset_search' THEN '清除搜尋'
    WHEN 'filters' THEN '篩選器'
    WHEN 'filterbar_filter_results' THEN '篩選結果'
    WHEN 'filterbar_view_content_as' THEN '內容顯示方式…'
    WHEN 'filterbar_add_manage_content' THEN '新增及管理內容'
    WHEN 'filterbar_select_visible_fields' THEN '選擇顯示欄位'
    WHEN 'text_search' THEN '文字搜尋'
    WHEN 'created' THEN '建立時間'
    WHEN 'updated' THEN '更新時間'
    WHEN 'header' THEN '標題'
    WHEN 'description' THEN '描述'
    WHEN 'show_more' THEN '顯示更多'
    WHEN 'tools' THEN '工具'
    WHEN 'more_actions' THEN '更多操作'
    ELSE COALESCE(NULLIF(yue, ''), en)
END
WHERE yue IS NULL OR yue = '';

-- Separate public sign-in visibility from server-enforced administrator-only access.
INSERT INTO public.system_config (key, boolean_value, json_value, text_value, value_type, creation_spec)
SELECT defaults.key, defaults.enabled, jsonb_build_object('value', defaults.enabled),
       defaults.enabled::text, 2, defaults.description
FROM (VALUES
    ('show_login_button', TRUE, 'Show visitor sign-in entry points. Direct /login remains available when hidden.'),
    ('only_admin_can_login', FALSE, 'Allow sign-in only for enabled administrators with administrator access; also disables effective self-registration.')
) AS defaults(key, enabled, description)
WHERE NOT EXISTS (SELECT 1 FROM public.system_config AS existing WHERE existing.key = defaults.key);
-- runtime.seed.sql
-- Seeds only the public runtime identity and version rows needed on first use.
-- Bridges generated release metadata and the reduced public-safe runtime schema.
-- Exists separately from multilingual mock content so runtime readiness stays explicit.

INSERT INTO public.system_about (id, title, description, admin_approved)
VALUES (
    4,
    'Filterest privacy notice',
    'This generated local preview contains synthetic demonstration data only.',
    TRUE
);

INSERT INTO public.system_config (key, json_value, creation_spec)
SELECT
    'production_update_notice',
    '{
      "schema_version": 1,
      "notice_id": "",
      "state": "cleared",
      "announced_at": "",
      "starts_at": "",
      "expires_at": "",
      "updated_at": ""
    }'::jsonb,
    'Manager-controlled fixed-schema administrator production-update notice; no operator-authored display text.'
WHERE NOT EXISTS (
    SELECT 1 FROM public.system_config WHERE key = 'production_update_notice'
);

INSERT INTO public.system_table_views (name, view_key, status)
VALUES
    ('table', 'table', 'active'),
    ('card', 'card', 'active'),
    ('normal', 'normal', 'active'),
    ('transposed', 'transposed', 'active'),
    ('tree', 'tree', 'active'),
    ('ticket', 'ticket', 'active'),
    ('product_card', 'product_card', 'active'),
    ('calendar', 'calendar', 'active'),
    ('map', 'map', 'active'),
    ('price_chart', 'price_chart', 'active'),
    ('settings', 'settings', 'active'),
    ('cloud_management', 'cloud_management', 'active')
ON CONFLICT (view_key) DO NOTHING;

WITH desired_tables (table_name, display_name, description, fk_display_column) AS (
    VALUES
        ('system_row_groups', 'Row Groups', 'Reusable multilingual row classification groups', 'slug'),
        ('system_row_group_memberships', 'Row Group Memberships', 'Generic assignments from dataset rows to reusable groups', 'id'),
        ('system_column_field_sets', 'Field Collections', 'Reusable personal and shared dataset field collections', 'name'),
        ('system_column_field_set_members', 'Field Collection Members', 'Ordered columns belonging to reusable field collections', 'column_uid'),
        ('system_view_field_set_assignments', 'View Field Assignments', 'Personal and site-default field collections selected for dataset views', 'id'),
        ('system_user_visual_preferences', 'User Visual Preferences', 'Allowlisted account-owned visual preferences', 'theme_mode')
)
INSERT INTO public.system_db_tables (
    table_name, description, cached_oid, folder_id, schema_name,
    fk_display_column, filterbar_visible_by_default, is_removable,
    display_name, sql_dump_policy
)
SELECT desired.table_name,
       desired.description,
       classes.oid::integer,
       folders.id,
       'public',
       desired.fk_display_column,
       FALSE,
       FALSE,
       desired.display_name,
       'all'
FROM desired_tables AS desired
JOIN pg_class AS classes ON classes.relname = desired.table_name
JOIN pg_namespace AS schemas ON schemas.oid = classes.relnamespace AND schemas.nspname = 'public'
LEFT JOIN LATERAL (
    SELECT id
    FROM public.system_table_folders
    WHERE folder_name = 'system'
    ORDER BY id
    LIMIT 1
) AS folders ON TRUE
WHERE NOT EXISTS (
    SELECT 1
    FROM public.system_db_tables AS existing
    WHERE existing.table_name = desired.table_name
      AND COALESCE(NULLIF(existing.schema_name, ''), 'public') = 'public'
);

DO $$
DECLARE
    table_record RECORD;
    registered_table_uid integer;
BEGIN
    FOR table_record IN
        SELECT unnest(ARRAY[
            'system_row_groups',
            'system_row_group_memberships',
            'system_column_field_sets',
            'system_column_field_set_members',
            'system_view_field_set_assignments',
            'system_user_visual_preferences'
        ]) AS table_name
    LOOP
        SELECT table_uid INTO registered_table_uid
        FROM public.system_db_tables
        WHERE table_name = table_record.table_name
          AND COALESCE(NULLIF(schema_name, ''), 'public') = 'public'
        LIMIT 1;

        INSERT INTO public.system_column_details (
            table_uid, column_name, data_type, co_number, editable_in_ui, created, updated
        )
        SELECT registered_table_uid,
               columns.column_name,
               columns.data_type,
               columns.ordinal_position,
               FALSE,
               now(),
               now()
        FROM information_schema.columns AS columns
        WHERE registered_table_uid IS NOT NULL
          AND columns.table_schema = 'public'
          AND columns.table_name = table_record.table_name
          AND NOT EXISTS (
              SELECT 1
              FROM public.system_column_details AS existing
              WHERE existing.table_uid = registered_table_uid
                AND existing.column_name = columns.column_name
          )
        ORDER BY columns.ordinal_position;
    END LOOP;

    UPDATE public.system_column_details AS details
    SET is_multilingual = TRUE,
        editable_in_ui = FALSE,
        updated = now()
    FROM public.system_db_tables AS tables
    WHERE tables.table_uid = details.table_uid
      AND tables.table_name = 'system_row_groups'
      AND details.column_name IN ('title', 'description');

    UPDATE public.system_column_details AS details
    SET editable_in_ui = FALSE,
        updated = now()
    FROM public.system_db_tables AS tables
    WHERE tables.table_uid = details.table_uid
      AND tables.table_name IN ('system_row_groups', 'system_row_group_memberships');

    SELECT table_uid INTO registered_table_uid
    FROM public.system_db_tables
    WHERE table_name = 'system_table_views'
      AND COALESCE(NULLIF(schema_name, ''), 'public') = 'public'
    LIMIT 1;

    INSERT INTO public.system_column_details (
        table_uid, column_name, data_type, co_number, editable_in_ui, created, updated
    )
    SELECT registered_table_uid,
           columns.column_name,
           columns.data_type,
           columns.ordinal_position,
           FALSE,
           now(),
           now()
    FROM information_schema.columns AS columns
    WHERE registered_table_uid IS NOT NULL
      AND columns.table_schema = 'public'
      AND columns.table_name = 'system_table_views'
      AND columns.column_name = 'view_key'
      AND NOT EXISTS (
          SELECT 1
          FROM public.system_column_details AS existing
          WHERE existing.table_uid = registered_table_uid
            AND existing.column_name = columns.column_name
      );
END $$;

WITH desired_functions (name, route, creation_spec) AS (
    VALUES
        ('system_table_tools.AdminRowGroupsHandler', '/api/admin/row-groups', 'Admin list/create API for reusable row groups.'),
        ('system_table_tools.AdminRowGroupMembershipsHandler', '/api/admin/row-group-memberships', 'Admin assignment API for generic row group memberships.'),
        ('system_table_tools.SavePersonalDatasetSortDefaultHandler', '/api/dataset-sort-default/personal', 'Saves a dataset sorting default owned by the authenticated user.'),
        ('system_table_tools.GetViewFieldSetsHandler', '/api/view-field-sets', 'Lists effective and reusable field collections for one authenticated dataset view.'),
        ('system_table_tools.SavePersonalViewFieldSetHandler', '/api/view-field-sets/personal/save', 'Saves and activates a field collection owned by the authenticated user.'),
        ('system_table_tools.AssignPersonalViewFieldSetHandler', '/api/view-field-sets/personal/assign', 'Selects a personal or shared field collection for the authenticated user.'),
        ('system_table_tools.ResetPersonalViewFieldSetHandler', '/api/view-field-sets/personal/reset', 'Removes a personal assignment so the site default is inherited.'),
        ('system_table_tools.DeletePersonalViewFieldSetHandler', '/api/view-field-sets/personal/delete', 'Deletes a field collection owned by the authenticated user.'),
        ('system_table_tools.SaveSiteViewFieldSetHandler', '/api/admin/view-field-sets/site/save', 'Saves and activates an administrator-managed site-default field collection.'),
        ('system_table_tools.AssignSiteViewFieldSetHandler', '/api/admin/view-field-sets/site/assign', 'Selects a shared field collection as a site default.'),
        ('system_table_tools.DeleteSharedViewFieldSetHandler', '/api/admin/view-field-sets/shared/delete', 'Deletes an administrator-managed shared field collection.')
)
INSERT INTO public.system_functions (
    name, disabled, created, updated, package, specific_table_related,
    creation_spec, rate_limit_amount, rate_limit_minutes, url_route_endpoint, ui_only
)
SELECT desired.name, FALSE, now(), now(), 'system_table_tools', FALSE,
       desired.creation_spec, 200, 20, desired.route, FALSE
FROM desired_functions AS desired
WHERE NOT EXISTS (
    SELECT 1 FROM public.system_functions AS existing WHERE existing.name = desired.name
);

INSERT INTO public.system_functions (
    name, disabled, created, updated, package, specific_table_related,
    creation_spec, rate_limit_amount, rate_limit_minutes, url_route_endpoint, ui_only
)
SELECT
    'auth.UserVisualPreferenceHandler',
    FALSE,
    now(),
    now(),
    'auth',
    FALSE,
    'Authenticated-user-owned allowlisted visual preferences.',
    240,
    20,
    '/api/user-visual-preference',
    FALSE
WHERE NOT EXISTS (
    SELECT 1
    FROM public.system_functions AS existing
    WHERE existing.name = 'auth.UserVisualPreferenceHandler'
);

WITH desired_functions (name, route, creation_spec) AS (
    VALUES
        ('router.systemUpdateNoticeHandler', '/system/update-notice', 'Manager-authenticated production-update notice state transition.'),
        ('router.adminUpdateNoticeStreamHandler', '/api/admin/update-notice/stream', 'Administrator-only bounded production-update notice stream.')
)
INSERT INTO public.system_functions (
    name, disabled, created, updated, package, specific_table_related,
    creation_spec, rate_limit_amount, rate_limit_minutes, url_route_endpoint, ui_only
)
SELECT desired.name, FALSE, now(), now(), 'router', FALSE,
       desired.creation_spec, 200, 20, desired.route, FALSE
FROM desired_functions AS desired
WHERE NOT EXISTS (
    SELECT 1 FROM public.system_functions AS existing WHERE existing.name = desired.name
);

INSERT INTO public.system_group_table_func_rights (
    user_group_id, function_id, target_schema_name, creation_spec, target_table_uid
)
SELECT groups.id,
       functions.id,
       'public',
       'Filterest public bootstrap administrator row-group API',
       NULL
FROM public.system_user_groups AS groups
JOIN public.system_functions AS functions
  ON functions.name IN (
      'system_table_tools.AdminRowGroupsHandler',
      'system_table_tools.AdminRowGroupMembershipsHandler'
  )
WHERE groups.name = 'admins'
  AND NOT EXISTS (
      SELECT 1
      FROM public.system_group_table_func_rights AS existing
      WHERE existing.user_group_id = groups.id
        AND existing.function_id = functions.id
        AND existing.target_table_uid IS NULL
        AND COALESCE(NULLIF(existing.target_schema_name, ''), 'public') = 'public'
  );

INSERT INTO public.system_group_table_func_rights (
    user_group_id, function_id, target_schema_name, creation_spec, target_table_uid
)
SELECT groups.id,
       functions.id,
       'public',
       'Filterest public bootstrap administrator production-update notice stream',
       NULL
FROM public.system_user_groups AS groups
JOIN public.system_functions AS functions
  ON functions.name = 'router.adminUpdateNoticeStreamHandler'
WHERE groups.name = 'admins'
  AND NOT EXISTS (
      SELECT 1
      FROM public.system_group_table_func_rights AS existing
      WHERE existing.user_group_id = groups.id
        AND existing.function_id = functions.id
        AND existing.target_table_uid IS NULL
        AND COALESCE(NULLIF(existing.target_schema_name, ''), 'public') = 'public'
  );

INSERT INTO public.system_group_table_func_rights (
    user_group_id, function_id, target_schema_name, creation_spec, target_table_uid
)
SELECT groups.id,
       functions.id,
       'public',
       'Filterest public bootstrap administrator field collection API',
       NULL
FROM public.system_user_groups AS groups
JOIN public.system_functions AS functions
  ON functions.name IN (
      'system_table_tools.SaveSiteViewFieldSetHandler',
      'system_table_tools.AssignSiteViewFieldSetHandler',
      'system_table_tools.DeleteSharedViewFieldSetHandler'
  )
WHERE groups.name = 'admins'
  AND NOT EXISTS (
      SELECT 1
      FROM public.system_group_table_func_rights AS existing
      WHERE existing.user_group_id = groups.id
        AND existing.function_id = functions.id
        AND existing.target_table_uid IS NULL
        AND COALESCE(NULLIF(existing.target_schema_name, ''), 'public') = 'public'
  );

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'readeronly') THEN
        GRANT USAGE ON SCHEMA public TO readeronly;
        GRANT SELECT ON TABLE public.system_table_views TO readeronly;
        GRANT SELECT ON TABLE
            public.system_row_groups,
            public.system_row_group_memberships
        TO readeronly;
        GRANT SELECT ON TABLE
            public.system_column_field_sets,
            public.system_column_field_set_members,
            public.system_view_field_set_assignments
        TO readeronly;
    END IF;

    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'admin_user') THEN
        GRANT SELECT ON TABLE public.system_table_views TO admin_user;
        GRANT SELECT, INSERT, UPDATE ON TABLE
            public.system_user_visual_preferences
        TO admin_user;
        GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE
            public.system_column_field_sets,
            public.system_column_field_set_members,
            public.system_view_field_set_assignments
        TO admin_user;
        GRANT USAGE, SELECT ON SEQUENCE
            public.system_column_field_sets_id_seq,
            public.system_view_field_set_assignments_id_seq
        TO admin_user;
    END IF;

    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'basic_user') THEN
        GRANT USAGE ON SCHEMA public TO basic_user;
        GRANT SELECT ON TABLE public.system_table_views TO basic_user;
        GRANT SELECT ON TABLE
            public.system_row_groups,
            public.system_row_group_memberships
        TO basic_user;
        GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE
            public.system_column_field_sets,
            public.system_column_field_set_members,
            public.system_view_field_set_assignments
        TO basic_user;
        GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE
            public.system_dataset_sort_defaults
        TO basic_user;
        GRANT SELECT, INSERT, UPDATE ON TABLE
            public.system_user_visual_preferences
        TO basic_user;
        GRANT USAGE, SELECT ON SEQUENCE
            public.system_column_field_sets_id_seq,
            public.system_view_field_set_assignments_id_seq,
            public.system_dataset_sort_defaults_id_seq
        TO basic_user;
    END IF;

    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'guest_user') THEN
        GRANT USAGE ON SCHEMA public TO guest_user;
        GRANT SELECT ON TABLE public.system_table_views TO guest_user;
        GRANT SELECT ON TABLE
            public.system_row_groups,
            public.system_row_group_memberships
        TO guest_user;
        GRANT SELECT ON TABLE
            public.system_column_field_sets,
            public.system_column_field_set_members,
            public.system_view_field_set_assignments
        TO guest_user;
        REVOKE ALL PRIVILEGES ON TABLE
            public.system_user_visual_preferences
        FROM guest_user;
    END IF;
END $$;

-- Administrator-only reversible dataset visibility; preserves all existing rights.
INSERT INTO public.system_functions
 (name, package, disabled, specific_table_related, url_route_endpoint, ui_only,
  rate_limit_amount, rate_limit_minutes, creation_spec)
VALUES ('system_table_tools.AdminDatasetUIVisibilityHandler', 'system_table_tools', FALSE, FALSE,
 '/api/admin/dataset-ui-visibility', FALSE, 200, 20, 'Administrator dataset UI hide and restore.')
ON CONFLICT (name) DO NOTHING;

INSERT INTO public.system_group_table_func_rights
 (user_group_id, function_id, target_schema_name, target_table_uid, creation_spec)
SELECT 1, id, 'public', NULL, 'Administrator dataset UI hide and restore.'
FROM public.system_functions f
WHERE f.name = 'system_table_tools.AdminDatasetUIVisibilityHandler'
 AND NOT EXISTS (
  SELECT 1 FROM public.system_group_table_func_rights rights
  WHERE rights.user_group_id = 1 AND rights.function_id = f.id
   AND rights.target_schema_name = 'public' AND rights.target_table_uid IS NULL
 )
ON CONFLICT DO NOTHING;

-- The version row is written last, by the acceptance block the generator appends,
-- and only after every completion marker and final check of the import has passed.

-- Administrator coding agents require an explicit production opt-in.
INSERT INTO public.system_config (key, value_type, boolean_value, text_value, json_value)
VALUES ('coding_agent_dev_only', 2, TRUE, 'true', '{"value":true}'::jsonb)
ON CONFLICT (key) DO NOTHING;
-- Filterest public bootstrap: metadata and multilingual content for the
-- established mock services, risks, documentation, and tickets workspace.

UPDATE public.system_table_folders
SET is_current_project = FALSE,
    tab_order_json = '[]'::jsonb,
    updated = CURRENT_DATE
WHERE id = 1;

-- A single ordinary example user gives the starter rows a human-readable
-- author without creating login credentials. First Run still creates the
-- installation administrator separately.
INSERT INTO public.system_users
    (id, username, full_name, created, updated, enabled, privileged,
     main_group_id, creation_spec, bio_social_medias, website,
     admin_access_allowed)
VALUES
  (2, 'teppo_tekija', 'Teppo Tekijä', '2026-08-05 00:00:00+00',
   '2026-08-05 00:00:00+00', TRUE, FALSE, 2,
   'Synthetic public example user without login credentials', '', '', FALSE);

INSERT INTO public.system_user_group_memberships
    (user_id, group_id, created, updated, id, creation_spec)
VALUES
  (2, 2, '2026-08-05 00:00:00', '2026-08-05 00:00:00', 1002,
   'public fixture seed');

INSERT INTO public.system_table_folders
    (id, folder_name, folder_description, created, updated, parent_id,
     creation_spec, is_current_project, admin_user_id, tab_order_json)
VALUES
  (2, 'system', 'Platform configuration and administration metadata', CURRENT_DATE, CURRENT_DATE, 1, 'public fixture seed', FALSE, NULL, '[]'::jsonb),
  (3, 'development', 'Development-time datasets and tools', CURRENT_DATE, CURRENT_DATE, 1, 'public fixture seed', FALSE, NULL, '[]'::jsonb),
  (4, 'apps', 'Application and project workspaces', CURRENT_DATE, CURRENT_DATE, 1, 'public fixture seed', FALSE, NULL, '[]'::jsonb),
  -- The front-page resolver opens the first current-project content tab. Keep
  -- documentation first without marking it undeletable through is_default.
  (5, 'filterest', 'Filterest public example workspace', CURRENT_DATE, CURRENT_DATE, 4, 'public fixture seed', TRUE, 2,
   '[{"tab_id":"dokumentaatio","sort_order":1},{"tab_id":"palvelukatalogi","sort_order":2},{"tab_id":"riskienhallinta","sort_order":3},{"tab_id":"tiketit","sort_order":4},{"tab_id":"system_users","sort_order":5},{"tab_id":"static:user","sort_order":6},{"tab_id":"static:logout","sort_order":7}]'::jsonb),
  (6, 'users_and_groups', 'Users, groups, and memberships', CURRENT_DATE, CURRENT_DATE, 2, 'public fixture seed', FALSE, NULL, '[]'::jsonb),
  (7, 'logs', 'Runtime and transaction logs', CURRENT_DATE, CURRENT_DATE, 2, 'public fixture seed', FALSE, NULL, '[]'::jsonb),
  (8, 'mgmt_helpers', 'Database-management helper metadata', CURRENT_DATE, CURRENT_DATE, 2, 'public fixture seed', FALSE, NULL, '[]'::jsonb),
  (9, 'functions_and_rights', 'Functions and group permissions', CURRENT_DATE, CURRENT_DATE, 2, 'public fixture seed', FALSE, NULL, '[]'::jsonb),
  (10, 'about', 'Product and privacy information', CURRENT_DATE, CURRENT_DATE, 2, 'public fixture seed', FALSE, NULL, '[]'::jsonb),
  (11, 'lang', 'Language keys and their sources', CURRENT_DATE, CURRENT_DATE, 2, 'public fixture seed', FALSE, NULL, '[]'::jsonb),
  (12, 'tables', 'Dataset and folder metadata', CURRENT_DATE, CURRENT_DATE, 2, 'public fixture seed', FALSE, NULL, '[]'::jsonb),
  (13, 'columns', 'Column metadata and user column settings', CURRENT_DATE, CURRENT_DATE, 2, 'public fixture seed', FALSE, NULL, '[]'::jsonb),
  (14, 'other_tables', 'Other platform and relation tables', CURRENT_DATE, CURRENT_DATE, 1, 'public fixture seed', FALSE, NULL, '[]'::jsonb);

UPDATE public.system_db_tables
SET folder_id = CASE table_name
        WHEN 'system_users' THEN 6
        WHEN 'system_config' THEN 2
        ELSE folder_id
    END,
    fk_display_column = CASE table_name
        WHEN 'system_users' THEN 'full_name'
        ELSE fk_display_column
    END,
    updated = CURRENT_TIMESTAMP
WHERE table_name IN ('system_users', 'system_config');

INSERT INTO public.system_db_tables
    (id, table_name, description, table_uid, cached_oid, folder_id, created, updated,
     creation_spec, default_view_id, schema_name, display_name, multi_lang_embeddings,
     is_default, filterbar_visible_by_default, is_removable, is_main_table,
     is_about_table, fk_display_column, icon_key)
VALUES
  (7, 'palvelukatalogi', 'Disposable multilingual mock services', 7, NULL, 5, '2026-07-17 00:00:00', '2026-07-17 00:00:00', 'public fixture seed', NULL, 'public', 'Services', FALSE, FALSE, TRUE, FALSE, TRUE, FALSE, 'palvelu', 'service'),
  (10, 'tiketit', 'Disposable multilingual mock tickets', 10, NULL, 5, '2026-07-17 00:00:00', '2026-07-17 00:00:00', 'public fixture seed', NULL, 'public', 'Tickets', FALSE, FALSE, TRUE, FALSE, FALSE, FALSE, 'otsikko', 'task'),
  (8, 'riskienhallinta', 'Disposable multilingual mock risks', 8, NULL, 5, '2026-07-17 00:00:00', '2026-07-17 00:00:00', 'public fixture seed', NULL, 'public', 'Risks', FALSE, FALSE, TRUE, FALSE, FALSE, FALSE, 'riski', 'warning'),
  (9, 'dokumentaatio', 'Disposable multilingual mock documentation', 9, NULL, 5, '2026-07-17 00:00:00', '2026-07-17 00:00:00', 'public fixture seed', NULL, 'public', 'Documents', FALSE, FALSE, TRUE, FALSE, FALSE, FALSE, 'otsikko', 'article'),
  (300, 'palvelukatalogi_assets', 'Shared image assets for services', 300, NULL, 14, '2026-08-05 00:00:00', '2026-08-05 00:00:00', 'public fixture seed', NULL, 'public', 'Service assets', FALSE, FALSE, FALSE, FALSE, FALSE, FALSE, 'filename', 'image'),
  (301, 'riskienhallinta_assets', 'Shared image assets for risks', 301, NULL, 14, '2026-08-05 00:00:00', '2026-08-05 00:00:00', 'public fixture seed', NULL, 'public', 'Risk assets', FALSE, FALSE, FALSE, FALSE, FALSE, FALSE, 'filename', 'image'),
  (302, 'dokumentaatio_assets', 'Shared image assets for documentation', 302, NULL, 14, '2026-08-05 00:00:00', '2026-08-05 00:00:00', 'public fixture seed', NULL, 'public', 'Documentation assets', FALSE, FALSE, FALSE, FALSE, FALSE, FALSE, 'filename', 'image'),
  (303, 'tiketit_assets', 'Shared image assets for tickets', 303, NULL, 14, '2026-08-05 00:00:00', '2026-08-05 00:00:00', 'public fixture seed', NULL, 'public', 'Ticket assets', FALSE, FALSE, FALSE, FALSE, FALSE, FALSE, 'filename', 'image'),
  (74, 'palvelukatalogi_riskienhallinta_relation', 'Mock service and risk links', 74, NULL, 14, '2026-07-17 00:00:00', '2026-07-17 00:00:00', 'public fixture seed', NULL, 'public', 'Services and risks', FALSE, FALSE, FALSE, FALSE, FALSE, FALSE, 'palvelu_id', NULL),
  (105, 'palvelukatalogi_dokumentaatio_relation', 'Mock service and documentation links', 105, NULL, 14, '2026-07-17 00:00:00', '2026-07-17 00:00:00', 'public fixture seed', NULL, 'public', 'Services and documentation', FALSE, FALSE, FALSE, FALSE, FALSE, FALSE, 'palvelu_id', NULL),
  (75, 'palvelukatalogi_tiketit_relation', 'Mock service and ticket links', 75, NULL, 14, '2026-07-17 00:00:00', '2026-07-17 00:00:00', 'public fixture seed', NULL, 'public', 'Services and tickets', FALSE, FALSE, FALSE, FALSE, FALSE, FALSE, 'palvelu_id', NULL),
  (76, 'riskienhallinta_dokumentaatio_relation', 'Mock risk and documentation links', 76, NULL, 14, '2026-07-17 00:00:00', '2026-07-17 00:00:00', 'public fixture seed', NULL, 'public', 'Risks and documentation', FALSE, FALSE, FALSE, FALSE, FALSE, FALSE, 'riski_id', NULL),
  (77, 'riskienhallinta_tiketit_relation', 'Mock risk and ticket links', 77, NULL, 14, '2026-07-17 00:00:00', '2026-07-17 00:00:00', 'public fixture seed', NULL, 'public', 'Risks and tickets', FALSE, FALSE, FALSE, FALSE, FALSE, FALSE, 'riski_id', NULL),
  (56, 'dokumentaatio_tiketit_relation', 'Mock documentation and ticket links', 56, NULL, 14, '2026-07-17 00:00:00', '2026-07-17 00:00:00', 'public fixture seed', NULL, 'public', 'Documentation and tickets', FALSE, FALSE, FALSE, FALSE, FALSE, FALSE, 'dokumentaatio_id', NULL),
  (201, 'system_about', 'Product information', 201, NULL, 10, '2026-07-20 00:00:00', '2026-07-20 00:00:00', 'public fixture seed', NULL, 'public', 'About', FALSE, FALSE, TRUE, FALSE, FALSE, TRUE, NULL, 'info'),
  (202, 'system_lang_keys', 'Language keys', 202, NULL, 11, '2026-07-20 00:00:00', '2026-07-20 00:00:00', 'public fixture seed', NULL, 'public', 'Language keys', FALSE, FALSE, TRUE, FALSE, FALSE, FALSE, 'lang_key', 'language'),
  (203, 'system_column_control', 'Column control', 203, NULL, 13, '2026-07-20 00:00:00', '2026-07-20 00:00:00', 'public fixture seed', NULL, 'public', 'Column control', FALSE, FALSE, TRUE, FALSE, FALSE, FALSE, NULL, 'columns'),
  (204, 'system_db_tables', 'Dataset metadata', 204, NULL, 12, '2026-07-20 00:00:00', '2026-07-20 00:00:00', 'public fixture seed', NULL, 'public', 'Database tables', FALSE, FALSE, TRUE, FALSE, FALSE, FALSE, 'table_name', 'table'),
  (205, 'system_table_folders', 'Dataset folders', 205, NULL, 12, '2026-07-20 00:00:00', '2026-07-20 00:00:00', 'public fixture seed', NULL, 'public', 'Table folders', FALSE, FALSE, TRUE, FALSE, FALSE, FALSE, 'folder_name', 'folder'),
  (206, 'system_db_version', 'Database version history', 206, NULL, 8, '2026-07-20 00:00:00', '2026-07-20 00:00:00', 'public fixture seed', NULL, 'public', 'Database version', FALSE, FALSE, TRUE, FALSE, FALSE, FALSE, 'version', 'history'),
  (207, 'system_foreign_key_relations_m_m', 'Many-to-many relation metadata', 207, NULL, 8, '2026-07-20 00:00:00', '2026-07-20 00:00:00', 'public fixture seed', NULL, 'public', 'Foreign-key relations M:M', FALSE, FALSE, TRUE, FALSE, FALSE, FALSE, NULL, 'link'),
  (208, 'system_child_tab_config', 'Child-tab configuration', 208, NULL, 14, '2026-07-20 00:00:00', '2026-07-20 00:00:00', 'public fixture seed', NULL, 'public', 'Child tab configuration', FALSE, FALSE, TRUE, FALSE, FALSE, FALSE, NULL, 'settings'),
  (209, 'spatial_ref_sys', 'Spatial reference systems', 209, NULL, 14, '2026-07-20 00:00:00', '2026-07-20 00:00:00', 'public fixture seed', NULL, 'public', 'Spatial reference systems', FALSE, FALSE, TRUE, FALSE, FALSE, FALSE, 'srid', 'map'),
  (211, 'system_audit_log', 'Audit log', 211, NULL, 14, '2026-07-20 00:00:00', '2026-07-20 00:00:00', 'public fixture seed', NULL, 'public', 'Audit log', FALSE, FALSE, TRUE, FALSE, FALSE, FALSE, NULL, 'history'),
  (212, 'system_user_groups', 'User groups', 212, NULL, 6, '2026-07-20 00:00:00', '2026-07-20 00:00:00', 'public fixture seed', NULL, 'public', 'User groups', FALSE, FALSE, TRUE, FALSE, FALSE, FALSE, 'name', 'users'),
  (213, 'system_group_table_func_rights', 'Group function permissions', 213, NULL, 9, '2026-07-20 00:00:00', '2026-07-20 00:00:00', 'public fixture seed', NULL, 'public', 'Group table-function rights', FALSE, FALSE, TRUE, FALSE, FALSE, FALSE, NULL, 'permissions'),
  (214, 'ai_chat_conversations', 'AI chat conversations', 214, NULL, 14, '2026-07-20 00:00:00', '2026-07-20 00:00:00', 'public fixture seed', NULL, 'public', 'AI chat conversations', FALSE, FALSE, TRUE, FALSE, FALSE, FALSE, NULL, 'chat'),
  (215, 'system_lang_keys_archive', 'Language-key archive', 215, NULL, 11, '2026-07-20 00:00:00', '2026-07-20 00:00:00', 'public fixture seed', NULL, 'public', 'Language-key archive', FALSE, FALSE, TRUE, FALSE, FALSE, FALSE, 'lang_key', 'archive'),
  (216, 'payments', 'Payment records', 216, NULL, 14, '2026-07-20 00:00:00', '2026-07-20 00:00:00', 'public fixture seed', NULL, 'public', 'Payments', FALSE, FALSE, TRUE, FALSE, FALSE, FALSE, NULL, 'payment'),
  (217, 'system_functions', 'Registered functions', 217, NULL, 9, '2026-07-20 00:00:00', '2026-07-20 00:00:00', 'public fixture seed', NULL, 'public', 'System functions', FALSE, FALSE, TRUE, FALSE, FALSE, FALSE, 'name', 'function'),
  (218, 'system_column_details', 'Column metadata', 218, NULL, 13, '2026-07-20 00:00:00', '2026-07-20 00:00:00', 'public fixture seed', NULL, 'public', 'Column details', FALSE, FALSE, TRUE, FALSE, FALSE, FALSE, 'column_name', 'columns'),
  (219, 'system_lang_key_sources', 'Language-key sources', 219, NULL, 11, '2026-07-20 00:00:00', '2026-07-20 00:00:00', 'public fixture seed', NULL, 'public', 'Language-key sources', FALSE, FALSE, TRUE, FALSE, FALSE, FALSE, NULL, 'source'),
  (220, 'system_user_group_memberships', 'User-group memberships', 220, NULL, 6, '2026-07-20 00:00:00', '2026-07-20 00:00:00', 'public fixture seed', NULL, 'public', 'User group memberships', FALSE, FALSE, TRUE, FALSE, FALSE, FALSE, NULL, 'users'),
  (221, 'system_transaction_log', 'Transaction log', 221, NULL, 7, '2026-07-20 00:00:00', '2026-07-20 00:00:00', 'public fixture seed', NULL, 'public', 'Transaction log', FALSE, FALSE, TRUE, FALSE, FALSE, FALSE, NULL, 'history'),
  (222, 'system_foreign_key_relations_1_m', 'One-to-many relation metadata', 222, NULL, 8, '2026-07-20 00:00:00', '2026-07-20 00:00:00', 'public fixture seed', NULL, 'public', 'Foreign-key relations 1:M', FALSE, FALSE, TRUE, FALSE, FALSE, FALSE, NULL, 'link'),
  (223, 'system_table_row_view_counts', 'Row-view counters', 223, NULL, 8, '2026-07-20 00:00:00', '2026-07-20 00:00:00', 'public fixture seed', NULL, 'public', 'Table row view counts', FALSE, FALSE, TRUE, FALSE, FALSE, FALSE, NULL, 'counter'),
  (224, 'system_table_views', 'Dataset view configuration', 224, NULL, 8, '2026-07-20 00:00:00', '2026-07-20 00:00:00', 'public fixture seed', NULL, 'public', 'Table views', FALSE, FALSE, TRUE, FALSE, FALSE, FALSE, NULL, 'view'),
  (225, 'system_schema_migrations', 'Applied schema migrations', 225, NULL, 8, '2026-07-20 00:00:00', '2026-07-20 00:00:00', 'public fixture seed', NULL, 'public', 'Schema migrations', FALSE, FALSE, TRUE, FALSE, FALSE, FALSE, 'filename', 'history'),
  (226, 'system_languages', 'Canonical UI-language registry and site availability controls', 226, NULL, 11, '2026-08-17 00:00:00', '2026-08-17 00:00:00', 'public fixture seed', NULL, 'public', 'Languages', FALSE, FALSE, FALSE, FALSE, FALSE, FALSE, 'native_name', 'language'),
  (227, 'system_lang_key_translations', 'Normalized translations for stable UI language keys', 227, NULL, 11, '2026-08-17 00:00:00', '2026-08-17 00:00:00', 'public fixture seed', NULL, 'public', 'Language key translations', FALSE, FALSE, FALSE, FALSE, FALSE, FALSE, 'translation', 'language'),
  (228, 'system_embedding_refresh_jobs', 'Content-free durable queue for refreshing row embeddings after committed data changes', 228, NULL, 8, '2026-08-17 00:00:00', '2026-08-17 00:00:00', 'public fixture seed', NULL, 'public', 'Embedding refresh jobs', FALSE, FALSE, FALSE, FALSE, FALSE, FALSE, NULL, 'refresh'),
  (229, 'system_dataset_sort_defaults', 'Per-dataset site-wide and authenticated-user-specific default sorting', 229, NULL, 8, '2026-08-18 00:00:00', '2026-08-25 00:00:00', 'public fixture seed', NULL, 'public', 'Dataset Sort Defaults', FALSE, FALSE, FALSE, FALSE, FALSE, FALSE, 'sort_column', 'settings'),
  (230, 'system_dataset_media', 'Dataset-level cover and content-background image registry', 230, NULL, 8, '2026-08-19 00:00:00', '2026-08-19 00:00:00', 'public fixture seed', NULL, 'public', 'Dataset Media', FALSE, FALSE, FALSE, FALSE, FALSE, FALSE, 'original_name', 'image');

INSERT INTO public.system_functions
    (id, name, disabled, created, updated, package, specific_table_related,
     creation_spec, rate_limit_amount, rate_limit_minutes, url_route_endpoint, ui_only)
VALUES
  (2010, 'Services', FALSE, '2026-07-17 00:00:00', '2026-07-17 00:00:00', 'app', TRUE, 'public fixture seed', 0, 0, '/palvelukatalogi', TRUE),
  (2012, 'Tickets', FALSE, '2026-07-17 00:00:00', '2026-07-17 00:00:00', 'app', TRUE, 'public fixture seed', 0, 0, '/tiketit', TRUE),
  (2013, 'Risks', FALSE, '2026-07-17 00:00:00', '2026-07-17 00:00:00', 'app', TRUE, 'public fixture seed', 0, 0, '/riskienhallinta', TRUE),
  (2014, 'Documents', FALSE, '2026-07-17 00:00:00', '2026-07-17 00:00:00', 'app', TRUE, 'public fixture seed', 0, 0, '/dokumentaatio', TRUE);

INSERT INTO public.system_column_details
    (table_uid, column_name, column_label, data_type, card_element, co_number,
     fco_number, sco_number, lang_key, creation_spec, show_key_on_card,
     show_value_on_card, hide_on_small_card, hide_in_filter_panel, is_multilingual,
     card_detail_icon_key)
VALUES
  (101, 'full_name', 'Full name', 'text', 'header', 1, 1, 1, 'full_name', 'public fixture seed', FALSE, TRUE, FALSE, FALSE, FALSE, NULL),
  (101, 'username', 'Username', 'text', 'details10', 2, 2, 2, 'username', 'public fixture seed', TRUE, TRUE, FALSE, FALSE, FALSE, 'user'),

  (7, 'palvelu', 'Service', 'text', 'header', 1, 1, 1, 'palvelu', 'public fixture seed', FALSE, TRUE, FALSE, FALSE, TRUE, NULL),
  (7, 'kuvaus', 'Description', 'text', 'description', 2, 2, 2, 'kuvaus', 'public fixture seed', FALSE, TRUE, FALSE, FALSE, TRUE, NULL),
  (7, 'cached_image', 'Image', 'image', 'image', 3, NULL, NULL, 'cached_image', 'public fixture seed', FALSE, TRUE, FALSE, TRUE, FALSE, NULL),
  (7, 'omistava_tiimi', 'Owning team', 'text', 'details10', 4, 3, 3, 'omistava_tiimi', 'public fixture seed', TRUE, TRUE, FALSE, FALSE, TRUE, 'user'),
  (7, 'palvelutaso', 'Service level', 'text', 'details20', 5, 4, 4, 'palvelutaso', 'public fixture seed', TRUE, TRUE, FALSE, FALSE, TRUE, 'layers'),
  (7, 'tila', 'Status', 'text', 'details30', 6, 5, 5, 'tila', 'public fixture seed', TRUE, TRUE, FALSE, FALSE, TRUE, 'check-circle'),
  (7, 'vastuuhenkilo', 'Owner', 'text', 'details40', 7, 6, 6, 'vastuuhenkilo', 'public fixture seed', TRUE, TRUE, FALSE, FALSE, TRUE, 'user'),
  (7, 'cached_username', 'Username', 'character varying', 'username', 9, -60, NULL, 'username', 'public fixture seed', FALSE, TRUE, FALSE, FALSE, FALSE, NULL),

  (8, 'riski', 'Risk', 'text', 'header', 1, 1, 1, 'riski', 'public fixture seed', FALSE, TRUE, FALSE, FALSE, TRUE, NULL),
  (8, 'alentamistoimet', 'Mitigation', 'text', 'description', 2, 2, 2, 'alentamistoimet', 'public fixture seed', FALSE, TRUE, FALSE, FALSE, TRUE, NULL),
  (8, 'cached_image', 'Image', 'image', 'image', 3, NULL, NULL, 'cached_image', 'public fixture seed', FALSE, TRUE, FALSE, TRUE, FALSE, NULL),
  (8, 'kuvaus', 'Description', 'text', 'details10', 4, 3, 3, 'kuvaus', 'public fixture seed', TRUE, TRUE, FALSE, FALSE, TRUE, 'file-text'),
  (8, 'vaikutus', 'Impact', 'text', 'details20', 5, 4, 4, 'vaikutus', 'public fixture seed', TRUE, TRUE, FALSE, FALSE, TRUE, 'alert-circle'),
  (8, 'riskitaso', 'Risk level', 'text', 'details30', 6, 5, 5, 'riskitaso', 'public fixture seed', TRUE, TRUE, FALSE, FALSE, TRUE, 'alert-circle'),
  (8, 'tila', 'Status', 'text', 'details40', 7, 6, 6, 'tila', 'public fixture seed', TRUE, TRUE, FALSE, FALSE, TRUE, 'check-circle'),
  (8, 'omistava_tiimi', 'Owning team', 'text', 'details', 8, 7, 7, 'omistava_tiimi', 'public fixture seed', TRUE, TRUE, TRUE, FALSE, TRUE, 'user'),
  (8, 'todennakoisyys', 'Likelihood', 'text', 'details', 9, 8, 8, 'todennakoisyys', 'public fixture seed', TRUE, TRUE, TRUE, FALSE, TRUE, 'ruler'),
  (8, 'palvelu_id', 'Service ID', 'integer', 'hidden', 10, NULL, NULL, 'palvelu_id', 'public fixture seed', FALSE, FALSE, TRUE, FALSE, FALSE, NULL),
  (8, 'cached_username', 'Username', 'character varying', 'username', 12, -60, NULL, 'username', 'public fixture seed', FALSE, TRUE, FALSE, FALSE, FALSE, NULL),

  (9, 'otsikko', 'Document', 'text', 'header', 1, 1, 1, 'otsikko', 'public fixture seed', FALSE, TRUE, FALSE, FALSE, TRUE, NULL),
  (9, 'ohje', 'Guidance', 'text', 'description', 2, 2, 2, 'ohje', 'public fixture seed', FALSE, TRUE, FALSE, FALSE, TRUE, NULL),
  (9, 'cached_image', 'Image', 'image', 'image', 3, NULL, NULL, 'cached_image', 'public fixture seed', FALSE, TRUE, FALSE, TRUE, FALSE, NULL),
  (9, 'kohdetiimi', 'Target team', 'text', 'details10', 4, 3, 3, 'kohdetiimi', 'public fixture seed', TRUE, TRUE, FALSE, FALSE, TRUE, 'user'),
  (9, 'voimassaolo', 'Validity', 'text', 'details20', 5, 4, 4, 'voimassaolo', 'public fixture seed', TRUE, TRUE, FALSE, FALSE, TRUE, 'check-circle'),
  (9, 'paivitetty', 'Reviewed', 'date', 'details30', 6, 5, 5, 'paivitetty', 'public fixture seed', TRUE, TRUE, FALSE, FALSE, FALSE, 'calendar'),
  (9, 'palvelu_id', 'Service ID', 'integer', 'hidden', 7, NULL, NULL, 'palvelu_id', 'public fixture seed', FALSE, FALSE, TRUE, FALSE, FALSE, NULL),
  (9, 'cached_username', 'Username', 'character varying', 'username', 9, -60, NULL, 'username', 'public fixture seed', FALSE, TRUE, FALSE, FALSE, FALSE, NULL),

  (10, 'otsikko', 'Ticket', 'text', 'header', 1, 1, 1, 'otsikko', 'public fixture seed', FALSE, TRUE, FALSE, FALSE, TRUE, NULL),
  (10, 'kuvaus', 'Description', 'text', 'description', 2, 2, 2, 'kuvaus', 'public fixture seed', FALSE, TRUE, FALSE, FALSE, TRUE, NULL),
  (10, 'cached_image', 'Image', 'image', 'image', 3, NULL, NULL, 'cached_image', 'public fixture seed', FALSE, TRUE, FALSE, TRUE, FALSE, NULL),
  (10, 'vastuutiimi', 'Responsible team', 'text', 'details10', 4, 3, 3, 'vastuutiimi', 'public fixture seed', TRUE, TRUE, FALSE, FALSE, TRUE, 'user'),
  (10, 'tila', 'Status', 'text', 'details20', 5, 4, 4, 'tila', 'public fixture seed', TRUE, TRUE, FALSE, FALSE, TRUE, 'check-circle'),
  (10, 'prioriteetti', 'Priority', 'text', 'details30', 6, 5, 5, 'prioriteetti', 'public fixture seed', TRUE, TRUE, FALSE, FALSE, TRUE, 'alert-circle'),
  (10, 'pyyntotyyppi', 'Request type', 'text', 'details40', 7, 6, 6, 'pyyntotyyppi', 'public fixture seed', TRUE, TRUE, FALSE, FALSE, TRUE, 'layers'),
  (10, 'maarapaiva', 'Due date', 'date', 'details', 8, 7, 7, 'maarapaiva', 'public fixture seed', TRUE, TRUE, TRUE, FALSE, FALSE, 'calendar'),
  (10, 'palvelu_id', 'Service ID', 'integer', 'hidden', 9, NULL, NULL, 'palvelu_id', 'public fixture seed', FALSE, FALSE, TRUE, FALSE, FALSE, NULL),
  (10, 'riski_id', 'Risk ID', 'integer', 'hidden', 10, NULL, NULL, 'riski_id', 'public fixture seed', FALSE, FALSE, TRUE, FALSE, FALSE, NULL),
  (10, 'dokumentaatio_id', 'Document ID', 'integer', 'hidden', 11, NULL, NULL, 'dokumentaatio_id', 'public fixture seed', FALSE, FALSE, TRUE, FALSE, FALSE, NULL),
  (10, 'cached_username', 'Username', 'character varying', 'username', 13, -60, NULL, 'username', 'public fixture seed', FALSE, TRUE, FALSE, FALSE, FALSE, NULL);

-- Actor metadata uses the same fields as upgrade registration (000002). The
-- cached name keeps its role until group B. co_number follows the physical column.
INSERT INTO public.system_column_details
    (table_uid, column_name, data_type, co_number, lang_key, card_element, insertable,
     editable_in_ui, hide_in_filter_panel, show_value_on_card, creation_spec)
SELECT registry.table_uid, actor.column_name, format_type(attribute.atttypid, attribute.atttypmod),
       attribute.attnum, actor.column_name, 'hidden', FALSE, FALSE, TRUE, TRUE, actor.spec
  FROM public.system_db_tables AS registry
 CROSS JOIN (VALUES ('created_by', 'WL58 row creator'), ('owner_id', 'WL58 row owner')) AS actor(column_name, spec)
  JOIN pg_catalog.pg_attribute AS attribute
    ON attribute.attrelid = to_regclass(format('public.%I', registry.table_name)) AND attribute.attname = actor.column_name
 WHERE registry.table_name IN ('palvelukatalogi', 'riskienhallinta', 'dokumentaatio', 'tiketit');
-- Register every language-registry field for the built-in administration
-- views. These rows are presentation metadata only; editing remains disabled
-- until the dedicated Site settings -> Languages UI is implemented.
INSERT INTO public.system_column_details (
    table_uid,
    column_name,
    column_label,
    data_type,
    card_element,
    co_number,
    lang_key,
    creation_spec,
    show_key_on_card,
    show_value_on_card,
    editable_in_ui
)
SELECT registered.table_uid,
       columns.column_name,
       initcap(replace(columns.column_name, '_', ' ')),
       columns.data_type,
       'details',
       columns.ordinal_position,
       columns.column_name,
       'public normalized language metadata seed',
       FALSE,
       TRUE,
       FALSE
FROM information_schema.columns AS columns
JOIN public.system_db_tables AS registered
  ON registered.table_name = columns.table_name
 AND registered.schema_name = columns.table_schema
WHERE columns.table_schema = 'public'
  AND columns.table_name IN (
      'system_languages',
      'system_lang_key_translations',
      'system_embedding_refresh_jobs',
      'system_dataset_sort_defaults',
      'system_dataset_media'
  )
  AND NOT EXISTS (
      SELECT 1
      FROM public.system_column_details AS existing
      WHERE existing.table_uid = registered.table_uid
        AND existing.column_name = columns.column_name
  )
ORDER BY registered.table_uid, columns.ordinal_position;

-- The embedding switches live on existing metadata tables, so register only
-- their newly added fields without manufacturing a second metadata source.
INSERT INTO public.system_column_details (
    table_uid,
    column_name,
    column_label,
    data_type,
    card_element,
    co_number,
    lang_key,
    creation_spec,
    show_key_on_card,
    show_value_on_card,
    editable_in_ui
)
SELECT registered.table_uid,
       columns.column_name,
       initcap(replace(columns.column_name, '_', ' ')),
       columns.data_type,
       'details',
       columns.ordinal_position,
       columns.column_name,
       'public embedding policy metadata seed',
       FALSE,
       TRUE,
       FALSE
FROM information_schema.columns AS columns
JOIN public.system_db_tables AS registered
  ON registered.table_name = columns.table_name
 AND registered.schema_name = columns.table_schema
WHERE columns.table_schema = 'public'
  AND (
      (columns.table_name = 'system_column_details'
       AND columns.column_name = 'external_embedding_allowed')
      OR
      (columns.table_name = 'system_db_tables'
       AND columns.column_name IN (
           'external_embedding_enabled',
           'external_embedding_policy_configured'
       ))
  )
  AND NOT EXISTS (
      SELECT 1
      FROM public.system_column_details AS existing
      WHERE existing.table_uid = registered.table_uid
        AND existing.column_name = columns.column_name
  )
ORDER BY registered.table_uid, columns.ordinal_position;

UPDATE public.system_column_details
SET insertable = FALSE
WHERE table_uid IN (7, 8, 9, 10)
  AND column_name = 'cached_username';

-- The file-upload relationship uses the same metadata contract as the runtime
-- Asset linking tool. It enables click and drag-and-drop image uploads while
-- keeping the parent row cached_image preview in sync.
WITH asset_relations(child_table, parent_table, fk_column, source_uid, target_uid) AS (
  VALUES
    ('palvelukatalogi_assets', 'palvelukatalogi', 'palvelukatalogi_id', 300, 7),
    ('riskienhallinta_assets', 'riskienhallinta', 'riskienhallinta_id', 301, 8),
    ('dokumentaatio_assets', 'dokumentaatio', 'dokumentaatio_id', 302, 9),
    ('tiketit_assets', 'tiketit', 'tiketit_id', 303, 10)
)
INSERT INTO public.system_foreign_key_relations_1_m
    (source_table_uid, target_table_uid, source_column_name, target_column_name,
     reference_direction, insert_new_source_with_target, target_insert_specs)
SELECT source_uid,
       target_uid,
       fk_column,
       'id',
       child_table || '->' || parent_table,
       TRUE,
       jsonb_build_object(
         'file_upload', jsonb_build_object(
           'enabled', TRUE,
           'profile_key', 'asset_linking',
           'asset_kinds', jsonb_build_array('image'),
           'allowed_file_types', jsonb_build_array(
             'jpg', 'jpeg', 'jfif', 'bmp', 'png', 'webp', 'avif',
             'gif', 'ico', 'tif', 'tiff', 'heic', 'heif'
           ),
           'filename_column', 'filename',
           'max_file_size_mb', 10,
           'target_directory', 'media',
           'cache_targets', jsonb_build_array(
             jsonb_build_object('table', parent_table, 'column', 'cached_image')
           ),
           'profiles', jsonb_build_object(
             'image', jsonb_build_object(
               'enabled', TRUE,
               'asset_kinds', jsonb_build_array('image'),
               'allowed_file_types', jsonb_build_array(
                 'jpg', 'jpeg', 'jfif', 'bmp', 'png', 'webp', 'avif',
                 'gif', 'ico', 'tif', 'tiff', 'heic', 'heif'
               ),
               'max_file_size_mb', 10,
               'target_directory', 'media',
               'cache_targets', jsonb_build_array(
                 jsonb_build_object('table', parent_table, 'column', 'cached_image')
               )
             )
           )
         )
       )
FROM asset_relations;

INSERT INTO public.palvelukatalogi
    (id, created_by, owner_id, cached_username, palvelu, kuvaus, omistava_tiimi,
     palvelutaso, tila, vastuuhenkilo)
VALUES (
    1,
    2,
    2,
    'teppo_tekija',
    json_build_object(
        'en', 'Design the services people can rely on',
        'fi', 'Muotoile palvelut, joihin ihmiset voivat luottaa',
        'yue', '設計大家可以信賴嘅服務'
    )::text,
    json_build_object(
        'en', 'Use Services to describe what your organization offers, who owns it, and what people can expect. This sample row and the whole table can be deleted; create one or several new tables whenever another structure fits your work better.',
        'fi', 'Kuvaa Palvelut-taulussa, mitä organisaatiosi tarjoaa, kuka palvelun omistaa ja mitä käyttäjät voivat odottaa. Voit poistaa tämän esimerkkirivin tai koko taulun ja luoda yhden tai useita uusia tauluja aina, kun jokin toinen rakenne palvelee työtäsi paremmin.',
        'yue', '喺服務資料表描述機構提供乜嘢、由邊個負責，同埋使用者可以期待乜嘢。你可以刪除呢個示例資料列或者成個資料表，亦可以按工作需要建立一個或多個新資料表。'
    )::text,
    json_build_object('en', 'Your organization', 'fi', 'Sinun organisaatiosi', 'yue', '你嘅機構')::text,
    json_build_object('en', 'Define the promise', 'fi', 'Määritä palvelulupaus', 'yue', '訂明服務承諾')::text,
    json_build_object('en', 'Example', 'fi', 'Esimerkki', 'yue', '示例')::text,
    json_build_object('en', 'Choose an owner', 'fi', 'Valitse omistaja', 'yue', '選擇負責人')::text
);

INSERT INTO public.riskienhallinta
    (id, created_by, owner_id, cached_username, palvelu_id, riski, kuvaus, vaikutus, riskitaso, tila,
     omistava_tiimi, todennakoisyys, alentamistoimet)
VALUES (
    1,
    2,
    2,
    'teppo_tekija',
    1,
    json_build_object(
        'en', 'Make uncertainty actionable',
        'fi', 'Muuta epävarmuus toiminnaksi',
        'yue', '將不確定性變成行動'
    )::text,
    json_build_object(
        'en', 'Capture an uncertain event, its causes, and the consequence that matters so the right people can decide what to do.',
        'fi', 'Kirjaa epävarma tapahtuma, sen syyt ja merkityksellinen seuraus, jotta oikeat ihmiset voivat päättää tarvittavista toimista.',
        'yue', '記錄不確定事件、成因同重要後果，等合適嘅人可以決定下一步。'
    )::text,
    json_build_object('en', 'Define the consequence', 'fi', 'Määritä seuraus', 'yue', '訂明後果')::text,
    json_build_object('en', 'Assess it together', 'fi', 'Arvioi yhdessä', 'yue', '一齊評估')::text,
    json_build_object('en', 'Example', 'fi', 'Esimerkki', 'yue', '示例')::text,
    json_build_object('en', 'Choose an owner', 'fi', 'Valitse omistaja', 'yue', '選擇負責人')::text,
    json_build_object('en', 'Estimate honestly', 'fi', 'Arvioi rehellisesti', 'yue', '如實估計')::text,
    json_build_object(
        'en', 'Use Risks to agree on ownership and practical mitigation instead of merely listing worries. This sample risk and the whole table are disposable; keep the structure, reshape it, or replace it with new tables that fit your decisions.',
        'fi', 'Sopikaa Riskit-taulussa omistajuudesta ja käytännön hallintatoimista pelkän huolilistan sijaan. Voit poistaa tämän esimerkkiriskin tai koko taulun, muokata rakennetta tai korvata sen päätöksillesi paremmin sopivilla uusilla tauluilla.',
        'yue', '用風險資料表協定負責人同實際緩解措施，而唔係淨係列出憂慮。你可以刪除呢個示例風險或者成個資料表、調整結構，或者建立更配合決策嘅新資料表。'
    )::text
);

INSERT INTO public.dokumentaatio
    (id, created_by, owner_id, cached_username, palvelu_id, otsikko, kohdetiimi,
     ohje, paivitetty, voimassaolo)
VALUES
  (
    1,
    2,
    2,
    'teppo_tekija',
    1,
    json_build_object('en', 'Start here', 'fi', 'Aloita tästä', 'yue', '由此開始')::text,
    json_build_object('en', 'New administrators', 'fi', 'Uudet ylläpitäjät', 'yue', '新管理員')::text,
    json_build_object(
        'en', 'This small workspace is yours to reshape. Every example row is synthetic, and every content row, document, and content table can be edited or deleted. Create one new table or several connected tables when you are ready to model your own work.',
        'fi', 'Tämä pieni työtila on sinun muokattavissasi. Kaikki esimerkkirivit ovat synteettisiä, ja jokaisen sisältörivin, dokumentin sekä sisältötaulun voi muokata tai poistaa. Luo yksi uusi taulu tai useita toisiinsa liittyviä tauluja, kun olet valmis mallintamaan oman työsi.',
        'yue', '呢個細小工作區由你自由重塑。所有示例資料都係合成內容，而每個內容資料列、文件同內容資料表都可以編輯或刪除。準備好建立自己嘅工作模型時，可以新增一個資料表或者多個互相關聯嘅資料表。'
    )::text,
    DATE '2026-08-04',
    json_build_object('en', 'Current', 'fi', 'Voimassa', 'yue', '現行')::text
  ),
  (
    2,
    2,
    2,
    'teppo_tekija',
    NULL,
    json_build_object('en', 'First dataset', 'fi', 'Ensimmäinen tietoaineisto', 'yue', '第一個資料集')::text,
    json_build_object('en', 'Workspace builders', 'fi', 'Työtilan rakentajat', 'yue', '工作區建立者')::text,
    json_build_object(
        'en', 'Begin with one list people already understand. Give every column a clear purpose, choose the full-name or title field that heads each card, and add multilingual fields only where readers truly need them. You can delete this guide, any other row, or an entire table after it has served its purpose.',
        'fi', 'Aloita yhdestä listasta, jonka ihmiset jo ymmärtävät. Anna jokaiselle sarakkeelle selkeä tarkoitus, valitse korttien otsikkona toimiva nimi- tai otsikkokenttä ja lisää monikielisiä kenttiä vain todelliseen tarpeeseen. Voit poistaa tämän ohjeen, minkä tahansa muun rivin tai kokonaisen taulun, kun se on täyttänyt tehtävänsä.',
        'yue', '由一張大家已經明白嘅清單開始。為每個欄位設定清楚用途、選擇用作卡片標題嘅全名或者標題欄位，只喺讀者真正需要時加入多語言欄位。呢份指引、任何其他資料列或者成個資料表完成用途後都可以刪除。'
    )::text,
    DATE '2026-08-04',
    json_build_object('en', 'Current', 'fi', 'Voimassa', 'yue', '現行')::text
  ),
  (
    3,
    2,
    2,
    'teppo_tekija',
    NULL,
    json_build_object(
        'en', 'Browse, filter and manage data',
        'fi', 'Selaa, suodata ja hallitse tietoja',
        'yue', '瀏覽、篩選同管理資料'
    )::text,
    json_build_object('en', 'Filterest administrators', 'fi', 'Filterest-ylläpitäjät', 'yue', 'Filterest 管理員')::text,
    json_build_object(
        'en', 'Open a table from the navigation, switch between cards and rows, search and filter, then open one item and make a harmless edit. The sample service, risk, ticket, documents, and even their tables are safe to remove; the point is to leave you with the workspace your work actually needs.',
        'fi', 'Avaa taulu navigaatiosta, vaihda kortti- ja rivinäkymien välillä, hae ja suodata sekä avaa lopuksi yksi kohde ja tee vaaraton muokkaus. Esimerkkipalvelun, -riskin, -tiketin, dokumentit ja jopa niiden taulut voi turvallisesti poistaa; tavoitteena on jättää jäljelle juuri sinun työhösi sopiva työtila.',
        'yue', '由導覽開啟資料表、喺卡片同資料列檢視之間切換、搜尋同篩選，再開啟一項內容作一次無害修改。示例服務、風險、工單、文件，甚至相關資料表都可以安全刪除；重點係最後留下真正配合你工作需要嘅工作區。'
    )::text,
    DATE '2026-08-04',
    json_build_object('en', 'Current', 'fi', 'Voimassa', 'yue', '現行')::text
  );

INSERT INTO public.tiketit
    (id, created_by, owner_id, cached_username, palvelu_id, riski_id, dokumentaatio_id,
     otsikko, vastuutiimi, maarapaiva, tila, prioriteetti, pyyntotyyppi, kuvaus)
VALUES (
    1,
    2,
    2,
    'teppo_tekija',
    1,
    1,
    3,
    json_build_object(
        'en', 'Turn a request into visible work',
        'fi', 'Muuta pyyntö näkyväksi työksi',
        'yue', '將請求變成可見工作'
    )::text,
    json_build_object('en', 'Choose a responsible team', 'fi', 'Valitse vastuutiimi', 'yue', '選擇負責團隊')::text,
    NULL,
    json_build_object('en', 'Example', 'fi', 'Esimerkki', 'yue', '示例')::text,
    json_build_object('en', 'Set the priority', 'fi', 'Aseta prioriteetti', 'yue', '設定優先次序')::text,
    json_build_object('en', 'Choose a workflow', 'fi', 'Valitse työnkulku', 'yue', '選擇工作流程')::text,
    json_build_object(
        'en', 'Use Tickets to give requests an owner, state, priority, and next step so work does not disappear into messages. This sample ticket and the whole table can be deleted; keep it only if a ticket workflow helps, or create different tables for the work you really manage.',
        'fi', 'Anna Tiketit-taulussa pyynnöille omistaja, tila, prioriteetti ja seuraava askel, jotta työ ei huku viesteihin. Voit poistaa tämän esimerkkitiketin tai koko taulun; säilytä se vain, jos tikettityönkulku auttaa, tai luo hallitsemallesi työlle paremmin sopivat taulut.',
        'yue', '用工單資料表為請求設定負責人、狀態、優先次序同下一步，避免工作消失喺訊息之中。你可以刪除呢個示例工單或者成個資料表；只喺工單流程有幫助時保留，否則可以為真正管理嘅工作建立其他資料表。'
    )::text
);

-- User-reviewed starter-row images captured from the verified asset-linking
-- upload flow. IDs, parent links, source metadata, ordering, and primary flags
-- match the accepted Filterest preview. The first startup for a strictly newer
-- media revision materializes only missing runtime copies. The completed
-- revision never overwrites or recreates operator-managed copies on restart.
INSERT INTO public.palvelukatalogi_assets
    (id, palvelukatalogi_id, asset_kind, filename, original_name, mime_type,
     size_bytes, title, description, sort_order, is_primary, metadata_json,
     created, updated)
VALUES (
    1, 1, 'image', '7_1_1.jpg',
    'service-collaboration.jpg', 'image/jpeg', 610101,
    'Service collaboration', NULL, 0, TRUE, NULL,
    TIMESTAMPTZ '2026-08-05 09:45:43.961655+03:00',
    TIMESTAMPTZ '2026-08-05 09:45:43.961655+03:00'
);

INSERT INTO public.riskienhallinta_assets
    (id, riskienhallinta_id, asset_kind, filename, original_name, mime_type,
     size_bytes, title, description, sort_order, is_primary, metadata_json,
     created, updated)
VALUES (
    1, 1, 'image', '8_1_1.jpg',
    'risk-workshop.jpg',
    'image/jpeg', 1091024,
    'Risk workshop',
    NULL, 0, FALSE, NULL,
    TIMESTAMPTZ '2026-08-05 09:51:48.525668+03:00',
    TIMESTAMPTZ '2026-08-05 09:51:48.525668+03:00'
);

INSERT INTO public.tiketit_assets
    (id, tiketit_id, asset_kind, filename, original_name, mime_type,
     size_bytes, title, description, sort_order, is_primary, metadata_json,
     created, updated)
VALUES (
    1, 1, 'image', '10_1_1.jpg',
    'ticket-teamwork.jpg',
    'image/jpeg', 498575,
    'Ticket teamwork',
    NULL, 0, FALSE, NULL,
    TIMESTAMPTZ '2026-08-05 09:56:43.752346+03:00',
    TIMESTAMPTZ '2026-08-05 09:56:43.752346+03:00'
);

INSERT INTO public.palvelukatalogi_riskienhallinta_relation (palvelu_id, riski_id)
VALUES (1, 1);
INSERT INTO public.palvelukatalogi_dokumentaatio_relation (palvelu_id, dokumentaatio_id)
VALUES (1, 1);
INSERT INTO public.palvelukatalogi_tiketit_relation (palvelu_id, tiketti_id)
VALUES (1, 1);
INSERT INTO public.riskienhallinta_dokumentaatio_relation (riski_id, dokumentaatio_id)
VALUES (1, 1);
INSERT INTO public.riskienhallinta_tiketit_relation (riski_id, tiketti_id)
VALUES (1, 1);
INSERT INTO public.dokumentaatio_tiketit_relation (dokumentaatio_id, tiketti_id)
VALUES (3, 1);

-- Bind starter rows to reviewed image names. Startup fills only missing files
-- for these names and never overwrites an existing mutable runtime copy.
UPDATE public.palvelukatalogi SET cached_image = '7_1_1.jpg' WHERE id = 1;
UPDATE public.riskienhallinta SET cached_image = '8_1_1.jpg' WHERE id = 1;
UPDATE public.dokumentaatio
SET cached_image = CASE id
    WHEN 1 THEN '9_1_1.png'
    WHEN 2 THEN '9_2_1.png'
    WHEN 3 THEN '9_3_1.png'
END
WHERE id IN (1, 2, 3);
UPDATE public.tiketit SET cached_image = '10_1_1.jpg' WHERE id = 1;

SELECT setval(pg_get_serial_sequence('public.palvelukatalogi','id'), 1, TRUE);
SELECT setval(pg_get_serial_sequence('public.riskienhallinta','id'), 1, TRUE);
SELECT setval(pg_get_serial_sequence('public.dokumentaatio','id'), 3, TRUE);
SELECT setval(pg_get_serial_sequence('public.tiketit','id'), 1, TRUE);
SELECT setval(pg_get_serial_sequence('public.palvelukatalogi_assets','id'), 1, TRUE);
SELECT setval(pg_get_serial_sequence('public.riskienhallinta_assets','id'), 1, TRUE);
SELECT setval(pg_get_serial_sequence('public.tiketit_assets','id'), 1, TRUE);
-- Filterest public bootstrap: menus and field labels for the established mock
-- workspace. Cantonese is stored in the first-class yue language column.

INSERT INTO public.system_lang_keys (lang_key, fi, en, ch, yue, creation_spec) VALUES
  ('palvelukatalogi', 'Palvelut', 'Services', '服务', '服務', 'public fixture seed'),
  ('palvelukatalogi_front_page', 'Palvelut', 'Services', '服务', '服務', 'public fixture seed'),
  ('search_slogan_palvelukatalogi', 'Löydä palveluja nimen, omistajan tai palvelutason perusteella.', 'Find services by name, owner, or service level.', '按名称、负责人或服务级别查找服务。', '按名稱、負責人或者服務級別搵服務。', 'public fixture seed'),
  ('search_for_palvelukatalogi', 'Hae palveluja nimellä, omistajalla tai palvelutasolla', 'Search services by name, owner, or service level', '按名称、负责人或服务级别搜索服务', '按名稱、負責人或者服務級別搜尋服務', 'public fixture seed'),
  ('add_row_palvelukatalogi', 'Lisää palvelu', 'Add service', '添加服务', '新增服務', 'public fixture seed'),

  ('tiketit', 'Tiketit', 'Tickets', '工单', '工單', 'public fixture seed'),
  ('tiketit_front_page', 'Tiketit', 'Tickets', '工单', '工單', 'public fixture seed'),
  ('search_slogan_tiketit', 'Löydä tikettejä otsikon, tilan, prioriteetin tai vastuutiimin perusteella.', 'Find tickets by title, status, priority, or responsible team.', '按标题、状态、优先级或负责团队查找工单。', '按標題、狀態、優先次序或者負責團隊搵工單。', 'public fixture seed'),
  ('search_for_tiketit', 'Hae tikettejä otsikolla, tilalla, prioriteetilla tai vastuutiimillä', 'Search tickets by title, status, priority, or responsible team', '按标题、状态、优先级或负责团队搜索工单', '按標題、狀態、優先次序或者負責團隊搜尋工單', 'public fixture seed'),
  ('add_row_tiketit', 'Lisää tiketti', 'Add ticket', '添加工单', '新增工單', 'public fixture seed'),

  ('riskienhallinta', 'Riskit', 'Risks', '风险', '風險', 'public fixture seed'),
  ('riskienhallinta_front_page', 'Riskit', 'Risks', '风险', '風險', 'public fixture seed'),
  ('search_slogan_riskienhallinta', 'Löydä riskejä vaikutuksen, riskitason tai vastuutiimin perusteella.', 'Find risks by impact, risk level, or responsible team.', '按影响、风险等级或负责团队查找风险。', '按影響、風險等級或者負責團隊搵風險。', 'public fixture seed'),
  ('search_for_riskienhallinta', 'Hae riskejä vaikutuksella, riskitasolla tai vastuutiimillä', 'Search risks by impact, risk level, or responsible team', '按影响、风险等级或负责团队搜索风险', '按影響、風險等級或者負責團隊搜尋風險', 'public fixture seed'),
  ('add_row_riskienhallinta', 'Lisää riski', 'Add risk', '添加风险', '新增風險', 'public fixture seed'),

  ('dokumentaatio', 'Dokumentaatio', 'Documentation', '文档', '文件', 'public fixture seed'),
  ('dokumentaatio_front_page', 'Dokumentaatio', 'Documentation', '文档', '文件', 'public fixture seed'),
  ('search_slogan_dokumentaatio', 'Löydä ohjeita otsikon, kohdetiimin tai voimassaolon perusteella.', 'Find guidance by title, audience, or validity.', '按标题、目标团队或有效性查找文档。', '按標題、目標團隊或者有效性搵文件。', 'public fixture seed'),
  ('search_for_dokumentaatio', 'Hae ohjeita otsikolla, kohdetiimillä tai voimassaololla', 'Search guidance by title, audience, or validity', '按标题、目标团队或有效性搜索文档', '按標題、目標團隊或者有效性搜尋文件', 'public fixture seed'),
  ('add_row_dokumentaatio', 'Lisää dokumentti', 'Add document', '添加文档', '新增文件', 'public fixture seed'),

  -- Image-asset datasets use curated public labels instead of exposing their
  -- technical table names or generated "front page" search copy.
  ('palvelukatalogi_assets', 'Palvelukuvat', 'Service images', '服务图片', '服務圖片', 'public fixture seed'),
  ('palvelukatalogi_assets_front_page', 'Palvelukuvat', 'Service images', '服务图片', '服務圖片', 'public fixture seed'),
  ('search_slogan_palvelukatalogi_assets', 'Hallinnoi palveluihin liitettyjä kuvia ja niiden kuvauksia.', 'Manage images linked to services and their descriptions.', '管理与服务关联的图片及其说明。', '管理同服務相關嘅圖片同說明。', 'public fixture seed'),
  ('search_for_palvelukatalogi_assets', 'Hae palvelukuvia tiedostonimellä tai kuvauksella', 'Search service images by filename or description', '按文件名或说明搜索服务图片', '按檔案名稱或者說明搜尋服務圖片', 'public fixture seed'),

  ('riskienhallinta_assets', 'Riskikuvat', 'Risk images', '风险图片', '風險圖片', 'public fixture seed'),
  ('riskienhallinta_assets_front_page', 'Riskikuvat', 'Risk images', '风险图片', '風險圖片', 'public fixture seed'),
  ('search_slogan_riskienhallinta_assets', 'Hallinnoi riskejä, vaikutuksia ja hallintatoimia havainnollistavia kuvia.', 'Manage images that illustrate risks, impacts, and mitigating actions.', '管理用于说明风险、影响和应对措施的图片。', '管理用嚟說明風險、影響同應對措施嘅圖片。', 'public fixture seed'),
  ('search_for_riskienhallinta_assets', 'Hae riskikuvia tiedostonimellä tai kuvauksella', 'Search risk images by filename or description', '按文件名或说明搜索风险图片', '按檔案名稱或者說明搜尋風險圖片', 'public fixture seed'),

  ('dokumentaatio_assets', 'Dokumentaation kuvat', 'Documentation images', '文档图片', '文件圖片', 'public fixture seed'),
  ('dokumentaatio_assets_front_page', 'Dokumentaation kuvat', 'Documentation images', '文档图片', '文件圖片', 'public fixture seed'),
  ('search_slogan_dokumentaatio_assets', 'Hallinnoi ohjeissa ja dokumentaatiossa käytettäviä kuvia sekä niiden kuvauksia.', 'Manage images used in guidance and documentation, together with their descriptions.', '管理指南和文档中使用的图片及其说明。', '管理指南同文件使用嘅圖片同說明。', 'public fixture seed'),
  ('search_for_dokumentaatio_assets', 'Hae dokumentaation kuvia tiedostonimellä tai kuvauksella', 'Search documentation images by filename or description', '按文件名或说明搜索文档图片', '按檔案名稱或者說明搜尋文件圖片', 'public fixture seed'),

  ('tiketit_assets', 'Tikettien kuvat', 'Ticket images', '工单图片', '工單圖片', 'public fixture seed'),
  ('tiketit_assets_front_page', 'Tikettien kuvat', 'Ticket images', '工单图片', '工單圖片', 'public fixture seed'),
  ('search_slogan_tiketit_assets', 'Hallinnoi tiketteihin liitettyjä kuvakaappauksia, kuvia ja kuvauksia.', 'Manage screenshots, images, and descriptions linked to tickets.', '管理与工单关联的截图、图片和说明。', '管理同工單相關嘅螢幕截圖、圖片同說明。', 'public fixture seed'),
  ('search_for_tiketit_assets', 'Hae tikettien kuvia tiedostonimellä tai kuvauksella', 'Search ticket images by filename or description', '按文件名或说明搜索工单图片', '按檔案名稱或者說明搜尋工單圖片', 'public fixture seed'),

  ('palvelu', 'Palvelu', 'Service', '服务', '服務', 'public fixture seed'),
  ('kuvaus', 'Kuvaus', 'Description', '描述', '描述', 'public fixture seed'),
  ('omistava_tiimi', 'Omistava tiimi', 'Owning team', '负责团队', '負責團隊', 'public fixture seed'),
  ('palvelutaso', 'Palvelutaso', 'Service level', '服务级别', '服務級別', 'public fixture seed'),
  ('tila', 'Tila', 'Status', '状态', '狀態', 'public fixture seed'),
  ('vastuuhenkilo', 'Vastuuhenkilö', 'Owner', '负责人', '負責人', 'public fixture seed'),
  ('riski', 'Riski', 'Risk', '风险', '風險', 'public fixture seed'),
  ('vaikutus', 'Vaikutus', 'Impact', '影响', '影響', 'public fixture seed'),
  ('riskitaso', 'Riskitaso', 'Risk level', '风险级别', '風險級別', 'public fixture seed'),
  ('todennakoisyys', 'Todennäköisyys', 'Likelihood', '可能性', '可能性', 'public fixture seed'),
  ('alentamistoimet', 'Hallintatoimet', 'Mitigation', '缓解措施', '緩解措施', 'public fixture seed'),
  ('otsikko', 'Otsikko', 'Title', '标题', '標題', 'public fixture seed'),
  ('kohdetiimi', 'Kohdetiimi', 'Target team', '目标团队', '目標團隊', 'public fixture seed'),
  ('ohje', 'Ohje', 'Guidance', '指南', '指引', 'public fixture seed'),
  ('paivitetty', 'Katselmoitu', 'Reviewed', '审核日期', '審查日期', 'public fixture seed'),
  ('voimassaolo', 'Voimassaolo', 'Validity', '有效性', '有效性', 'public fixture seed'),
  ('vastuutiimi', 'Vastuutiimi', 'Responsible team', '负责团队', '負責團隊', 'public fixture seed'),
  ('maarapaiva', 'Määräpäivä', 'Due date', '截止日期', '截止日期', 'public fixture seed'),
  ('prioriteetti', 'Prioriteetti', 'Priority', '优先级', '優先次序', 'public fixture seed'),
  ('pyyntotyyppi', 'Pyyntötyyppi', 'Request type', '请求类型', '請求類型', 'public fixture seed'),
  ('cached_image', 'Kuva', 'Image', '图片', '圖片', 'public fixture seed'),
  ('cached_username', 'Käyttäjänimi', 'Username', '用户名', '用戶名稱', 'public fixture seed'),
  ('search_for_cached_username', 'Hae käyttäjänimellä', 'Search by username', '按用户名搜索', '按用戶名稱搜尋', 'public fixture seed'),
  ('sort_images_first', 'Kuvalliset ensin', 'Rows with images first', '有图片的行优先', '有圖片嘅資料列優先', 'public fixture seed'),

  -- Travel datasets keep exact bilingual navigation names before and after
  -- the planned app_ technical-prefix normalization. Other locales fall back
  -- to English until project-owned translations are authored and reviewed.
  ('travel_info', 'Matkainfo', 'Travel info', '', '', 'curated bilingual travel dataset label'),
  ('travel_info_front_page', 'Matkainfo', 'Travel information', '', '', 'curated bilingual travel dataset hero label'),
  ('app_travel_info', 'Matkainfo', 'Travel info', '', '', 'curated bilingual travel dataset label'),
  ('travel_deals', 'Matkatarjoukset', 'Travel deals', '', '', 'curated bilingual travel dataset label'),
  ('app_travel_deals', 'Matkatarjoukset', 'Travel deals', '', '', 'curated bilingual travel dataset label'),

  -- Calendar presentation controls are product-owned copy. They must be
  -- available before the view renders; the public runtime never calls AI to
  -- repair missing translations.
  ('calendar_month', 'Kuukausi', 'Month', '月', '月', 'public fixture seed'),
  ('calendar_week', 'Viikko', 'Week', '周', '週', 'public fixture seed'),
  ('calendar_day', 'Päivä', 'Day', '日', '日', 'public fixture seed'),
  ('calendar_agenda', 'Agenda', 'Agenda', '日程', '議程', 'public fixture seed'),
  ('calendar_today', 'Tänään', 'Today', '今天', '今日', 'public fixture seed'),
  ('calendar_no_events', 'Ei tapahtumia', 'No events', '没有事件', '冇活動', 'public fixture seed'),
  ('calendar_no_date_column', 'Kalenterille sopivaa päivämääräkenttää ei löytynyt', 'No calendar date column found', '未找到日历日期字段', '搵唔到日曆日期欄位', 'public fixture seed'),

  -- Shared navigation and tool labels rendered by the public application shell.
  ('account', 'Tili', 'Account', '账户', '帳戶', 'public fixture seed'),
  ('logout', 'Kirjaudu ulos', 'Logout', '退出登录', '登出', 'public fixture seed'),
  ('privacy_notice_login_read_link', 'Lue tietosuojaseloste', 'Read the privacy notice', '阅读隐私声明', '閱讀私隱聲明', 'Sign-in page link that opens the privacy notice; reading it is not required to sign in (K111).'),
  ('filter_mode_exact_value', 'Tarkka arvo', 'Exact value', '精确值', '精確值', 'Tooltip and accessible name for the filter mode that matches one exact value.'),
  ('filter_mode_range', 'Arvoväli', 'Range', '范围', '範圍', 'Tooltip and accessible name for the filter mode that matches a lower-to-upper range.'),
  ('filter_mode_condition_expression', 'Kaava', 'Query', '查询', '查詢', 'Tooltip and accessible name for the filter mode that accepts a query.'),
  ('system_config', 'Järjestelmäasetukset', 'System configuration', '系统配置', '系統設定', 'public fixture seed'),
  ('users', 'Käyttäjät', 'Users', '用户', '用戶', 'public fixture seed'),
  ('system_users_front_page', 'Käyttäjät', 'Users', '用户', '用戶', 'public fixture seed'),
  ('search_slogan_system_users', 'Löydä käyttäjiä nimen, käyttäjätunnuksen tai käyttöoikeusryhmän perusteella.', 'Find users by name, username, or permission group.', '按姓名、用户名或权限组查找用户。', '按姓名、用戶名稱或者權限群組搵用戶。', 'public fixture seed'),
  ('search_for_system_users', 'Hae käyttäjiä nimellä, käyttäjätunnuksella tai käyttöoikeusryhmällä', 'Search users by name, username, or permission group', '按姓名、用户名或权限组搜索用户', '按姓名、用戶名稱或者權限群組搜尋用戶', 'public fixture seed'),
  ('admin_and_development_tools', 'Ylläpidon ja kehityksen työkalut', 'Admin and development tools', '管理和开发工具', '管理及開發工具', 'public fixture seed'),
  ('admin_tools', 'Ylläpidon työkalut', 'Admin tools', '管理工具', '管理工具', 'public fixture seed'),
  ('permissions', 'Käyttöoikeudet', 'Permissions', '权限', '權限', 'public fixture seed'),
  ('table_tools', 'Taulutyökalut', 'Table tools', '表格工具', '資料表工具', 'public fixture seed'),
  ('create_table', 'Luo taulu', 'Create table', '创建表格', '建立資料表', 'public fixture seed'),
  ('foreign_keys', 'Vierasavaimet', 'Foreign keys', '外键', '外鍵', 'public fixture seed'),
  ('asset_linking', 'Assettien linkitys', 'Asset linking', '资源关联', '資產連結', 'public fixture seed'),
  ('card_visibility', 'Korttien näkyvyys', 'Card visibility', '卡片可见性', '卡片顯示設定', 'public fixture seed'),
  ('service_catalog_moderation', 'Palvelukatalogin moderointi', 'Service catalog moderation', '服务目录审核', '服務目錄審核', 'public fixture seed'),
  ('child_tab_config', 'Alivälilehtien asetukset', 'Child tab configuration', '子标签页配置', '子分頁設定', 'public fixture seed'),
  ('dataset_alias_management', 'Tietojoukkoaliasten hallinta', 'Dataset alias management', '数据集别名管理', '資料集別名管理', 'public fixture seed'),
  ('dataset_header_config', 'Tietojoukko-otsikoiden asetukset', 'Dataset header configuration', '数据集标题配置', '資料集標題設定', 'public fixture seed'),
  ('maintenance', 'Ylläpito', 'Maintenance', '维护', '維護', 'public fixture seed'),
  ('add_notification_trigger', 'Lisää ilmoituslaukaisin', 'Add notification trigger', '添加通知触发器', '新增通知觸發器', 'public fixture seed'),
  ('refresh_embeddings', 'Päivitä upotukset', 'Refresh embeddings', '刷新嵌入', '更新嵌入資料', 'public fixture seed'),
  ('check_json_columns', 'Tarkista JSON-sarakkeet', 'Check JSON columns', '检查 JSON 列', '檢查 JSON 欄位', 'public fixture seed'),
  ('database_consistency', 'Tietokannan eheys', 'Database consistency', '数据库一致性', '資料庫一致性', 'public fixture seed'),
  ('empty_rows', 'Tyhjät rivit', 'Empty rows', '空行', '空白資料列', 'public fixture seed'),
  ('fix_media_subfolders', 'Korjaa median alikansiot', 'Fix media subfolders', '修复媒体子文件夹', '修正媒體子資料夾', 'public fixture seed'),
  ('check_and_fix_all_datasets', 'Tarkista ja korjaa kaikki aineistot', 'Check & fix all datasets', '检查并修复所有数据集', '檢查並修正所有資料集', 'public fixture seed'),
  ('check_all_media_subfolders', 'Tarkista kaikki aineistot', 'Check all datasets', '检查所有数据集', '檢查所有資料集', 'public fixture seed'),
  ('fk_cache_triggers', 'Vierasavainvälimuistin laukaisimet', 'Foreign-key cache triggers', '外键缓存触发器', '外鍵快取觸發器', 'public fixture seed'),
  ('translation_helper', 'Käännösavustaja', 'Translation helper', '翻译助手', '翻譯助手', 'public fixture seed'),
  ('text_index_maintenance', 'Teksti-indeksien ylläpito', 'Text index maintenance', '文本索引维护', '文字索引維護', 'public fixture seed'),
  ('user_tools', 'Käyttäjän työkalut', 'User tools', '用户工具', '用戶工具', 'public fixture seed'),
  ('create', 'Luo', 'Create', '创建', '建立', 'public fixture seed'),
  ('user', 'Käyttäjä', 'User', '用户', '用戶', 'public fixture seed'),
  ('register', 'Rekisteröidy', 'Register', '注册', '註冊', 'public fixture seed'),
  ('database', 'Tietokanta', 'Database', '数据库', '資料庫', 'public fixture seed'),
  ('system', 'Järjestelmä', 'System', '系统', '系統', 'public fixture seed'),
  ('development', 'Kehitys', 'Development', '开发', '開發', 'public fixture seed'),
  ('apps', 'Sovellukset', 'Apps', '应用', '應用程式', 'public fixture seed'),
  ('filterest', 'Filterest', 'Filterest', 'Filterest', 'Filterest', 'public fixture seed'),
  ('users_and_groups', 'Käyttäjät ja ryhmät', 'Users and groups', '用户与用户组', '用戶同群組', 'public fixture seed'),
  ('logs', 'Lokit', 'Logs', '日志', '日誌', 'public fixture seed'),
  ('mgmt_helpers', 'Hallinnan apurakenteet', 'Management helpers', '管理辅助项', '管理輔助項目', 'public fixture seed'),
  ('functions_and_rights', 'Toiminnot ja oikeudet', 'Functions and rights', '功能与权限', '功能同權限', 'public fixture seed'),
  ('about', 'Tietoja', 'About', '关于', '關於', 'public fixture seed'),
  ('lang', 'Kielet', 'Language', '语言', '語言', 'public fixture seed'),
  ('tables', 'Taulut', 'Tables', '表格', '資料表', 'public fixture seed'),
  ('columns', 'Sarakkeet', 'Columns', '列', '欄位', 'public fixture seed'),
  ('other_tables', 'Muut taulut', 'Other tables', '其他表格', '其他資料表', 'public fixture seed'),

  -- Public runtime tables and fixture relations shown in the database tree.
  ('ai_chat_conversations', 'AI-keskustelut', 'AI chat conversations', 'AI 聊天记录', 'AI 對話', 'public fixture seed'),
  ('dokumentaatio_tiketit_relation', 'Dokumenttien ja tikettien relaatiot', 'Document and ticket relations', '文档与工单关系', '文件與工單關係', 'public fixture seed'),
  ('palvelukatalogi_dokumentaatio_relation', 'Palvelujen ja dokumenttien relaatiot', 'Service and document relations', '服务与文档关系', '服務與文件關係', 'public fixture seed'),
  ('palvelukatalogi_riskienhallinta_relation', 'Palvelujen ja riskien relaatiot', 'Service and risk relations', '服务与风险关系', '服務與風險關係', 'public fixture seed'),
  ('palvelukatalogi_tiketit_relation', 'Palvelujen ja tikettien relaatiot', 'Service and ticket relations', '服务与工单关系', '服務與工單關係', 'public fixture seed'),
  ('payments', 'Maksut', 'Payments', '付款', '付款', 'public fixture seed'),
  ('riskienhallinta_dokumentaatio_relation', 'Riskien ja dokumenttien relaatiot', 'Risk and document relations', '风险与文档关系', '風險與文件關係', 'public fixture seed'),
  ('riskienhallinta_tiketit_relation', 'Riskien ja tikettien relaatiot', 'Risk and ticket relations', '风险与工单关系', '風險與工單關係', 'public fixture seed'),
  ('spatial_ref_sys', 'Koordinaattijärjestelmät', 'Spatial reference systems', '空间参考系统', '空間參考系統', 'public fixture seed'),
  ('system_about', 'Tietoa', 'About', '关于', '關於', 'public fixture seed'),
  ('system_audit_log', 'Auditointiloki', 'Audit log', '审计日志', '稽核記錄', 'public fixture seed'),
  ('system_child_tab_config', 'Alivälilehtien asetukset', 'Child tab configuration', '子标签页配置', '子分頁設定', 'public fixture seed'),
  ('system_column_control', 'Sarakkeiden hallinta', 'Column control', '列控制', '欄位控制', 'public fixture seed'),
  ('system_column_details', 'Sarakkeiden tiedot', 'Column details', '列详情', '欄位詳細資料', 'public fixture seed'),
  ('system_db_tables', 'Tietokannan taulut', 'Database tables', '数据库表', '資料庫資料表', 'public fixture seed'),
  ('system_db_version', 'Tietokantaversio', 'Database version', '数据库版本', '資料庫版本', 'public fixture seed'),
  ('system_embedding_refresh_jobs', 'Embedding-päivitysjono', 'Embedding refresh jobs', '嵌入刷新任务', '嵌入重新整理工作', 'public fixture seed'),
  ('system_dataset_sort_defaults', 'Taulujen lajitteluoletukset', 'Dataset Sort Defaults', '数据表排序默认值', '資料表排序預設值', 'public fixture seed'),
  ('system_dataset_media', 'Tietojoukkojen kuvat', 'Dataset Media', '数据集媒体', '資料集媒體', 'public fixture seed'),
  ('system_foreign_key_relations_1_m', 'Vierasavainrelaatiot 1:M', 'Foreign-key relations 1:M', '外键关系 1:M', '外鍵關係 1:M', 'public fixture seed'),
  ('system_foreign_key_relations_m_m', 'Vierasavainrelaatiot M:M', 'Foreign-key relations M:M', '外键关系 M:M', '外鍵關係 M:M', 'public fixture seed'),
  ('system_functions', 'Järjestelmätoiminnot', 'System functions', '系统功能', '系統功能', 'public fixture seed'),
  ('system_group_table_func_rights', 'Ryhmien taulutoimintojen oikeudet', 'Group table-function rights', '组表功能权限', '群組資料表功能權限', 'public fixture seed'),
  ('system_languages', 'Kielet', 'Languages', '语言', '語言', 'Static database-tree label for the canonical UI-language registry; authored for every supported locale so normal navigation never requests an AI translation.'),
  ('system_lang_key_translations', 'Kieliavainten käännökset', 'Language key translations', '语言键翻译', '語言鍵翻譯', 'Static database-tree label for normalized UI language-key translations; authored for every supported locale so normal navigation never requests an AI translation.'),
  ('system_lang_keys', 'Kieliavaimet', 'Language keys', '语言键', '語言鍵', 'public fixture seed'),
  ('system_lang_keys_archive', 'Kieliavainarkisto', 'Language-key archive', '语言键归档', '語言鍵封存', 'public fixture seed'),
  ('system_lang_key_sources', 'Kieliavainlähteet', 'Language-key sources', '语言键来源', '語言鍵來源', 'public fixture seed'),
  ('system_schema_migrations', 'Skeemamigraatiot', 'Schema migrations', '架构迁移', '結構描述遷移', 'public fixture seed'),
  ('system_table_folders', 'Taulukansiot', 'Table folders', '表格文件夹', '資料表資料夾', 'public fixture seed'),
  ('system_table_row_view_counts', 'Rivien näyttökerrat', 'Table row view counts', '表行查看次数', '資料列檢視次數', 'public fixture seed'),
  ('system_table_views', 'Taulunäkymät', 'Table views', '表格视图', '資料表檢視', 'public fixture seed'),
  ('system_transaction_log', 'Tapahtumaloki', 'Transaction log', '事务日志', '交易記錄', 'public fixture seed'),
  ('system_column_field_sets', 'Kenttäkokoelmat', 'Field collections', '字段集合', '欄位集合', 'public fixture seed'),
  ('system_column_field_set_members', 'Kenttäkokoelmien kentät', 'Field collection members', '字段集合成员', '欄位集合成員', 'public fixture seed'),
  ('system_view_field_set_assignments', 'Näkymien kenttäkokoelmat', 'View field assignments', '视图字段分配', '檢視欄位指派', 'public fixture seed'),
  ('system_user_visual_preferences', 'Käyttäjän ulkoasuvalinnat', 'User Visual Preferences', '用户视觉偏好', '用戶視覺偏好', 'Static database-tree label for account-owned visual preferences.'),
  ('theme_toggle_system', 'Teema: järjestelmän mukaan', 'Theme: system', '主题：跟随系统', '主題：跟隨系統', 'Accessible label for the system theme state.'),
  ('theme_toggle_dark', 'Teema: tumma', 'Theme: dark', '主题：深色', '主題：深色', 'Accessible label for the dark theme state.'),
  ('theme_toggle_light', 'Teema: vaalea', 'Theme: light', '主题：浅色', '主題：淺色', 'Accessible label for the light theme state.'),
  ('theme_toggle_locked_light', 'Teema: lukittu vaaleaksi', 'Theme: locked light', '主题：锁定浅色', '主題：鎖定淺色', 'Accessible label for the site-locked light theme state.'),
  ('theme_toggle_locked_dark', 'Teema: lukittu tummaksi', 'Theme: locked dark', '主题：锁定深色', '主題：鎖定深色', 'Accessible label for the site-locked dark theme state.'),
  ('edit_site_field_default', 'Muokkaa sivuston oletusta', 'Edit site default', '编辑站点默认字段', '編輯網站預設欄位', 'public fixture seed'),
  ('edit_personal_field_selection', 'Palaa omaan valintaan', 'Return to personal selection', '返回个人字段选择', '返回個人欄位選擇', 'public fixture seed'),
  ('return_to_site_default', 'Palaa sivuston oletukseen', 'Return to site default', '继承站点默认值', '使用網站預設值', 'public fixture seed'),
  ('site_default_restored', 'Sivuston oletus palautettu', 'Site default restored', '已恢复站点默认值', '已恢復網站預設值', 'public fixture seed'),
  ('shared', 'Jaettu', 'Shared', '共享', '共用', 'public fixture seed'),
  ('field_set_fields_placeholder', 'Kentät kenttäjoukossa', 'Fields in collection', '字段集中的字段', '欄位集中的欄位', 'public fixture seed'),
  ('fields_selected', 'kenttää valittu', 'fields selected', '个字段已选择', '個欄位已選取', 'public fixture seed'),
  ('system_user_group_memberships', 'Käyttäjäryhmien jäsenyydet', 'User group memberships', '用户组成员关系', '用戶群組成員關係', 'public fixture seed'),
  ('system_user_groups', 'Käyttäjäryhmät', 'User groups', '用户组', '用戶群組', 'public fixture seed'),
  ('system_users', 'Järjestelmän käyttäjät', 'System users', '系统用户', '系統用戶', 'public fixture seed'),
  ('views', 'Näkymät', 'Views', '视图', '檢視', 'public fixture seed'),
  ('geography_columns', 'Maantieteelliset sarakkeet', 'Geography columns', '地理列', '地理欄位', 'public fixture seed'),
  ('geometry_columns', 'Geometriasarakkeet', 'Geometry columns', '几何列', '幾何欄位', 'public fixture seed'),

  -- Article fields, generated relation labels, search labels, and child-tab actions.
  ('palvelu_id', 'Palvelun id', 'Service id', '服务 ID', '服務 ID', 'public fixture seed'),
  ('open_in_new_tab', 'Avaa uudessa välilehdessä', 'Open in new tab', '在新标签页中打开', '喺新分頁開啟', 'public fixture seed'),
  ('palvelu_name', 'Palvelun nimi', 'Service name', '服务名称', '服務名稱', 'public fixture seed'),
  ('dokumentaatio_id', 'Dokumentin id', 'Document id', '文档 ID', '文件 ID', 'public fixture seed'),
  ('dokumentaatio_name', 'Dokumentin nimi', 'Document name', '文档名称', '文件名稱', 'public fixture seed'),
  ('kuva', 'Kuva', 'Image', '图片', '圖片', 'public fixture seed'),
  ('riski_id', 'Riskin id', 'Risk id', '风险 ID', '風險 ID', 'public fixture seed'),
  ('riski_name', 'Riskin nimi', 'Risk name', '风险名称', '風險名稱', 'public fixture seed'),
  ('edit', 'Muokkaa', 'Edit', '编辑', '編輯', 'public fixture seed'),
  ('cancel', 'Peruuta', 'Cancel', '取消', '取消', 'public fixture seed'),
  ('delete', 'Poista', 'Delete', '删除', '刪除', 'public fixture seed'),
  ('riski_name (ln)', 'Riskin nimi', 'Risk name', '风险名称', '風險名稱', 'public fixture seed'),
  ('search_for_riski_name (ln)', 'Hae riskin nimestä', 'Search risk name', '搜索风险名称', '搜尋風險名稱', 'public fixture seed'),
  ('palvelu_name (ln)', 'Palvelun nimi', 'Service name', '服务名称', '服務名稱', 'public fixture seed'),
  ('search_for_palvelu_name (ln)', 'Hae palvelun nimestä', 'Search service name', '搜索服务名称', '搜尋服務名稱', 'public fixture seed'),
  ('dokumentaatio_name (ln)', 'Dokumentin nimi', 'Document name', '文档名称', '文件名稱', 'public fixture seed'),
  ('search_for_dokumentaatio_name (ln)', 'Hae dokumentin nimestä', 'Search document name', '搜索文档名称', '搜尋文件名稱', 'public fixture seed'),
  ('search_for_riski_id', 'Hae riskin id:stä', 'Search risk id', '搜索风险 ID', '搜尋風險 ID', 'public fixture seed'),
  ('search_for_maarapaiva', 'Hae määräpäivästä', 'Search due date', '搜索截止日期', '搜尋截止日期', 'public fixture seed'),
  ('search_for_id', 'Hae id:stä', 'Search id', '搜索 ID', '搜尋 ID', 'public fixture seed'),
  ('search_for_palvelu_id', 'Hae palvelun id:stä', 'Search service id', '搜索服务 ID', '搜尋服務 ID', 'public fixture seed'),
  ('search_for_dokumentaatio_id', 'Hae dokumentin id:stä', 'Search document id', '搜索文档 ID', '搜尋文件 ID', 'public fixture seed'),
  ('search_for_kuva', 'Hae kuvasta', 'Search image', '搜索图片', '搜尋圖片', 'public fixture seed'),
  ('search_for_created', 'Hae luontiajasta', 'Search creation time', '搜索创建时间', '搜尋建立時間', 'public fixture seed'),
  ('search_for_updated', 'Hae päivitysajasta', 'Search update time', '搜索更新时间', '搜尋更新時間', 'public fixture seed'),
  ('chat_for_table', 'Keskustelu – $table_name', 'Chat – $table_name', '$table_name 表聊天', '$table_name 資料表傾偈', 'public fixture seed'),
  ('chat_welcome_message', 'Miten voin auttaa tämän taulun kanssa?', 'How can I help with this table?', '我能如何协助处理此表？', '我可以點樣幫你處理呢個資料表？', 'public fixture seed'),
  ('delete_history', 'Poista keskusteluhistoria', 'Delete chat history', '删除聊天记录', '刪除對話記錄', 'public fixture seed'),
  ('open', 'Avaa', 'Open', '打开', '開啟', 'public fixture seed'),
  ('showing_first_50', 'Näytetään ensimmäiset 50 riviä', 'Showing the first 50 rows', '显示前 50 行', '顯示首 50 個資料列', 'public fixture seed'),
  ('name', 'Nimi', 'Name', '名称', '名稱', 'public fixture seed'),
  ('comments', 'Kommentit', 'Comments', '评论', '留言', 'public fixture seed'),
  ('write_comment', 'Kirjoita kommentti', 'Write a comment', '撰写评论', '撰寫留言', 'public fixture seed'),
  ('send', 'Lähetä', 'Send', '发送', '傳送', 'public fixture seed'),

  ('row_article_section_details', 'Tiedot', 'Details', '详细信息', '詳細資料', 'public fixture seed'),
  ('row_article_section_task_progress', 'Edistyminen', 'Progress', '进度', '進度', 'public fixture seed'),
  ('row_article_section_images', 'Kuvat', 'Images', '图片', '圖片', 'public fixture seed'),
  ('row_article_section_attachments', 'Liitteet', 'Attachments', '附件', '附件', 'public fixture seed'),
  ('row_article_section_related_rows', 'Liittyvät rivit', 'Related rows', '关联行', '關聯資料列', 'public fixture seed'),
  ('search_for_palvelu', 'Hae palvelusta', 'Search service', '搜索服务', '搜尋服務', 'public fixture seed'),
  ('search_for_kuvaus', 'Hae kuvauksesta', 'Search description', '搜索描述', '搜尋描述', 'public fixture seed'),
  ('search_for_omistava_tiimi', 'Hae omistavasta tiimistä', 'Search owning team', '搜索负责团队', '搜尋負責團隊', 'public fixture seed'),
  ('search_for_palvelutaso', 'Hae palvelutasosta', 'Search service level', '搜索服务级别', '搜尋服務級別', 'public fixture seed'),
  ('search_for_tila', 'Hae tilasta', 'Search status', '搜索状态', '搜尋狀態', 'public fixture seed'),
  ('search_for_vastuuhenkilo', 'Hae vastuuhenkilöstä', 'Search owner', '搜索负责人', '搜尋負責人', 'public fixture seed'),
  ('search_for_riski', 'Hae riskistä', 'Search risk', '搜索风险', '搜尋風險', 'public fixture seed'),
  ('search_for_vaikutus', 'Hae vaikutuksesta', 'Search impact', '搜索影响', '搜尋影響', 'public fixture seed'),
  ('search_for_riskitaso', 'Hae riskitasosta', 'Search risk level', '搜索风险级别', '搜尋風險級別', 'public fixture seed'),
  ('search_for_todennakoisyys', 'Hae todennäköisyydestä', 'Search likelihood', '搜索可能性', '搜尋可能性', 'public fixture seed'),
  ('search_for_alentamistoimet', 'Hae hallintatoimista', 'Search mitigation', '搜索缓解措施', '搜尋緩解措施', 'public fixture seed'),
  ('search_for_otsikko', 'Hae otsikosta', 'Search title', '搜索标题', '搜尋標題', 'public fixture seed'),
  ('search_for_kohdetiimi', 'Hae kohdetiimistä', 'Search target team', '搜索目标团队', '搜尋目標團隊', 'public fixture seed'),
  ('search_for_ohje', 'Hae ohjeesta', 'Search guidance', '搜索指南', '搜尋指引', 'public fixture seed'),
  ('search_for_voimassaolo', 'Hae voimassaolosta', 'Search validity', '搜索有效性', '搜尋有效性', 'public fixture seed'),
  ('search_for_vastuutiimi', 'Hae vastuutiimistä', 'Search responsible team', '搜索负责团队', '搜尋負責團隊', 'public fixture seed'),
  ('search_for_prioriteetti', 'Hae prioriteetista', 'Search priority', '搜索优先级', '搜尋優先次序', 'public fixture seed'),
  ('search_for_pyyntotyyppi', 'Hae pyyntötyypistä', 'Search request type', '搜索请求类型', '搜尋請求類型', 'public fixture seed')
ON CONFLICT (lang_key) DO UPDATE
SET fi = EXCLUDED.fi,
    en = EXCLUDED.en,
    ch = EXCLUDED.ch,
    yue = EXCLUDED.yue,
    updated = now(),
    creation_spec = EXCLUDED.creation_spec;

-- Public runtime metadata columns. Finnish and English values are aligned with
-- the current Filterest VPS where available; Chinese values are curated here so
-- generated instances never need AI translation for ordinary dataset metadata.
INSERT INTO public.system_lang_keys (lang_key, fi, en, ch, yue, creation_spec) VALUES
  ('id', 'Tunniste', 'ID', 'ID', 'ID', 'public fixture metadata seed'),
  ('created', 'Luotu', 'Created', '创建时间', '建立時間', 'public fixture metadata seed'),
  ('updated', 'Päivitetty', 'Updated', '更新时间', '更新時間', 'public fixture metadata seed'),
  ('description', 'Kuvaus', 'Description', '描述', '描述', 'curated shared row-description label'),
  ('link', 'Linkki', 'Link', '链接', '連結', 'curated shared row-link label'),
  ('keywords', 'Avainsanat', 'Keywords', '关键词', '關鍵字', 'curated shared row-keywords label'),
  ('admin_access_allowed', 'Kelpaa ylläpitäjäksi', 'Admin eligible', '可担任管理员', '可擔任管理員', 'public fixture metadata seed'),
  ('admin_approved', 'Hyväksytty', 'Approved', '已批准', '已批准', 'public fixture metadata seed'),
  ('admin_user_id', 'Järjestelmänvalvojan käyttäjätunnus', 'Admin user ID', '管理员用户 ID', '管理員用戶 ID', 'public fixture metadata seed'),
  ('amount_cents', 'Summa (sentteinä)', 'Amount (cents)', '金额（分）', '金額（仙）', 'public fixture metadata seed'),
  ('applied_at', 'Käytetty', 'Applied at', '应用时间', '套用時間', 'public fixture metadata seed'),
  ('app_name', 'Sovelluksen nimi', 'App name', '应用名称', '應用程式名稱', 'public fixture metadata seed'),
  ('archived_at', 'Arkistoitu', 'Archived at', '归档时间', '封存時間', 'public fixture metadata seed'),
  ('auth_name', 'Auktoriteetin nimi', 'Authority name', '授权机构名称', '授權機構名稱', 'public fixture metadata seed'),
  ('auth_srid', 'Auktoriteetin SRID', 'Authority SRID', '授权机构 SRID', '授權機構 SRID', 'public fixture metadata seed'),
  ('bio_social_medias', 'Bio', 'Bio', '个人简介', '個人簡介', 'public fixture metadata seed'),
  ('boolean_value', 'Totuusarvo', 'Boolean value', '布尔值', '布林值', 'public fixture metadata seed'),
  ('bridging_col_a', 'Yhdistävä sarake A', 'Bridging column A', '桥接列 A', '橋接欄位 A', 'public fixture metadata seed'),
  ('bridging_col_b', 'Yhdistävä sarake B', 'Bridging column B', '桥接列 B', '橋接欄位 B', 'public fixture metadata seed'),
  ('bridging_table_name', 'Yhdistävän taulun nimi', 'Bridging table name', '桥接表名称', '橋接資料表名稱', 'public fixture metadata seed'),
  ('bridging_table_uid', 'Välitaulun UID', 'Bridging table UID', '桥接表 UID', '橋接資料表 UID', 'public fixture metadata seed'),
  ('cached_name_col_in_src', '@nimen sarake lähteessä', '@name column in source', '源表中的缓存名称列', '來源資料表嘅快取名稱欄位', 'public fixture metadata seed'),
  ('cached_oid', '@OID', 'Cached OID', '缓存 OID', '快取 OID', 'public fixture metadata seed'),
  ('card_detail_capitalization', 'Kortin yksityiskohdan kapitalisointi', 'Card detail capitalization', '卡片详情首字母大写', '卡片詳細資料首字母大寫', 'public fixture metadata seed'),
  ('card_detail_icon_key', 'Kortin yksityiskohdan kuvakeavain', 'Card detail icon key', '卡片详情图标键', '卡片詳細資料圖示鍵', 'public fixture metadata seed'),
  ('card_detail_icon_svg', 'Kortin yksityiskohdan kuvake SVG', 'Card detail icon SVG', '卡片详情图标 SVG', '卡片詳細資料圖示 SVG', 'public fixture metadata seed'),
  ('card_detail_label_mode', 'Kortin yksityiskohdan otsikon tila', 'Card detail label mode', '卡片详情标签模式', '卡片詳細資料標籤模式', 'public fixture metadata seed'),
  ('card_details_layout', 'Kortin tietojen asettelu', 'Card details layout', '卡片详情布局', '卡片詳細資料版面', 'public fixture metadata seed'),
  ('card_element', 'Kortin elementti', 'Card element', '卡片元素', '卡片元素', 'public fixture metadata seed'),
  ('card_style_variant', 'Kortin tyylivariantti', 'Card style variant', '卡片样式变体', '卡片樣式變體', 'public fixture metadata seed'),
  ('ch', 'Kiina', 'Chinese', '简体中文', '簡體中文', 'public fixture metadata seed'),
  ('column_label', 'Sarakkeen otsikko', 'Column label', '列标签', '欄位標籤', 'public fixture metadata seed'),
  ('column_name', 'Sarakkeen nimi', 'Column name', '列名', '欄位名稱', 'public fixture metadata seed'),
  ('column_uid', 'Sarakkeen UID', 'Column UID', '列 UID', '欄位 UID', 'public fixture metadata seed'),
  ('column_width_px', 'Sarakkeen leveys (px)', 'Column width (px)', '列宽（像素）', '欄位寬度（像素）', 'public fixture metadata seed'),
  ('co_number', 'CO-numero', 'CO number', 'CO 编号', 'CO 編號', 'public fixture metadata seed'),
  ('created_at', 'Luotu', 'Created at', '创建时间', '建立時間', 'public fixture metadata seed'),
  ('creation_spec', 'Tiedot luomisesta', 'Creation specification', '创建说明', '建立規格', 'public fixture metadata seed'),
  ('currency', 'Valuutta', 'Currency', '货币', '貨幣', 'public fixture metadata seed'),
  ('customer_email', 'Asiakkaan sähköposti', 'Customer email', '客户电子邮件', '客戶電郵', 'public fixture metadata seed'),
  ('dataset', 'Aineisto', 'Dataset', '数据集', '資料集', 'public fixture metadata seed'),
  ('data_type', 'Datatyyppi', 'Data type', '数据类型', '資料類型', 'public fixture metadata seed'),
  ('default_view_id', 'Näkymän oletustunnus', 'Default view ID', '默认视图 ID', '預設檢視 ID', 'public fixture metadata seed'),
  ('details', 'Tiedot', 'Details', '详细信息', '詳細資料', 'public fixture metadata seed'),
  ('disabled', 'Pois käytöstä', 'Disabled', '已禁用', '已停用', 'public fixture metadata seed'),
  ('display_name', 'Näyttönimi', 'Display name', '显示名称', '顯示名稱', 'public fixture metadata seed'),
  ('duration_ms', 'Kesto (ms)', 'Duration (ms)', '持续时间（毫秒）', '持續時間（毫秒）', 'public fixture metadata seed'),
  ('editable_in_ui', 'Muokattavissa käyttöliittymässä', 'Editable in UI', '可在界面中编辑', '可喺介面編輯', 'public fixture metadata seed'),
  ('en', 'Englanti', 'English', '英语', '英文', 'public fixture metadata seed'),
  ('enabled', 'Käytössä', 'Enabled', '已启用', '已啟用', 'public fixture metadata seed'),
  ('error_message', 'Virheilmoitus', 'Error message', '错误消息', '錯誤訊息', 'public fixture metadata seed'),
  ('external_order_id', 'Ulkoinen tilaus-ID', 'External order ID', '外部订单 ID', '外部訂單 ID', 'public fixture metadata seed'),
  ('fco_number', 'FCO-numero', 'FCO number', 'FCO 编号', 'FCO 編號', 'public fixture metadata seed'),
  ('fi', 'Suomi', 'Finnish', '芬兰语', '芬蘭文', 'public fixture metadata seed'),
  ('filename', 'Tiedostonimi', 'Filename', '文件名', '檔案名稱', 'public fixture metadata seed'),
  ('filterbar_visible_by_default', 'Suodatinpalkki oletuksena näkyvissä', 'Filter bar visible by default', '默认显示筛选栏', '預設顯示篩選列', 'public fixture metadata seed'),
  ('fk_display_column', 'Viiteavaimen näyttösarake', 'FK display column', '外键显示列', '外鍵顯示欄位', 'public fixture metadata seed'),
  ('folder_description', 'Kansion kuvaus', 'Folder description', '文件夹描述', '資料夾描述', 'public fixture metadata seed'),
  ('folder_id', 'Kansion tunnus', 'Folder ID', '文件夹 ID', '資料夾 ID', 'public fixture metadata seed'),
  ('folder_name', 'Kansion nimi', 'Folder name', '文件夹名称', '資料夾名稱', 'public fixture metadata seed'),
  ('full_name', 'Koko nimi', 'Full name', '全名', '全名', 'public fixture metadata seed'),
  ('function_id', 'Toiminnon tunniste', 'Function ID', '功能 ID', '功能 ID', 'public fixture metadata seed'),
  ('group_id', 'Ryhmä ID', 'Group ID', '用户组 ID', '群組 ID', 'public fixture metadata seed'),
  ('handler_name', 'Käsittelijän nimi', 'Handler name', '处理程序名称', '處理程式名稱', 'public fixture metadata seed'),
  ('hidden', 'Piilotettu', 'Hidden', '已隐藏', '已隱藏', 'public fixture metadata seed'),
  ('hide_everywhere', 'Piilota kaikkialla', 'Hide everywhere', '在所有位置隐藏', '喺所有位置隱藏', 'public fixture metadata seed'),
  ('hide_false_null_on_big_crd', 'Piilota epätosi/tyhjä isossa kortissa', 'Hide false/null on big card', '在文章视图中隐藏假值或空值', '喺文章檢視隱藏假值或空值', 'public fixture metadata seed'),
  ('hide_false_null_on_sml_crd', 'Piilota epätosi/tyhjä pienessä kortissa', 'Hide false/null on small card', '在小卡片中隐藏假值或空值', '喺細卡片隱藏假值或空值', 'public fixture metadata seed'),
  ('hide_in_filter_panel', 'Piilota suodatinpaneelissa', 'Hide in filter panel', '在筛选面板中隐藏', '喺篩選面板隱藏', 'public fixture metadata seed'),
  ('hide_on_bg_crd_if_not_own', 'Piilota isossa kortissa, jos ei oma', 'Hide on big card if not own', '非本人记录时在文章视图中隐藏', '唔係自己記錄時喺文章檢視隱藏', 'public fixture metadata seed'),
  ('hide_on_small_card', 'Piilota pienessä kortissa', 'Hide on small card', '在小卡片中隐藏', '喺細卡片隱藏', 'public fixture metadata seed'),
  ('http_method', 'HTTP-menetelmä', 'HTTP method', 'HTTP 方法', 'HTTP 方法', 'public fixture metadata seed'),
  ('icon_key', 'Kuvakkeen avain', 'Icon key', '图标键', '圖示鍵', 'public fixture metadata seed'),
  ('insertable', 'Lisättävä', 'Insertable', '可插入', '可新增', 'public fixture metadata seed'),
  ('insert_expln_langkey', 'Lisää selitys', 'Insert explanation', '插入说明', '新增說明', 'public fixture metadata seed'),
  ('insert_new_source_with_target', 'Lisää uusi lähde kohteella', 'Insert new source with target', '使用目标插入新来源', '使用目標新增來源', 'public fixture metadata seed'),
  ('insert_new_target_with_source', 'Lisää uusi kohde lähteellä', 'Insert new target with source', '使用来源插入新目标', '使用來源新增目標', 'public fixture metadata seed'),
  ('instance_id', 'Instanssin tunniste', 'Instance ID', '实例 ID', '執行個體 ID', 'public fixture metadata seed'),
  ('int_value', 'Kokonaisluku', 'Integer value', '整数值', '整數值', 'public fixture metadata seed'),
  ('ip_address', 'IP-osoite', 'IP address', 'IP 地址', 'IP 位址', 'public fixture metadata seed'),
  ('is_about_table', 'Onko tietoja-taulu', 'Is about table', '是信息表', '係資訊資料表', 'public fixture metadata seed'),
  ('is_current_project', 'On nykyinen projekti', 'Is current project', '是当前项目', '係目前專案', 'public fixture metadata seed'),
  ('is_default', 'On oletus', 'Is default', '是默认值', '係預設值', 'public fixture metadata seed'),
  ('is_hidden', 'On piilotettu', 'Is hidden', '已隐藏', '已隱藏', 'public fixture metadata seed'),
  ('is_main_table', 'Onko päätaulu', 'Is main table', '是主表', '係主要資料表', 'public fixture metadata seed'),
  ('is_multilingual', 'On monikielinen', 'Is multilingual', '支持多语言', '支援多語言', 'public fixture metadata seed'),
  ('is_removable', 'On poistettavissa', 'Is removable', '可删除', '可刪除', 'public fixture metadata seed'),
  ('json_value', 'JSON-arvo', 'JSON value', 'JSON 值', 'JSON 值', 'public fixture metadata seed'),
  ('key', 'Avain', 'Key', '键', '鍵', 'public fixture metadata seed'),
  ('lang_key', 'Avain', 'Key', '语言键', '語言鍵', 'public fixture metadata seed'),
  ('lang_key_id', 'Kieliavaimen tunniste', 'Language key ID', '语言键 ID', '語言鍵 ID', 'public fixture metadata seed'),
  ('lang_key_type', 'Kieliavaintyyppi', 'Language key type', '语言键类型', '語言鍵類型', 'public fixture metadata seed'),
  ('last_seen', 'Viimeksi nähty', 'Last seen', '最后出现时间', '最後出現時間', 'public fixture metadata seed'),
  ('main_group_id', 'Pääryhmän tunniste', 'Main group ID', '主用户组 ID', '主要群組 ID', 'public fixture metadata seed'),
  ('mandatory', 'Pakollinen', 'Mandatory', '必填', '必填', 'public fixture metadata seed'),
  ('messages', 'Viestit', 'Messages', '消息', '訊息', 'public fixture metadata seed'),
  ('metadata', 'Metatiedot', 'Metadata', '元数据', '中繼資料', 'public fixture metadata seed'),
  ('method', 'Menetelmä', 'Method', '方法', '方法', 'public fixture metadata seed'),
  ('multi_lang_embeddings', 'Monikieliset upotteet', 'Multilingual embeddings', '多语言嵌入', '多語言嵌入', 'public fixture metadata seed'),
  ('must_be_true_unless_own', 'Täytyy olla tosi, ellei oma', 'Must be true unless own', '除本人记录外必须为真', '除自己記錄外必須為真', 'public fixture metadata seed'),
  ('name_col_in_tgt', 'Nimisarake kohteessa', 'Name column in target', '目标中的名称列', '目標入面嘅名稱欄位', 'public fixture metadata seed')
ON CONFLICT (lang_key) DO UPDATE
SET fi = EXCLUDED.fi,
    en = EXCLUDED.en,
    ch = EXCLUDED.ch,
    yue = EXCLUDED.yue,
    updated = now(),
    creation_spec = EXCLUDED.creation_spec;

INSERT INTO public.system_lang_keys (lang_key, fi, en, ch, yue, creation_spec) VALUES
  ('operation_type', 'Toiminnon tyyppi', 'Operation type', '操作类型', '操作類型', 'public fixture metadata seed'),
  ('original_created', 'Alkuperäinen luontiaika', 'Original created', '原始创建时间', '原始建立時間', 'public fixture metadata seed'),
  ('original_id', 'Alkuperäinen ID', 'Original ID', '原始 ID', '原始 ID', 'public fixture metadata seed'),
  ('original_updated', 'Alkuperäinen päivitysaika', 'Original updated', '原始更新时间', '原始更新時間', 'public fixture metadata seed'),
  ('orphan_since', 'Orpo siitä lähtien', 'Orphan since', '成为孤立项的时间', '成為孤立項目嘅時間', 'public fixture metadata seed'),
  ('package', 'Paketti', 'Package', '包', '套件', 'public fixture metadata seed'),
  ('paid_at', 'Maksettu', 'Paid at', '付款时间', '付款時間', 'public fixture metadata seed'),
  ('parent_id', 'Vanhempi-ID', 'Parent ID', '父级 ID', '上層 ID', 'public fixture metadata seed'),
  ('parent_table', 'Päätaulu', 'Parent table', '父表', '上層資料表', 'public fixture metadata seed'),
  ('payment_token', 'Maksutunniste', 'Payment token', '支付令牌', '付款權杖', 'public fixture metadata seed'),
  ('predecessor_id', 'Edeltäjän ID', 'Predecessor ID', '前置项 ID', '前置項目 ID', 'public fixture metadata seed'),
  ('preview', 'Esikatselu', 'Preview', '预览', '預覽', 'public fixture metadata seed'),
  ('privileged', 'Etuoikeutettu', 'Privileged', '特权用户', '特權用戶', 'public fixture metadata seed'),
  ('proj4text', 'PROJ.4-teksti', 'PROJ.4 text', 'PROJ.4 文本', 'PROJ.4 文字', 'public fixture metadata seed'),
  ('rate_limit_amount', 'Rajoituksen määrä', 'Rate limit amount', '速率限制数量', '速率限制數量', 'public fixture metadata seed'),
  ('rate_limit_minutes', 'Rajoituksen minuutit', 'Rate limit minutes', '速率限制分钟数', '速率限制分鐘數', 'public fixture metadata seed'),
  ('reference_direction', 'Viittauksen suunta', 'Reference direction', '引用方向', '參照方向', 'public fixture metadata seed'),
  ('revolut_checkout_url', 'Revolut-kassan URL', 'Revolut checkout URL', 'Revolut 结账 URL', 'Revolut 結帳 URL', 'public fixture metadata seed'),
  ('revolut_order_id', 'Revolut-tilaus-ID', 'Revolut order ID', 'Revolut 订单 ID', 'Revolut 訂單 ID', 'public fixture metadata seed'),
  ('row_id', 'Rivitunnus', 'Row ID', '行 ID', '資料列 ID', 'public fixture metadata seed'),
  ('row_policy_owner_column', 'Rivipolitiikan omistajasarake', 'Row-policy owner column', '行策略所有者列', '資料列政策擁有者欄位', 'public fixture metadata seed'),
  ('schema_name', 'Skeeman nimi', 'Schema name', '模式名称', '結構描述名稱', 'public fixture metadata seed'),
  ('sco_number', 'SCO-numero', 'SCO number', 'SCO 编号', 'SCO 編號', 'public fixture metadata seed'),
  ('search_placeholder', 'Hakupaikkamerkki', 'Search placeholder', '搜索占位文本', '搜尋預留位置文字', 'public fixture metadata seed'),
  ('search_slogan', 'Hakuiskulause', 'Search slogan', '搜索提示语', '搜尋提示語', 'public fixture metadata seed'),
  ('search_vector_simple', 'Yksinkertainen hakuvektori', 'Simple search vector', '简单搜索向量', '簡單搜尋向量', 'public fixture metadata seed'),
  ('show_key_on_card', 'Näytä avain kortilla', 'Show key on card', '在卡片上显示键', '喺卡片顯示鍵', 'public fixture metadata seed'),
  ('show_value_on_card', 'Näytä arvo kortissa', 'Show value on card', '在卡片上显示值', '喺卡片顯示值', 'public fixture metadata seed'),
  ('sort_order', 'Lajittelujärjestys', 'Sort order', '排序顺序', '排序次序', 'public fixture metadata seed'),
  ('source_column_name', 'Lähdesarakkeen nimi', 'Source column name', '源列名称', '來源欄位名稱', 'public fixture metadata seed'),
  ('source_high', 'Lähde korkea', 'Source high', '高优先级来源', '高優先級來源', 'public fixture metadata seed'),
  ('source_insert_specs', 'Lähteen lisäyksen määrittelyt', 'Source insert specifications', '来源插入规范', '來源新增規格', 'public fixture metadata seed'),
  ('source_low', 'Lähde matala', 'Source low', '低优先级来源', '低優先級來源', 'public fixture metadata seed'),
  ('source_table_uid', 'Lähdetaulun UID', 'Source table UID', '源表 UID', '來源資料表 UID', 'public fixture metadata seed'),
  ('source_type', 'Lähteen tyyppi', 'Source type', '来源类型', '來源類型', 'public fixture metadata seed'),
  ('specific_table_related', 'Tiettyyn tauluun liittyvä', 'Specific table related', '与特定表相关', '同特定資料表相關', 'public fixture metadata seed'),
  ('sql_dump_policy', 'SQL dump -käytäntö', 'SQL dump policy', 'SQL 转储策略', 'SQL 傾印政策', 'public fixture metadata seed'),
  ('srid', 'SRID', 'SRID', 'SRID', 'SRID', 'public fixture metadata seed'),
  ('srtext', 'Paikkaviitteen määritelmä', 'Spatial reference text', '空间参考文本', '空間參照文字', 'public fixture metadata seed'),
  ('status', 'Tila', 'Status', '状态', '狀態', 'public fixture metadata seed'),
  ('success', 'Onnistui', 'Success', '成功', '成功', 'public fixture metadata seed'),
  ('tab_key', 'Välilehden avain', 'Tab key', '标签页键', '分頁鍵', 'public fixture metadata seed'),
  ('table_a_column', 'Taulun A sarake', 'Table A column', '表 A 的列', '資料表 A 嘅欄位', 'public fixture metadata seed'),
  ('table_a_uid', 'Taulun A UID', 'Table A UID', '表 A UID', '資料表 A UID', 'public fixture metadata seed'),
  ('table_b_column', 'Taulun B sarake', 'Table B column', '表 B 的列', '資料表 B 嘅欄位', 'public fixture metadata seed'),
  ('table_b_uid', 'Taulun B UID', 'Table B UID', '表 B UID', '資料表 B UID', 'public fixture metadata seed'),
  ('table_name', 'Taulun nimi', 'Table name', '表名', '資料表名稱', 'public fixture metadata seed'),
  ('table_uid', 'Taulun UID', 'Table UID', '表 UID', '資料表 UID', 'public fixture metadata seed'),
  ('tab_order', 'Välilehtien järjestys', 'Tab order', '标签页顺序', '分頁次序', 'public fixture metadata seed'),
  ('tab_order_json', 'Välilehtien järjestys JSON', 'Tab order JSON', '标签页顺序 JSON', '分頁次序 JSON', 'public fixture metadata seed'),
  ('target_column_name', 'Kohdesarakkeen nimi', 'Target column name', '目标列名称', '目標欄位名稱', 'public fixture metadata seed'),
  ('target_insert_specs', 'Kohteen lisäyksen määrittelyt', 'Target insert specifications', '目标插入规范', '目標新增規格', 'public fixture metadata seed'),
  ('target_schema_name', 'Kohdeskeeman nimi', 'Target schema name', '目标模式名称', '目標結構描述名稱', 'public fixture metadata seed'),
  ('target_table_uid', 'Kohdetaulun UID', 'Target table UID', '目标表 UID', '目標資料表 UID', 'public fixture metadata seed'),
  ('text_value', 'Tekstiarvo', 'Text value', '文本值', '文字值', 'public fixture metadata seed'),
  ('tiketti_id', 'Tiketin ID', 'Ticket ID', '工单 ID', '工單 ID', 'public fixture metadata seed'),
  ('title', 'Otsikko', 'Title', '标题', '標題', 'public fixture metadata seed'),
  ('ui_only', 'Vain käyttöliittymä', 'UI only', '仅限界面', '只限介面', 'public fixture metadata seed'),
  ('updated_at', 'Päivitetty', 'Updated at', '更新时间', '更新時間', 'public fixture metadata seed'),
  ('url_path', 'URL-polku', 'URL path', 'URL 路径', 'URL 路徑', 'public fixture metadata seed'),
  ('url_route_endpoint', 'URL-reitin päätepiste', 'URL route endpoint', 'URL 路由端点', 'URL 路由端點', 'public fixture metadata seed'),
  ('usage_explanation', 'Käyttöselite', 'Usage explanation', '使用说明', '使用說明', 'public fixture metadata seed'),
  ('user_group_id', 'Käyttäjäryhmän tunnus', 'User group ID', '用户组 ID', '用戶群組 ID', 'public fixture metadata seed'),
  ('email', 'Sähköposti', 'Email', '电子邮件', '電郵', 'public fixture metadata seed'),
  ('password', 'Salasana', 'Password', '密码', '密碼', 'public fixture metadata seed'),
  ('username', 'Käyttäjätunnus', 'Username', '用户名', '用戶名稱', 'public fixture metadata seed'),
  ('value_type', 'Arvon tyyppi', 'Value type', '值类型', '值類型', 'public fixture metadata seed'),
  ('version', 'Versio', 'Version', '版本', '版本', 'public fixture metadata seed'),
  ('viewed_by_user_id', 'Katsottu käyttäjätunnuksella', 'Viewed by user ID', '查看者用户 ID', '檢視者用戶 ID', 'public fixture metadata seed'),
  ('visible', 'Näkyvä', 'Visible', '可见', '可見', 'public fixture metadata seed'),
  ('webhook_received_at', 'Webhook vastaanotettu', 'Webhook received at', '收到 Webhook 的时间', '收到 Webhook 嘅時間', 'public fixture metadata seed'),
  ('previous_image', 'Edellinen kuva', 'Previous image', '上一张图片', '上一張圖片', 'Accessible label for moving to the previous image in an image-first article.'),
  ('next_image', 'Seuraava kuva', 'Next image', '下一张图片', '下一張圖片', 'Accessible label for moving to the next image in an image-first article.'),
  ('previous_row', 'Edellinen tietue', 'Previous record', '上一条记录', '上一筆資料', 'Accessible label for experimental navigation to the previous permitted result row.'),
  ('next_row', 'Seuraava tietue', 'Next record', '下一条记录', '下一筆資料', 'Accessible label for experimental navigation to the next permitted result row.'),
  ('open_article', 'Avaa artikkeli', 'Open article', '打开文章', '開啟文章', 'Accessible label for opening an image-first article from its card image.'),
  ('article_records', 'Artikkelin tietueet', 'Article records', '文章记录', '文章資料', 'Accessible navigation-region label for moving between permitted result rows.'),
  ('yue', 'Kantoninkiina', 'Cantonese', '粤语', '粵語', 'public fixture metadata seed')
ON CONFLICT (lang_key) DO UPDATE
SET fi = EXCLUDED.fi,
    en = EXCLUDED.en,
    ch = EXCLUDED.ch,
    yue = EXCLUDED.yue,
    updated = now(),
    creation_spec = EXCLUDED.creation_spec;

-- A fresh public installation asks its owner to choose the first login-ready
-- administrator. These labels mirror the upgrade migration so the reduced
-- deterministic bootstrap works without opening the general migration gate.
INSERT INTO public.system_lang_keys (lang_key, fi, en, ch, yue, creation_spec) VALUES
  ('first_run_admin_title', 'Luo ensimmäinen pääkäyttäjä', 'Create the first administrator', '创建首位管理员', '建立第一位管理員', 'Public first-run administrator setup label.'),
  ('first_run_admin_description', 'Valitse tämän asennuksen sivuston nimi ja pääkäyttäjän tunnukset. Sähköpostia käytetään myös tilin palautukseen ja viesteihin.', 'Choose the site name and administrator credentials for this installation. Email is also used for account recovery and messages.', '为此安装设置站点名称和管理员凭据。电子邮件也用于账户恢复和消息。', '為此安裝設定網站名稱及管理員登入資料。電郵亦用於帳戶復原及訊息。', 'Public first-run administrator setup label.'),
  ('first_run_admin_submit', 'Luo pääkäyttäjä', 'Create administrator', '创建管理员', '建立管理員', 'Public first-run administrator setup label.'),
  ('confirm_password', 'Vahvista salasana', 'Confirm password', '确认密码', '確認密碼', 'Public first-run administrator setup label.'),
  ('first_run_username_invalid', 'Käytä 3–64 merkkiä: kirjaimia, numeroita, pisteitä, alaviivoja tai yhdysmerkkejä.', 'Use 3–64 characters: letters, numbers, dots, underscores, or hyphens.', '请输入 3–64 个字符，可使用字母、数字、句点、下划线或连字符。', '請輸入 3–64 個字元，可使用字母、數字、句號、底線或連字號。', 'Public first-run administrator validation label.'),
  ('first_run_email_invalid', 'Anna kelvollinen sähköpostiosoite.', 'Enter a valid email address.', '请输入有效的电子邮件地址。', '請輸入有效的電郵地址。', 'Public first-run administrator validation label.'),
  ('first_run_password_invalid', 'Käytä 12–128 merkin pituista salasanaa.', 'Use a password containing 12–128 characters.', '密码长度须为 12–128 个字符。', '密碼長度須為 12–128 個字元。', 'Public first-run administrator validation label.'),
  ('first_run_password_mismatch', 'Salasanat eivät täsmää.', 'The passwords do not match.', '两次输入的密码不一致。', '兩次輸入的密碼不一致。', 'Public first-run administrator validation label.'),
  ('first_run_admin_creation_failed', 'Pääkäyttäjää ei voitu luoda. Mitään asetusmuutoksia ei tallennettu.', 'The administrator could not be created. No setup changes were saved.', '无法创建管理员，未保存任何设置更改。', '無法建立管理員，未儲存任何設定變更。', 'Public first-run administrator failure label.'),
  ('form_sections', 'Lomakkeen osiot', 'Form sections', '表单部分', '表格部分', 'Public reusable form navigation label.'),
  ('previous', 'Edellinen', 'Previous', '上一步', '上一步', 'Public reusable form navigation label.'),
  ('next', 'Seuraava', 'Next', '下一步', '下一步', 'Public reusable form navigation label.'),
  ('back', 'Takaisin', 'Back', '返回', '返回', 'Public reusable form navigation label.'),
  ('proceed', 'Jatka', 'Proceed', '继续', '繼續', 'Public reusable form navigation label.'),
  ('first_run_welcome', 'Tervetuloa Filterestiin!', 'Welcome to Filterest!', '欢迎使用 Filterest！', '歡迎使用 Filterest！', 'Public First Run label.'),
  ('first_run_site_name', 'Sivuston nimi', 'Site name', '站点名称', '網站名稱', 'Public First Run label.'),
  ('first_run_site_name_invalid', 'Anna sivustolle 1–100 merkkiä pitkä nimi.', 'Enter a site name containing 1–100 characters.', '请输入 1–100 个字符的站点名称。', '請輸入 1–100 個字元的網站名稱。', 'Public First Run validation label.'),
  ('first_run_section_settings', 'Ympäristö', 'Environment', '环境', '環境', 'Public First Run label.'),
  ('first_run_section_credentials', 'Tunnukset', 'Credentials', '登录凭据', '登入資料', 'Public First Run label.'),
  ('first_run_settings_title', 'Määritä työympäristö', 'Set up your workspace', '设置工作区', '設定工作區', 'Public First Run label.'),
  ('first_run_settings_description', 'Valitse asennuksen käyttötarkoitus ja tapa, jolla ensimmäinen pääkäyttäjä varmentaa kirjautumiset.', 'Choose how this installation is used and how the first administrator verifies sign-ins.', '选择此安装的用途以及首位管理员验证登录的方式。', '選擇此安裝的用途，以及首位管理員驗證登入的方式。', 'Public First Run label.'),
  ('first_run_environment_legend', 'Ympäristö', 'Environment', '环境', '環境', 'Public First Run label.'),
  ('environment_development', 'Devaus', 'Development', '开发', '開發', 'Public First Run label.'),
  ('environment_development_description', 'Sovelluksen kehittämiseen ja muuttamiseen.', 'For building and changing the application.', '用于构建和修改应用程序。', '用於建構及修改應用程式。', 'Public First Run label.'),
  ('environment_testing', 'Testaus', 'Testing', '测试', '測試', 'Public First Run label.'),
  ('environment_testing_description', 'Devausta vastaavaan testaukseen.', 'For testing in a development-like environment.', '用于类似开发环境的测试。', '用於類似開發環境的測試。', 'Public First Run label.'),
  ('environment_qa', 'QA', 'QA', 'QA', 'QA', 'Public First Run label.'),
  ('environment_qa_description', 'Laadunvarmistukseen ja julkaisujen tarkistukseen.', 'For quality assurance and release verification.', '用于质量保证和发布验证。', '用於品質保證及發佈驗證。', 'Public First Run label.'),
  ('environment_production', 'Tuotanto', 'Production', '生产', '正式環境', 'Public First Run label.'),
  ('environment_production_description', 'Oikeille käyttäjille ja tuotantodatalle.', 'For real users and live data.', '用于真实用户和正式数据。', '用於真實使用者及正式資料。', 'Public First Run label.'),
  ('first_run_verification_legend', 'Kirjautumisen varmennus', 'Sign-in verification', '登录验证', '登入驗證', 'Public First Run label.'),
  ('verification_none', 'Ei lisävarmennusta', 'No additional verification', '无额外验证', '不作額外驗證', 'Public First Run label.'),
  ('verification_none_description', 'Kirjaudu vain käyttäjätunnuksella ja salasanalla.', 'Sign in with username and password only.', '仅使用用户名和密码登录。', '只使用使用者名稱及密碼登入。', 'Public First Run label.'),
  ('verification_fixed_pin', 'Kiinteä PIN', 'Fixed PIN', '固定 PIN', '固定 PIN', 'Public First Run label.'),
  ('verification_fixed_pin_description', 'Käytä samaa yksityistä 4–8 numeron PIN-koodia jokaisella kirjautumisella.', 'Use the same private 4–8 digit PIN at every sign-in.', '每次登录都使用同一个私密的 4–8 位数字 PIN。', '每次登入都使用同一個私密的 4–8 位數字 PIN。', 'Public First Run label.'),
  ('verification_authenticator', 'Autentikaattorisovellus', 'Authenticator app', '身份验证器应用', '驗證器應用程式', 'Public First Run label.'),
  ('verification_authenticator_description', 'Toimii standardia TOTP:tä tukevilla sovelluksilla, myös Google Authenticatorilla.', 'Works with standard TOTP apps, including Google Authenticator.', '适用于标准 TOTP 应用，包括 Google Authenticator。', '適用於標準 TOTP 應用程式，包括 Google Authenticator。', 'Public First Run label.'),
  ('verification_email', 'Sähköposti', 'Email', '电子邮件', '電郵', 'Public First Run label.'),
  ('verification_email_description', 'Lähettää kertakäyttökoodin Postmarkin kautta. Vaatii ilmaisen ulkoisen Postmark-tilin.', 'Sends a one-time code through Postmark. Requires a free external Postmark account.', '通过 Postmark 发送一次性代码。需要免费的外部 Postmark 账户。', '透過 Postmark 傳送一次性驗證碼。需要免費的外部 Postmark 帳戶。', 'Public First Run label.'),
  ('fixed_pin', 'Kiinteä PIN', 'Fixed PIN', '固定 PIN', '固定 PIN', 'Public First Run label.'),
  ('confirm_fixed_pin', 'Vahvista kiinteä PIN', 'Confirm fixed PIN', '确认固定 PIN', '確認固定 PIN', 'Public First Run label.'),
  ('authenticator_setup_key', 'Lisää tämä käyttöönottoavain autentikaattorisovellukseesi:', 'Add this setup key to your authenticator app:', '将此设置密钥添加到身份验证器应用中：', '將此設定密鑰加入驗證器應用程式：', 'Public First Run label.'),
  ('authenticator_confirmation_code', 'Vahvista käyttöönotto syöttämällä nykyinen 6-numeroinen koodi', 'Enter the current 6-digit code to confirm setup', '输入当前的 6 位代码以确认设置', '輸入目前的 6 位驗證碼以確認設定', 'Public First Run label.'),
  ('verification_fixed_pin_prompt', 'Syötä kiinteä PIN-koodisi.', 'Enter your fixed PIN.', '输入固定 PIN。', '輸入固定 PIN。', 'Public login verification prompt.'),
  ('verification_authenticator_prompt', 'Syötä autentikaattorisovelluksen nykyinen koodi.', 'Enter the current code from your authenticator app.', '输入身份验证器应用中的当前代码。', '輸入驗證器應用程式中的目前驗證碼。', 'Public login verification prompt.'),
  ('verification_email_prompt', 'Vahvistuskoodi lähetetty: $site_name', 'Verification code sent: $site_name', '验证代码已发送：$site_name', '驗證碼已傳送：$site_name', 'Public login verification prompt.'),
  ('first_run_environment_invalid', 'Valitse ympäristö.', 'Choose an environment.', '请选择环境。', '請選擇環境。', 'Public First Run validation label.'),
  ('first_run_verification_invalid', 'Valitse kirjautumisen varmennustapa.', 'Choose a sign-in verification method.', '请选择登录验证方式。', '請選擇登入驗證方式。', 'Public First Run validation label.'),
  ('first_run_fixed_pin_invalid', 'Käytä kiinteässä PIN-koodissa 4–8 numeroa.', 'Use 4–8 digits for the fixed PIN.', '固定 PIN 需使用 4–8 位数字。', '固定 PIN 需使用 4–8 位數字。', 'Public First Run validation label.'),
  ('first_run_fixed_pin_mismatch', 'Kiinteät PIN-koodit eivät täsmää.', 'The fixed PIN values do not match.', '两次输入的固定 PIN 不一致。', '兩次輸入的固定 PIN 不一致。', 'Public First Run validation label.'),
  ('first_run_totp_invalid', 'Vahvista autentikaattorin käyttöönotto kelvollisella nykyisellä koodilla.', 'Confirm the authenticator setup with a valid current code.', '请使用有效的当前代码确认身份验证器设置。', '請使用有效的目前驗證碼確認驗證器設定。', 'Public First Run validation label.'),
  ('first_run_postmark_required', 'Sähköpostivarmennus vaatii suojattuun ympäristötiedostoon POSTMARK_API_KEY- ja EMAIL_FROM_ADDRESS-arvot.', 'Email verification requires POSTMARK_API_KEY and EMAIL_FROM_ADDRESS in the protected environment file.', '电子邮件验证需要在受保护的环境文件中设置 POSTMARK_API_KEY 和 EMAIL_FROM_ADDRESS。', '電郵驗證需要在受保護的環境檔案中設定 POSTMARK_API_KEY 及 EMAIL_FROM_ADDRESS。', 'Public First Run validation label.')
ON CONFLICT (lang_key) DO UPDATE
SET fi = EXCLUDED.fi,
    en = EXCLUDED.en,
    ch = EXCLUDED.ch,
    yue = EXCLUDED.yue,
    updated = now(),
    creation_spec = EXCLUDED.creation_spec;

-- Field labels for the canonical language registry and its normalized values.
-- Seed these before derived search labels so the fresh installation never
-- needs a page-load AI request for the new administration fields.
INSERT INTO public.system_lang_keys (lang_key, fi, en, ch, yue, creation_spec) VALUES
  ('site_settings', 'Sivustoasetukset', 'Site settings', '站点设置', '網站設定', 'Admin navigation group for site-wide settings.'),
  ('site_languages', 'Sivuston kielet', 'Site languages', '站点语言', '網站語言', 'Admin view for the canonical site-language registry.'),
  ('site_languages_description', 'Valitse sivuston kielet, yksi oletuskieli, selkeät varakielet ja julkisessa kielivalitsimessa näkyvät tarkistetut kielet.', 'Choose the site languages, one default, explicit fallbacks, and which reviewed languages may appear publicly.', '选择站点语言、一个默认语言、明确的后备语言，以及可在公共语言选择器中显示的已审核语言。', '選擇網站語言、一個預設語言、明確嘅後備語言，同埋可以喺公開語言選擇器顯示嘅已審核語言。', 'Explanation above the administrator-owned site-language registry.'),
  ('language', 'Kieli', 'Language', '语言', '語言', 'Column heading in the site-language registry.'),
  ('default_language', 'Oletuskieli', 'Default language', '默认语言', '預設語言', 'The one root language used by the site.'),
  ('fallback_language', 'Varakieli', 'Fallback language', '后备语言', '後備語言', 'Explicit fallback used when a translation is unavailable.'),
  ('translation_coverage', 'Käännösten kattavuus', 'Translation coverage', '翻译覆盖率', '翻譯覆蓋程度', 'Coverage status shown in the site-language registry.'),
  ('public_selector', 'Julkinen kielivalitsin', 'Public language selector', '公共语言选择器', '公開語言選擇器', 'Whether an approved language may appear in the public selector.'),
  ('save', 'Tallenna', 'Save', '保存', '儲存', 'Shared save action.'),
  ('saving', 'Tallennetaan…', 'Saving…', '正在保存…', '儲存緊…', 'Progress copy while site-language settings are saved.'),
  ('settings_saved', 'Asetukset tallennettu.', 'Settings saved.', '设置已保存。', '設定已儲存。', 'Confirmation after settings are saved.'),
  ('save_failed', 'Tallennus epäonnistui.', 'Save failed.', '保存失败。', '儲存失敗。', 'Safe generic failure copy for a settings update.'),
  ('load_failed', 'Lataus epäonnistui.', 'Loading failed.', '加载失败。', '載入失敗。', 'Safe generic failure copy for a settings view load.'),
  ('language_code', 'Kielikoodi', 'Language code', '语言代码', '語言代碼', 'Canonical language registry field.'),
  ('english_name', 'Englanninkielinen nimi', 'English name', '英文名称', '英文名稱', 'Canonical language registry field.'),
  ('native_name', 'Omankielinen nimi', 'Native name', '本地名称', '本地名稱', 'Canonical language registry field.'),
  ('script_code', 'Kirjoitusjärjestelmän koodi', 'Script code', '文字代码', '文字代碼', 'Canonical language registry field.'),
  ('region_code', 'Aluekoodi', 'Region code', '地区代码', '地區代碼', 'Canonical language registry field.'),
  ('is_enabled', 'Käytössä sivustolla', 'Enabled on site', '在网站上启用', '在網站上啟用', 'Canonical language registry field.'),
  ('fallback_language_code', 'Varakieli', 'Fallback language', '后备语言', '後備語言', 'Canonical language registry field.'),
  ('coverage_status', 'Käännöskattavuus', 'Translation coverage', '翻译覆盖率', '翻譯覆蓋率', 'Canonical language registry field.'),
  ('review_status', 'Tarkistustila', 'Review status', '审核状态', '審核狀態', 'Canonical language registry field.'),
  ('public_selector_ready', 'Valmis kielivalitsimeen', 'Ready for language selector', '可用于语言选择器', '可用於語言選擇器', 'Canonical language registry field.'),
  ('translation', 'Käännös', 'Translation', '翻译', '翻譯', 'Normalized translation field.'),
  ('source_kind', 'Käännöksen alkuperä', 'Translation source', '翻译来源', '翻譯來源', 'Normalized translation field.')
ON CONFLICT (lang_key) DO NOTHING;

INSERT INTO public.system_lang_keys (lang_key, fi, en, ch, yue, creation_spec) VALUES
  ('external_embedding_allowed', 'Sallittu ulkoiseen embeddingiin', 'Allowed for external embeddings', '允许用于外部嵌入', '允許用於外部嵌入', 'Per-field administrator choice for the configured external embedding provider.'),
  ('external_embedding_enabled', 'Ulkoiset embeddingit käytössä', 'External embeddings enabled', '已启用外部嵌入', '已啟用外部嵌入', 'Per-table administrator switch for the configured external embedding provider.'),
  ('external_embedding_policy_configured', 'Embedding-kenttävalinta määritetty', 'Embedding field policy configured', '已配置嵌入字段策略', '已設定嵌入欄位政策', 'Technical marker showing that the administrator has saved an explicit field selection.'),
  ('generation', 'Sukupolvi', 'Generation', '生成版本', '產生版本', 'Content-free embedding refresh queue field.'),
  ('attempt_count', 'Yritysten määrä', 'Attempt count', '尝试次数', '嘗試次數', 'Content-free embedding refresh queue field.'),
  ('available_at', 'Käsiteltävissä', 'Available at', '可处理时间', '可處理時間', 'Content-free embedding refresh queue field.'),
  ('lease_token', 'Työvarauksen tunniste', 'Lease token', '租约令牌', '租約權杖', 'Content-free embedding refresh queue field.'),
  ('lease_expires_at', 'Työvaraus päättyy', 'Lease expires at', '租约到期时间', '租約到期時間', 'Content-free embedding refresh queue field.'),
  ('last_error_code', 'Viimeisin virhekoodi', 'Last error code', '最后错误代码', '最後錯誤代碼', 'Content-free embedding refresh queue field.'),
  ('embedding_external_fields', 'Ulkoiseen embedding-palveluun lähetettävät kentät', 'Fields sent to the external embedding provider', '发送到外部嵌入服务的字段', '傳送到外部嵌入服務嘅欄位', 'Admin label for selecting technically eligible dataset fields for the configured external embedding provider.'),
  ('embedding_enable_dataset', 'Salli ulkoiset embeddingit tälle taululle', 'Enable external embeddings for this table', '为此表启用外部嵌入', '為此資料表啟用外部嵌入', 'Admin switch that enables external embedding processing for one public-schema dataset.'),
  ('embedding_external_warning', 'Kun taulu otetaan käyttöön, sen teknisesti sopivat tekstikentät ovat aluksi valittuina. Poista valinta kentistä, joita et halua lähettää määritetylle ulkoiselle embedding-palvelulle. Restricted-skeeman kenttiä ei voi valita tässä.', 'When a table is enabled, its technically eligible text fields are initially selected. Clear any fields you do not want sent to the configured external embedding provider. Restricted-schema fields cannot be selected here.', '启用表后，技术上适用的文本字段将默认被选中。请取消选择不希望发送到已配置外部嵌入服务的字段。此处无法选择受限架构中的字段。', '啟用資料表後，技術上適用嘅文字欄位會預設揀選。請取消揀選唔想傳送到已設定外部嵌入服務嘅欄位。受限制綱要嘅欄位無法喺呢度揀選。', 'Explanation beside the administrator-owned table and field policy for external embedding generation.'),
  ('embedding_save_field_policy', 'Tallenna embedding-asetukset', 'Save embedding settings', '保存嵌入设置', '儲存嵌入設定', 'Admin action that saves the table switch and explicit field selection.'),
  ('embedding_field_policy_saved', 'Embedding-asetukset tallennettu ja päivitys jonotettu', 'Embedding settings saved and refresh queued', '嵌入设置已保存，刷新已排队', '嵌入設定已儲存，重新整理已排程', 'Confirmation after enabled embedding settings are saved and refresh work is queued.')
ON CONFLICT (lang_key) DO UPDATE
SET fi = EXCLUDED.fi,
    en = EXCLUDED.en,
    ch = EXCLUDED.ch,
    yue = EXCLUDED.yue,
    updated = now(),
    creation_spec = EXCLUDED.creation_spec;

-- Filter inputs derive predictable labels from their already translated field
-- name. Existing hand-written labels (including the four example apps) win.
INSERT INTO public.system_lang_keys (lang_key, fi, en, ch, yue, creation_spec)
SELECT 'search_for_' || base.lang_key,
       'Hae: ' || base.fi,
       'Search: ' || base.en,
       '搜索：' || base.ch,
       '搜尋：' || base.yue,
       'public fixture metadata seed'
FROM (
    SELECT DISTINCT COALESCE(NULLIF(details.lang_key, ''), details.column_name) AS lang_key
    FROM public.system_column_details details
) required
JOIN public.system_lang_keys base ON base.lang_key = required.lang_key
WHERE NOT EXISTS (
    SELECT 1
    FROM public.system_lang_keys existing
    WHERE existing.lang_key = 'search_for_' || base.lang_key
);

-- Every registered public dataset receives stable page-title and global-search
-- labels from its translated table name, again preserving curated overrides.
INSERT INTO public.system_lang_keys (lang_key, fi, en, ch, yue, creation_spec)
SELECT derived.lang_key,
       derived.fi,
       derived.en,
       derived.ch,
       derived.yue,
       'public fixture metadata seed'
FROM (
    SELECT 'search_for_' || tables.table_name AS lang_key,
           'Hae: ' || base.fi AS fi,
           'Search: ' || base.en AS en,
           '搜索：' || COALESCE(NULLIF(base.ch, ''), base.en) AS ch,
           '搜尋：' || COALESCE(NULLIF(base.yue, ''), NULLIF(base.ch, ''), base.en) AS yue
    FROM public.system_db_tables tables
    JOIN public.system_lang_keys base ON base.lang_key = tables.table_name
    UNION ALL
    SELECT tables.table_name || '_front_page' AS lang_key,
           base.fi AS fi,
           base.en AS en,
           COALESCE(NULLIF(base.ch, ''), base.en) AS ch,
           COALESCE(NULLIF(base.yue, ''), NULLIF(base.ch, ''), base.en) AS yue
    FROM public.system_db_tables tables
    JOIN public.system_lang_keys base ON base.lang_key = tables.table_name
) derived
WHERE NOT EXISTS (
    SELECT 1
    FROM public.system_lang_keys existing
    WHERE existing.lang_key = derived.lang_key
);

-- Fresh installs receive exactly the same five-locale registry as an upgraded
-- database. Only semantically proven legacy values are copied. In particular,
-- Cantonese yue text is not relabelled as reviewed Hong Kong Chinese (zh-HK).
INSERT INTO public.system_languages (
    language_code,
    english_name,
    native_name,
    script_code,
    region_code,
    is_enabled,
    is_default,
    fallback_language_code,
    coverage_status,
    review_status,
    public_selector_ready,
    sort_order
) VALUES
  ('en',    'English',                              'English',              'Latn', NULL, TRUE,  TRUE,  NULL, 'complete',    'approved',     TRUE,   10),
  ('fi',    'Finnish',                              'Suomi',                'Latn', NULL, TRUE,  FALSE, 'en', 'complete',    'approved',     TRUE,   20),
  ('zh-CN', 'Chinese (Simplified, Mainland China)', '简体中文（中国大陆）',   'Hans', 'CN', FALSE, FALSE, 'en', 'partial',     'needs_review', FALSE,  30),
  ('zh-TW', 'Chinese (Traditional, Taiwan)',        '繁體中文（台灣）',     'Hant', 'TW', FALSE, FALSE, 'en', 'not_started', 'unreviewed',   FALSE,  40),
  ('zh-HK', 'Chinese (Traditional, Hong Kong)',     '繁體中文（香港）',     'Hant', 'HK', FALSE, FALSE, 'en', 'not_started', 'unreviewed',   FALSE,  50)
ON CONFLICT (language_code) DO NOTHING;

WITH legacy_translations AS (
    SELECT source.id AS lang_key_id,
           'en'::TEXT AS language_code,
           source.en AS translation,
           'legacy_en'::TEXT AS source_kind,
           'approved'::TEXT AS review_status
    FROM public.system_lang_keys AS source
    UNION ALL
    SELECT source.id, 'fi'::TEXT, source.fi, 'legacy_fi'::TEXT, 'approved'::TEXT
    FROM public.system_lang_keys AS source
    UNION ALL
    SELECT source.id, 'zh-CN'::TEXT, source.ch, 'legacy_ch'::TEXT, 'needs_review'::TEXT
    FROM public.system_lang_keys AS source
)
INSERT INTO public.system_lang_key_translations (
    lang_key_id,
    language_code,
    translation,
    source_kind,
    review_status
)
SELECT source.lang_key_id,
       source.language_code,
       source.translation,
       source.source_kind,
       source.review_status
FROM legacy_translations AS source
WHERE NULLIF(btrim(source.translation), '') IS NOT NULL
ON CONFLICT (lang_key_id, language_code) DO NOTHING;

-- The two language-model table labels are authored static navigation copy,
-- not candidates for runtime AI fallback. Seed every canonical locale row;
-- the legacy columns above remain available during the compatibility period.
WITH authored_translations(lang_key, language_code, translation, review_status) AS (
    VALUES
        ('system_languages', 'en', 'Languages', 'approved'),
        ('system_languages', 'fi', 'Kielet', 'approved'),
        ('system_languages', 'zh-CN', '语言', 'needs_review'),
        ('system_languages', 'zh-TW', '語言', 'needs_review'),
        ('system_languages', 'zh-HK', '語言', 'needs_review'),
        ('system_lang_key_translations', 'en', 'Language key translations', 'approved'),
        ('system_lang_key_translations', 'fi', 'Kieliavainten käännökset', 'approved'),
        ('system_lang_key_translations', 'zh-CN', '语言键翻译', 'needs_review'),
        ('system_lang_key_translations', 'zh-TW', '語言鍵翻譯', 'needs_review'),
        ('system_lang_key_translations', 'zh-HK', '語言鍵翻譯', 'needs_review'),
        ('system_column_field_sets', 'en', 'Field collections', 'approved'),
        ('system_column_field_sets', 'fi', 'Kenttäkokoelmat', 'approved'),
        ('system_column_field_sets', 'zh-CN', '字段集合', 'needs_review'),
        ('system_column_field_sets', 'zh-TW', '欄位集合', 'needs_review'),
        ('system_column_field_sets', 'zh-HK', '欄位集合', 'needs_review'),
        ('system_column_field_set_members', 'en', 'Field collection members', 'approved'),
        ('system_column_field_set_members', 'fi', 'Kenttäkokoelmien kentät', 'approved'),
        ('system_column_field_set_members', 'zh-CN', '字段集合成员', 'needs_review'),
        ('system_column_field_set_members', 'zh-TW', '欄位集合成員', 'needs_review'),
        ('system_column_field_set_members', 'zh-HK', '欄位集合成員', 'needs_review'),
        ('system_view_field_set_assignments', 'en', 'View field assignments', 'approved'),
        ('system_view_field_set_assignments', 'fi', 'Näkymien kenttäkokoelmat', 'approved'),
        ('system_view_field_set_assignments', 'zh-CN', '视图字段分配', 'needs_review'),
        ('system_view_field_set_assignments', 'zh-TW', '檢視欄位指派', 'needs_review'),
        ('system_view_field_set_assignments', 'zh-HK', '檢視欄位指派', 'needs_review'),
        ('system_user_visual_preferences', 'en', 'User Visual Preferences', 'approved'),
        ('system_user_visual_preferences', 'fi', 'Käyttäjän ulkoasuvalinnat', 'approved'),
        ('system_user_visual_preferences', 'zh-CN', '用户视觉偏好', 'needs_review'),
        ('system_user_visual_preferences', 'zh-TW', '用戶視覺偏好', 'needs_review'),
        ('system_user_visual_preferences', 'zh-HK', '用戶視覺偏好', 'needs_review'),
        ('theme_toggle_system', 'en', 'Theme: system', 'approved'),
        ('theme_toggle_system', 'fi', 'Teema: järjestelmän mukaan', 'approved'),
        ('theme_toggle_system', 'zh-CN', '主题：跟随系统', 'needs_review'),
        ('theme_toggle_system', 'zh-TW', '主題：跟隨系統', 'needs_review'),
        ('theme_toggle_system', 'zh-HK', '主題：跟隨系統', 'needs_review'),
        ('theme_toggle_dark', 'en', 'Theme: dark', 'approved'),
        ('theme_toggle_dark', 'fi', 'Teema: tumma', 'approved'),
        ('theme_toggle_dark', 'zh-CN', '主题：深色', 'needs_review'),
        ('theme_toggle_dark', 'zh-TW', '主題：深色', 'needs_review'),
        ('theme_toggle_dark', 'zh-HK', '主題：深色', 'needs_review'),
        ('theme_toggle_light', 'en', 'Theme: light', 'approved'),
        ('theme_toggle_light', 'fi', 'Teema: vaalea', 'approved'),
        ('theme_toggle_light', 'zh-CN', '主题：浅色', 'needs_review'),
        ('theme_toggle_light', 'zh-TW', '主題：淺色', 'needs_review'),
        ('theme_toggle_light', 'zh-HK', '主題：淺色', 'needs_review'),
        ('theme_toggle_locked_light', 'en', 'Theme: locked light', 'approved'),
        ('theme_toggle_locked_light', 'fi', 'Teema: lukittu vaaleaksi', 'approved'),
        ('theme_toggle_locked_light', 'zh-CN', '主题：锁定浅色', 'needs_review'),
        ('theme_toggle_locked_light', 'zh-TW', '主題：鎖定淺色', 'needs_review'),
        ('theme_toggle_locked_light', 'zh-HK', '主題：鎖定淺色', 'needs_review'),
        ('theme_toggle_locked_dark', 'en', 'Theme: locked dark', 'approved'),
        ('theme_toggle_locked_dark', 'fi', 'Teema: lukittu tummaksi', 'approved'),
        ('theme_toggle_locked_dark', 'zh-CN', '主题：锁定深色', 'needs_review'),
        ('theme_toggle_locked_dark', 'zh-TW', '主題：鎖定深色', 'needs_review'),
        ('theme_toggle_locked_dark', 'zh-HK', '主題：鎖定深色', 'needs_review'),
        ('edit_site_field_default', 'en', 'Edit site default', 'approved'),
        ('edit_site_field_default', 'fi', 'Muokkaa sivuston oletusta', 'approved'),
        ('edit_site_field_default', 'zh-CN', '编辑站点默认字段', 'needs_review'),
        ('edit_site_field_default', 'zh-TW', '編輯網站預設欄位', 'needs_review'),
        ('edit_site_field_default', 'zh-HK', '編輯網站預設欄位', 'needs_review'),
        ('edit_personal_field_selection', 'en', 'Return to personal selection', 'approved'),
        ('edit_personal_field_selection', 'fi', 'Palaa omaan valintaan', 'approved'),
        ('edit_personal_field_selection', 'zh-CN', '返回个人字段选择', 'needs_review'),
        ('edit_personal_field_selection', 'zh-TW', '返回個人欄位選擇', 'needs_review'),
        ('edit_personal_field_selection', 'zh-HK', '返回個人欄位選擇', 'needs_review'),
        ('return_to_site_default', 'en', 'Return to site default', 'approved'),
        ('return_to_site_default', 'fi', 'Palaa sivuston oletukseen', 'approved'),
        ('return_to_site_default', 'zh-CN', '继承站点默认值', 'needs_review'),
        ('return_to_site_default', 'zh-TW', '使用網站預設值', 'needs_review'),
        ('return_to_site_default', 'zh-HK', '使用網站預設值', 'needs_review'),
        ('site_default_restored', 'en', 'Site default restored', 'approved'),
        ('site_default_restored', 'fi', 'Sivuston oletus palautettu', 'approved'),
        ('site_default_restored', 'zh-CN', '已恢复站点默认值', 'needs_review'),
        ('site_default_restored', 'zh-TW', '已恢復網站預設值', 'needs_review'),
        ('site_default_restored', 'zh-HK', '已恢復網站預設值', 'needs_review'),
        ('shared', 'en', 'Shared', 'approved'),
        ('shared', 'fi', 'Jaettu', 'approved'),
        ('shared', 'zh-CN', '共享', 'needs_review'),
        ('shared', 'zh-TW', '共用', 'needs_review'),
        ('shared', 'zh-HK', '共用', 'needs_review'),
        ('field_set_fields_placeholder', 'en', 'Fields in collection', 'approved'),
        ('field_set_fields_placeholder', 'fi', 'Kentät kenttäjoukossa', 'approved'),
        ('field_set_fields_placeholder', 'zh-CN', '字段集中的字段', 'needs_review'),
        ('field_set_fields_placeholder', 'zh-TW', '欄位集中的欄位', 'needs_review'),
        ('field_set_fields_placeholder', 'zh-HK', '欄位集中的欄位', 'needs_review'),
        ('fields_selected', 'en', 'fields selected', 'approved'),
        ('fields_selected', 'fi', 'kenttää valittu', 'approved'),
        ('fields_selected', 'zh-CN', '个字段已选择', 'needs_review'),
        ('fields_selected', 'zh-TW', '個欄位已選取', 'needs_review'),
        ('fields_selected', 'zh-HK', '個欄位已選取', 'needs_review'),
        ('filter_mode_exact_value', 'en', 'Exact value', 'approved'),
        ('filter_mode_exact_value', 'fi', 'Tarkka arvo', 'approved'),
        ('filter_mode_exact_value', 'zh-CN', '精确值', 'needs_review'),
        ('filter_mode_exact_value', 'zh-TW', '精確值', 'needs_review'),
        ('filter_mode_exact_value', 'zh-HK', '精確值', 'needs_review'),
        ('filter_mode_range', 'en', 'Range', 'approved'),
        ('filter_mode_range', 'fi', 'Arvoväli', 'approved'),
        ('filter_mode_range', 'zh-CN', '范围', 'needs_review'),
        ('filter_mode_range', 'zh-TW', '範圍', 'needs_review'),
        ('filter_mode_range', 'zh-HK', '範圍', 'needs_review'),
        ('filter_mode_condition_expression', 'en', 'Query', 'approved'),
        ('filter_mode_condition_expression', 'fi', 'Kaava', 'approved'),
        ('filter_mode_condition_expression', 'zh-CN', '查询', 'needs_review'),
        ('filter_mode_condition_expression', 'zh-TW', '查詢', 'needs_review'),
        ('filter_mode_condition_expression', 'zh-HK', '查詢', 'needs_review'),
        ('previous_image', 'en', 'Previous image', 'approved'),
        ('previous_image', 'fi', 'Edellinen kuva', 'approved'),
        ('previous_image', 'zh-CN', '上一张图片', 'needs_review'),
        ('previous_image', 'zh-TW', '上一張圖片', 'needs_review'),
        ('previous_image', 'zh-HK', '上一張圖片', 'needs_review'),
        ('next_image', 'en', 'Next image', 'approved'),
        ('next_image', 'fi', 'Seuraava kuva', 'approved'),
        ('next_image', 'zh-CN', '下一张图片', 'needs_review'),
        ('next_image', 'zh-TW', '下一張圖片', 'needs_review'),
        ('next_image', 'zh-HK', '下一張圖片', 'needs_review'),
        ('previous_row', 'en', 'Previous record', 'approved'),
        ('previous_row', 'fi', 'Edellinen tietue', 'approved'),
        ('previous_row', 'zh-CN', '上一条记录', 'needs_review'),
        ('previous_row', 'zh-TW', '上一筆資料', 'needs_review'),
        ('previous_row', 'zh-HK', '上一筆資料', 'needs_review'),
        ('next_row', 'en', 'Next record', 'approved'),
        ('next_row', 'fi', 'Seuraava tietue', 'approved'),
        ('next_row', 'zh-CN', '下一条记录', 'needs_review'),
        ('next_row', 'zh-TW', '下一筆資料', 'needs_review'),
        ('next_row', 'zh-HK', '下一筆資料', 'needs_review'),
        ('open_article', 'en', 'Open article', 'approved'),
        ('open_article', 'fi', 'Avaa artikkeli', 'approved'),
        ('open_article', 'zh-CN', '打开文章', 'needs_review'),
        ('open_article', 'zh-TW', '開啟文章', 'needs_review'),
        ('open_article', 'zh-HK', '開啟文章', 'needs_review'),
        ('article_records', 'en', 'Article records', 'approved'),
        ('article_records', 'fi', 'Artikkelin tietueet', 'approved'),
        ('article_records', 'zh-CN', '文章记录', 'needs_review'),
        ('article_records', 'zh-TW', '文章資料', 'needs_review'),
        ('article_records', 'zh-HK', '文章資料', 'needs_review')
), resolved AS (
    SELECT
        keys.id AS lang_key_id,
        authored.language_code,
        authored.translation,
        authored.review_status
    FROM authored_translations AS authored
    JOIN public.system_lang_keys AS keys
      ON keys.lang_key = authored.lang_key
)
INSERT INTO public.system_lang_key_translations (
    lang_key_id,
    language_code,
    translation,
    source_kind,
    review_status
)
SELECT
    resolved.lang_key_id,
    resolved.language_code,
    resolved.translation,
    'manual',
    resolved.review_status
FROM resolved
ON CONFLICT (lang_key_id, language_code) DO UPDATE
SET translation = EXCLUDED.translation,
    source_kind = EXCLUDED.source_kind,
    review_status = EXCLUDED.review_status,
    updated = now();

INSERT INTO public.system_lang_key_sources (
    lang_key_id, source_type, source_high, source_low, usage_explanation, last_seen
)
SELECT keys.id,
       'code',
       'frontend/core_components/filterbar/filter_list/column_view_preset_builder.js',
       '',
       'Per-view personal and site-default field collection controls.',
       CURRENT_DATE
FROM public.system_lang_keys AS keys
WHERE keys.lang_key IN (
    'edit_site_field_default',
    'edit_personal_field_selection',
    'return_to_site_default',
    'site_default_restored',
    'shared',
    'field_set_fields_placeholder',
    'fields_selected'
)
ON CONFLICT (lang_key_id, source_type, source_high) DO UPDATE
SET source_low = EXCLUDED.source_low,
    usage_explanation = EXCLUDED.usage_explanation,
    last_seen = CURRENT_DATE;

INSERT INTO public.system_lang_key_sources (
    lang_key_id, source_type, source_high, source_low, usage_explanation, last_seen
)
SELECT keys.id,
       'code',
       'frontend/core_components/theme.js',
       '',
       'Localized accessible theme-toggle states.',
       CURRENT_DATE
FROM public.system_lang_keys AS keys
WHERE keys.lang_key IN (
    'theme_toggle_system',
    'theme_toggle_dark',
    'theme_toggle_light',
    'theme_toggle_locked_light',
    'theme_toggle_locked_dark'
)
ON CONFLICT (lang_key_id, source_type, source_high) DO UPDATE
SET source_low = EXCLUDED.source_low,
    usage_explanation = EXCLUDED.usage_explanation,
    last_seen = CURRENT_DATE;
-- db_9_7_0.seed.sql
-- Seeds DB 9.7.0 runtime metadata, normalized actions, routes, and database-role grants.
-- Bridges fresh-install schema objects with accepted administrator workflows #874 and #879.
-- Exists so first use has the same fail-closed capabilities as a migrated installation.

INSERT INTO public.system_config (
    key, boolean_value, text_value, value_type, creation_spec
)
VALUES (
    'postgresql_rls_backend_enabled',
    FALSE,
    'false',
    2,
    'Global readiness gate for future PostgreSQL RLS rollout. False never disables application-layer row authorization.'
)
ON CONFLICT (key) DO UPDATE
SET boolean_value = FALSE,
    text_value = 'false',
    value_type = 2,
    creation_spec = EXCLUDED.creation_spec,
    updated = now();

WITH desired_categories(category_key, label_lang_key, sort_order) AS (
    VALUES
        ('content', 'permission_category_content', 10),
        ('distribution', 'permission_category_distribution', 20),
        ('workflow', 'permission_category_workflow', 30),
        ('administration', 'permission_category_administration', 40)
)
INSERT INTO public.system_permission_categories (
    category_key, label_lang_key, sort_order, enabled
)
SELECT category_key, label_lang_key, sort_order, TRUE
FROM desired_categories
ON CONFLICT (category_key) DO UPDATE
SET label_lang_key = EXCLUDED.label_lang_key,
    sort_order = EXCLUDED.sort_order,
    enabled = TRUE,
    updated = now();

WITH desired_actions(category_key, action_key, scope_type, label_lang_key, sort_order) AS (
    VALUES
        ('content', 'create', 'dataset', 'permission_action_create', 10),
        ('content', 'read', 'row', 'permission_action_read', 20),
        ('content', 'update', 'row', 'permission_action_update', 30),
        ('content', 'delete', 'row', 'permission_action_delete', 40),
        ('distribution', 'export', 'dataset', 'permission_action_export', 10),
        ('administration', 'manage_permissions', 'system', 'permission_action_manage_permissions', 10),
        ('administration', 'delegate', 'system', 'permission_action_delegate', 20)
)
INSERT INTO public.system_permission_actions (
    category_id, action_key, scope_type, label_lang_key, sort_order, enabled
)
SELECT categories.id,
       desired.action_key,
       desired.scope_type,
       desired.label_lang_key,
       desired.sort_order,
       TRUE
FROM desired_actions AS desired
JOIN public.system_permission_categories AS categories
  ON categories.category_key = desired.category_key
ON CONFLICT (action_key) DO UPDATE
SET category_id = EXCLUDED.category_id,
    scope_type = EXCLUDED.scope_type,
    label_lang_key = EXCLUDED.label_lang_key,
    sort_order = EXCLUDED.sort_order,
    enabled = TRUE,
    updated = now();

WITH desired_tables (table_name, display_name, description, fk_display_column) AS (
    VALUES
        ('system_permission_categories', 'Permission Categories', 'Translatable grouping for normalized permission actions', 'category_key'),
        ('system_permission_actions', 'Permission Actions', 'Stable dataset, row, and system permission actions', 'action_key'),
        ('system_row_access_rules', 'Row Access Rules', 'Exact-row user and group allow-deny rules', 'id'),
        ('system_row_access_rule_events', 'Row Access Rule Events', 'Append-only audit events for row-access changes', 'id')
)
INSERT INTO public.system_db_tables (
    table_name, description, cached_oid, folder_id, schema_name,
    fk_display_column, filterbar_visible_by_default, is_removable,
    display_name, sql_dump_policy
)
SELECT desired.table_name,
       desired.description,
       classes.oid::integer,
       folders.id,
       'public',
       desired.fk_display_column,
       FALSE,
       FALSE,
       desired.display_name,
       'all'
FROM desired_tables AS desired
JOIN pg_class AS classes ON classes.relname = desired.table_name
JOIN pg_namespace AS schemas ON schemas.oid = classes.relnamespace AND schemas.nspname = 'public'
LEFT JOIN LATERAL (
    SELECT id
    FROM public.system_table_folders
    WHERE folder_name = 'system'
    ORDER BY id
    LIMIT 1
) AS folders ON TRUE
WHERE NOT EXISTS (
    SELECT 1
    FROM public.system_db_tables AS existing
    WHERE existing.table_name = desired.table_name
      AND COALESCE(NULLIF(existing.schema_name, ''), 'public') = 'public'
);

DO $$
DECLARE
    table_record RECORD;
    registered_table_uid INTEGER;
BEGIN
    FOR table_record IN
        SELECT unnest(ARRAY[
            'system_permission_categories',
            'system_permission_actions',
            'system_row_access_rules',
            'system_row_access_rule_events'
        ]) AS table_name
    LOOP
        SELECT table_uid INTO registered_table_uid
        FROM public.system_db_tables
        WHERE table_name = table_record.table_name
          AND COALESCE(NULLIF(schema_name, ''), 'public') = 'public'
        LIMIT 1;

        INSERT INTO public.system_column_details (
            table_uid, column_name, data_type, co_number, editable_in_ui, created, updated
        )
        SELECT registered_table_uid,
               columns.column_name,
               columns.data_type,
               columns.ordinal_position,
               FALSE,
               now(),
               now()
        FROM information_schema.columns AS columns
        WHERE registered_table_uid IS NOT NULL
          AND columns.table_schema = 'public'
          AND columns.table_name = table_record.table_name
          AND NOT EXISTS (
              SELECT 1
              FROM public.system_column_details AS existing
              WHERE existing.table_uid = registered_table_uid
                AND existing.column_name = columns.column_name
          )
        ORDER BY columns.ordinal_position;
    END LOOP;
END $$;

-- Technical vectors stay available to backend ranking and filtering but do not
-- become ordinary result fields serialized to an authorized browser client.
UPDATE public.system_column_details AS details
SET client_delivery_mode = 'server_only',
    updated = now()
FROM public.system_db_tables AS tables
JOIN information_schema.columns AS columns
  ON columns.table_schema = COALESCE(NULLIF(tables.schema_name, ''), 'public')
 AND columns.table_name = tables.table_name
WHERE details.table_uid = tables.table_uid
  AND details.column_name = columns.column_name
  AND details.column_name <> 'id'
  AND (
      columns.udt_name IN ('vector', 'tsvector')
      OR lower(details.column_name) ~ '(^|_)(embedding|embeddings|search_vector)(_|$)'
  );

WITH desired_functions(name, route, package_name, ui_only, creation_spec) AS (
    VALUES
        (
            'system_table_tools.AdminRowAccessRulesHandler',
            '/api/admin/row-access-rules',
            'system_table_tools',
            FALSE,
            'Administrator-only exact-row access rule read and fail-closed bulk mutation API.'
        ),
        (
            'system_table_tools.ResetSharedViewFieldSetHandler',
            '/api/admin/view-field-sets/shared/reset',
            'system_table_tools',
            FALSE,
            'Administrator-only reset for exact site or group view-field assignments.'
        ),
        (
            'ui.admin.view_field_assignments',
            '/ui/admin/view_field_assignments',
            'frontend',
            TRUE,
            'Administrator navigation permission for group and site view-field assignments.'
        )
)
INSERT INTO public.system_functions (
    name, disabled, created, updated, package, specific_table_related,
    creation_spec, rate_limit_amount, rate_limit_minutes, url_route_endpoint, ui_only
)
SELECT name, FALSE, now(), now(), package_name, FALSE,
       creation_spec, 200, 20, route, ui_only
FROM desired_functions
ON CONFLICT (name) DO UPDATE
SET disabled = FALSE,
    updated = now(),
    package = EXCLUDED.package,
    specific_table_related = FALSE,
    creation_spec = EXCLUDED.creation_spec,
    rate_limit_amount = 200,
    rate_limit_minutes = 20,
    url_route_endpoint = EXCLUDED.url_route_endpoint,
    ui_only = EXCLUDED.ui_only;

INSERT INTO public.system_group_table_func_rights (
    user_group_id, function_id, target_schema_name, creation_spec, target_table_uid
)
SELECT groups.id,
       functions.id,
       'public',
       'Filterest DB 9.7.0 accepted administrator access-control workflows',
       NULL
FROM public.system_user_groups AS groups
JOIN public.system_functions AS functions
  ON functions.name IN (
      'system_table_tools.AdminRowAccessRulesHandler',
      'system_table_tools.ResetSharedViewFieldSetHandler',
      'ui.admin.view_field_assignments'
  )
WHERE groups.name = 'admins'
  AND NOT EXISTS (
      SELECT 1
      FROM public.system_group_table_func_rights AS existing
      WHERE existing.user_group_id = groups.id
        AND existing.function_id = functions.id
        AND existing.target_table_uid IS NULL
        AND COALESCE(NULLIF(existing.target_schema_name, ''), 'public') = 'public'
  );

DO $$
DECLARE
    role_name TEXT;
BEGIN
    FOREACH role_name IN ARRAY ARRAY['admin_user', 'readeronly']
    LOOP
        IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = role_name) THEN
            EXECUTE format(
                'GRANT SELECT ON TABLE public.system_permission_categories, public.system_permission_actions, public.system_row_access_rules, public.system_row_access_rule_events TO %I',
                role_name
            );
        END IF;
    END LOOP;

    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'admin_user') THEN
        GRANT INSERT, UPDATE, DELETE ON TABLE public.system_row_access_rules TO admin_user;
        GRANT INSERT ON TABLE public.system_row_access_rule_events TO admin_user;
        GRANT USAGE, SELECT ON SEQUENCE
            public.system_row_access_rules_id_seq,
            public.system_row_access_rule_events_id_seq
        TO admin_user;
    END IF;
END $$;
-- db_9_7_0.lang_keys.sql
-- Seeds complete localized copy for the DB 9.7.0 field and row-access administrator surfaces.
-- Bridges accepted UI controls, database-tree labels, normalized translations, and source evidence.
-- Exists so a fresh installation never depends on browser AI to explain security-sensitive choices.

WITH authored_keys(lang_key, fi, en, ch, yue, usage_explanation) AS (
    VALUES
        ('client_delivery_mode', 'Toimitus selaimelle', 'Client delivery', '客户端传送', '用戶端傳送', 'Column-level client projection mode in the administration editor.'),
        ('client_delivery_include', 'Lähetä selaimelle', 'Include in client data', '包含在客户端数据中', '包含喺用戶端資料', 'Client-delivery option that includes authorized field data.'),
        ('client_delivery_server_only', 'Vain palvelimelle', 'Server only', '仅限服务器', '只限伺服器', 'Client-delivery option that keeps technical field data on the backend.'),
        ('edit_row_permissions', 'Muokkaa rivioikeuksia', 'Edit row permissions', '编辑行权限', '編輯列權限', 'Selected-row action and modal title for exact-row access rules.'),
        ('row_access_principal', 'Käyttäjät tai ryhmät', 'Users or groups', '用户或组', '用戶或群組', 'Principal multiselect label in the row-access editor.'),
        ('row_access_user', 'Käyttäjä', 'User', '用户', '用戶', 'User principal type in the row-access editor.'),
        ('row_access_group', 'Ryhmä', 'Group', '组', '群組', 'Group principal type in the row-access editor.'),
        ('row_access_groups', 'Ryhmät', 'Groups', '组', '群組', 'Group principal option heading in the row-access editor.'),
        ('row_access_users', 'Käyttäjät', 'Users', '用户', '用戶', 'User principal option heading in the row-access editor.'),
        ('row_access_choose_principals', 'Valitse käyttäjiä tai ryhmiä…', 'Select users or groups…', '选择用户或组…', '選擇用戶或群組…', 'Placeholder for the row-access principal multiselect.'),
        ('row_access_search_principals', 'Hae nimellä, käyttäjänimellä tai ID:llä…', 'Search by name, username, or ID…', '按姓名、用户名或 ID 搜索…', '按姓名、用戶名稱或 ID 搜尋…', 'Search placeholder for the row-access principal multiselect.'),
        ('row_access_no_matching_principals', 'Ei vastaavia käyttäjiä tai ryhmiä', 'No matching users or groups', '没有匹配的用户或组', '沒有符合的用戶或群組', 'Empty search result in the row-access principal multiselect.'),
        ('row_access_clear_principals', 'Tyhjennä valitut käyttäjät ja ryhmät', 'Clear selected users and groups', '清除所选用户和组', '清除所選用戶和群組', 'Accessible clear action for the row-access principal multiselect.'),
        ('row_access_principals_selected', 'käyttäjää tai ryhmää valittu', 'users or groups selected', '个用户或组已选择', '個用戶或群組已選擇', 'Selected principal count suffix in the row-access editor.'),
        ('row_access_select_principals', 'Valitse vähintään yksi käyttäjä tai ryhmä.', 'Select at least one user or group.', '请至少选择一个用户或组。', '請至少選擇一個用戶或群組。', 'Prompt shown before row-access actions can be edited.'),
        ('row_access_maximum_principals', 'Valitse enintään $count käyttäjää tai ryhmää kerrallaan.', 'Select at most $count users or groups at a time.', '一次最多选择 $count 个用户或组。', '每次最多選擇 $count 個用戶或群組。', 'Principal-count limit for one row-access transaction.'),
        ('row_access_maximum_assignments', 'Pienennä valinta enintään $count rivi–käyttöoikeuskohteeseen.', 'Reduce the selection to at most $count row-and-principal targets.', '请将选择减少到最多 $count 个行与权限主体组合。', '請將選擇減少到最多 $count 個列與權限主體組合。', 'Cartesian row and principal limit for one transaction.'),
        ('row_access_no_change', 'Ei muutosta', 'No change', '不更改', '不變更', 'Bulk row-access action state that leaves existing direct rules unchanged.'),
        ('row_access_allow', 'Salli', 'Allow', '允许', '允許', 'Explicit allow effect in the row-access editor.'),
        ('row_access_deny', 'Estä', 'Deny', '拒绝', '拒絕', 'Explicit deny effect in the row-access editor.'),
        ('row_access_remove_direct', 'Poista suora sääntö', 'Remove direct rule', '移除直接规则', '移除直接規則', 'Bulk row-access action state that restores inherited behavior.'),
        ('row_access_inherited', 'Peritty (ei suoraa sääntöä)', 'Inherited (no direct rule)', '继承（无直接规则）', '繼承（無直接規則）', 'Current state when selected rows have no direct rule for the principal.'),
        ('row_access_mixed', 'Useita nykytiloja', 'Mixed current states', '多种当前状态', '多種目前狀態', 'Summary for selected rows whose direct rule states differ.'),
        ('row_access_read', 'Luku', 'Read', '读取', '讀取', 'Read action label in the row-access editor.'),
        ('row_access_update', 'Muokkaus', 'Update', '更新', '更新', 'Update action label in the row-access editor.'),
        ('row_access_delete', 'Poisto', 'Delete', '删除', '刪除', 'Delete action label in the row-access editor.'),
        ('row_access_reason', 'Muutoksen perustelu', 'Reason for change', '更改原因', '變更原因', 'Optional audit reason in the row-access editor.'),
        ('row_access_selected_rows', 'Valitut rivit: $count', 'Selected rows: $count', '已选行：$count', '已選列：$count', 'Selected-row count in the row-access editor.'),
        ('row_access_select_first', 'Valitse ensin vähintään yksi rivi.', 'Select at least one row first.', '请先选择至少一行。', '請先選擇至少一列。', 'Warning when the row-access editor has no stable selected rows.'),
        ('row_access_maximum_rows', 'Valitse enintään $count riviä kerrallaan.', 'Select at most $count rows at a time.', '一次最多选择 $count 行。', '每次最多選擇 $count 列。', 'Warning when the row-access editor exceeds its transactional row limit.'),
        ('row_access_no_principals', 'Sopivia käyttäjiä tai ryhmiä ei ole.', 'No eligible users or groups are available.', '没有可用的用户或组。', '沒有可用的用戶或群組。', 'Error when the row-access editor has no eligible principal.'),
        ('row_access_load_failed', 'Rivioikeuksia ei voitu ladata.', 'Row access rules could not be loaded.', '无法加载行权限规则。', '無法載入列權限規則。', 'Fail-closed row-access editor load error.'),
        ('row_access_save_failed', 'Rivioikeuksia ei voitu tallentaa.', 'Row permissions could not be updated.', '无法更新行权限。', '無法更新列權限。', 'Fail-closed row-access editor save error.'),
        ('row_access_invalid_response', 'Rivioikeusvastaus oli puutteellinen. Mitään ei muutettu.', 'The row access response was incomplete. Nothing was changed.', '行权限响应不完整。未进行任何更改。', '列權限回應不完整。未進行任何變更。', 'Fail-closed notice for incomplete or mismatched row-access readback.'),
        ('save_row_permissions', 'Tallenna rivioikeudet', 'Save row permissions', '保存行权限', '儲存列權限', 'Submit label in the row-access editor.'),
        ('row_permissions_updated', 'Rivioikeudet päivitettiin', 'Row permissions updated', '行权限已更新', '列權限已更新', 'Success notice after a bulk row-access transaction.'),
        ('permission_category_content', 'Sisältö', 'Content', '内容', '內容', 'Permission category title.'),
        ('permission_category_distribution', 'Jakelu', 'Distribution', '分发', '發佈', 'Permission category title.'),
        ('permission_category_workflow', 'Työnkulku', 'Workflow', '工作流', '工作流程', 'Permission category title.'),
        ('permission_category_administration', 'Hallinta', 'Administration', '管理', '管理', 'Permission category title.'),
        ('permission_action_create', 'Luonti', 'Create', '创建', '建立', 'Normalized dataset-scope permission action.'),
        ('permission_action_read', 'Luku', 'Read', '读取', '讀取', 'Normalized row-scope permission action.'),
        ('permission_action_update', 'Muokkaus', 'Update', '更新', '更新', 'Normalized row-scope permission action.'),
        ('permission_action_delete', 'Poisto', 'Delete', '删除', '刪除', 'Normalized row-scope permission action.'),
        ('permission_action_export', 'Vienti', 'Export', '导出', '匯出', 'Normalized distribution permission action.'),
        ('permission_action_manage_permissions', 'Oikeuksien hallinta', 'Manage permissions', '管理权限', '管理權限', 'Normalized system permission action.'),
        ('permission_action_delegate', 'Oikeuksien delegointi', 'Delegate permissions', '委派权限', '委派權限', 'Normalized system permission action.'),
        ('field_set_source_group', 'Ryhmäkohtainen oletus on käytössä', 'Group default in use', '正在使用组默认设置', '正在使用群組預設設定', 'Effective view-field source label.'),
        ('view_field_assignments', 'Näkymien kenttäkohdistukset', 'View field assignments', '视图字段分配', '檢視欄位分配', 'Administrator tool title and navigation label.'),
        ('view_field_assignments_description', 'Valitse datasetti ja näkymä, ja määritä sitten yhteinen kenttäjärjestys koko sivustolle tai valituille käyttäjäryhmille.', 'Choose a dataset and view, then set the shared field order for the site or selected user groups.', '选择数据集和视图，然后为整个站点或所选用户组设置共享字段顺序。', '揀選資料集同檢視，然後為全站或所選用戶群組設定共用欄位次序。', 'Administrator tool description.'),
        ('view_field_assignments_instructions', 'Valitse datasetti puurakenteesta ladataksesi sen näkymäkentät.', 'Select a dataset from the tree to load its view fields.', '从树中选择数据集以加载其视图字段。', '請喺樹狀清單揀選資料集，以載入檢視欄位。', 'Initial administrator tool instructions.'),
        ('view_field_assignments_view', 'Näkymä', 'View', '视图', '檢視', 'View selector label.'),
        ('view_field_assignments_groups', 'Käyttäjäryhmät', 'User groups', '用户组', '用戶群組', 'Group selector label.'),
        ('view_field_assignments_group_placeholder', 'Valitse käyttäjäryhmät', 'Select user groups', '选择用户组', '揀選用戶群組', 'Group multiselect placeholder.'),
        ('view_field_assignments_group_search', 'Etsi käyttäjäryhmiä', 'Search user groups', '搜索用户组', '搜尋用戶群組', 'Group multiselect search placeholder.'),
        ('view_field_assignments_select_group', 'Valitse vähintään yksi käyttäjäryhmä ennen tallennusta tai perinnän palautusta.', 'Select at least one user group before saving or restoring inheritance.', '保存或恢复继承前，请至少选择一个用户组。', '儲存或還原繼承之前，請至少揀一個用戶群組。', 'Empty target warning.'),
        ('view_field_assignments_select_field', 'Jätä jokaiselle valitulle ryhmälle vähintään yksi näkyvä kenttä ennen tallennusta.', 'Keep at least one visible field for every selected group before saving.', '保存前，请为每个所选组保留至少一个可见字段。', '儲存之前，請為每個所選群組保留至少一個顯示欄位。', 'Fail-closed validation message for group field variants.'),
        ('view_field_assignments_target_site', 'Koskee koko sivustoa', 'Applies to the whole site', '应用于整个站点', '套用到全站', 'Site-default target summary.'),
        ('view_field_assignments_target_groups', 'Koskee vain valittuja ryhmiä', 'Applies only to the selected groups', '仅应用于所选组', '只套用到所選群組', 'Explicit group target summary.'),
        ('view_field_assignments_name', 'Kenttäjoukon nimi', 'Field collection name', '字段集合名称', '欄位集合名稱', 'Shared field-set name label.'),
        ('view_field_assignments_priority', 'Ryhmäprioriteetti', 'Group priority', '组优先级', '群組優先次序', 'Group precedence label.'),
        ('view_field_assignments_priority_help_label', 'Selitä ryhmäprioriteetti', 'Explain group priority', '说明组优先级', '說明群組優先次序', 'Accessible label for the group-priority help disclosure.'),
        ('view_field_assignments_priority_help', 'Suurempi numero voittaa, kun käyttäjä kuuluu useaan ryhmään, joilla on eri kenttäkohdistukset. Käyttäjän oma valinta ohittaa silti kaikki ryhmät, ja ryhmäkohtainen kohdistus ohittaa koko sivuston oletuksen. Jos ryhmäprioriteetit ovat samat, pienemmän numerotunnisteen ryhmä voittaa aina samalla tavalla. Käytä tavallisesti arvoa 0 ja muuta sitä vain, kun ryhmäjäsenyydet menevät tarkoituksella päällekkäin.', 'A larger number wins when a user belongs to several groups with different field assignments. A personal choice still wins over every group, and every group wins over the site default. If group priorities are equal, the group with the smaller numeric ID wins deterministically. Keep 0 for ordinary assignments and change it only when group memberships overlap intentionally.', '当用户属于多个且字段分配不同的组时，较大的数字优先。用户个人选择仍优先于所有组，任何组分配都优先于站点默认值。若组优先级相同，则数字 ID 较小的组以确定方式胜出。普通分配请保留 0，仅在组成员关系有意重叠时更改。', '當用戶屬於多個而且欄位分配唔同嘅群組時，較大數字優先。用戶個人選擇仍然優先過所有群組，而任何群組分配都優先過全站預設。如果群組優先次序相同，數字 ID 較細嘅群組會穩定勝出。一般分配請保留 0，只喺群組成員關係有意重疊時先更改。', 'Long-form explanation of view-field assignment precedence.'),
        ('view_field_assignments_fields', 'Kentät', 'Fields', '字段', '欄位', 'Field list heading.'),
        ('view_field_assignments_search_fields', 'Etsi kenttiä', 'Search fields', '搜索字段', '搜尋欄位', 'Field search placeholder.'),
        ('view_field_assignments_visible', 'Näkyvissä', 'Visible', '可见', '顯示', 'Per-field visibility label.'),
        ('view_field_assignments_drag', 'Vedä järjestääksesi', 'Drag to reorder', '拖动排序', '拖動排序', 'Field drag-handle tooltip.'),
        ('view_field_assignments_move_up', 'Siirrä ylös', 'Move up', '上移', '上移', 'Field move-up accessible label.'),
        ('view_field_assignments_move_down', 'Siirrä alas', 'Move down', '下移', '下移', 'Field move-down accessible label.'),
        ('view_field_assignments_mixed_warning', 'Valituilla ryhmillä on eri kohdistukset. Viiva säilyttää kentän nykyisen arvon kullakin ryhmällä; valittu tai tyhjä asettaa yhden arvon kaikille valituille ryhmille.', 'The selected groups use different assignments. A dash keeps that field''s current value for each group; checked or empty applies one value to every selected group.', '所选组使用不同的分配。横线会为每个组保留该字段的当前值；选中或清空会对所有所选组应用同一值。', '所選群組使用唔同分配。橫線會為每個群組保留該欄位而家嘅值；剔選或清空就會向所有所選群組套用同一個值。', 'Warning and behavior explanation for mixed group field assignments.'),
        ('view_field_assignments_mixed_confirm', 'Tallennetaanko yhteiset muutokset ja säilytetäänkö viivalla näkyvien kenttien nykyiset ryhmäkohtaiset arvot?', 'Save the shared changes while preserving each group''s current value for fields that still show a dash?', '是否保存共享更改，并保留仍显示横线的字段在各组中的当前值？', '要唔要儲存共用變更，同時保留仍然顯示橫線嘅欄位喺各群組而家嘅值？', 'Confirmation for transactional mixed group field assignment saves.'),
        ('view_field_assignments_mixed_value', 'Eri arvot', 'Different values', '不同的值', '唔同值', 'Placeholder for a group setting whose selected targets have different values.'),
        ('view_field_assignments_save', 'Tallenna kohdistus', 'Save assignment', '保存分配', '儲存分配', 'Save action label.'),
        ('view_field_assignments_restore', 'Palauta perintä', 'Restore inheritance', '恢复继承', '還原繼承', 'Restore inherited assignment action.'),
        ('view_field_assignments_restore_confirm', 'Poistetaanko valittu kohdistus ja palautetaanko perityt kentät?', 'Remove the selected assignment and restore inherited fields?', '移除所选分配并恢复继承字段？', '移除所選分配並還原繼承欄位？', 'Restore inherited assignment confirmation.'),
        ('view_field_assignments_loading', 'Ladataan kenttäkohdistuksia…', 'Loading field assignments…', '正在加载字段分配…', '載入緊欄位分配…', 'Loading status.'),
        ('view_field_assignments_load_error', 'Kenttäkohdistuksia ei voitu ladata. Mitään ei muutettu.', 'Field assignments could not be loaded. Nothing was changed.', '无法加载字段分配。未进行任何更改。', '未能載入欄位分配。冇作出任何更改。', 'Fail-closed load error.'),
        ('common', 'Yhteiset', 'Common', '通用', '共用', 'Static database-tree folder label.'),
        ('system_column_field_sets', 'Kenttäkokoelmat', 'Field collections', '字段集合', '欄位集合', 'Static database-tree label for reusable field collections.'),
        ('system_column_field_set_members', 'Kenttäkokoelmien kentät', 'Field collection members', '字段集合成员', '欄位集合成員', 'Static database-tree label for ordered field collection members.'),
        ('system_view_field_set_assignments', 'Näkymien kenttäkokoelmat', 'View field assignments', '视图字段分配', '檢視欄位指派', 'Static database-tree label for view field assignments.'),
        ('system_row_groups', 'Riviryhmät', 'Row groups', '行组', '資料列群組', 'Static database-tree label for reusable row groups.'),
        ('system_row_group_memberships', 'Riviryhmien jäsenyydet', 'Row group memberships', '行组成员关系', '資料列群組成員關係', 'Static database-tree label for row group memberships.'),
        ('system_permission_actions', 'Käyttöoikeustoiminnot', 'Permission actions', '权限操作', '權限操作', 'Static database-tree label for permission actions.'),
        ('system_permission_categories', 'Käyttöoikeusluokat', 'Permission categories', '权限类别', '權限類別', 'Static database-tree label for permission categories.'),
        ('system_row_access_rules', 'Rivioikeussäännöt', 'Row access rules', '行访问规则', '資料列存取規則', 'Static database-tree label for row-access rules.'),
        ('system_row_access_rule_events', 'Rivioikeuksien muutosloki', 'Row access rule events', '行访问规则事件', '資料列存取規則事件', 'Static database-tree label for row-access audit events.')
)
INSERT INTO public.system_lang_keys (lang_key, fi, en, ch, yue, creation_spec)
SELECT lang_key,
       fi,
       en,
       ch,
       yue,
       'Filterest DB 9.7.0 public bootstrap: ' || usage_explanation
FROM authored_keys
ON CONFLICT (lang_key) DO UPDATE
SET fi = EXCLUDED.fi,
    en = EXCLUDED.en,
    ch = EXCLUDED.ch,
    yue = EXCLUDED.yue,
    creation_spec = EXCLUDED.creation_spec,
    updated = now();

WITH selected_keys AS (
    SELECT id, fi, en, ch, yue
    FROM public.system_lang_keys
    WHERE creation_spec LIKE 'Filterest DB 9.7.0 public bootstrap:%'
), authored_translations AS (
    SELECT selected.id AS lang_key_id,
           translations.language_code,
           translations.translation,
           translations.review_status
    FROM selected_keys AS selected
    CROSS JOIN LATERAL (
        VALUES
            ('fi', selected.fi, 'approved'),
            ('en', selected.en, 'approved'),
            ('zh-CN', selected.ch, 'needs_review'),
            ('zh-TW', selected.yue, 'needs_review'),
            ('zh-HK', selected.yue, 'needs_review')
    ) AS translations(language_code, translation, review_status)
)
INSERT INTO public.system_lang_key_translations (
    lang_key_id, language_code, translation, source_kind, review_status
)
SELECT lang_key_id, language_code, translation, 'manual', review_status
FROM authored_translations
ON CONFLICT (lang_key_id, language_code) DO UPDATE
SET translation = EXCLUDED.translation,
    review_status = EXCLUDED.review_status,
    source_kind = EXCLUDED.source_kind,
    updated = now();

WITH selected_keys AS (
    SELECT id,
           lang_key,
           regexp_replace(
               creation_spec,
               '^Filterest DB 9\.7\.0 public bootstrap: ',
               ''
           ) AS usage_explanation
    FROM public.system_lang_keys
    WHERE creation_spec LIKE 'Filterest DB 9.7.0 public bootstrap:%'
)
INSERT INTO public.system_lang_key_sources (
    lang_key_id, source_type, source_high, source_low, usage_explanation, last_seen
)
SELECT id,
       CASE
           WHEN lang_key = 'common' OR lang_key LIKE 'system\_%' ESCAPE '\' THEN 'schema'
           ELSE 'code'
       END,
       CASE
           WHEN lang_key = 'common' OR lang_key LIKE 'system\_%' ESCAPE '\'
               THEN 'system_db_tables'
           WHEN lang_key LIKE 'client_delivery\_%' ESCAPE '\'
               OR lang_key = 'client_delivery_mode'
               THEN 'frontend/core_components/admin_tools/card_visibility_view.js'
           WHEN lang_key = 'field_set_source_group'
               THEN 'frontend/core_components/filterbar/filter_list/column_view_preset_builder.js'
           WHEN lang_key = 'view_field_assignments'
               OR lang_key LIKE 'view_field_assignments\_%' ESCAPE '\'
               THEN 'frontend/core_components/admin_tools/view_field_assignments_view.js'
           ELSE 'frontend/core_components/admin_tools/row_access_editor.js'
       END,
       CASE
           WHEN lang_key = 'common' OR lang_key LIKE 'system\_%' ESCAPE '\' THEN lang_key
           ELSE ''
       END,
       usage_explanation,
       CURRENT_DATE
FROM selected_keys
ON CONFLICT (lang_key_id, source_type, source_high) DO UPDATE
SET source_low = EXCLUDED.source_low,
    usage_explanation = EXCLUDED.usage_explanation,
    last_seen = CURRENT_DATE;
-- Seeds field-collection ownership and inheritance copy before the first view opens.
-- Connects the field selector to reviewed Finnish/English and existing legacy fallbacks.
-- Preserves nonempty site-authored translations and records each key's actual UI source.
-- Shared by fresh public bootstrap and the matching additive upgrade migration.

WITH authored_keys(lang_key, fi, en, ch, yue, creation_spec) AS (
    VALUES
        ('field_set_owner_personal', 'Henkilökohtainen', 'Personal', '个人', '個人', 'Labels a field collection owned only by the current user.'),
        ('field_set_source_personal', 'Henkilökohtainen ohitus on käytössä', 'Personal override in use', '正在使用个人覆盖设置', '正在使用個人覆寫設定', 'Explains that the user''s personal field selection overrides inherited defaults.'),
        ('field_set_source_group', 'Ryhmäkohtainen oletus on käytössä', 'Group default in use', '正在使用组默认设置', '正在使用群組預設設定', 'Explains that the effective field selection comes from a user-group default.'),
        ('field_set_source_site', 'Sivuston oletus on käytössä', 'Site default in use', '正在使用站点默认设置', '正在使用網站預設設定', 'Explains that the effective field selection comes from the site default.'),
        ('field_set_source_metadata', 'Metadatan oletus on käytössä', 'Metadata default in use', '正在使用元数据默认设置', '正在使用中繼資料預設設定', 'Explains that the effective field selection comes from column metadata.'),
        ('field_set_editing_site_default', 'Muokataan sivuston oletusta (vain jaetut kenttäjoukot)', 'Editing site default (shared collections only)', '正在编辑站点默认设置（仅限共享集合）', '正在編輯網站預設設定（只限共用集合）', 'Explains why only shared field collections are editable as the site default.'),
        ('field_set_assignment_unavailable', 'Tallennettu kenttäjoukkovalinta ei ole käytettävissä. Palvelimen turvallinen kenttävalinta on edelleen käytössä.', 'The saved field collection is unavailable. The server''s safe field selection remains in use.', '已保存的字段集合不可用。服务器的安全字段选择仍在使用。', '已儲存嘅欄位集合用唔到。伺服器嘅安全欄位選擇仍然使用中。', 'Explains that the server keeps a safe field selection when a saved collection is unavailable.'),
        ('use_site_default', 'Käytä sivuston oletusta', 'Use site default', '使用站点默认设置', '使用網站預設設定', 'Restores inherited site defaults after removing a personal field selection.'),
        ('use_metadata_default', 'Käytä metadatan oletusta', 'Use metadata default', '使用元数据默认设置', '使用中繼資料預設設定', 'Restores column-metadata defaults when no site field selection exists.'),
        ('field_set_inheritance_restored', 'Oma ohitus poistettiin', 'Personal override removed', '已移除个人覆盖设置', '已移除個人覆寫設定', 'Confirms that a personal field-selection override was removed.')
)
INSERT INTO public.system_lang_keys (lang_key, fi, en, ch, yue, creation_spec)
SELECT lang_key, fi, en, ch, yue, creation_spec FROM authored_keys
ON CONFLICT (lang_key) DO UPDATE
SET fi = CASE WHEN NULLIF(btrim(system_lang_keys.fi), '') IS NULL THEN EXCLUDED.fi ELSE system_lang_keys.fi END,
    en = CASE WHEN NULLIF(btrim(system_lang_keys.en), '') IS NULL THEN EXCLUDED.en ELSE system_lang_keys.en END,
    ch = CASE WHEN NULLIF(btrim(system_lang_keys.ch), '') IS NULL THEN EXCLUDED.ch ELSE system_lang_keys.ch END,
    yue = CASE WHEN NULLIF(btrim(system_lang_keys.yue), '') IS NULL THEN EXCLUDED.yue ELSE system_lang_keys.yue END,
    creation_spec = CASE WHEN NULLIF(btrim(system_lang_keys.creation_spec), '') IS NULL THEN EXCLUDED.creation_spec ELSE system_lang_keys.creation_spec END,
    updated = now()
WHERE NULLIF(btrim(system_lang_keys.fi), '') IS NULL
   OR NULLIF(btrim(system_lang_keys.en), '') IS NULL
   OR NULLIF(btrim(system_lang_keys.ch), '') IS NULL
   OR NULLIF(btrim(system_lang_keys.yue), '') IS NULL
   OR NULLIF(btrim(system_lang_keys.creation_spec), '') IS NULL;

-- Only reviewed locales are published into the normalized translation catalog.
-- Existing Chinese/Cantonese fallbacks remain in their legacy fields; this change
-- does not claim a new locale review or map Cantonese to an unreviewed region.
WITH selected_keys AS (
    SELECT id, fi, en
    FROM public.system_lang_keys
    WHERE lang_key IN (
        'field_set_owner_personal',
        'field_set_source_personal',
        'field_set_source_group',
        'field_set_source_site',
        'field_set_source_metadata',
        'field_set_editing_site_default',
        'field_set_assignment_unavailable',
        'use_site_default',
        'use_metadata_default',
        'field_set_inheritance_restored'
    )
), authored_translations AS (
    SELECT keys.id AS lang_key_id, copy.language_code, copy.translation
    FROM selected_keys AS keys
    CROSS JOIN LATERAL (VALUES ('fi', keys.fi), ('en', keys.en))
        AS copy(language_code, translation)
)
INSERT INTO public.system_lang_key_translations (
    lang_key_id, language_code, translation, source_kind, review_status
)
SELECT lang_key_id, language_code, translation, 'manual', 'approved'
FROM authored_translations
ON CONFLICT (lang_key_id, language_code) DO UPDATE
SET translation = EXCLUDED.translation,
    source_kind = EXCLUDED.source_kind,
    review_status = EXCLUDED.review_status,
    updated = now()
WHERE NULLIF(btrim(system_lang_key_translations.translation), '') IS NULL;

INSERT INTO public.system_lang_key_sources (
    lang_key_id, source_type, source_high, source_low, usage_explanation, last_seen
)
SELECT keys.id,
       'code',
       'frontend/core_components/filterbar/filter_list/column_view_preset_builder.js',
       '',
       keys.creation_spec,
       CURRENT_DATE
FROM public.system_lang_keys AS keys
WHERE keys.lang_key IN (
    'field_set_owner_personal',
    'field_set_source_personal',
    'field_set_source_group',
    'field_set_source_site',
    'field_set_source_metadata',
    'field_set_editing_site_default',
    'field_set_assignment_unavailable',
    'use_site_default',
    'use_metadata_default',
    'field_set_inheritance_restored'
)
ON CONFLICT (lang_key_id, source_type, source_high) DO UPDATE
SET last_seen = CURRENT_DATE;
-- label_value_layout.lang_keys.sql
-- Retains wrapping translations and tracks the four live site-selector keys.
-- Connects fresh installations to the site-wide appearance control after WL52.
-- Keeps retired copy without false code sources, for normal orphan archival.

-- BEGIN label/value layout language seed (shared with fresh bootstrap).
WITH authored_keys(lang_key, fi, en, creation_spec) AS (
    VALUES
    ('label_value_layout', 'Kentän otsikon ja arvon asettelu', 'Field label and value layout', 'Names the site-wide field wrapping choice, separately from field placement and visibility.'),
    ('label_value_layout_inherit', 'Nykyinen oletus', 'Current default', 'Restores each renderer''s existing behavior without an explicit column layout.'),
    ('label_value_layout_auto', 'Automaattinen', 'Automatic', 'Lets the configured field pair wrap according to text and available space.'),
    ('label_value_layout_inline', 'Rinnakkain', 'Side by side', 'Keeps the label and value in adjacent areas while allowing text to wrap.'),
    ('label_value_layout_stacked', 'Allekkain', 'Stacked', 'Places the field value below its label.'),
    ('label_value_layout_help', 'Otsikon ja arvon asettelu on sarakkeen yhteinen oletus korttien ja artikkelien tietokentille. Se ei muuta kentän paikkaa tai näkyvyyttä. Nykyinen oletus säilyttää näkymän aiemman toiminnan.', 'Label and value layout is the shared column default for card and article detail fields. It does not change field placement or visibility. Current default preserves the previous behavior of each view.', 'Explains the shared default and the unchanged placement, visibility and inherited behavior.'),
    ('label_value_layout_readback_failed', 'Asetuksen tallennusta ei voitu varmistaa. Lataa asetukset uudelleen.', 'The saved setting could not be verified. Reload the settings.', 'Reports a mismatch when reading the saved field layout back through the API.')
)
INSERT INTO public.system_lang_keys (lang_key, fi, en, creation_spec)
SELECT lang_key, fi, en, creation_spec FROM authored_keys
ON CONFLICT (lang_key) DO UPDATE
SET fi = CASE WHEN NULLIF(btrim(system_lang_keys.fi), '') IS NULL THEN EXCLUDED.fi ELSE system_lang_keys.fi END,
    en = CASE WHEN NULLIF(btrim(system_lang_keys.en), '') IS NULL THEN EXCLUDED.en ELSE system_lang_keys.en END,
    creation_spec = CASE WHEN NULLIF(btrim(system_lang_keys.creation_spec), '') IS NULL THEN EXCLUDED.creation_spec ELSE system_lang_keys.creation_spec END,
    updated = now()
WHERE NULLIF(btrim(system_lang_keys.fi), '') IS NULL
   OR NULLIF(btrim(system_lang_keys.en), '') IS NULL
   OR NULLIF(btrim(system_lang_keys.creation_spec), '') IS NULL;

INSERT INTO public.system_lang_key_translations
    (lang_key_id, language_code, translation, source_kind, review_status)
SELECT keys.id, copy.language_code, copy.translation, 'manual', 'approved'
FROM public.system_lang_keys keys
CROSS JOIN LATERAL (VALUES ('fi', keys.fi), ('en', keys.en)) AS copy(language_code, translation)
WHERE keys.lang_key IN ('label_value_layout', 'label_value_layout_inherit', 'label_value_layout_auto', 'label_value_layout_inline', 'label_value_layout_stacked', 'label_value_layout_help', 'label_value_layout_readback_failed')
ON CONFLICT (lang_key_id, language_code) DO UPDATE
SET translation = EXCLUDED.translation, source_kind = EXCLUDED.source_kind,
    review_status = EXCLUDED.review_status, updated = now()
WHERE NULLIF(btrim(system_lang_key_translations.translation), '') IS NULL;

INSERT INTO public.system_lang_key_sources
    (lang_key_id, source_type, source_high, source_low, usage_explanation, last_seen)
-- Inherit/help/readback copy belonged to the retired column editor. Keep its
-- translations, but do not invent live sources; the startup orphan lifecycle
-- owns retirement. Old installations' unreferenced code sources expire normally.
SELECT id, 'code', 'frontend/core_components/admin_tools/site_label_value_layout_control.js',
       '', creation_spec, CURRENT_DATE
FROM public.system_lang_keys
WHERE lang_key IN ('label_value_layout', 'label_value_layout_auto', 'label_value_layout_inline', 'label_value_layout_stacked')
ON CONFLICT (lang_key_id, source_type, source_high) DO UPDATE SET last_seen = CURRENT_DATE;
-- END label/value layout language seed.
-- article_view.seed.sql
-- Includes reviewed public feature metadata in a fresh installation.
-- Mirrors the corresponding incremental migration without importing runtime data.
-- Keeps clean installs and upgraded databases on the same feature contract.

-- 20260908000004_add_article_view_and_field_settings.sql
-- Registers an independent article view and the clear field-settings route.
-- Bridges existing view assignments and permissions with compatible UI names.
-- Preserves existing card choices, legacy assignments, and administrator translations.
-- VERSION_DB: 9.7.7

-- Retain a legacy article dimension's identity and all FK-backed settings.
UPDATE public.system_table_views
SET view_key = 'article_view'
WHERE id = (
    SELECT id FROM public.system_table_views
    WHERE view_key IN ('article', 'big_card', 'row_article')
    ORDER BY CASE view_key WHEN 'article' THEN 0 WHEN 'big_card' THEN 1 ELSE 2 END, id
    LIMIT 1
)
AND NOT EXISTS (SELECT 1 FROM public.system_table_views WHERE view_key = 'article_view');

INSERT INTO public.system_table_views (name, view_key, status)
VALUES ('article_view', 'article_view', 'active')
ON CONFLICT (view_key) DO NOTHING;

-- If several old aliases existed, retain their records and fill only missing
-- canonical targets. Explicit article settings take precedence over aliases.
INSERT INTO public.system_view_field_set_assignments
    (user_id, group_id, table_uid, view_id, field_set_id, group_priority, created_by, created, updated)
SELECT old.user_id, old.group_id, old.table_uid, canonical.id,
       old.field_set_id, old.group_priority, old.created_by, old.created, old.updated
FROM public.system_view_field_set_assignments old
JOIN public.system_table_views legacy ON legacy.id = old.view_id
CROSS JOIN public.system_table_views canonical
WHERE legacy.view_key IN ('article', 'big_card', 'row_article')
  AND canonical.view_key = 'article_view'
ORDER BY CASE legacy.view_key WHEN 'article' THEN 0 WHEN 'big_card' THEN 1 ELSE 2 END, old.id
ON CONFLICT DO NOTHING;

WITH desired(name, route) AS (
    VALUES ('ui.view.article_view', '/ui/view/article_view'),
           ('ui.admin.view_field_settings', '/ui/admin/view_field_settings')
)
INSERT INTO public.system_functions
    (name, package, disabled, specific_table_related, url_route_endpoint, ui_only,
     rate_limit_amount, rate_limit_minutes, creation_spec)
SELECT name, 'frontend', FALSE, FALSE, route, TRUE, 200, 20,
       'Independent article presentation and compatible field-settings navigation.'
FROM desired
ON CONFLICT (name) DO NOTHING;

-- Preserve exactly the existing route audience, including target scoping.
-- Old routes remain available to saved bookmarks and permission integrations.
INSERT INTO public.system_group_table_func_rights
    (user_group_id, function_id, target_schema_name, target_table_uid, creation_spec)
SELECT rights.user_group_id, current_route.id, rights.target_schema_name,
       rights.target_table_uid, 'Preserved audience for the canonical article/settings route.'
FROM public.system_group_table_func_rights rights
JOIN public.system_functions old_route ON old_route.id = rights.function_id
JOIN public.system_functions current_route ON current_route.name = CASE old_route.name
    WHEN 'ui.view.card' THEN 'ui.view.article_view'
    WHEN 'ui.admin.view_field_assignments' THEN 'ui.admin.view_field_settings' END
WHERE old_route.name IN ('ui.view.card', 'ui.admin.view_field_assignments')
  AND NOT EXISTS (
      SELECT 1 FROM public.system_group_table_func_rights existing
      WHERE existing.user_group_id = rights.user_group_id
        AND existing.function_id = current_route.id
        AND existing.target_schema_name IS NOT DISTINCT FROM rights.target_schema_name
        AND existing.target_table_uid IS NOT DISTINCT FROM rights.target_table_uid
  )
ON CONFLICT DO NOTHING;

WITH authored(lang_key, fi, en, ch, yue, creation_spec) AS (
    VALUES ('view_field_settings', 'Näkymien kenttäasetukset', 'View field settings',
            '视图字段设置', '檢視欄位設定', 'Canonical navigation title for per-view field settings.'),
           ('view_article', 'Artikkeli', 'Article', '文章', '文章',
            'Independent article presentation with its own field settings.')
)
INSERT INTO public.system_lang_keys (lang_key, fi, en, ch, yue, creation_spec)
SELECT lang_key, fi, en, ch, yue, creation_spec FROM authored
ON CONFLICT (lang_key) DO UPDATE
SET fi = CASE WHEN NULLIF(btrim(system_lang_keys.fi), '') IS NULL THEN EXCLUDED.fi ELSE system_lang_keys.fi END,
    en = CASE WHEN NULLIF(btrim(system_lang_keys.en), '') IS NULL THEN EXCLUDED.en ELSE system_lang_keys.en END,
    ch = CASE WHEN NULLIF(btrim(system_lang_keys.ch), '') IS NULL THEN EXCLUDED.ch ELSE system_lang_keys.ch END,
    yue = CASE WHEN NULLIF(btrim(system_lang_keys.yue), '') IS NULL THEN EXCLUDED.yue ELSE system_lang_keys.yue END
WHERE NULLIF(btrim(system_lang_keys.fi), '') IS NULL
   OR NULLIF(btrim(system_lang_keys.en), '') IS NULL
   OR NULLIF(btrim(system_lang_keys.ch), '') IS NULL
   OR NULLIF(btrim(system_lang_keys.yue), '') IS NULL;

INSERT INTO public.system_lang_key_translations
    (lang_key_id, language_code, translation, source_kind, review_status)
SELECT keys.id, copy.language_code, copy.translation, 'manual', 'approved'
FROM public.system_lang_keys keys
-- Legacy ch/yue fields remain intact; they are not normalized language codes.
CROSS JOIN LATERAL (VALUES ('fi', keys.fi), ('en', keys.en))
    AS copy(language_code, translation)
WHERE keys.lang_key IN ('view_field_settings', 'view_article')
ON CONFLICT (lang_key_id, language_code) DO UPDATE
SET translation = EXCLUDED.translation
WHERE NULLIF(btrim(system_lang_key_translations.translation), '') IS NULL;
-- column_supported_views.seed.sql
-- Includes reviewed public feature metadata in a fresh installation.
-- Mirrors the corresponding incremental migration without importing runtime data.
-- Keeps clean installs and upgraded databases on the same feature contract.

INSERT INTO public.system_db_tables (
    table_name,
    description,
    cached_oid,
    folder_id,
    schema_name,
    fk_display_column,
    filterbar_visible_by_default,
    is_removable,
    display_name,
    sql_dump_policy,
    default_view_id
)
SELECT
    'system_column_supported_views',
    'Read-only filterable matrix of registered columns and supported views',
    classes.oid::INTEGER,
    (
        SELECT metadata.folder_id
        FROM public.system_db_tables AS metadata
        WHERE metadata.table_name = 'system_table_views'
          AND COALESCE(NULLIF(metadata.schema_name, ''), 'public') = 'public'
        LIMIT 1
    ),
    'public',
    'column_name',
    TRUE,
    FALSE,
    'Column Supported Views',
    'none',
    (
        SELECT id
        FROM public.system_table_views
        WHERE view_key = 'table'
        LIMIT 1
    )
FROM pg_class AS classes
JOIN pg_namespace AS schemas
  ON schemas.oid = classes.relnamespace
 AND schemas.nspname = 'public'
WHERE classes.relname = 'system_column_supported_views'
  AND classes.relkind = 'v'
  AND NOT EXISTS (
      SELECT 1
      FROM public.system_db_tables AS existing
      WHERE existing.table_name = 'system_column_supported_views'
        AND COALESCE(NULLIF(existing.schema_name, ''), 'public') = 'public'
  );

UPDATE public.system_db_tables AS target
SET description = 'Read-only filterable matrix of registered columns and supported views',
    cached_oid = classes.oid::INTEGER,
    folder_id = COALESCE(target.folder_id, (
        SELECT metadata.folder_id
        FROM public.system_db_tables AS metadata
        WHERE metadata.table_name = 'system_table_views'
          AND COALESCE(NULLIF(metadata.schema_name, ''), 'public') = 'public'
        LIMIT 1
    )),
    schema_name = 'public',
    fk_display_column = 'column_name',
    filterbar_visible_by_default = TRUE,
    is_removable = FALSE,
    display_name = 'Column Supported Views',
    sql_dump_policy = 'none',
    default_view_id = COALESCE(target.default_view_id, (
        SELECT id
        FROM public.system_table_views
        WHERE view_key = 'table'
        LIMIT 1
    )),
    updated = now()
FROM pg_class AS classes
JOIN pg_namespace AS schemas
  ON schemas.oid = classes.relnamespace
 AND schemas.nspname = 'public'
WHERE target.table_name = 'system_column_supported_views'
  AND COALESCE(NULLIF(target.schema_name, ''), 'public') = 'public'
  AND classes.relname = 'system_column_supported_views'
  AND classes.relkind = 'v';

DO $$
DECLARE
    matrix_table_uid INTEGER;
BEGIN
    SELECT table_uid
    INTO matrix_table_uid
    FROM public.system_db_tables
    WHERE table_name = 'system_column_supported_views'
      AND COALESCE(NULLIF(schema_name, ''), 'public') = 'public'
    LIMIT 1;

    IF matrix_table_uid IS NULL THEN
        RAISE EXCEPTION 'column support matrix registration failed';
    END IF;

    INSERT INTO public.system_column_details (
        table_uid,
        column_name,
        data_type,
        co_number,
        editable_in_ui,
        is_multilingual,
        created,
        updated
    )
    SELECT
        matrix_table_uid,
        columns.column_name,
        columns.data_type,
        columns.ordinal_position,
        FALSE,
        FALSE,
        now(),
        now()
    FROM information_schema.columns AS columns
    WHERE columns.table_schema = 'public'
      AND columns.table_name = 'system_column_supported_views'
      AND NOT EXISTS (
          SELECT 1
          FROM public.system_column_details AS existing
          WHERE existing.table_uid = matrix_table_uid
            AND existing.column_name = columns.column_name
      )
    ORDER BY columns.ordinal_position;

    UPDATE public.system_column_details
    SET editable_in_ui = FALSE,
        is_multilingual = FALSE,
        hide_everywhere = FALSE,
        hide_in_filter_panel = FALSE,
        client_delivery_mode = 'include',
        updated = now()
    WHERE table_uid = matrix_table_uid;
END $$;

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'readeronly') THEN
        GRANT SELECT ON TABLE public.system_column_supported_views TO readeronly;
    END IF;
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'admin_user') THEN
        GRANT SELECT ON TABLE public.system_column_supported_views TO admin_user;
    END IF;
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'basic_user') THEN
        GRANT SELECT ON TABLE public.system_column_supported_views TO basic_user;
    END IF;
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'guest_user') THEN
        GRANT SELECT ON TABLE public.system_column_supported_views TO guest_user;
    END IF;
END $$;

INSERT INTO public.system_group_table_func_rights (
    user_group_id,
    function_id,
    target_schema_name,
    creation_spec,
    target_table_uid
)
SELECT
    groups.id,
    functions.id,
    'public',
    'Filterest DB 9.7.3 administrator column support matrix read access',
    matrix.table_uid
FROM public.system_user_groups AS groups
JOIN public.system_functions AS functions
  ON functions.name IN (
      'dtt_1_row_read.GetResultsHandlerWrapper',
      'dtt_1_row_read.GetRowCountHandlerWrapper',
      'dtt_1_row_read.GetFilterOptionsHandler',
      'dtt_3_table_read.GetTableViewHandlerWrapper',
      'dtt_2_column_crud.GetTableColumnsHandler'
  )
JOIN public.system_db_tables AS matrix
  ON matrix.table_name = 'system_column_supported_views'
 AND COALESCE(NULLIF(matrix.schema_name, ''), 'public') = 'public'
WHERE groups.name = 'admins'
  AND NOT EXISTS (
      SELECT 1
      FROM public.system_group_table_func_rights AS existing
      WHERE existing.user_group_id = groups.id
        AND existing.function_id = functions.id
        AND existing.target_table_uid = matrix.table_uid
        AND COALESCE(NULLIF(existing.target_schema_name, ''), 'public') = 'public'
  );

WITH authored_keys(lang_key, fi, en, ch, yue, creation_spec) AS (
    VALUES
        ('system_column_supported_views', 'Sarakkeiden tuetut näkymät', 'Column Supported Views', '列支持的视图', '欄位支援的檢視', 'Dataset title for the read-only column-to-view support matrix.'),
        ('view_key', 'Näkymäavain', 'View key', '视图键', '檢視鍵', 'Stable registered view identifier in the support matrix.'),
        ('view_status', 'Näkymän tila', 'View status', '视图状态', '檢視狀態', 'Registered view lifecycle status in the support matrix.'),
        ('is_supported', 'Tuettu näkymässä', 'Supported in view', '在视图中受支持', '喺檢視中支援', 'Effective column support flag in the support matrix.'),
        ('support_state', 'Tuen tila', 'Support state', '支持状态', '支援狀態', 'Deterministic reason behind the effective support flag.'),
        ('is_filterable', 'Suodatettavissa', 'Filterable', '可筛选', '可篩選', 'Whether the column is available to the ordinary filter panel.'),
        ('supported', 'Tuettu', 'Supported', '受支持', '支援', 'Support-matrix state for a client-visible column.'),
        ('server_only', 'Vain palvelimella', 'Server only', '仅限服务器', '只限伺服器', 'Support-matrix state for data intentionally withheld from client projections.'),
        ('hidden_everywhere', 'Piilotettu kaikkialla', 'Hidden everywhere', '全局隐藏', '全域隱藏', 'Support-matrix state for globally hidden presentation metadata.'),
        ('hidden_on_card', 'Piilotettu korteissa', 'Hidden on cards', '在卡片中隐藏', '喺卡片中隱藏', 'Support-matrix state for columns hidden by the card default.')
)
INSERT INTO public.system_lang_keys (lang_key, fi, en, ch, yue, creation_spec)
SELECT lang_key, fi, en, ch, yue, creation_spec
FROM authored_keys
ON CONFLICT (lang_key) DO UPDATE
SET fi = EXCLUDED.fi,
    en = EXCLUDED.en,
    ch = EXCLUDED.ch,
    yue = EXCLUDED.yue,
    creation_spec = EXCLUDED.creation_spec,
    updated = now();

WITH selected_keys AS (
    SELECT id, lang_key, fi, en, ch, yue
    FROM public.system_lang_keys
    WHERE lang_key IN (
        'system_column_supported_views',
        'view_key',
        'view_status',
        'is_supported',
        'support_state',
        'is_filterable',
        'supported',
        'server_only',
        'hidden_everywhere',
        'hidden_on_card'
    )
), authored_translations AS (
    SELECT selected.id AS lang_key_id,
           translations.language_code,
           translations.translation,
           translations.review_status
    FROM selected_keys AS selected
    CROSS JOIN LATERAL (
        VALUES
            ('fi', selected.fi, 'approved'),
            ('en', selected.en, 'approved'),
            ('zh-CN', selected.ch, 'needs_review'),
            ('zh-TW', selected.yue, 'needs_review'),
            ('zh-HK', selected.yue, 'needs_review')
    ) AS translations(language_code, translation, review_status)
)
INSERT INTO public.system_lang_key_translations (
    lang_key_id, language_code, translation, source_kind, review_status
)
SELECT lang_key_id, language_code, translation, 'manual', review_status
FROM authored_translations
ON CONFLICT (lang_key_id, language_code) DO UPDATE
SET translation = EXCLUDED.translation,
    review_status = EXCLUDED.review_status,
    source_kind = EXCLUDED.source_kind,
    updated = now();

INSERT INTO public.system_lang_key_sources (
    lang_key_id, source_type, source_high, source_low, usage_explanation, last_seen
)
SELECT keys.id,
       'migration',
       'server_tools/migrations/20260906000002_add_column_view_support_matrix.sql',
       '',
       'Column-to-supported-view matrix dataset and field labels.',
       CURRENT_DATE
FROM public.system_lang_keys AS keys
WHERE keys.lang_key IN (
    'system_column_supported_views',
    'view_key',
    'view_status',
    'is_supported',
    'support_state',
    'is_filterable',
    'supported',
    'server_only',
    'hidden_everywhere',
    'hidden_on_card'
)
ON CONFLICT (lang_key_id, source_type, source_high) DO UPDATE
SET source_low = EXCLUDED.source_low,
    usage_explanation = EXCLUDED.usage_explanation,
    last_seen = CURRENT_DATE;
-- media_library.lang_keys.sql
-- Includes reviewed public feature metadata in a fresh installation.
-- Mirrors the corresponding incremental migration without importing runtime data.
-- Keeps clean installs and upgraded databases on the same feature contract.


WITH authored_keys(lang_key, fi, en, creation_spec) AS (
    VALUES
    ('media_library_choose', 'Käytä olemassa olevaa kuvaa', 'Use an existing image', 'Existing-image reuse: choose.'),
    ('media_library_close', 'Sulje kuvalista', 'Close image list', 'Existing-image reuse: close.'),
    ('media_library_clear', 'Poista valinta', 'Clear selection', 'Existing-image reuse: clear.'),
    ('media_library_next', 'Lisää kuvia', 'More images', 'Existing-image reuse: next.'),
    ('media_library_loading', 'Ladataan kuvia…', 'Loading images…', 'Existing-image reuse: loading.'),
    ('media_library_scope', 'Valitse saman aineiston kuva. Kuva ja sen nykyiset kuvatekstit liitetään, kun tallennat rivin.', 'Choose an image from this dataset. Its current captions are copied when you save the row.', 'Existing-image reuse: scope.'),
    ('media_library_unavailable', 'Kuvaa ei voi käyttää uudelleen näillä oikeuksilla.', 'This image cannot be reused with these permissions.', 'Existing-image reuse: unavailable.'),
    ('media_library_empty', 'Uudelleenkäytettäviä kuvia ei löytynyt.', 'No reusable images were found.', 'Existing-image reuse: empty.'),
    ('media_library_selected', 'Valittu kuva', 'Selected image', 'Existing-image reuse: selected.')
)
INSERT INTO public.system_lang_keys (lang_key, fi, en, creation_spec)
SELECT lang_key, fi, en, creation_spec FROM authored_keys
ON CONFLICT (lang_key) DO UPDATE
SET fi = CASE WHEN NULLIF(btrim(system_lang_keys.fi), '') IS NULL THEN EXCLUDED.fi ELSE system_lang_keys.fi END,
    en = CASE WHEN NULLIF(btrim(system_lang_keys.en), '') IS NULL THEN EXCLUDED.en ELSE system_lang_keys.en END,
    creation_spec = CASE WHEN NULLIF(btrim(system_lang_keys.creation_spec), '') IS NULL THEN EXCLUDED.creation_spec ELSE system_lang_keys.creation_spec END,
    updated = now()
WHERE NULLIF(btrim(system_lang_keys.fi), '') IS NULL
   OR NULLIF(btrim(system_lang_keys.en), '') IS NULL
   OR NULLIF(btrim(system_lang_keys.creation_spec), '') IS NULL;

INSERT INTO public.system_lang_key_translations
    (lang_key_id, language_code, translation, source_kind, review_status)
SELECT keys.id, copy.language_code, copy.translation, 'manual', 'approved'
FROM public.system_lang_keys keys
CROSS JOIN LATERAL (VALUES ('fi', keys.fi), ('en', keys.en)) AS copy(language_code, translation)
WHERE keys.lang_key IN ('media_library_choose', 'media_library_close', 'media_library_clear', 'media_library_next', 'media_library_loading', 'media_library_scope', 'media_library_unavailable', 'media_library_empty', 'media_library_selected')
ON CONFLICT (lang_key_id, language_code) DO UPDATE
SET translation = EXCLUDED.translation, source_kind = EXCLUDED.source_kind,
    review_status = EXCLUDED.review_status, updated = now()
WHERE NULLIF(btrim(system_lang_key_translations.translation), '') IS NULL;

INSERT INTO public.system_lang_key_sources
    (lang_key_id, source_type, source_high, source_low, usage_explanation, last_seen)
SELECT id, 'code', 'frontend/reusable_components/media_library_picker/media_library_picker.js',
       '', creation_spec, CURRENT_DATE
FROM public.system_lang_keys
WHERE lang_key IN ('media_library_choose', 'media_library_close', 'media_library_clear', 'media_library_next', 'media_library_loading', 'media_library_scope', 'media_library_unavailable', 'media_library_empty', 'media_library_selected')
ON CONFLICT (lang_key_id, source_type, source_high) DO UPDATE SET last_seen = CURRENT_DATE;
-- Supplies reviewed web-image picker copy for existing and fresh installations.
-- Connects the picker URL, clipboard help and original-page link to the language catalog.
-- Preserves nonempty site-authored copy while seeding missing Finnish and English text.
-- Shared by the incremental migration and the independent public bootstrap.

WITH authored_keys(lang_key, fi, en, creation_spec) AS (
    VALUES
        ('image_source_picker_help', 'Liitä Unsplash-, Pexels- tai Pixabay-kuvasivun osoite. Kuva ja sen lähdetieto tallennetaan vain tälle uudelle riville.', 'Paste an Unsplash, Pexels, or Pixabay photo-page URL. The image and its credit will be saved only with this new row.', 'Web-image picker URL, clipboard action, or preview feedback.'),
        ('image_source_url', 'Kuvasivun osoite', 'Image page URL', 'Web-image picker URL, clipboard action, or preview feedback.'),
        ('see_original_page', 'Katso alkuperäinen sivu', 'See original page', 'Web-image picker URL, clipboard action, or preview feedback.'),
        ('paste_and_preview', 'Liitä ja esikatsele', 'Paste & preview', 'Web-image picker URL, clipboard action, or preview feedback.'),
        ('image_clipboard_help', 'Voit liittää osoitteen suoraan kenttään. Selain voi pyytää erillisen Liitä-vahvistuksen, kun käytät painiketta.', 'You can paste the URL directly into the field. Your browser may ask for a separate Paste confirmation when using the button.', 'Web-image picker URL, clipboard action, or preview feedback.'),
        ('image_clipboard_unavailable', 'Leikepöytää ei voitu lukea. Liitä kuvasivun osoite kenttään ja valitse Esikatsele.', 'The clipboard could not be read. Paste the photo-page URL into the field and choose Preview.', 'Web-image picker URL, clipboard action, or preview feedback.'),
        ('image_clipboard_empty', 'Leikepöydällä ei ole osoitetta. Kopioi kuvasivun osoite tai kirjoita se kenttään.', 'The clipboard is empty. Copy a photo-page URL or enter it in the field.', 'Web-image picker URL, clipboard action, or preview feedback.'),
        ('image_source_url_invalid', 'Anna kokonainen HTTPS-kuvasivun osoite.', 'Enter a complete HTTPS photo-page URL.', 'Web-image picker URL, clipboard action, or preview feedback.'),
        ('image_preview_failed', 'Kuvan esikatselu epäonnistui. Tarkista kuvasivun osoite ja yritä uudelleen.', 'The image preview failed. Check the photo-page URL and try again.', 'Web-image picker URL, clipboard action, or preview feedback.'),
        ('image_provider_unsupported', 'Tätä kuvapalvelua ei tueta. Käytä yllä mainittua kuvapalvelua.', 'This image provider is not supported. Use one of the providers listed above.', 'Web-image picker URL, clipboard action, or preview feedback.'),
        ('image_provider_unavailable', 'Kuvapalvelu ei ole juuri nyt käytettävissä. Voit yrittää myöhemmin uudelleen.', 'The image provider is not available right now. Please try again later.', 'Web-image picker URL, clipboard action, or preview feedback.')
)
INSERT INTO public.system_lang_keys (lang_key, fi, en, creation_spec)
SELECT lang_key, fi, en, creation_spec FROM authored_keys
ON CONFLICT (lang_key) DO UPDATE
SET fi = CASE WHEN NULLIF(btrim(system_lang_keys.fi), '') IS NULL THEN EXCLUDED.fi ELSE system_lang_keys.fi END,
    en = CASE WHEN NULLIF(btrim(system_lang_keys.en), '') IS NULL THEN EXCLUDED.en ELSE system_lang_keys.en END,
    creation_spec = CASE WHEN NULLIF(btrim(system_lang_keys.creation_spec), '') IS NULL THEN EXCLUDED.creation_spec ELSE system_lang_keys.creation_spec END,
    updated = now()
WHERE NULLIF(btrim(system_lang_keys.fi), '') IS NULL
   OR NULLIF(btrim(system_lang_keys.en), '') IS NULL
   OR NULLIF(btrim(system_lang_keys.creation_spec), '') IS NULL;

WITH selected_keys AS (
    SELECT id, fi, en FROM public.system_lang_keys
    WHERE lang_key IN (
        'image_source_picker_help',
        'image_source_url',
        'see_original_page',
        'paste_and_preview',
        'image_clipboard_help',
        'image_clipboard_unavailable',
        'image_clipboard_empty',
        'image_source_url_invalid',
        'image_preview_failed',
        'image_provider_unsupported',
        'image_provider_unavailable'
    )
)
INSERT INTO public.system_lang_key_translations (
    lang_key_id, language_code, translation, source_kind, review_status
)
SELECT keys.id, copy.language_code, copy.translation, 'manual', 'approved'
FROM selected_keys AS keys
CROSS JOIN LATERAL (VALUES ('fi', keys.fi), ('en', keys.en)) AS copy(language_code, translation)
ON CONFLICT (lang_key_id, language_code) DO UPDATE
SET translation = EXCLUDED.translation, source_kind = EXCLUDED.source_kind,
    review_status = EXCLUDED.review_status, updated = now()
WHERE NULLIF(btrim(system_lang_key_translations.translation), '') IS NULL;

INSERT INTO public.system_lang_key_sources (
    lang_key_id, source_type, source_high, source_low, usage_explanation, last_seen
)
SELECT keys.id, 'code',
       'frontend/reusable_components/image_source_picker/image_source_picker.js', '',
       keys.creation_spec, CURRENT_DATE
FROM public.system_lang_keys AS keys
WHERE keys.lang_key IN (
    'image_source_picker_help',
    'image_source_url',
    'see_original_page',
    'paste_and_preview',
    'image_clipboard_help',
    'image_clipboard_unavailable',
    'image_clipboard_empty',
    'image_source_url_invalid',
    'image_preview_failed',
    'image_provider_unsupported',
    'image_provider_unavailable'
)
ON CONFLICT (lang_key_id, source_type, source_high) DO UPDATE SET last_seen = CURRENT_DATE;
-- Seeds the notice explaining automatic text-search results without selected filters.
-- Connects the common search presentation to reviewed Finnish and English copy.
-- Preserves every existing nonempty site translation and never changes user data.
-- Shared by the public bootstrap and the corresponding additive upgrade migration.

INSERT INTO public.system_lang_keys (lang_key, fi, en, creation_spec)
VALUES (
    'search_results_without_filters',
    'Valituilla suodattimilla ei löytynyt tekstiosumia. Näytetään tulokset ilman suodattimia. Valinnat säilyvät seuraavaa hakua varten.',
    'No text matches with the selected filters. Showing results without filters. Your selections are kept for the next search.',
    'Explains that authorized text results are shown without optional filters while retaining the selected filters for the next query.'
)
ON CONFLICT (lang_key) DO UPDATE
SET fi = CASE WHEN NULLIF(btrim(system_lang_keys.fi), '') IS NULL THEN EXCLUDED.fi ELSE system_lang_keys.fi END,
    en = CASE WHEN NULLIF(btrim(system_lang_keys.en), '') IS NULL THEN EXCLUDED.en ELSE system_lang_keys.en END,
    creation_spec = CASE WHEN NULLIF(btrim(system_lang_keys.creation_spec), '') IS NULL THEN EXCLUDED.creation_spec ELSE system_lang_keys.creation_spec END,
    updated = now()
WHERE NULLIF(btrim(system_lang_keys.fi), '') IS NULL
   OR NULLIF(btrim(system_lang_keys.en), '') IS NULL
   OR NULLIF(btrim(system_lang_keys.creation_spec), '') IS NULL;

INSERT INTO public.system_lang_key_translations (
    lang_key_id, language_code, translation, source_kind, review_status
)
SELECT keys.id, copy.language_code, copy.translation, 'manual', 'approved'
FROM public.system_lang_keys AS keys
CROSS JOIN LATERAL (VALUES ('fi', keys.fi), ('en', keys.en)) AS copy(language_code, translation)
WHERE keys.lang_key = 'search_results_without_filters'
ON CONFLICT (lang_key_id, language_code) DO UPDATE
SET translation = EXCLUDED.translation, source_kind = EXCLUDED.source_kind,
    review_status = EXCLUDED.review_status, updated = now()
WHERE NULLIF(btrim(system_lang_key_translations.translation), '') IS NULL;

INSERT INTO public.system_lang_key_sources (
    lang_key_id, source_type, source_high, source_low, usage_explanation, last_seen
)
SELECT id, 'code', 'frontend/core_components/filterbar/text_search/dataset_search_executor.js',
       '', creation_spec, CURRENT_DATE
FROM public.system_lang_keys
WHERE lang_key = 'search_results_without_filters'
ON CONFLICT (lang_key_id, source_type, source_high) DO UPDATE SET last_seen = CURRENT_DATE;
-- article_editor.lang_keys.sql
-- Supplies reviewed copy for one multilingual article content field.
-- Connects existing sites and the fresh public bootstrap to the same editor labels.
-- Preserves all nonempty site-authored translations and review metadata.

WITH authored_keys(lang_key, fi, en, creation_spec) AS (
    VALUES
        ('article_edit_languages', 'Muokkaa kieliversioita', 'Edit language versions', 'One-field multilingual article editor with preserved drafts and translations.'),
        ('article_language_field', 'Kenttä', 'Field', 'One-field multilingual article editor with preserved drafts and translations.'),
        ('article_language_help', 'Muokkaa yhtä kenttää eri kielillä. Voit säätää tekstialueen korkeutta alareunasta vetämällä. Muiden kielten tekstit säilyvät.', 'Edit one field across languages. Drag the lower edge of a text area to resize it. Other languages are preserved.', 'One-field multilingual article editor with preserved drafts and translations.'),
        ('article_language_save_failed', 'Tallennus epäonnistui. Muutoksesi ovat yhä tässä; yritä uudelleen tai peru.', 'Saving failed. Your changes are still here; retry or cancel.', 'One-field multilingual article editor with preserved drafts and translations.'),
        ('article_language_load_failed', 'Kenttää ei voitu ladata. Yritä uudelleen.', 'The field could not be loaded. Try again.', 'One-field multilingual article editor with preserved drafts and translations.')
)
INSERT INTO public.system_lang_keys (lang_key, fi, en, creation_spec)
SELECT lang_key, fi, en, creation_spec FROM authored_keys
ON CONFLICT (lang_key) DO UPDATE
SET fi = CASE WHEN NULLIF(btrim(system_lang_keys.fi), '') IS NULL THEN EXCLUDED.fi ELSE system_lang_keys.fi END,
    en = CASE WHEN NULLIF(btrim(system_lang_keys.en), '') IS NULL THEN EXCLUDED.en ELSE system_lang_keys.en END,
    creation_spec = CASE WHEN NULLIF(btrim(system_lang_keys.creation_spec), '') IS NULL THEN EXCLUDED.creation_spec ELSE system_lang_keys.creation_spec END,
    updated = now()
WHERE NULLIF(btrim(system_lang_keys.fi), '') IS NULL
   OR NULLIF(btrim(system_lang_keys.en), '') IS NULL
   OR NULLIF(btrim(system_lang_keys.creation_spec), '') IS NULL;

WITH selected_keys AS (
    SELECT id, fi, en FROM public.system_lang_keys
    WHERE lang_key IN (
        'article_edit_languages',
        'article_language_field',
        'article_language_help',
        'article_language_save_failed',
        'article_language_load_failed'
    )
)
INSERT INTO public.system_lang_key_translations (
    lang_key_id, language_code, translation, source_kind, review_status
)
SELECT keys.id, copy.language_code, copy.translation, 'manual', 'approved'
FROM selected_keys AS keys
CROSS JOIN LATERAL (VALUES ('fi', keys.fi), ('en', keys.en)) AS copy(language_code, translation)
ON CONFLICT (lang_key_id, language_code) DO UPDATE
SET translation = EXCLUDED.translation, source_kind = EXCLUDED.source_kind,
    review_status = EXCLUDED.review_status, updated = now()
WHERE NULLIF(btrim(system_lang_key_translations.translation), '') IS NULL;

INSERT INTO public.system_lang_key_sources (
    lang_key_id, source_type, source_high, source_low, usage_explanation, last_seen
)
SELECT keys.id, 'code',
       'frontend/core_components/table_views/article_view/article_language_editor.js', '',
       keys.creation_spec, CURRENT_DATE
FROM public.system_lang_keys AS keys
WHERE keys.lang_key IN (
        'article_edit_languages',
        'article_language_field',
        'article_language_help',
        'article_language_save_failed',
        'article_language_load_failed'
)
ON CONFLICT (lang_key_id, source_type, source_high) DO UPDATE SET last_seen = CURRENT_DATE;
-- dataset_rights.seed.sql
-- Grants the starter groups their read and structure rights on the seeded datasets.
-- Bridges the datasets several reviewed seed fragments create with the permission
-- rows that decide who may read, filter and change each of them.
-- Exists as its own fragment because a right names the dataset it is granted on:
-- it can only be seeded once that dataset row exists, and these grants reach
-- across fragments, so they are assembled last. The foreign key restored in
-- database version 9.9.0 turns that ordering from a convention into a rule.

INSERT INTO public.system_group_table_func_rights (
  user_group_id, function_id, target_schema_name, creation_spec, target_table_uid
)
SELECT 1, functions.id, 'public', 'public fixture seed', table_uids.table_uid
FROM (VALUES (7), (8), (9), (10)) AS table_uids(table_uid)
JOIN public.system_functions functions
  ON functions.name IN (
    'dtt_crud_workflows.ModifyColumnsHandler',
    'dtt_3_table_delete.DropTableHandler'
  );

INSERT INTO public.system_group_table_func_rights (
  user_group_id, function_id, target_schema_name, creation_spec, target_table_uid
)
SELECT group_ids.user_group_id, functions.id, 'public', 'public fixture seed', table_uids.table_uid
FROM (VALUES (1), (2), (3)) AS group_ids(user_group_id)
CROSS JOIN (VALUES
  (7), (8), (9), (10),
  (56), (74), (75), (76), (77), (105),
  (300), (301), (302), (303)
) AS table_uids(table_uid)
JOIN public.system_functions functions
  ON functions.name IN (
    'dtt_1_row_read.GetResultsHandlerWrapper',
    'dtt_1_row_read.GetRowCountHandlerWrapper',
    'dtt_1_row_read.GetFilterOptionsHandler',
    'dtt_1_row_read.GetIntelligentResultsHandlerWrapper',
    'dtt_1_row_read.GetResultsVector',
    'dtt_3_table_read.GetTableViewHandlerWrapper',
    'dtt_2_column_crud.GetTableColumnsHandler',
    'dtt_1_row_read.GetDynamicChildItemsHandler'
  );
-- 20260919000009_seed_developer_workflow_metadata.sql
-- Seeds product-owned workflow vocabularies, table metadata, and interface labels.
-- Bridges the developer schema with generic dataset discovery and multilingual UI paths.
-- Exists so fresh installations work without inheriting any maintainer's ticket data.
-- VERSION_DB: 9.8.0
-- VERSION_DB_OWNER: 20260919000010_record_developer_workflow_schema_release.sql

WITH desired(
    slug, lang_key, title, description, sort_order,
    is_active, is_terminal, is_claimable
) AS (
    VALUES
        ('new', 'dev_agent_task_status_new', 'New',
         'Work exists but has not yet been claimed and is ready for the active inbox.',
         10, TRUE, FALSE, TRUE),
        ('backlog', 'dev_agent_task_status_backlog', 'Backlog',
         'Work is intentionally parked outside the immediate inbox but remains claimable.',
         15, TRUE, FALSE, TRUE),
        ('backlog_later', 'dev_agent_task_status_backlog_later', 'Backlog / Later',
         'Work belongs in backlog and is explicitly deferred for later.',
         16, TRUE, FALSE, TRUE),
        ('backlog_nice_to_have', 'dev_agent_task_status_backlog_nice_to_have', 'Backlog / Nice To Have',
         'Work belongs in backlog and is intentionally marked as optional or lower-desirability.',
         17, TRUE, FALSE, TRUE),
        ('in_progress', 'dev_agent_task_status_in_progress', 'In Progress',
         'Work is actively being handled by a human or agent.',
         20, TRUE, FALSE, FALSE),
        ('on_hold', 'dev_agent_task_status_on_hold', 'On Hold',
         'Work is paused because of a blocker, timing issue, or dependency.',
         30, TRUE, FALSE, TRUE),
        ('awaiting_human_decision', 'dev_agent_task_status_awaiting_human_decision', 'Awaiting Human Decision',
         'Work is blocked until a human makes a real decision or approval.',
         40, TRUE, FALSE, FALSE),
        ('done', 'dev_agent_task_status_done', 'Done',
         'Work has been completed and accepted as finished.',
         50, FALSE, TRUE, FALSE),
        ('rejected', 'dev_agent_task_status_rejected', 'Rejected',
         'Work will not be pursued in its current form.',
         60, FALSE, TRUE, FALSE),
        ('aborted', 'dev_agent_task_status_aborted', 'Aborted',
         'Work was started and then intentionally stopped, superseded, or merged elsewhere before completion.',
         65, FALSE, TRUE, FALSE),
        ('archived', 'dev_agent_task_status_archived', 'Archived',
         'Work is intentionally kept only for historical reference.',
         70, FALSE, TRUE, FALSE),
        ('to_be_deleted', 'dev_agent_task_status_to_be_deleted', 'To Be Deleted',
         'Work is marked for deletion or cleanup after retention checks.',
         80, FALSE, TRUE, FALSE)
)
INSERT INTO public.dev_agent_task_statuses (
    slug, lang_key, title, description, sort_order,
    is_active, is_terminal, is_claimable
)
SELECT desired.slug, desired.lang_key, desired.title, desired.description,
       desired.sort_order, desired.is_active, desired.is_terminal, desired.is_claimable
FROM desired
WHERE NOT EXISTS (
    SELECT 1 FROM public.dev_agent_task_statuses AS existing
    WHERE existing.slug = desired.slug
);

WITH desired(
    slug, lang_key, title, description, sort_order,
    is_completion_status, is_terminal
) AS (
    VALUES
        ('todo', 'dev_agent_task_todo_status_todo', 'Todo',
         'Work has not yet been verified as implemented.', 10, FALSE, FALSE),
        ('partially_done', 'dev_agent_task_todo_status_partially_done', 'Partially Done',
         'Some meaningful implementation exists, but the component is incomplete or too broad to close.',
         20, FALSE, FALSE),
        ('needs_review', 'dev_agent_task_todo_status_needs_review', 'Needs Review',
         'Implementation may exist, but the current evidence is not strong enough to mark it done.',
         30, FALSE, FALSE),
        ('not_applicable', 'dev_agent_task_todo_status_not_applicable', 'Not Applicable',
         'The component is intentionally outside the current product scope or does not fit this app model.',
         40, FALSE, TRUE),
        ('done', 'dev_agent_task_todo_status_done', 'Done',
         'Implementation exists and the todo can be treated as completed independently from the parent ticket.',
         50, TRUE, TRUE)
)
INSERT INTO public.dev_agent_task_todo_statuses (
    slug, lang_key, title, description, sort_order,
    is_completion_status, is_terminal
)
SELECT desired.slug, desired.lang_key, desired.title, desired.description,
       desired.sort_order, desired.is_completion_status, desired.is_terminal
FROM desired
WHERE NOT EXISTS (
    SELECT 1 FROM public.dev_agent_task_todo_statuses AS existing
    WHERE existing.slug = desired.slug
);

WITH desired(slug, title, description, sort_order) AS (
    VALUES
        ('frontend', 'Frontend', 'Frontend UI and JavaScript work.', 10),
        ('backend', 'Backend', 'Go backend and API work.', 20),
        ('database', 'Database', 'Schema, migrations, and query work.', 30),
        ('security', 'Security', 'Security hardening, auth, and access control.', 40),
        ('stability', 'Stability', 'Reliability, error handling, and resilience.', 50),
        ('testing', 'Testing', 'Test coverage, E2E, and test infrastructure.', 60),
        ('documentation', 'Documentation', 'Docs, comments, and knowledge capture.', 70)
)
INSERT INTO public.dev_agent_task_groups (slug, title, description, sort_order)
SELECT desired.slug, desired.title, desired.description, desired.sort_order
FROM desired
WHERE NOT EXISTS (
    SELECT 1 FROM public.dev_agent_task_groups AS existing
    WHERE existing.slug = desired.slug
);

-- Add the final references to an older installation without rejecting legacy
-- rows. Clean installations validate each constraint immediately; an older
-- installation with an orphan keeps its row and receives a NOT VALID guard for
-- all new writes until that historical inconsistency is reviewed separately.
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'chk_dev_agent_tasks_issue_type'
          AND conrelid = 'public.dev_agent_tasks'::regclass
    ) THEN
        ALTER TABLE public.dev_agent_tasks
            ADD CONSTRAINT chk_dev_agent_tasks_issue_type
            CHECK (issue_type IN ('task', 'incident', 'bug', 'epic')) NOT VALID;
    END IF;
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'dev_agent_tasks_parent_id_fkey'
          AND conrelid = 'public.dev_agent_tasks'::regclass
    ) THEN
        ALTER TABLE public.dev_agent_tasks
            ADD CONSTRAINT dev_agent_tasks_parent_id_fkey
            FOREIGN KEY (parent_id) REFERENCES public.dev_agent_tasks(id)
            ON DELETE SET NULL NOT VALID;
    END IF;
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'fk_dev_agent_tasks_queue_id'
          AND conrelid = 'public.dev_agent_tasks'::regclass
    ) THEN
        ALTER TABLE public.dev_agent_tasks
            ADD CONSTRAINT fk_dev_agent_tasks_queue_id
            FOREIGN KEY (queue_id) REFERENCES public.dev_agent_task_queues(id)
            ON DELETE SET NULL NOT VALID;
    END IF;
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'fk_dev_agent_tasks_status'
          AND conrelid = 'public.dev_agent_tasks'::regclass
    ) THEN
        ALTER TABLE public.dev_agent_tasks
            ADD CONSTRAINT fk_dev_agent_tasks_status
            FOREIGN KEY (status) REFERENCES public.dev_agent_task_statuses(slug)
            ON UPDATE CASCADE NOT VALID;
    END IF;
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'fk_dev_agent_task_todos_status'
          AND conrelid = 'public.dev_agent_task_todos'::regclass
    ) THEN
        ALTER TABLE public.dev_agent_task_todos
            ADD CONSTRAINT fk_dev_agent_task_todos_status
            FOREIGN KEY (status) REFERENCES public.dev_agent_task_todo_statuses(slug)
            ON UPDATE CASCADE NOT VALID;
    END IF;
END $$;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM public.dev_agent_tasks
        WHERE issue_type NOT IN ('task', 'incident', 'bug', 'epic')
    ) THEN
        ALTER TABLE public.dev_agent_tasks VALIDATE CONSTRAINT chk_dev_agent_tasks_issue_type;
    END IF;
    IF NOT EXISTS (
        SELECT 1 FROM public.dev_agent_tasks AS child
        WHERE child.parent_id IS NOT NULL
          AND NOT EXISTS (SELECT 1 FROM public.dev_agent_tasks AS parent WHERE parent.id = child.parent_id)
    ) THEN
        ALTER TABLE public.dev_agent_tasks VALIDATE CONSTRAINT dev_agent_tasks_parent_id_fkey;
    END IF;
    IF NOT EXISTS (
        SELECT 1 FROM public.dev_agent_tasks AS tasks
        WHERE tasks.queue_id IS NOT NULL
          AND NOT EXISTS (SELECT 1 FROM public.dev_agent_task_queues AS queues WHERE queues.id = tasks.queue_id)
    ) THEN
        ALTER TABLE public.dev_agent_tasks VALIDATE CONSTRAINT fk_dev_agent_tasks_queue_id;
    END IF;
    IF NOT EXISTS (
        SELECT 1 FROM public.dev_agent_tasks AS tasks
        WHERE NOT EXISTS (SELECT 1 FROM public.dev_agent_task_statuses AS statuses WHERE statuses.slug = tasks.status)
    ) THEN
        ALTER TABLE public.dev_agent_tasks VALIDATE CONSTRAINT fk_dev_agent_tasks_status;
    END IF;
    IF NOT EXISTS (
        SELECT 1 FROM public.dev_agent_task_todos AS todos
        WHERE NOT EXISTS (SELECT 1 FROM public.dev_agent_task_todo_statuses AS statuses WHERE statuses.slug = todos.status)
    ) THEN
        ALTER TABLE public.dev_agent_task_todos VALIDATE CONSTRAINT fk_dev_agent_task_todos_status;
    END IF;
END $$;

WITH desired(
    table_name, display_name, description, fk_display_column,
    filterbar_visible, sql_dump_policy, icon_key
) AS (
    VALUES
        ('dev_agent_tasks', 'Agent Tasks', 'Database-backed development tickets', 'title', TRUE, 'schema_only', 'task'),
        ('dev_agent_task_statuses', 'Agent Task Statuses', 'Workflow status registry for development tickets', 'title', FALSE, 'all', NULL),
        ('dev_agent_task_todo_statuses', 'Agent Task Todo Statuses', 'Status registry for structured ticket todos', 'title', FALSE, 'all', NULL),
        ('dev_agent_task_queues', 'Agent Task Queues', 'Optional queue registry for development tickets', 'title', FALSE, 'all', NULL),
        ('dev_agent_task_groups', 'Agent Task Groups', 'Reusable classification groups for development tickets', 'title', FALSE, 'all', NULL),
        ('dev_agent_task_group_relations', 'Agent Task Group Relations', 'Links between development tickets and task groups', 'id', FALSE, 'schema_only', NULL),
        ('dev_agent_task_runs', 'Agent Task Runs', 'Local worker execution history for development tickets', 'run_id', FALSE, 'schema_only', NULL),
        ('dev_agent_task_todos', 'Agent Task Todos', 'Structured checklist rows for development tickets', 'todo_text', TRUE, 'schema_only', NULL),
        ('dev_agent_tasks_assets', 'Agent Task Assets', 'Images and attachments linked to development tickets', 'filename', FALSE, 'schema_only', NULL),
        ('dev_agent_worklines', 'Agent Worklines', 'Stable development workline identities', 'title', TRUE, 'schema_only', NULL),
        ('dev_agent_workline_reports', 'Agent Workline Reports', 'Immutable reports for development worklines', 'title', TRUE, 'schema_only', NULL),
        ('dev_agent_workline_tasks', 'Agent Workline Tasks', 'Optional links between worklines and tickets', 'id', TRUE, 'schema_only', NULL),
        ('dev_agent_handover_reports', 'Agent Handover Reports', 'Canonical handover manifests', 'title', TRUE, 'schema_only', NULL),
        ('dev_agent_handover_report_items', 'Agent Handover Report Items', 'Ordered report references in a handover', 'id', TRUE, 'schema_only', NULL),
        ('dev_agent_release_goals', 'Agent Release Goals', 'Versioned release decisions for worklines', 'title', TRUE, 'schema_only', NULL),
        ('dev_agent_release_goal_contracts', 'Agent Release Goal Contracts', 'Per-workline completion rules for a release goal', 'id', TRUE, 'schema_only', NULL)
)
INSERT INTO public.system_db_tables (
    table_name, description, cached_oid, schema_name, fk_display_column,
    filterbar_visible_by_default, is_removable, display_name,
    sql_dump_policy, icon_key
)
SELECT desired.table_name, desired.description, classes.oid::INTEGER, 'public',
       desired.fk_display_column, desired.filterbar_visible, FALSE,
       desired.display_name, desired.sql_dump_policy, desired.icon_key
FROM desired
JOIN pg_class AS classes ON classes.relname = desired.table_name
JOIN pg_namespace AS schemas
  ON schemas.oid = classes.relnamespace AND schemas.nspname = 'public'
WHERE NOT EXISTS (
    SELECT 1 FROM public.system_db_tables AS existing
    WHERE existing.table_name = desired.table_name
      AND COALESCE(NULLIF(existing.schema_name, ''), 'public') = 'public'
);

UPDATE public.system_db_tables AS metadata
SET cached_oid = classes.oid::INTEGER,
    updated = now()
FROM pg_class AS classes
JOIN pg_namespace AS schemas
  ON schemas.oid = classes.relnamespace AND schemas.nspname = 'public'
WHERE metadata.table_name = classes.relname
  AND metadata.table_name LIKE 'dev_agent_%'
  AND COALESCE(NULLIF(metadata.schema_name, ''), 'public') = 'public'
  AND metadata.cached_oid IS DISTINCT FROM classes.oid::INTEGER;

DO $$
DECLARE
    table_record RECORD;
    registered_table_uid INTEGER;
BEGIN
    FOR table_record IN
        SELECT table_name
        FROM public.system_db_tables
        WHERE table_name IN (
            'dev_agent_tasks',
            'dev_agent_task_statuses',
            'dev_agent_task_todo_statuses',
            'dev_agent_task_queues',
            'dev_agent_task_groups',
            'dev_agent_task_group_relations',
            'dev_agent_task_runs',
            'dev_agent_task_todos',
            'dev_agent_tasks_assets',
            'dev_agent_worklines',
            'dev_agent_workline_reports',
            'dev_agent_workline_tasks',
            'dev_agent_handover_reports',
            'dev_agent_handover_report_items',
            'dev_agent_release_goals',
            'dev_agent_release_goal_contracts'
        )
          AND COALESCE(NULLIF(schema_name, ''), 'public') = 'public'
    LOOP
        SELECT table_uid INTO registered_table_uid
        FROM public.system_db_tables
        WHERE table_name = table_record.table_name
          AND COALESCE(NULLIF(schema_name, ''), 'public') = 'public'
        LIMIT 1;

        INSERT INTO public.system_column_details (
            table_uid, column_name, data_type, co_number, created, updated
        )
        SELECT registered_table_uid, columns.column_name, columns.data_type,
               columns.ordinal_position, now(), now()
        FROM information_schema.columns AS columns
        WHERE columns.table_schema = 'public'
          AND columns.table_name = table_record.table_name
          AND NOT EXISTS (
              SELECT 1 FROM public.system_column_details AS existing
              WHERE existing.table_uid = registered_table_uid
                AND existing.column_name = columns.column_name
          )
        ORDER BY columns.ordinal_position;
    END LOOP;
END $$;

-- Reports, handovers, and release contracts are changed only through their
-- dedicated APIs; the generic table editor remains read-only for them.
UPDATE public.system_column_details AS details
SET editable_in_ui = FALSE,
    updated = now()
FROM public.system_db_tables AS tables
WHERE tables.table_uid = details.table_uid
  AND tables.table_name IN (
      'dev_agent_task_runs',
      'dev_agent_worklines',
      'dev_agent_workline_reports',
      'dev_agent_workline_tasks',
      'dev_agent_handover_reports',
      'dev_agent_handover_report_items',
      'dev_agent_release_goals',
      'dev_agent_release_goal_contracts'
  );

WITH authored(lang_key, fi, en, creation_spec) AS (
    VALUES
        ('dev_agent_tasks', 'Agentin tehtävät', 'Agent tasks', 'Database-tree label for development tickets.'),
        ('dev_agent_task_statuses', 'Agentin tehtävien tilat', 'Agent task statuses', 'Database-tree label for ticket statuses.'),
        ('dev_agent_task_todo_statuses', 'Agentin tehtävälistan tilat', 'Agent task todo statuses', 'Database-tree label for ticket todo statuses.'),
        ('dev_agent_task_queues', 'Agentin tehtäväjonot', 'Agent task queues', 'Database-tree label for ticket queues.'),
        ('dev_agent_task_groups', 'Agentin tehtäväryhmät', 'Agent task groups', 'Database-tree label for ticket groups.'),
        ('dev_agent_task_group_relations', 'Agentin tehtäväryhmien suhteet', 'Agent task group relations', 'Database-tree label for ticket group links.'),
        ('dev_agent_task_runs', 'Agentin tehtävien suoritukset', 'Agent task runs', 'Database-tree label for ticket run history.'),
        ('dev_agent_task_todos', 'Agentin tehtävän muistilista', 'Agent task todos', 'Database-tree label for structured ticket todos.'),
        ('dev_agent_tasks_assets', 'Agentin tehtävien liitteet', 'Agent task assets', 'Database-tree label for ticket assets.'),
        ('dev_agent_worklines', 'Agenttien työlinjat', 'Agent worklines', 'Database-tree label for stable development worklines.'),
        ('dev_agent_workline_reports', 'Agenttien työlinjaraportit', 'Agent workline reports', 'Database-tree label for workline reports.'),
        ('dev_agent_workline_tasks', 'Agenttien työlinjojen tiketit', 'Agent workline tasks', 'Database-tree label for workline ticket links.'),
        ('dev_agent_handover_reports', 'Agenttien handover-raportit', 'Agent handover reports', 'Database-tree label for handover reports.'),
        ('dev_agent_handover_report_items', 'Agenttien handover-raporttien kohdat', 'Agent handover report items', 'Database-tree label for handover items.'),
        ('dev_agent_release_goals', 'Agenttien julkaisutavoitteet', 'Agent release goals', 'Database-tree label for release goals.'),
        ('dev_agent_release_goal_contracts', 'Agenttien julkaisutavoitteiden ehdot', 'Agent release goal contracts', 'Database-tree label for release-goal contracts.'),
        ('workline_observatory', 'Työlinjojen tilannekuva', 'Workline observatory', 'Navigation label for the workline observatory.'),
        ('dev_agent_task_status_new', 'Uusi', 'New', 'Development-ticket workflow status.'),
        ('dev_agent_task_status_backlog', 'Backlog', 'Backlog', 'Development-ticket workflow status.'),
        ('dev_agent_task_status_backlog_later', 'Backlog / myöhemmin', 'Backlog / Later', 'Development-ticket workflow status.'),
        ('dev_agent_task_status_backlog_nice_to_have', 'Backlog / kiva jos ehtii', 'Backlog / Nice To Have', 'Development-ticket workflow status.'),
        ('dev_agent_task_status_in_progress', 'Työn alla', 'In Progress', 'Development-ticket workflow status.'),
        ('dev_agent_task_status_on_hold', 'Tauolla', 'On Hold', 'Development-ticket workflow status.'),
        ('dev_agent_task_status_awaiting_human_decision', 'Odottaa ihmisen päätöstä', 'Awaiting Human Decision', 'Development-ticket workflow status.'),
        ('dev_agent_task_status_done', 'Valmis', 'Done', 'Development-ticket workflow status.'),
        ('dev_agent_task_status_rejected', 'Hylätty', 'Rejected', 'Development-ticket workflow status.'),
        ('dev_agent_task_status_aborted', 'Keskeytetty', 'Aborted', 'Development-ticket workflow status.'),
        ('dev_agent_task_status_archived', 'Arkistoitu', 'Archived', 'Development-ticket workflow status.'),
        ('dev_agent_task_status_to_be_deleted', 'Poistettava', 'To Be Deleted', 'Development-ticket workflow status.'),
        ('dev_agent_task_todo_status_todo', 'Tekemättä', 'Todo', 'Development-ticket todo status.'),
        ('dev_agent_task_todo_status_partially_done', 'Osittain tehty', 'Partially Done', 'Development-ticket todo status.'),
        ('dev_agent_task_todo_status_needs_review', 'Tarkistettava', 'Needs Review', 'Development-ticket todo status.'),
        ('dev_agent_task_todo_status_not_applicable', 'Ei sovellu', 'Not Applicable', 'Development-ticket todo status.'),
        ('dev_agent_task_todo_status_done', 'Valmis', 'Done', 'Development-ticket todo status.')
)
INSERT INTO public.system_lang_keys (lang_key, fi, en, creation_spec)
SELECT authored.lang_key, authored.fi, authored.en, authored.creation_spec
FROM authored
WHERE NOT EXISTS (
    SELECT 1 FROM public.system_lang_keys AS existing
    WHERE existing.lang_key = authored.lang_key
);

WITH selected AS (
    SELECT id, fi, en
    FROM public.system_lang_keys
    WHERE lang_key LIKE 'dev_agent_%' OR lang_key = 'workline_observatory'
), authored AS (
    SELECT selected.id AS lang_key_id,
           translations.language_code,
           translations.translation
    FROM selected
    CROSS JOIN LATERAL (
        VALUES ('fi', selected.fi), ('en', selected.en)
    ) AS translations(language_code, translation)
    WHERE translations.translation IS NOT NULL
)
INSERT INTO public.system_lang_key_translations (
    lang_key_id, language_code, translation, source_kind, review_status
)
SELECT authored.lang_key_id, authored.language_code, authored.translation,
       'manual', 'approved'
FROM authored
JOIN public.system_languages AS languages
  ON languages.language_code = authored.language_code
WHERE NOT EXISTS (
    SELECT 1 FROM public.system_lang_key_translations AS existing
    WHERE existing.lang_key_id = authored.lang_key_id
      AND existing.language_code = authored.language_code
);

INSERT INTO public.system_lang_key_sources (
    lang_key_id, source_type, source_high, source_low,
    usage_explanation, last_seen
)
SELECT keys.id, 'schema', 'developer_workflow', keys.lang_key,
       'Developer ticket and workline database interface.', CURRENT_DATE
FROM public.system_lang_keys AS keys
WHERE (keys.lang_key LIKE 'dev_agent_%' OR keys.lang_key = 'workline_observatory')
  AND NOT EXISTS (
      SELECT 1 FROM public.system_lang_key_sources AS existing
      WHERE existing.lang_key_id = keys.id
        AND existing.source_type = 'schema'
        AND existing.source_high = 'developer_workflow'
  );

DO $$
DECLARE
    table_name TEXT;
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'readeronly') THEN
        FOREACH table_name IN ARRAY ARRAY[
            'dev_agent_tasks', 'dev_agent_task_statuses',
            'dev_agent_task_todo_statuses', 'dev_agent_task_queues',
            'dev_agent_task_groups', 'dev_agent_task_group_relations',
            'dev_agent_task_runs', 'dev_agent_task_todos',
            'dev_agent_tasks_assets', 'dev_agent_worklines',
            'dev_agent_workline_reports', 'dev_agent_workline_tasks',
            'dev_agent_handover_reports', 'dev_agent_handover_report_items',
            'dev_agent_release_goals', 'dev_agent_release_goal_contracts'
        ]
        LOOP
            EXECUTE format('GRANT SELECT ON TABLE public.%I TO readeronly', table_name);
        END LOOP;
    END IF;
END $$;
-- row_actor_metadata.seed.sql
-- Gives the creator and owner columns this release adds to the development tables the
-- metadata an upgrade gives them: hidden on cards and in the filter panel, never
-- insertable or editable, with their own language keys.
-- Bridges the schema completion source, which adds the columns before any seed, and the
-- development metadata seed, which then describes every physical column generically.
-- Exists because a new installation must equal an upgraded one: on upgrade the data step
-- 000004 creates these rows itself. The six creator columns older than 9.10.0 keep the
-- row the development seed gives them, as they do on upgrade.
UPDATE public.system_column_details AS details
   SET card_element = 'hidden',
       insertable = FALSE,
       editable_in_ui = FALSE,
       hide_in_filter_panel = TRUE,
       show_value_on_card = TRUE,
       lang_key = details.column_name,
       creation_spec = CASE details.column_name WHEN 'created_by' THEN 'WL58 row creator' ELSE 'WL58 row owner' END,
       updated = now()
  FROM public.system_db_tables AS registry
 WHERE registry.table_uid = details.table_uid
   AND ((details.column_name = 'owner_id' AND registry.table_name IN (
            'dev_agent_task_statuses', 'dev_agent_task_todo_statuses', 'dev_agent_task_queues',
            'dev_agent_task_groups', 'dev_agent_tasks', 'dev_agent_task_todos', 'dev_agent_worklines',
            'dev_agent_workline_reports', 'dev_agent_handover_reports', 'dev_agent_release_goals',
            'dev_agent_release_goal_contracts'))
     OR (details.column_name = 'created_by' AND registry.table_name IN (
            'dev_agent_task_statuses', 'dev_agent_task_todo_statuses', 'dev_agent_task_queues',
            'dev_agent_task_groups', 'dev_agent_tasks')));
-- 20260919000005_seed_dataset_form_dimension_language_keys.sql
-- Adds the interface copy for the dataset dimensions both dataset forms now offer.
-- Bridges the shared folder, reading-rights, picture, deletion-protection and
-- foreign-key controls with the installation's own language keys.
-- Exists so those controls read from language keys instead of hardcoded copy.
-- Finnish and English are served from the columns of system_lang_keys, so the
-- authored copy is written there first and mirrored into the normalized table.
-- VERSION_DB: 9.7.16
-- VERSION_DB_OWNER: 20260918000001_record_site_assistant_release.sql

WITH authored_keys(lang_key, fi, en, creation_spec) AS (
    VALUES
        ('dataset_folder_unavailable', 'Kansioita ei voitu lukea.', 'The folders could not be read.',
         'Dataset dimensions: the navigation folders could not be read.'),
        ('dataset_folder_save_failed', 'Kansion tallennus epäonnistui.', 'The folder could not be saved.',
         'Dataset dimensions: moving the dataset to another folder failed.'),
        ('dataset_folder_move_anyway', 'Siirrä silti', 'Move anyway',
         'Dataset dimensions: confirms a folder move the server asked about.'),
        ('dataset_permissions_loading', 'Luetaan lukuoikeuksia…', 'Reading the rights…',
         'Dataset dimensions: status while the dataset reading rights are being read.'),
        ('dataset_permissions_unavailable', 'Lukuoikeuksia ei voitu lukea.', 'The rights could not be read.',
         'Dataset dimensions: the dataset reading rights could not be read.'),
        ('dataset_permissions_save_failed', 'Lukuoikeuksien tallennus epäonnistui.', 'The rights could not be saved.',
         'Dataset dimensions: saving the dataset reading rights failed.'),
        ('dataset_images_unavailable', 'Kuva-asetusta ei voitu lukea.', 'The picture setting could not be read.',
         'Dataset dimensions: the picture-attachment setting could not be read.'),
        ('dataset_images_save_failed', 'Kuva-asetuksen tallennus epäonnistui.', 'The picture setting could not be saved.',
         'Dataset dimensions: saving the picture-attachment setting failed.'),
        ('dataset_deletion_protection_unavailable', 'Poistosuojausta ei voitu lukea.',
         'The deletion protection could not be read.',
         'Dataset dimensions: the deletion protection could not be read.'),
        ('dataset_foreign_keys_title', 'Linkit toisiin aineistoihin', 'Links to other datasets',
         'Dataset dimensions: heading of the links to other datasets.'),
        ('dataset_foreign_keys_none', 'Tällä aineistolla ei ole vielä linkkejä.', 'This dataset has no links yet.',
         'Dataset dimensions: the dataset has no links to other datasets yet.'),
        ('dataset_foreign_keys_unavailable', 'Linkkejä ei voitu lukea.', 'The links could not be read.',
         'Dataset dimensions: the links to other datasets could not be read.'),
        ('dataset_foreign_key_save_failed', 'Linkin lisääminen epäonnistui.', 'The link could not be added.',
         'Dataset dimensions: adding a link to another dataset failed.'),
        ('manage_table_settings_need_attention',
         'Sarakkeet tallennettiin. Yksi aineiston asetus jäi kesken – katso lomakkeen viesti.',
         'The columns were saved. One dataset setting still needs attention — see the message in the form.',
         'Dataset dimensions: the columns saved, but one dataset setting did not.')
)
INSERT INTO public.system_lang_keys (lang_key, fi, en, creation_spec)
SELECT lang_key, fi, en, creation_spec
FROM authored_keys
ON CONFLICT (lang_key) DO UPDATE
SET fi = EXCLUDED.fi,
    en = EXCLUDED.en,
    creation_spec = EXCLUDED.creation_spec,
    updated = now();

WITH selected_keys AS (
    SELECT id, fi, en
    FROM public.system_lang_keys
    WHERE creation_spec LIKE 'Dataset dimensions:%'
), authored_translations AS (
    SELECT selected.id AS lang_key_id, translations.language_code, translations.translation
    FROM selected_keys AS selected
    CROSS JOIN LATERAL (
        VALUES ('fi', selected.fi), ('en', selected.en)
    ) AS translations(language_code, translation)
    WHERE translations.translation IS NOT NULL
)
INSERT INTO public.system_lang_key_translations (
    lang_key_id, language_code, translation, source_kind, review_status
)
SELECT lang_key_id, language_code, translation, 'manual', 'approved'
FROM authored_translations
ON CONFLICT (lang_key_id, language_code) DO UPDATE
SET translation = EXCLUDED.translation,
    review_status = EXCLUDED.review_status,
    source_kind = EXCLUDED.source_kind,
    updated = now();
-- 20260922000001_seed_failure_notice_and_dataset_form_language_keys.sql
-- Seeds interface copy that until now existed only as frontend fallback text.
-- Bridges the failed-request notices of the global fetch monitor and the dataset
-- form (its column table and folder hint) with the language keys of the installation.
-- Exists because the notices were hardcoded Finnish, two column headings had no
-- runtime row, and the folder hint still held wording made from the name of its key.
-- A nonempty translation is never overwritten; only that exact unreviewed
-- wording gives way. Running the file again changes nothing. The public
-- bootstrap runs this same file, so a new installation receives the same rows.
-- Finnish and English are served from the columns of system_lang_keys and are
-- mirrored into the normalized table as reviewed copy. Chinese (ch) and
-- Cantonese (yue) fill only their own columns, as the earlier seeds do: they
-- are not a review of the zh-CN, zh-TW or zh-HK locales.
-- VERSION_DB: 9.8.1
-- VERSION_DB_OWNER: 20260921000002_record_public_table_creation_release.sql

-- 1. Wording generated from the name of a key before its copy was written was
--    never reviewed. Where a site still holds exactly that wording, it counts
--    as missing copy: it is withdrawn here and filled in step 2 like any empty
--    value. Any other text, a reviewed translation included, stays as it is.
WITH superseded_placeholders(lang_key, fi, en) AS (
    VALUES
        ('table_folder_hint', 'Taulukon kansion vihje', 'Table folder hint')
), withdrawn_translations AS (
    DELETE FROM public.system_lang_key_translations AS stored
    USING public.system_lang_keys AS keys, superseded_placeholders AS superseded
    WHERE keys.id = stored.lang_key_id
      AND keys.lang_key = superseded.lang_key
      AND ((stored.language_code = 'fi' AND stored.translation = superseded.fi)
        OR (stored.language_code = 'en' AND stored.translation = superseded.en))
    RETURNING stored.lang_key_id
)
UPDATE public.system_lang_keys AS keys
SET fi = CASE WHEN keys.fi = superseded.fi THEN NULL ELSE keys.fi END,
    en = CASE WHEN keys.en = superseded.en THEN NULL ELSE keys.en END,
    updated = now()
FROM superseded_placeholders AS superseded
WHERE keys.lang_key = superseded.lang_key
  AND (keys.fi = superseded.fi OR keys.en = superseded.en);

-- 2. Add the missing keys, fill only empty columns, and mirror the served
--    Finnish and English into the normalized table where a row is missing.
WITH authored_keys(lang_key, fi, en, ch, yue, creation_spec) AS (
    VALUES
        ('server_error_notice',
         'Palvelussa tapahtui virhe. Yritä hetken kuluttua uudelleen.',
         'The service ran into an error. Please try again in a moment.',
         '服务出现错误。请稍后再试。',
         '服務出咗錯。請稍後再試。',
         'Failed-request notice: the service answered with a server error (5xx). The status code follows in parentheses.'),
        ('network_error_notice',
         'Palveluun ei saatu yhteyttä. Tarkista verkkoyhteys ja yritä uudelleen.',
         'The service could not be reached. Check your connection and try again.',
         '无法连接到服务。请检查网络连接后重试。',
         '連唔到服務。請檢查網絡連線再試。',
         'Failed-request notice: the request never reached the service, for example because the connection was lost.'),
        ('dataset_column_type_parameters',
         'Pituus / tarkkuus',
         'Length / precision',
         '长度 / 精度',
         '長度 / 精度',
         'Dataset form: heading of the column table''s length or precision column.'),
        ('actions',
         'Toiminnot',
         'Actions',
         '操作',
         '操作',
         'Heading of a column holding row or item actions, for example in the dataset form''s column table.'),
        ('table_folder_hint',
         'Valitse olemassa oleva kansio tai luo uusi. Oletuskansio on database / other_tables.',
         'Choose an existing folder or create one. The default folder is database / other_tables.',
         '选择现有文件夹或创建新文件夹。默认文件夹为 database / other_tables。',
         '選擇現有資料夾或建立新資料夾。預設資料夾係 database / other_tables。',
         'Dataset form: hint under the folder selector of a new dataset.')
), written_keys AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, ch, yue, creation_spec)
    SELECT lang_key, fi, en, ch, yue, creation_spec
    FROM authored_keys
    ON CONFLICT (lang_key) DO UPDATE
    SET fi = CASE WHEN NULLIF(btrim(existing.fi), '') IS NULL THEN EXCLUDED.fi ELSE existing.fi END,
        en = CASE WHEN NULLIF(btrim(existing.en), '') IS NULL THEN EXCLUDED.en ELSE existing.en END,
        ch = CASE WHEN NULLIF(btrim(existing.ch), '') IS NULL THEN EXCLUDED.ch ELSE existing.ch END,
        yue = CASE WHEN NULLIF(btrim(existing.yue), '') IS NULL THEN EXCLUDED.yue ELSE existing.yue END,
        creation_spec = CASE WHEN NULLIF(btrim(existing.creation_spec), '') IS NULL
                             THEN EXCLUDED.creation_spec ELSE existing.creation_spec END,
        updated = now()
    WHERE NULLIF(btrim(existing.fi), '') IS NULL
       OR NULLIF(btrim(existing.en), '') IS NULL
       OR NULLIF(btrim(existing.ch), '') IS NULL
       OR NULLIF(btrim(existing.yue), '') IS NULL
       OR NULLIF(btrim(existing.creation_spec), '') IS NULL
    RETURNING existing.id, existing.lang_key, existing.fi, existing.en
), served_keys AS (
    -- One statement does not read its own writes, so the keys as they read
    -- after it are the rows written above plus the rest of the authored keys.
    SELECT id, fi, en FROM written_keys
    UNION ALL
    SELECT keys.id, keys.fi, keys.en
    FROM public.system_lang_keys AS keys
    JOIN authored_keys USING (lang_key)
    WHERE keys.lang_key NOT IN (SELECT lang_key FROM written_keys)
)
INSERT INTO public.system_lang_key_translations (
    lang_key_id, language_code, translation, source_kind, review_status
)
SELECT served.id, copy.language_code, copy.translation, 'manual', 'approved'
FROM served_keys AS served
CROSS JOIN LATERAL (VALUES ('fi', served.fi), ('en', served.en)) AS copy(language_code, translation)
JOIN public.system_languages AS languages ON languages.language_code = copy.language_code
WHERE NULLIF(btrim(copy.translation), '') IS NOT NULL
ON CONFLICT (lang_key_id, language_code) DO NOTHING;
-- 20260922000004_seed_request_notice_and_interface_language_keys.sql
-- Seeds the failed-request notices the API pipeline shows for 4xx, 429 and 503.
-- Bridges the notices of request_failure_notice.js with the language keys of the
-- installation, beside server_error_notice and network_error_notice (20260922000001).
-- Exists because the rate-limit notice was Finnish only, the maintenance notice
-- chose between hardcoded Finnish and English, and other refusals showed the
-- route name and the raw server text.
-- A nonempty translation is never overwritten. Running the file again changes
-- nothing. The public bootstrap runs this same file, so a new installation
-- receives the same rows. The other interface copy of this release follows in
-- 20260922000005.
-- Finnish and English are served from the columns of system_lang_keys and are
-- mirrored into the normalized table as reviewed copy. Chinese (ch) and
-- Cantonese (yue) fill only their own columns, as the earlier seeds do: they
-- are not a review of the zh-CN, zh-TW or zh-HK locales.
-- VERSION_DB: 9.8.1
-- VERSION_DB_OWNER: 20260921000002_record_public_table_creation_release.sql

-- Add the missing keys, fill only empty columns, and mirror the served
-- Finnish and English into the normalized table where a row is missing.
WITH authored_keys(lang_key, fi, en, ch, yue, creation_spec) AS (
    VALUES
        ('request_failed_notice',
         'Pyyntöä ei voitu suorittaa.',
         'The request could not be completed.',
         '无法完成请求。',
         '完成唔到呢個請求。',
         'Failed-request notice: the service refused or could not complete the request (4xx). The status code follows in parentheses.'),
        ('rate_limit_notice',
         'Pyyntöjä tuli liian monta. Odota hetki ja yritä uudelleen.',
         'Too many requests. Wait a moment and try again.',
         '请求过多。请稍等片刻后重试。',
         '請求太多。請等一陣再試。',
         'Failed-request notice: the service refused the request because too many were sent in a short time (429).'),
        ('service_unavailable_notice',
         'Palvelu on hetkellisesti huoltotilassa. Yritä pian uudelleen.',
         'The service is temporarily under maintenance. Please retry shortly.',
         '服务正在临时维护。请稍后重试。',
         '服務暫時維護緊。請稍後再試。',
         'Failed-request notice: the service is temporarily unavailable, for example during maintenance or an update (503).')
), written_keys AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, ch, yue, creation_spec)
    SELECT lang_key, fi, en, ch, yue, creation_spec
    FROM authored_keys
    ON CONFLICT (lang_key) DO UPDATE
    SET fi = CASE WHEN NULLIF(btrim(existing.fi), '') IS NULL THEN EXCLUDED.fi ELSE existing.fi END,
        en = CASE WHEN NULLIF(btrim(existing.en), '') IS NULL THEN EXCLUDED.en ELSE existing.en END,
        ch = CASE WHEN NULLIF(btrim(existing.ch), '') IS NULL THEN EXCLUDED.ch ELSE existing.ch END,
        yue = CASE WHEN NULLIF(btrim(existing.yue), '') IS NULL THEN EXCLUDED.yue ELSE existing.yue END,
        creation_spec = CASE WHEN NULLIF(btrim(existing.creation_spec), '') IS NULL
                             THEN EXCLUDED.creation_spec ELSE existing.creation_spec END,
        updated = now()
    WHERE NULLIF(btrim(existing.fi), '') IS NULL
       OR NULLIF(btrim(existing.en), '') IS NULL
       OR NULLIF(btrim(existing.ch), '') IS NULL
       OR NULLIF(btrim(existing.yue), '') IS NULL
       OR NULLIF(btrim(existing.creation_spec), '') IS NULL
    RETURNING existing.id, existing.lang_key, existing.fi, existing.en
), served_keys AS (
    -- One statement does not read its own writes, so the keys as they read
    -- after it are the rows written above plus the rest of the authored keys.
    SELECT id, fi, en FROM written_keys
    UNION ALL
    SELECT keys.id, keys.fi, keys.en
    FROM public.system_lang_keys AS keys
    JOIN authored_keys USING (lang_key)
    WHERE keys.lang_key NOT IN (SELECT lang_key FROM written_keys)
)
INSERT INTO public.system_lang_key_translations (
    lang_key_id, language_code, translation, source_kind, review_status
)
SELECT served.id, copy.language_code, copy.translation, 'manual', 'approved'
FROM served_keys AS served
CROSS JOIN LATERAL (VALUES ('fi', served.fi), ('en', served.en)) AS copy(language_code, translation)
JOIN public.system_languages AS languages ON languages.language_code = copy.language_code
WHERE NULLIF(btrim(copy.translation), '') IS NOT NULL
ON CONFLICT (lang_key_id, language_code) DO NOTHING;
-- 20260922000005_seed_interface_language_keys_of_9_8_1.sql
-- Seeds the interface copy the other 9.8.1 changes added as frontend fallback text.
-- Bridges the dataset form, the shared confirm and input dialogs and the other
-- screens changed in this release with the language keys of the installation.
-- Exists so every label, hint and question reads in the languages of the site
-- from its own translations, and so copy an earlier seed or a generated
-- placeholder wrote gives way to its reviewed successor.
-- A nonempty translation is never overwritten; only the exact superseded wording
-- listed in step 1 gives way. Running the file again changes nothing. The public
-- bootstrap runs this same file, so a new installation receives the same rows.
-- Finnish and English are served from the columns of system_lang_keys and are
-- mirrored into the normalized table as reviewed copy. Chinese (ch) and
-- Cantonese (yue) fill only their own columns, as the earlier seeds do: they
-- are not a review of the zh-CN, zh-TW or zh-HK locales. Placeholders such as
-- {folder}, {dataset}, $count and $table_name are filled by the page and stay
-- literal in every language.
-- VERSION_DB: 9.8.1
-- VERSION_DB_OWNER: 20260921000002_record_public_table_creation_release.sql

-- 1. Wording that is withdrawn where a site still holds exactly it: copy an
--    earlier seed wrote before it was rewritten, and wording generated from
--    the name of a key. It then counts as missing copy and is filled in step 2
--    like any empty value. Any other text, a reviewed translation included,
--    stays as it is. NULL matches nothing.
WITH superseded_copy(lang_key, fi, en, ch, yue) AS (
    VALUES
        -- Seeded by 20260922000001, before new datasets defaulted to the folder of the current project.
        ('table_folder_hint', 'Valitse olemassa oleva kansio tai luo uusi. Oletuskansio on database / other_tables.', 'Choose an existing folder or create one. The default folder is database / other_tables.', '选择现有文件夹或创建新文件夹。默认文件夹为 database / other_tables。', '選擇現有資料夾或建立新資料夾。預設資料夾係 database / other_tables。'),
        -- Generated from the name of the key and its machine translation, never reviewed.
        ('confirm_save_permissions', 'Vahvista tallennusoikeudet', 'Confirm save permissions', NULL, NULL)
), withdrawn_translations AS (
    DELETE FROM public.system_lang_key_translations AS stored
    USING public.system_lang_keys AS keys, superseded_copy AS superseded
    WHERE keys.id = stored.lang_key_id
      AND keys.lang_key = superseded.lang_key
      AND ((stored.language_code = 'fi' AND stored.translation = superseded.fi)
        OR (stored.language_code = 'en' AND stored.translation = superseded.en))
    RETURNING stored.lang_key_id
)
UPDATE public.system_lang_keys AS keys
SET fi = CASE WHEN keys.fi = superseded.fi THEN NULL ELSE keys.fi END,
    en = CASE WHEN keys.en = superseded.en THEN NULL ELSE keys.en END,
    ch = CASE WHEN keys.ch = superseded.ch THEN NULL ELSE keys.ch END,
    yue = CASE WHEN keys.yue = superseded.yue THEN NULL ELSE keys.yue END,
    updated = now()
FROM superseded_copy AS superseded
WHERE keys.lang_key = superseded.lang_key
  AND (keys.fi = superseded.fi OR keys.en = superseded.en
    OR keys.ch = superseded.ch OR keys.yue = superseded.yue);

-- 2. Add the missing keys, fill only empty columns, and mirror the served
--    Finnish and English into the normalized table where a row is missing.
WITH authored_keys(lang_key, fi, en, ch, yue, creation_spec) AS (
    VALUES
        -- Dataset form: folder of a new dataset (dataset_form_translation_fallbacks.js).
        ('table_folder_hint',
         'Uusi aineisto tallennetaan oletuksena nykyisen projektin kansioon, jolloin se näkyy sivuston navigaatiossa. Jos projektia ei ole valittu, oletus on database / other_tables. Muiden kansioiden aineistot eivät näy navigaatiossa.',
         'By default a new dataset goes into the current project''s folder, where it appears in the site navigation. Without a current project the default is database / other_tables. Datasets in other folders do not appear in the navigation.',
         '新数据集默认放入当前项目的文件夹，并显示在网站导航中。如果没有当前项目，默认文件夹为 database / other_tables。其他文件夹中的数据集不会显示在导航中。',
         '新資料集預設會放入目前項目嘅資料夾，並會喺網站導覽顯示。如果冇目前項目，預設資料夾係 database / other_tables。其他資料夾入面嘅資料集唔會喺導覽顯示。',
         'Dataset form: hint under the folder selector of a new dataset.'),
        ('dataset_folder_for_new_dataset',
         'Valitse kansio uudelle taululle',
         'Choose a folder for the new dataset',
         '为新数据集选择文件夹',
         '為新資料集選擇資料夾',
         'Dataset form: label of the folder choice of a new dataset, where a new folder can also be created.'),
        ('dataset_folder_option_current_project',
         '{folder} (nykyinen projekti)',
         '{folder} (current project)',
         '{folder}（当前项目）',
         '{folder}（目前項目）',
         'Dataset form: folder option that is the folder of the current project. {folder} is the folder name.'),
        ('dataset_new_folder_open',
         'Uusi kansio…',
         'New folder…',
         '新建文件夹…',
         '新增資料夾…',
         'Dataset form: button that opens the fields for creating a new folder.'),
        ('dataset_new_folder_cancel',
         'Älä luo uutta kansiota',
         'Don''t create a new folder',
         '不新建文件夹',
         '唔新增資料夾',
         'Dataset form: button that closes the new-folder fields without creating a folder.'),
        ('dataset_new_folder_parent',
         'Uuden kansion yläkansio',
         'Parent folder of the new folder',
         '新文件夹的上级文件夹',
         '新資料夾嘅上層資料夾',
         'Dataset form: label of the parent-folder selector of a new folder.'),
        ('dataset_new_folder_name_required',
         'Anna uudelle kansiolle nimi tai valitse, ettei uutta kansiota luoda.',
         'Name the new folder, or choose not to create one.',
         '请为新文件夹命名，或选择不新建文件夹。',
         '請為新資料夾命名，或者揀唔新增資料夾。',
         'Dataset form: validation message when the new-folder fields are open but the name is empty.'),
        ('dataset_select_target',
         'Valitse aineisto',
         'Choose a dataset',
         '选择数据集',
         '選擇資料集',
         'Dataset form: placeholder of the selector that chooses the dataset a foreign key refers to.'),
        ('dataset_created_in_folder',
         'Aineisto {dataset} luotiin kansioon {folder}.',
         'Dataset {dataset} was created in the folder {folder}.',
         '数据集 {dataset} 已创建在文件夹 {folder} 中。',
         '資料集 {dataset} 已經建立喺資料夾 {folder}。',
         'Dataset form: success notice after creation. {dataset} and {folder} are the dataset and folder names.'),
        ('dataset_created_outside_navigation',
         'Se ei näy sivuston navigaatiossa, koska navigaatio näyttää vain nykyisen projektin kansiossa suoraan olevat aineistot. Voit siirtää sen aineiston hallinnasta.',
         'It will not appear in the site navigation, which lists only the datasets directly in the current project''s folder. You can move it in the dataset''s Manage table dialog.',
         '它不会显示在网站导航中，因为导航只列出直接位于当前项目文件夹中的数据集。您可以在数据集的管理窗口中移动它。',
         '佢唔會喺網站導覽顯示，因為導覽只會列出直接喺目前項目資料夾入面嘅資料集。你可以喺資料集嘅管理視窗移動佢。',
         'Dataset form: note after creation when the new dataset is outside the folder the site navigation lists.'),
        ('dataset_open',
         'Avaa aineisto',
         'Open dataset',
         '打开数据集',
         '開啟資料集',
         'Dataset form: button in the creation notice that opens the new dataset.'),
        -- Shared confirm and input dialogs (confirm_prompt_translation_fallbacks.js).
        ('confirm',
         'Vahvista',
         'Confirm',
         '确认',
         '確認',
         'Confirm dialog: default confirming button.'),
        ('continue',
         'Jatka',
         'Continue',
         '继续',
         '繼續',
         'Input dialog: button that continues with the entered value, as in the current-password prompt.'),
        ('confirm_current_password_message',
         'Vahvista muutos antamalla nykyinen salasanasi.',
         'Enter your current password to confirm this change.',
         '请输入当前密码以确认此更改。',
         '請輸入而家嘅密碼確認呢個更改。',
         'User profile: prompt asking for the current password before an account change.'),
        ('confirm_delete_folder',
         'Poistetaanko tämä kansio? Vain tyhjän kansion voi poistaa.',
         'Delete this folder? Only empty folders can be deleted.',
         '要删除此文件夹吗？只能删除空文件夹。',
         '要刪除呢個資料夾嗎？只可以刪除空資料夾。',
         'Navigation tree: question before deleting a folder.'),
        ('tree_move_project_title',
         'Siirretäänkö toiseen projektiin?',
         'Move to another project?',
         '移动到另一个项目？',
         '移去另一個項目？',
         'Navigation tree: title of the question before moving an item to another project.'),
        ('tree_move_folder_to_project',
         'Siirretäänkö tämä kansio toiseen projektiin? Kaikki kansion taulut siirtyvät sen mukana.',
         'Move this folder to another project? All tables inside it move with it.',
         '要将此文件夹移动到另一个项目吗？其中的所有表都会一起移动。',
         '要將呢個資料夾移去另一個項目嗎？入面所有表都會一齊移動。',
         'Navigation tree: question before moving a folder to another project.'),
        ('tree_move_table_to_project',
         'Siirretäänkö tämä taulu toiseen projektiin? Taulun projekti vaihtuu.',
         'Move this table to another project? This changes which project includes the table.',
         '要将此表移动到另一个项目吗？这会改变包含该表的项目。',
         '要將呢個表移去另一個項目嗎？咁會改變包含呢個表嘅項目。',
         'Navigation tree: question before moving a table to another project.'),
        ('tree_move_tab_visibility_title',
         'Muutetaanko välilehtien näkyvyyttä?',
         'Change tab visibility?',
         '更改标签页可见性？',
         '更改分頁可見性？',
         'Navigation tree: title of the question before a move that changes the main tabs of a project.'),
        ('tree_move_table_to_root',
         'Siirretäänkö tämä taulu projektin juureen? Se näkyy projektin päävälilehdissä.',
         'Move this table to the project root? It will appear in the project''s main tabs.',
         '要将此表移动到项目根目录吗？它将显示在项目的主标签页中。',
         '要將呢個表移去項目根目錄嗎？佢會喺項目嘅主分頁度顯示。',
         'Navigation tree: question before moving a table to the root of its project.'),
        ('tree_move_table_to_subfolder',
         'Siirretäänkö tämä taulu alikansioon? Se pysyy projektissa, mutta poistuu projektin päävälilehdistä.',
         'Move this table into a subfolder? It stays in the project but leaves the project''s main tabs.',
         '要将此表移动到子文件夹吗？它仍在项目中，但会从项目的主标签页中移除。',
         '要將呢個表移入子資料夾嗎？佢仍然喺項目入面，但會喺項目嘅主分頁度消失。',
         'Navigation tree: question before moving a table into a subfolder of its project.'),
        ('tree_move_confirm',
         'Siirrä',
         'Move',
         '移动',
         '移動',
         'Navigation tree: confirming button of a move question.'),
        ('confirm_delete_rows',
         'Poistetaanko $count riviä?',
         'Delete $count rows?',
         '要删除 $count 行吗？',
         '要刪除 $count 行嗎？',
         'Admin tools: question before deleting rows. $count is the number of rows.'),
        ('confirm_archive_unknown_storage_roots',
         'Arkistoidaanko kaikki tuntemattomat tallennustilan juurikansiot storage_deleted-kansioon?',
         'Archive all unknown storage root folders into the storage_deleted folder?',
         '要将所有未知的存储根文件夹归档到 storage_deleted 文件夹吗？',
         '要將所有未知嘅儲存根資料夾封存去 storage_deleted 資料夾嗎？',
         'Admin tools: question before archiving unknown storage root folders.'),
        ('confirm_purge_archived_storage_roots',
         'Poistetaanko pysyvästi kaikki arkistoidut storage_deleted-juurikansiot, joilla ei enää ole käytössä olevaa aineistoa?',
         'Permanently delete all archived storage_deleted root folders that no longer have a live dataset?',
         '要永久删除所有不再对应在用数据集的已归档 storage_deleted 根文件夹吗？',
         '要永久刪除所有已經冇對應在用資料集嘅已封存 storage_deleted 根資料夾嗎？',
         'Admin tools: question before permanently deleting archived storage root folders.'),
        ('confirm_save_child_tab_config',
         'Tallennetaanko muutokset ennen taulun vaihtoa?',
         'Save changes before switching tables?',
         '切换表之前保存更改吗？',
         '切換表之前要唔要儲存變更？',
         'Admin tools: question before switching tables with unsaved child-tab settings.'),
        ('confirm_save_child_tab_config_on_exit',
         'Tallennetaanko muutokset ennen muokkauksen lopettamista?',
         'Save changes before you stop editing?',
         '停止编辑前保存更改吗？',
         '停止編輯之前要唔要儲存變更？',
         'Admin tools: question before leaving the child-tab settings with unsaved changes.'),
        ('confirm_save_card_visibility',
         'Tallennetaanko muutokset ennen taulun vaihtoa?',
         'Save changes before switching tables?',
         '切换表之前保存更改吗？',
         '切換表之前要唔要儲存變更？',
         'Admin tools: question before switching tables with unsaved card visibility settings.'),
        ('confirm_delete_foreign_key',
         'Poistetaanko valittu viiteavain?',
         'Delete the selected foreign key?',
         '要删除所选外键吗？',
         '要刪除所選外鍵嗎？',
         'Admin tools: question before deleting a foreign key.'),
        ('confirm_fix_all_issues',
         'Korjataanko kaikki korjattavissa olevat ongelmat? Tätä ei voi perua.',
         'Fix all fixable issues? This cannot be undone.',
         '要修复所有可修复的问题吗？此操作无法撤销。',
         '要修復所有可以修復嘅問題嗎？呢個操作無法撤銷。',
         'Admin tools: question before fixing every fixable database consistency issue.'),
        ('asset_linking_remove_images_confirm',
         'Poistetaanko taulun "$table_name" kuvaliitokset pysyvästi? Alla näkyvä kuvataulu ja KAIKKI ladatut kuvat poistetaan.',
         'Permanently remove image assets for "$table_name"? The image table below and ALL uploaded images are deleted.',
         '要永久移除“$table_name”的图片资源吗？下方的图片表和所有已上传的图片都会被删除。',
         '要永久移除「$table_name」嘅圖片資源嗎？下面嘅圖片表同所有已上載嘅圖片都會被刪除。',
         'Admin tools: question before removing the image assets of a table. $table_name is the table.'),
        ('asset_linking_remove_attachments_confirm',
         'Poistetaanko taulun "$table_name" liitekytkentä pysyvästi? Alla näkyvä jaettu liitetaulu poistetaan, jos mikään muu liiteprofiili ei enää käytä sitä.',
         'Permanently remove attachment linking for "$table_name"? The shared asset table below is deleted if no other asset profile still uses it.',
         '要永久移除“$table_name”的附件关联吗？如果没有其他资源配置仍在使用，下方的共享资源表将被删除。',
         '要永久移除「$table_name」嘅附件關聯嗎？如果冇其他資源設定仲用緊，下面嘅共用資源表會被刪除。',
         'Admin tools: question before removing the attachment linking of a table. $table_name is the table.'),
        ('confirm_delete_image',
         'Poistetaanko tämä kuva?',
         'Delete this image?',
         '要删除此图片吗？',
         '要刪除呢張圖片嗎？',
         'Article view: question before deleting an image.'),
        ('confirm_delete_attachment',
         'Poistetaanko tämä liite?',
         'Delete this attachment?',
         '要删除此附件吗？',
         '要刪除呢個附件嗎？',
         'Article view: question before deleting an attachment.'),
        -- Dataset chat: the two coding-agent modes and their availability (table_chat_coding_agent_copy.js). Keys an earlier seed wrote in Finnish and English only keep that description and gain Chinese and Cantonese.
        ('coding_agent_mode_code_workspace',
         'Koodityötila (Codex)',
         'Code workspace (Codex)',
         '代码工作区 (Codex)',
         '程式碼工作區 (Codex)',
         'Dataset chat: name of the mode that edits the code of this machine, in the selector, the waiting message and the answer footer.'),
        ('coding_agent_mode_site_assistant',
         'Sivustoavustaja (Codex)',
         'Site assistant (Codex)',
         '站点助手 (Codex)',
         '網站助手 (Codex)',
         'Dataset chat: name of the API-only site assistant mode, in the selector, the waiting message and the answer footer.'),
        ('coding_agent_code_workspace_started',
         'Koodityötila aloitti työn.',
         'Code workspace started working.',
         '代码工作区已开始工作。',
         '程式碼工作區開始咗工作。',
         'Dataset chat: first waiting message of the code workspace.'),
        ('coding_agent_code_workspace_context',
         'Codex lukee keskustelua ja tämän koneen koodia.',
         'Codex is reading the chat and this machine''s code.',
         'Codex 正在阅读对话和本机代码。',
         'Codex 睇緊對話同呢部機嘅程式碼。',
         'Dataset chat: code workspace waiting message about reading the chat and the code.'),
        ('coding_agent_code_workspace_scope',
         'Koodityötila voi muokata tämän koneen koodia, ajaa testejä ja käynnistää kehityspalvelimen uudelleen.',
         'Code workspace may edit this machine''s code, run tests and restart the development server.',
         '代码工作区可以编辑本机代码、运行测试并重启开发服务器。',
         '程式碼工作區可以改呢部機嘅程式碼、行測試同重新啟動開發伺服器。',
         'Dataset chat: code workspace waiting message about what it may change.'),
        ('coding_agent_code_workspace_working',
         'Koodityötila työskentelee edelleen.',
         'Code workspace is still working.',
         '代码工作区仍在工作。',
         '程式碼工作區仲做緊。',
         'Dataset chat: continuing waiting message of the code workspace.'),
        ('coding_agent_code_workspace_duration',
         'Pitkä koodityö voi kestää enintään 40 minuuttia. Palvelimen uudelleenkäynnistys ei keskeytä sitä.',
         'Long code work may take up to 40 minutes. A server restart does not interrupt it.',
         '较长的代码工作最多可能需要 40 分钟。重启服务器不会中断它。',
         '長嘅程式碼工作最多可能要 40 分鐘。重新啟動伺服器唔會打斷佢。',
         'Dataset chat: duration guidance for the code workspace.'),
        ('coding_agent_not_running',
         'Koodausagentin ajuri ei ole käynnissä. Käynnistä se kehityskoneella komennolla ./ctl agent start.',
         'The coding agent runner is not running. On the development machine, start it with ./ctl agent start.',
         '编码代理运行器未运行。请在开发机器上用 ./ctl agent start 启动它。',
         '編碼代理執行器冇行緊。喺開發機用 ./ctl agent start 啟動佢。',
         'Dataset chat: the coding agent runner is not running on the development machine.'),
        ('coding_agent_sign_in_required',
         'Codex ei ole kirjautunut tällä koneella. Kirjaudu komennolla codex login ja tarkista ./ctl agent check.',
         'Codex is not signed in on this machine. Sign in with codex login, then run ./ctl agent check.',
         'Codex 尚未在本机登录。请用 codex login 登录，然后运行 ./ctl agent check。',
         'Codex 未喺呢部機登入。用 codex login 登入，再行 ./ctl agent check。',
         'Dataset chat: Codex is not signed in on the development machine.'),
        ('coding_agent_answered_by',
         'Vastasi',
         'Answered by',
         '回答者',
         '回答者',
         'Dataset chat: prefix of the answer footer naming the mode that answered.'),
        ('site_assistant_started',
         'Sivustoavustaja aloitti työn.',
         'Site assistant started working.',
         '站点助手已开始工作。',
         '網站助手開始咗工作。',
         'Dataset chat: first waiting message for the API-only site assistant.'),
        ('site_assistant_context',
         'Sivustoavustaja lukee keskustelua ja sivuston kontekstia.',
         'Site assistant is reading the chat and site context.',
         '站点助手正在阅读对话和站点上下文。',
         '網站助手睇緊對話同網站內容。',
         'Dataset chat: site assistant waiting message about reading context.'),
        ('site_assistant_scope',
         'Sivustoavustaja voi tarkistaa sivustoa ja valmistella API-muutoksia hyväksyttäväksesi.',
         'Site assistant may inspect the site and prepare API changes for your approval.',
         '站点助手可以检查站点并准备 API 更改供您批准。',
         '網站助手可以檢查網站同準備 API 更改俾你批准。',
         'Dataset chat: site assistant waiting message about its approved API boundary.'),
        ('site_assistant_working',
         'Sivustoavustaja työskentelee edelleen.',
         'Site assistant is still working.',
         '站点助手仍在工作。',
         '網站助手仲做緊。',
         'Dataset chat: continuing waiting message for the site assistant.'),
        ('site_assistant_duration',
         'Pitkä sivustoavustajan työ voi kestää enintään 40 minuuttia.',
         'Long site-assistant jobs may take up to 40 minutes.',
         '较长的站点助手工作最多可能需要 40 分钟。',
         '長嘅網站助手工作最多可能要 40 分鐘。',
         'Dataset chat: duration guidance for the site assistant.'),
        ('coding_agent_service_label',
         'Tekoälypalvelu',
         'AI service',
         'AI 服务',
         'AI 服務',
         'Dataset chat: label of the AI service selector.'),
        ('coding_agent_service_api',
         'API-tekoäly',
         'API AI',
         'API AI',
         'API AI',
         'Dataset chat: AI service option that answers from dataset reads.'),
        ('coding_agent_checking',
         'Tarkistetaan saatavuutta…',
         'Checking availability…',
         '正在检查可用性…',
         '檢查緊可唔可以用…',
         'Dataset chat: status while assistant availability is being read.'),
        ('coding_agent_not_ready',
         'Koodausagentti ei ole valmis. Ylläpitäjän on viimeisteltävä sen käyttöönotto.',
         'Coding agent is not ready. An administrator must finish its setup.',
         '编码代理尚未就绪。管理员必须完成设置。',
         '編碼代理未準備好。管理員要完成設定。',
         'Dataset chat: assistant is permitted but its runner setup is unfinished.'),
        ('coding_agent_dev_only',
         'Koodausagentti on rajattu kehitysympäristöön.',
         'Coding agent is restricted to development.',
         '编码代理仅限开发环境使用。',
         '編碼代理只限開發環境用。',
         'Dataset chat: assistant is allowed only in the development environment.'),
        ('coding_agent_job_pending',
         'Työ on yhä käynnissä. Keskustelun avaaminen jatkaa sen tilan seurantaa.',
         'A job is still running. Reopening this chat resumes its status.',
         '任务仍在运行。重新打开此对话将继续显示其状态。',
         '工作仲行緊。再打開呢個對話會繼續顯示佢嘅狀態。',
         'Dataset chat: an assistant job continues after the chat is closed.'),
        ('coding_agent_job_failed',
         'Työ keskeytyi tai epäonnistui. Sen loki säilyy ylläpitäjälle.',
         'The job stopped or failed. Its log remains available to the administrator.',
         '任务已停止或失败。其日志仍可供管理员查看。',
         '工作停咗或者失敗咗。佢嘅記錄仍然俾管理員睇到。',
         'Dataset chat: an assistant job ended without an answer.'),
        -- Embedding status view of the administration (embedding_status_translation_fallbacks.js).
        ('embedding_status_title',
         'Upotusten tila',
         'Embedding status',
         '嵌入状态',
         '嵌入狀態',
         'Embedding status view: title.'),
        ('embedding_status_intro',
         'Tästä näet, mitkä aineistot on upotettu, kuinka kattavasti ja millä mallilla. Näkymä vain lukee tietoja.',
         'See which datasets are embedded, how completely and with which model. This view only reads.',
         '查看哪些数据集已嵌入、覆盖程度以及使用的模型。此视图只读取数据。',
         '睇吓邊啲資料集已經嵌入、覆蓋幾多，同埋用咗邊個模型。呢個畫面只會讀取資料。',
         'Embedding status view: introduction under the title.'),
        ('embedding_status_loading',
         'Luetaan upotusten tilaa…',
         'Reading the embedding status…',
         '正在读取嵌入状态…',
         '讀緊嵌入狀態…',
         'Embedding status view: status while the view is read.'),
        ('embedding_status_unavailable',
         'Upotusten tilaa ei voitu lukea.',
         'The embedding status could not be read.',
         '无法读取嵌入状态。',
         '讀取唔到嵌入狀態。',
         'Embedding status view: message when the status could not be read.'),
        ('embedding_status_empty',
         'Yhtään aineistoa ei löytynyt.',
         'No datasets found.',
         '未找到数据集。',
         '搵唔到資料集。',
         'Embedding status view: message when no dataset exists.'),
        ('embedding_status_provider',
         'Palvelu',
         'Provider',
         '服务商',
         '服務供應商',
         'Embedding status view: label of the embedding provider.'),
        ('embedding_status_model',
         'Malli',
         'Model',
         '模型',
         '模型',
         'Embedding status view: label of the embedding model.'),
        ('embedding_status_dimensions',
         '$count ulottuvuutta',
         '$count dimensions',
         '$count 维',
         '$count 維',
         'Embedding status view: vector size of the model. $count is the number of dimensions.'),
        ('embedding_status_key_configured',
         'API-avain asetettu',
         'API key configured',
         '已配置 API 密钥',
         '已設定 API 金鑰',
         'Embedding status view: the API key of the provider is set.'),
        ('embedding_status_key_missing',
         'API-avain puuttuu',
         'API key missing',
         '缺少 API 密钥',
         '欠缺 API 金鑰',
         'Embedding status view: the API key of the provider is missing.'),
        ('embedding_status_column_dataset',
         'Aineisto',
         'Dataset',
         '数据集',
         '資料集',
         'Embedding status view: column heading: dataset.'),
        ('embedding_status_column_state',
         'Tila',
         'State',
         '状态',
         '狀態',
         'Embedding status view: column heading: embedding state.'),
        ('embedding_status_column_rows',
         'Upotetut rivit',
         'Embedded rows',
         '已嵌入的行',
         '已嵌入嘅行',
         'Embedding status view: column heading: embedded rows.'),
        ('embedding_status_column_changed',
         'Muuttunut upotuksen jälkeen',
         'Changed since embedding',
         '嵌入后已更改',
         '嵌入之後有改動',
         'Embedding status view: column heading: rows changed since their embedding.'),
        ('embedding_status_changed_hint',
         'Rivit, joita on muokattu kieliupotuksen luomisen jälkeen. Upotus ei ehkä enää vastaa niiden sisältöä.',
         'Rows edited after their language embedding was made. The embedding may no longer match them.',
         '在语言嵌入生成后被编辑的行。嵌入可能已不再与其内容相符。',
         '語言嵌入整好之後再被改過嘅行。嵌入可能已經唔再啱佢哋嘅內容。',
         'Embedding status view: explanation of the changed-since-embedding column.'),
        ('embedding_status_column_languages',
         'Kielet',
         'Languages',
         '语言',
         '語言',
         'Embedding status view: column heading: embedded languages.'),
        ('embedding_status_column_refreshed',
         'Viimeksi päivitetty',
         'Last refreshed',
         '上次刷新',
         '上次更新',
         'Embedding status view: column heading: time of the last refresh.'),
        ('embedding_status_column_automatic',
         'Päivittyy rivin muuttuessa',
         'Updates when a row changes',
         '行更改时自动更新',
         '行有改動時自動更新',
         'Embedding status view: column heading: whether embeddings refresh when a row changes.'),
        ('embedding_status_state_embedded',
         'Upotettu',
         'Embedded',
         '已嵌入',
         '已嵌入',
         'Embedding status view: state: every row is embedded.'),
        ('embedding_status_state_partial',
         'Osittain upotettu',
         'Partly embedded',
         '部分嵌入',
         '部分嵌入',
         'Embedding status view: state: some rows are embedded.'),
        ('embedding_status_state_none',
         'Ei upotettu',
         'Not embedded',
         '未嵌入',
         '未嵌入',
         'Embedding status view: state: no row is embedded.'),
        ('embedding_status_state_unavailable',
         'Tila ei saatavilla',
         'Status unavailable',
         '状态不可用',
         '狀態唔可用',
         'Embedding status view: state: the status of the dataset could not be read.'),
        ('embedding_status_rows_without',
         '$count ilman upotusta',
         '$count without an embedding',
         '$count 行没有嵌入',
         '$count 行未有嵌入',
         'Embedding status view: rows without an embedding. $count is the number of rows.'),
        ('embedding_status_not_tracked',
         'Ei seurata',
         'Not tracked',
         '未跟踪',
         '冇追蹤',
         'Embedding status view: value when the time of an embedding is not stored.'),
        ('embedding_status_not_tracked_hint',
         'Yleiselle upotukselle ei tallenneta aikaa, joten sen ikää tai rivin myöhempiä muutoksia ei tiedetä.',
         'The general embedding stores no time, so its age and later row changes are unknown.',
         '通用嵌入不记录时间，因此无法得知其生成时间以及之后的行更改。',
         '通用嵌入冇記錄時間，所以唔知佢幾時整，亦唔知之後行有冇改動。',
         'Embedding status view: explanation of why the general embedding has no time.'),
        ('embedding_status_general_embedding',
         'Yleinen, kaikki kielet yhdessä',
         'General, all languages together',
         '通用，所有语言合并',
         '通用，所有語言合埋',
         'Embedding status view: name of the general embedding that covers all languages.'),
        ('embedding_status_current_model',
         'Nykyinen malli',
         'Current model',
         '当前模型',
         '而家嘅模型',
         'Embedding status view: embeddings made with the current model.'),
        ('embedding_status_other_model',
         '$count tehty toisella mallilla',
         '$count made with another model',
         '$count 个由其他模型生成',
         '$count 個由其他模型整',
         'Embedding status view: embeddings made with another model. $count is their number.'),
        ('embedding_status_other_model_hint',
         'Nämä upotukset eivät vastaa nykyistä mallia, joten haku ei voi verrata niitä. Luo ne uudelleen.',
         'These embeddings do not match the current model, so search cannot compare them. Create them again.',
         '这些嵌入与当前模型不匹配，搜索无法比较它们。请重新生成。',
         '呢啲嵌入同而家嘅模型唔夾，搜尋冇辦法比較。請重新整過。',
         'Embedding status view: explanation of why embeddings of another model must be made again.'),
        ('embedding_status_orphans',
         '$count poistettujen rivien upotusta',
         '$count embeddings of deleted rows',
         '$count 个已删除行的嵌入',
         '$count 個已刪除行嘅嵌入',
         'Embedding status view: embeddings left from deleted rows. $count is their number.'),
        ('embedding_status_automatic_on',
         'Kyllä',
         'Yes',
         '是',
         '係',
         'Embedding status view: value when embeddings refresh automatically.'),
        ('embedding_status_blocker_no_embedding_storage',
         'Ei – aineistolla ei ole upotuksia',
         'No – the dataset has no embeddings',
         '否 – 数据集没有嵌入',
         '唔會 – 資料集冇嵌入',
         'Embedding status view: why automatic refresh is off: the dataset has no embeddings.'),
        ('embedding_status_blocker_provider_sending_disabled',
         'Ei – ulkoiset upotukset eivät ole käytössä tälle taululle',
         'No – external embeddings are not enabled for this table',
         '否 – 此表未启用外部嵌入',
         '唔會 – 呢個資料表未啟用外部嵌入',
         'Embedding status view: why automatic refresh is off: external embeddings are not enabled for the table.'),
        ('embedding_status_blocker_no_approved_fields',
         'Ei – yhtään kenttää ei ole sallittu lähetettäväksi',
         'No – no fields are approved for sending',
         '否 – 没有允许发送的字段',
         '唔會 – 冇批准傳送嘅欄位',
         'Embedding status view: why automatic refresh is off: no field is approved for sending.'),
        ('embedding_status_blocker_queue_unavailable',
         'Ei – päivitysjono puuttuu',
         'No – the refresh queue is missing',
         '否 – 缺少刷新队列',
         '唔會 – 欠缺更新隊列',
         'Embedding status view: why automatic refresh is off: the refresh queue is missing.'),
        ('embedding_status_pending',
         '$count odottaa',
         '$count waiting',
         '$count 个等待中',
         '$count 個等緊',
         'Embedding status view: refresh jobs waiting. $count is their number.'),
        ('embedding_status_failing',
         '$count epäonnistunut',
         '$count failing',
         '$count 个失败',
         '$count 個失敗',
         'Embedding status view: refresh jobs failing. $count is their number.'),
        -- Foreign-keys admin page and its Add dialog (foreign_keys_translation_fallbacks.js). Keys the database already holds in Finnish and English gain Chinese and Cantonese.
        ('referencing_table',
         'Viittaava taulu',
         'Referencing table',
         '引用表',
         '引用表',
         'Foreign-keys admin: label of the table that holds the referencing column.'),
        ('foreign_key_added_successfully',
         'Viiteavain lisätty onnistuneesti',
         'Foreign key added successfully',
         '外键添加成功',
         '外鍵已成功加入',
         'Foreign-keys admin: notice after a foreign key was added.'),
        ('select_table',
         'Valitse taulu',
         'Select table',
         '选择表',
         '選擇表',
         'Foreign-keys admin: placeholder of a table selector.'),
        ('fill_all_fields',
         'Täytä kaikki kentät',
         'Fill all fields',
         '请填写所有字段',
         '請填寫所有欄位',
         'Foreign-keys admin: validation message when a field of the Add dialog is empty.'),
        ('foreign_key_deleted_successfully',
         'Viiteavain poistettu onnistuneesti',
         'Foreign key deleted successfully',
         '外键删除成功',
         '外鍵已成功刪除',
         'Foreign-keys admin: notice after a foreign key was deleted.'),
        ('select_foreign_key_to_delete',
         'Valitse poistettava viiteavain',
         'Select foreign key to delete',
         '请选择要删除的外键',
         '請選擇要刪除嘅外鍵',
         'Foreign-keys admin: validation message when no foreign key is selected for deletion.'),
        ('delete_selected_foreign_key',
         'Poista valittu viiteavain',
         'Delete selected foreign key',
         '删除所选外键',
         '刪除所選外鍵',
         'Foreign-keys admin: button that deletes the selected foreign key.'),
        -- Permission editor: its save question had only wording generated from the key name.
        ('confirm_save_permissions',
         'Tallennetaanko muutetut oikeudet?',
         'Save the changed permissions?',
         '保存已更改的权限吗？',
         '要唔要儲存已更改嘅權限？',
         'Permission editor: question before saving changed permissions.')
), written_keys AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, ch, yue, creation_spec)
    SELECT lang_key, fi, en, ch, yue, creation_spec
    FROM authored_keys
    ON CONFLICT (lang_key) DO UPDATE
    SET fi = CASE WHEN NULLIF(btrim(existing.fi), '') IS NULL THEN EXCLUDED.fi ELSE existing.fi END,
        en = CASE WHEN NULLIF(btrim(existing.en), '') IS NULL THEN EXCLUDED.en ELSE existing.en END,
        ch = CASE WHEN NULLIF(btrim(existing.ch), '') IS NULL THEN EXCLUDED.ch ELSE existing.ch END,
        yue = CASE WHEN NULLIF(btrim(existing.yue), '') IS NULL THEN EXCLUDED.yue ELSE existing.yue END,
        creation_spec = CASE WHEN NULLIF(btrim(existing.creation_spec), '') IS NULL
                             THEN EXCLUDED.creation_spec ELSE existing.creation_spec END,
        updated = now()
    WHERE NULLIF(btrim(existing.fi), '') IS NULL
       OR NULLIF(btrim(existing.en), '') IS NULL
       OR NULLIF(btrim(existing.ch), '') IS NULL
       OR NULLIF(btrim(existing.yue), '') IS NULL
       OR NULLIF(btrim(existing.creation_spec), '') IS NULL
    RETURNING existing.id, existing.lang_key, existing.fi, existing.en
), served_keys AS (
    -- One statement does not read its own writes, so the keys as they read
    -- after it are the rows written above plus the rest of the authored keys.
    SELECT id, fi, en FROM written_keys
    UNION ALL
    SELECT keys.id, keys.fi, keys.en
    FROM public.system_lang_keys AS keys
    JOIN authored_keys USING (lang_key)
    WHERE keys.lang_key NOT IN (SELECT lang_key FROM written_keys)
)
INSERT INTO public.system_lang_key_translations (
    lang_key_id, language_code, translation, source_kind, review_status
)
SELECT served.id, copy.language_code, copy.translation, 'manual', 'approved'
FROM served_keys AS served
CROSS JOIN LATERAL (VALUES ('fi', served.fi), ('en', served.en)) AS copy(language_code, translation)
JOIN public.system_languages AS languages ON languages.language_code = copy.language_code
WHERE NULLIF(btrim(copy.translation), '') IS NOT NULL
ON CONFLICT (lang_key_id, language_code) DO NOTHING;
-- 20260922000006_seed_dataset_creation_warning_language_key.sql
-- Seeds the warning the dataset form shows when a dataset was created but one of
-- its later settings, such as its symbol, could not be saved.
-- Bridges the creation mode of the dataset form with the language keys of the
-- installation.
-- Exists because that warning reused the wording of the editing dialog, which
-- speaks of saved columns; the copy came after 20260922000005 was applied to the
-- development database, so it is seeded here rather than there.
-- A nonempty translation is never overwritten. Running the file again changes
-- nothing. The public bootstrap runs this same file, so a new installation
-- receives the same row.
-- Finnish and English are served from the columns of system_lang_keys and are
-- mirrored into the normalized table as reviewed copy. Chinese (ch) and
-- Cantonese (yue) fill only their own columns, as the earlier seeds do: they
-- are not a review of the zh-CN, zh-TW or zh-HK locales.
-- VERSION_DB: 9.8.1
-- VERSION_DB_OWNER: 20260921000002_record_public_table_creation_release.sql

-- Add the missing keys, fill only empty columns, and mirror the served
-- Finnish and English into the normalized table where a row is missing.
WITH authored_keys(lang_key, fi, en, ch, yue, creation_spec) AS (
    VALUES
        -- Dataset form, creation mode (dataset_form_translation_fallbacks.js).
        ('dataset_created_settings_need_attention',
         'Aineisto luotiin, mutta yksi sen asetuksista jäi tallentamatta – katso lomakkeen viesti. Voit tallentaa asetuksen aineiston hallinnasta.',
         'The dataset was created, but one of its settings was not saved — see the message in the form. You can save it in the dataset''s Manage table dialog.',
         '数据集已创建，但其中一项设置未能保存——请查看表单中的提示。您可以在数据集的管理窗口中保存该设置。',
         '資料集已經建立，但其中一項設定儲存唔到——請睇表單入面嘅訊息。你可以喺資料集嘅管理視窗儲存呢項設定。',
         'Dataset form, creation mode: warning after a dataset was created but one of its later settings (such as its symbol) could not be saved.')
), written_keys AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, ch, yue, creation_spec)
    SELECT lang_key, fi, en, ch, yue, creation_spec
    FROM authored_keys
    ON CONFLICT (lang_key) DO UPDATE
    SET fi = CASE WHEN NULLIF(btrim(existing.fi), '') IS NULL THEN EXCLUDED.fi ELSE existing.fi END,
        en = CASE WHEN NULLIF(btrim(existing.en), '') IS NULL THEN EXCLUDED.en ELSE existing.en END,
        ch = CASE WHEN NULLIF(btrim(existing.ch), '') IS NULL THEN EXCLUDED.ch ELSE existing.ch END,
        yue = CASE WHEN NULLIF(btrim(existing.yue), '') IS NULL THEN EXCLUDED.yue ELSE existing.yue END,
        creation_spec = CASE WHEN NULLIF(btrim(existing.creation_spec), '') IS NULL
                             THEN EXCLUDED.creation_spec ELSE existing.creation_spec END,
        updated = now()
    WHERE NULLIF(btrim(existing.fi), '') IS NULL
       OR NULLIF(btrim(existing.en), '') IS NULL
       OR NULLIF(btrim(existing.ch), '') IS NULL
       OR NULLIF(btrim(existing.yue), '') IS NULL
       OR NULLIF(btrim(existing.creation_spec), '') IS NULL
    RETURNING existing.id, existing.lang_key, existing.fi, existing.en
), served_keys AS (
    -- One statement does not read its own writes, so the keys as they read
    -- after it are the rows written above plus the rest of the authored keys.
    SELECT id, fi, en FROM written_keys
    UNION ALL
    SELECT keys.id, keys.fi, keys.en
    FROM public.system_lang_keys AS keys
    JOIN authored_keys USING (lang_key)
    WHERE keys.lang_key NOT IN (SELECT lang_key FROM written_keys)
)
INSERT INTO public.system_lang_key_translations (
    lang_key_id, language_code, translation, source_kind, review_status
)
SELECT served.id, copy.language_code, copy.translation, 'manual', 'approved'
FROM served_keys AS served
CROSS JOIN LATERAL (VALUES ('fi', served.fi), ('en', served.en)) AS copy(language_code, translation)
JOIN public.system_languages AS languages ON languages.language_code = copy.language_code
WHERE NULLIF(btrim(copy.translation), '') IS NOT NULL
ON CONFLICT (lang_key_id, language_code) DO NOTHING;
-- 20260922000007_seed_embedding_refresh_and_dataset_header_language_keys.sql
-- Seeds the copy of the embedding refresh controls and of the dataset header settings.
-- Bridges the embedding administration page and the dataset header settings screen
-- with the language keys of the installation.
-- Exists because both screens showed hardcoded English or keys without Chinese
-- and Cantonese; the copy came after 20260922000005 was applied to the development
-- database, so it is seeded here. Shared keys these screens reuse gain the copy a
-- new installation already has, and wording generated from the name of a key or
-- left untranslated in a column gives way to it.
-- A nonempty translation is never overwritten; only the exact superseded wording
-- listed in step 1 gives way. Running the file again changes nothing. The public
-- bootstrap runs this same file, so a new installation receives the same rows.
-- Finnish and English are served from the columns of system_lang_keys and are
-- mirrored into the normalized table as reviewed copy. Chinese (ch) and
-- Cantonese (yue) fill only their own columns, as the earlier seeds do: they
-- are not a review of the zh-CN, zh-TW or zh-HK locales. $count is filled by the
-- page and stays literal.
-- VERSION_DB: 9.8.1
-- VERSION_DB_OWNER: 20260921000002_record_public_table_creation_release.sql

-- 1. Wording that is withdrawn where a site still holds exactly it: copy an
--    earlier seed wrote before it was rewritten, and wording generated from
--    the name of a key. It then counts as missing copy and is filled in step 2
--    like any empty value. Any other text, a reviewed translation included,
--    stays as it is. NULL matches nothing.
WITH superseded_copy(lang_key, fi, en, ch, yue) AS (
    VALUES
        -- Generated from the name of the key and its machine translation, never reviewed.
        ('dataset_header_config', 'Tietojoukon otsikon konfiguraatio', 'Dataset header config', NULL, NULL),
        -- Generated from the name of the key into the Finnish column.
        ('usage_explanation', 'Usage explanation', NULL, NULL, NULL),
        -- English left in the Chinese column.
        ('search', NULL, NULL, 'Search', NULL)
), withdrawn_translations AS (
    DELETE FROM public.system_lang_key_translations AS stored
    USING public.system_lang_keys AS keys, superseded_copy AS superseded
    WHERE keys.id = stored.lang_key_id
      AND keys.lang_key = superseded.lang_key
      AND ((stored.language_code = 'fi' AND stored.translation = superseded.fi)
        OR (stored.language_code = 'en' AND stored.translation = superseded.en))
    RETURNING stored.lang_key_id
)
UPDATE public.system_lang_keys AS keys
SET fi = CASE WHEN keys.fi = superseded.fi THEN NULL ELSE keys.fi END,
    en = CASE WHEN keys.en = superseded.en THEN NULL ELSE keys.en END,
    ch = CASE WHEN keys.ch = superseded.ch THEN NULL ELSE keys.ch END,
    yue = CASE WHEN keys.yue = superseded.yue THEN NULL ELSE keys.yue END,
    updated = now()
FROM superseded_copy AS superseded
WHERE keys.lang_key = superseded.lang_key
  AND (keys.fi = superseded.fi OR keys.en = superseded.en
    OR keys.ch = superseded.ch OR keys.yue = superseded.yue);

-- 2. Add the missing keys, fill only empty columns, and mirror the served
--    Finnish and English into the normalized table where a row is missing.
WITH authored_keys(lang_key, fi, en, ch, yue, creation_spec) AS (
    VALUES
        -- Embedding administration: refresh controls (embedding_status_translation_fallbacks.js).
        ('embedding_refresh_rows_to_process',
         'Käsiteltäviä rivejä: $count',
         'Rows to process: $count',
         '待处理行数：$count',
         '待處理行數：$count',
         'Embedding administration, refresh controls: number of rows the refresh will process. $count is that number.'),
        ('embedding_refresh_loading',
         'Ladataan…',
         'Loading…',
         '正在加载…',
         '載入緊…',
         'Embedding administration, refresh controls: status while the refresh settings are read.'),
        ('embedding_refresh_field_policy_unavailable',
         'Kenttävalintaa ei voitu lukea',
         'The field selection could not be read',
         '无法读取字段选择',
         '讀取唔到欄位選擇',
         'Embedding administration, refresh controls: message when the field selection of a dataset could not be read.'),
        ('embedding_refresh_no_eligible_fields',
         'Ei sopivia tekstikenttiä',
         'No eligible text fields',
         '没有符合条件的文本字段',
         '冇合資格嘅文字欄位',
         'Embedding administration, refresh controls: message when a dataset has no text field that may be embedded.'),
        ('embedding_refresh_start',
         'Aloita upotus',
         'Start embedding',
         '开始嵌入',
         '開始嵌入',
         'Embedding administration, refresh controls: button that starts embedding.'),
        ('embedding_refresh_done',
         'Upotukset päivitetty',
         'Embeddings refreshed',
         '嵌入已刷新',
         '嵌入已更新',
         'Embedding administration, refresh controls: notice after the embeddings were refreshed.'),
        -- Dataset header settings screen (dataset_header_config_translation_fallbacks.js). Shared keys keep the fresh-install copy.
        ('dataset_header_config_intro',
         'Muokkaa tässä aineiston omia tekstejä: otsikkoa, iskulausetta ja hakukentän vihjetekstiä.',
         'Edit the dataset''s own texts here: its title, slogan and search placeholder.',
         '在此编辑数据集自己的文本：标题、标语和搜索占位文本。',
         '喺度編輯資料集自己嘅文字：標題、標語同搜尋預留位置文字。',
         'Dataset header settings: introduction of the screen.'),
        ('dataset_header_config_text_keys',
         'Aineiston tekstit',
         'Dataset texts',
         '数据集文本',
         '資料集文字',
         'Dataset header settings: heading of the dataset texts section.'),
        ('dataset_header_config_text_keys_hint',
         'Jokaisella tekstillä on valmis kieliavain, joka näkyy alla. Tallenna tänne käännökset ja tekoälylle tarkoitettu käyttöselite; aineistonäkymä käyttää näitä avaimia.',
         'Each text has a ready-made language key, shown below. Save its translations and the usage explanation for AI translation here; the dataset view keeps using these keys.',
         '每段文本都有现成的语言键，显示在下方。请在此保存其翻译以及供 AI 翻译使用的使用说明；数据集视图会继续使用这些键。',
         '每段文字都有現成嘅語言鍵，顯示喺下面。請喺度儲存佢嘅翻譯同埋畀 AI 翻譯用嘅使用說明；資料集檢視會繼續用呢啲鍵。',
         'Dataset header settings: explanation of the language keys of the dataset texts.'),
        ('dataset_header_config_slogan',
         'Iskulause',
         'Slogan',
         '标语',
         '標語',
         'Dataset header settings: label of the dataset slogan.'),
        ('dataset_header_config_usage_placeholder',
         'Kerro, mitä avain tarkoittaa ja missä sitä käytetään, jotta tekoäly osaa kääntää sen.',
         'Explain what this key means and where it is used, so AI translation gets it right.',
         '说明此键的含义和用途，以便 AI 正确翻译。',
         '講解呢個鍵嘅意思同用途，等 AI 翻譯得準確。',
         'Dataset header settings: placeholder of the usage explanation field for AI translation.'),
        ('dataset_header_config_cover_title',
         'Aineiston kansikuva',
         'Dataset cover image',
         '数据集封面图片',
         '資料集封面圖片',
         'Dataset header settings: heading of the dataset cover image section.'),
        ('dataset_header_config_cover_hint',
         'Näkyy aineiston otsikkoalueen taustalla. Kuva kuuluu vain valitulle aineistolle.',
         'Shown behind the dataset hero. The image belongs only to the selected dataset.',
         '显示在数据集标题区域的背景中。图片只属于所选数据集。',
         '顯示喺資料集標題區嘅背景。圖片只屬於所選資料集。',
         'Dataset header settings: explanation of the dataset cover image.'),
        ('dataset_header_config_background_title',
         'Aineiston sisällön tausta',
         'Dataset content background',
         '数据集内容背景',
         '資料集內容背景',
         'Dataset header settings: heading of the dataset content background section.'),
        ('dataset_header_config_background_hint',
         'Näkyy hienovaraisesti tulosmäärän ja aineiston sisällön takana, kansikuvasta riippumatta.',
         'Shown subtly behind the result count and dataset content, independently of the hero cover.',
         '淡淡地显示在结果数量和数据集内容后面，与封面图片无关。',
         '淡淡咁顯示喺結果數目同資料集內容後面，同封面圖片無關。',
         'Dataset header settings: explanation of the dataset content background.'),
        ('dataset_header_config_replace_image',
         'Vaihda kuva',
         'Replace image',
         '更换图片',
         '更換圖片',
         'Dataset header settings: button that replaces an image.'),
        ('dataset_header_config_remove_image',
         'Poista nykyinen kuva tallennettaessa',
         'Remove current image on save',
         '保存时删除当前图片',
         '儲存時刪除目前圖片',
         'Dataset header settings: option that removes the current image on save.'),
        ('dataset_header_config_no_image',
         'Kuvaa ei ole vielä ladattu.',
         'No image uploaded yet.',
         '尚未上传图片。',
         '仲未上載圖片。',
         'Dataset header settings: text when no image has been uploaded.'),
        ('dataset_header_config_no_datasets',
         'Asetettavia aineistoja ei ole.',
         'No datasets available for header configuration.',
         '没有可配置标题的数据集。',
         '冇可以設定標題嘅資料集。',
         'Dataset header settings: text when no dataset can be configured.'),
        ('dataset_header_config_not_loaded',
         'Tämän aineiston asetuksia ei saatu ladattua, joten tallennus on estetty, ettei toisen aineiston tekstejä tallennu sen päälle. Valitse aineisto uudelleen yrittääksesi uudestaan.',
         'This dataset''s settings did not load, so saving is off to keep another dataset''s texts from overwriting them. Choose the dataset again to retry.',
         '此数据集的设置未能加载，因此已停用保存，以免其他数据集的文本覆盖它们。请重新选择该数据集以重试。',
         '呢個資料集嘅設定載入唔到，所以已停用儲存，免得其他資料集嘅文字覆蓋佢哋。請重新揀選呢個資料集再試。',
         'Dataset header settings: warning that saving is off because the settings of the dataset did not load.'),
        ('dataset_header_config',
         'Tietojoukko-otsikoiden asetukset',
         'Dataset header configuration',
         '数据集标题配置',
         '資料集標題設定',
         'Admin tools: name of the dataset header settings screen.'),
        ('close',
         'Sulje',
         'Close',
         '关闭',
         '關閉',
         'Shared: button that closes a panel or dialog.'),
        ('saved',
         'Tallennettu',
         'Saved',
         '已保存',
         '已儲存',
         'Shared: status after changes were saved.'),
        ('unsaved_changes',
         'Tallentamattomat muutokset',
         'Unsaved changes',
         '未保存的更改',
         '未儲存嘅變更',
         'Shared: status when there are changes not yet saved.'),
        ('dataset',
         'Aineisto',
         'Dataset',
         '数据集',
         '資料集',
         'Shared: the word dataset, as a label.'),
        ('lang_key',
         'Avain',
         'Key',
         '语言键',
         '語言鍵',
         'Shared: label of a language key.'),
        ('title',
         'Otsikko',
         'Title',
         '标题',
         '標題',
         'Shared: label of a title.'),
        ('search_placeholder',
         'Hakupaikkamerkki',
         'Search placeholder',
         '搜索占位文本',
         '搜尋預留位置文字',
         'Shared: label of the placeholder text of a search field.'),
        ('usage_explanation',
         'Käyttöselite',
         'Usage explanation',
         '使用说明',
         '使用說明',
         'Shared: label of the usage explanation of a language key, used as context for AI translation.'),
        ('search',
         'Haku',
         'Search',
         '搜索',
         '搜尋',
         'Shared: label or button for search.'),
        ('fi',
         'Suomi',
         'Finnish',
         '芬兰语',
         '芬蘭文',
         'Language name: Finnish.'),
        ('en',
         'Englanti',
         'English',
         '英语',
         '英文',
         'Language name: English.'),
        ('ch',
         'Kiina',
         'Chinese',
         '简体中文',
         '簡體中文',
         'Language name: Chinese.')
), written_keys AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, ch, yue, creation_spec)
    SELECT lang_key, fi, en, ch, yue, creation_spec
    FROM authored_keys
    ON CONFLICT (lang_key) DO UPDATE
    SET fi = CASE WHEN NULLIF(btrim(existing.fi), '') IS NULL THEN EXCLUDED.fi ELSE existing.fi END,
        en = CASE WHEN NULLIF(btrim(existing.en), '') IS NULL THEN EXCLUDED.en ELSE existing.en END,
        ch = CASE WHEN NULLIF(btrim(existing.ch), '') IS NULL THEN EXCLUDED.ch ELSE existing.ch END,
        yue = CASE WHEN NULLIF(btrim(existing.yue), '') IS NULL THEN EXCLUDED.yue ELSE existing.yue END,
        creation_spec = CASE WHEN NULLIF(btrim(existing.creation_spec), '') IS NULL
                             THEN EXCLUDED.creation_spec ELSE existing.creation_spec END,
        updated = now()
    WHERE NULLIF(btrim(existing.fi), '') IS NULL
       OR NULLIF(btrim(existing.en), '') IS NULL
       OR NULLIF(btrim(existing.ch), '') IS NULL
       OR NULLIF(btrim(existing.yue), '') IS NULL
       OR NULLIF(btrim(existing.creation_spec), '') IS NULL
    RETURNING existing.id, existing.lang_key, existing.fi, existing.en
), served_keys AS (
    -- One statement does not read its own writes, so the keys as they read
    -- after it are the rows written above plus the rest of the authored keys.
    SELECT id, fi, en FROM written_keys
    UNION ALL
    SELECT keys.id, keys.fi, keys.en
    FROM public.system_lang_keys AS keys
    JOIN authored_keys USING (lang_key)
    WHERE keys.lang_key NOT IN (SELECT lang_key FROM written_keys)
)
INSERT INTO public.system_lang_key_translations (
    lang_key_id, language_code, translation, source_kind, review_status
)
SELECT served.id, copy.language_code, copy.translation, 'manual', 'approved'
FROM served_keys AS served
CROSS JOIN LATERAL (VALUES ('fi', served.fi), ('en', served.en)) AS copy(language_code, translation)
JOIN public.system_languages AS languages ON languages.language_code = copy.language_code
WHERE NULLIF(btrim(copy.translation), '') IS NOT NULL
ON CONFLICT (lang_key_id, language_code) DO NOTHING;
-- 20260929000001_seed_connect_two_fields_language_keys.sql
-- Seeds the copy of the links section of the dataset form and the column labels of the foreign-keys page.
-- Bridges the Connect two fields controls of the dataset form and the technical
-- foreign-keys page with the language keys of the installation.
-- Exists because the form showed copy that no language key held, and shared four
-- column labels with the technical page whose rows had Finnish and English only,
-- so a site showed the older technical wording in the form and English to a
-- reader of Chinese or Cantonese. The form now has keys of its own; the technical
-- page keeps the shared keys and their stored wording, and the four link messages
-- 20260919000005 wrote gain Chinese and Cantonese.
-- A nonempty translation is never overwritten. Running the file again changes
-- nothing. The public bootstrap runs this same file, so a new installation
-- receives the same rows.
-- Finnish and English are served from the columns of system_lang_keys and are
-- mirrored into the normalized table as reviewed copy. Chinese (ch) and
-- Cantonese (yue) fill only their own columns, as the earlier seeds do: they
-- are not a review of the zh-CN, zh-TW or zh-HK locales.
-- VERSION_DB: 9.9.1
-- VERSION_DB_OWNER: 20260929000003_record_database_release_9_9_1.sql

-- Add the missing keys, fill only empty columns, and mirror the served Finnish
-- and English into the normalized table where a row is missing.
WITH authored_keys(lang_key, fi, en, ch, yue, creation_spec) AS (
    VALUES
        -- Dataset form, links to other datasets (dataset_form_translation_fallbacks.js).
        ('connect_two_fields',
         'Yhdistä kaksi kenttää',
         'Connect two fields',
         '连接两个字段',
         '連接兩個欄位',
         'Dataset form, links to other datasets: button that adds a link from a column of this dataset to a column of another dataset.'),
        ('connect_two_fields_explain',
         'Mitä kahden kentän yhdistäminen tarkoittaa?',
         'What does connecting two fields mean?',
         '连接两个字段是什么意思？',
         '連接兩個欄位係咩意思？',
         'Dataset form, links to other datasets: name of the information symbol that opens the explanation, read by keyboard and screen reader users.'),
        ('connect_two_fields_explanation',
         'Tämän aineiston rivi osoittaa toisen aineiston riviin, jolloin toisen rivin tiedot voidaan näyttää tässä ja arvo pysyy kelvollisena. Linkki kulkee tämän aineiston viittaavasta sarakkeesta toisen aineiston viitattavaan sarakkeeseen. Tunnetaan myös nimellä viiteavain.',
         'A row of this dataset points at a row of another dataset, so the other row''s information can be shown here and the value stays valid. The link runs from the referencing column of this dataset to the referenced column of the other one. Also known as a foreign key.',
         '本数据集中的一行指向另一个数据集中的一行，这样就能在这里显示另一行的信息，并且该值始终有效。链接从本数据集的引用列指向另一个数据集的被引用列。也称为外键。',
         '呢個資料集嘅一行會指向另一個資料集嘅一行，噉就可以喺呢度顯示嗰行嘅資料，個值亦會一直有效。連結由呢個資料集嘅引用欄位指向另一個資料集嘅被引用欄位。亦叫做外鍵。',
         'Dataset form, links to other datasets: explanation of what connecting two fields does, naming the referencing and the referenced column and the technical term foreign key.'),
        ('connect_two_fields_referencing_column',
         'Viittaava sarake',
         'Referencing column',
         '引用列',
         '引用欄位',
         'Dataset form, links to other datasets: label of the column of this dataset that points at the other dataset.'),
        ('connect_two_fields_referenced_dataset',
         'Viitattava aineisto',
         'Referenced dataset',
         '被引用的数据集',
         '被引用資料集',
         'Dataset form, links to other datasets: label of the dataset the link points at.'),
        ('connect_two_fields_referenced_column',
         'Viitattava sarake',
         'Referenced column',
         '被引用的列',
         '被引用欄位',
         'Dataset form, links to other datasets: label of the column of the other dataset the link points at.'),
        ('connect_two_fields_choose_column',
         'Valitse sarake',
         'Choose a column',
         '选择列',
         '選擇欄位',
         'Dataset form, links to other datasets: placeholder of a column selector.'),
        -- The link messages 20260919000005 wrote in Finnish and English, with its own description.
        ('dataset_foreign_keys_title',
         'Linkit toisiin aineistoihin',
         'Links to other datasets',
         '与其他数据集的链接',
         '同其他資料集嘅連結',
         'Dataset dimensions: heading of the links to other datasets.'),
        ('dataset_foreign_keys_none',
         'Tällä aineistolla ei ole vielä linkkejä.',
         'This dataset has no links yet.',
         '此数据集还没有链接。',
         '呢個資料集仲未有連結。',
         'Dataset dimensions: the dataset has no links to other datasets yet.'),
        ('dataset_foreign_keys_unavailable',
         'Linkkejä ei voitu lukea.',
         'The links could not be read.',
         '无法读取链接。',
         '讀取唔到連結。',
         'Dataset dimensions: the links to other datasets could not be read.'),
        ('dataset_foreign_key_save_failed',
         'Linkin lisääminen epäonnistui.',
         'The link could not be added.',
         '无法添加链接。',
         '加唔到連結。',
         'Dataset dimensions: adding a link to another dataset failed.'),
        -- Foreign-keys admin page (foreign_keys_translation_fallbacks.js), in the wording sites already store.
        ('referencing_column',
         'Viittaava sarake',
         'Referencing column',
         '引用列',
         '引用欄位',
         'Foreign-keys admin: label of the column that holds the reference.'),
        ('referenced_table',
         'Viitattu taulu',
         'Referenced table',
         '被引用的表',
         '被引用表',
         'Foreign-keys admin: label of the table the reference points at.'),
        ('referenced_column',
         'Viitattu sarake',
         'Referenced column',
         '被引用的列',
         '被引用欄位',
         'Foreign-keys admin: label of the column the reference points at.'),
        ('select_column',
         'Valitse sarake',
         'Select column',
         '选择列',
         '選擇欄位',
         'Foreign-keys admin and notification rules: placeholder of a column selector.')
), written_keys AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, ch, yue, creation_spec)
    SELECT lang_key, fi, en, ch, yue, creation_spec
    FROM authored_keys
    ON CONFLICT (lang_key) DO UPDATE
    SET fi = CASE WHEN NULLIF(btrim(existing.fi), '') IS NULL THEN EXCLUDED.fi ELSE existing.fi END,
        en = CASE WHEN NULLIF(btrim(existing.en), '') IS NULL THEN EXCLUDED.en ELSE existing.en END,
        ch = CASE WHEN NULLIF(btrim(existing.ch), '') IS NULL THEN EXCLUDED.ch ELSE existing.ch END,
        yue = CASE WHEN NULLIF(btrim(existing.yue), '') IS NULL THEN EXCLUDED.yue ELSE existing.yue END,
        creation_spec = CASE WHEN NULLIF(btrim(existing.creation_spec), '') IS NULL
                             THEN EXCLUDED.creation_spec ELSE existing.creation_spec END,
        updated = now()
    WHERE NULLIF(btrim(existing.fi), '') IS NULL
       OR NULLIF(btrim(existing.en), '') IS NULL
       OR NULLIF(btrim(existing.ch), '') IS NULL
       OR NULLIF(btrim(existing.yue), '') IS NULL
       OR NULLIF(btrim(existing.creation_spec), '') IS NULL
    RETURNING existing.id, existing.lang_key, existing.fi, existing.en
), served_keys AS (
    -- One statement does not read its own writes, so the keys as they read
    -- after it are the rows written above plus the rest of the authored keys.
    SELECT id, fi, en FROM written_keys
    UNION ALL
    SELECT keys.id, keys.fi, keys.en
    FROM public.system_lang_keys AS keys
    JOIN authored_keys USING (lang_key)
    WHERE keys.lang_key NOT IN (SELECT lang_key FROM written_keys)
)
INSERT INTO public.system_lang_key_translations (
    lang_key_id, language_code, translation, source_kind, review_status
)
SELECT served.id, copy.language_code, copy.translation, 'manual', 'approved'
FROM served_keys AS served
CROSS JOIN LATERAL (VALUES ('fi', served.fi), ('en', served.en)) AS copy(language_code, translation)
JOIN public.system_languages AS languages ON languages.language_code = copy.language_code
WHERE NULLIF(btrim(copy.translation), '') IS NOT NULL
ON CONFLICT (lang_key_id, language_code) DO NOTHING;
-- 20260929000005_seed_missing_media_check_language_keys.sql
-- Seeds the copy of the missing media files section of the media maintenance screen.
-- Bridges the section (missing_media_check_panel.js, its result printer and
-- missing_media_check_translation_fallbacks.js) with the language keys of the
-- installation.
-- Exists because the copy of the section was written by a startup routine, which ran
-- at every server start outside the migrations and the public bootstrap, filled the
-- key columns without a description or the reviewed Finnish and English rows, and
-- knew nothing of the settings, notices and details this release adds. The routine
-- is retired: this file seeds its keys in the same wording, and the new keys. Only
-- the two keys of the unused-file list it wrote are reworded, to files no
-- recognised reference uses, because a picture linked from free text is not
-- recognised and such a file is not safe to remove unseen.
-- A nonempty translation is never overwritten; only the exact wording of the
-- routine listed in step 1 gives way. Running the file again changes nothing. The
-- public bootstrap runs this same file, so a new installation receives the same rows.
-- Finnish and English are served from the columns of system_lang_keys and are
-- mirrored into the normalized table as reviewed copy. Chinese (ch) and
-- Cantonese (yue) fill only their own columns, as the earlier seeds do: they
-- are not a review of the zh-CN, zh-TW or zh-HK locales.
-- VERSION_DB: 9.9.2
-- VERSION_DB_OWNER: 20260929000006_record_database_release_9_9_2.sql

-- 1. The wording the retired startup routine wrote for the unused-file list,
--    withdrawn where a site still holds exactly it. It then counts as missing
--    copy and is filled in step 2 like any empty value. Any other text, a
--    reviewed translation included, stays as it is.
WITH superseded_copy(lang_key, fi, en, ch, yue) AS (
    VALUES
        ('missing_media_check_unused_files_setting', 'Kerro myös tiedostoista, joita mikään rivi ei käytä', 'Also report files that no row uses', '同时报告没有任何行使用的文件', '同時報告冇任何行用緊嘅檔案'),
        ('missing_media_check_unused_files', 'Käyttämättömiä tiedostoja', 'Unused files', '未使用的文件', '冇用到嘅檔案')
), withdrawn_translations AS (
    DELETE FROM public.system_lang_key_translations AS stored
    USING public.system_lang_keys AS keys, superseded_copy AS superseded
    WHERE keys.id = stored.lang_key_id
      AND keys.lang_key = superseded.lang_key
      AND ((stored.language_code = 'fi' AND stored.translation = superseded.fi)
        OR (stored.language_code = 'en' AND stored.translation = superseded.en))
    RETURNING stored.lang_key_id
)
UPDATE public.system_lang_keys AS keys
SET fi = CASE WHEN keys.fi = superseded.fi THEN NULL ELSE keys.fi END,
    en = CASE WHEN keys.en = superseded.en THEN NULL ELSE keys.en END,
    ch = CASE WHEN keys.ch = superseded.ch THEN NULL ELSE keys.ch END,
    yue = CASE WHEN keys.yue = superseded.yue THEN NULL ELSE keys.yue END,
    updated = now()
FROM superseded_copy AS superseded
WHERE keys.lang_key = superseded.lang_key
  AND (keys.fi = superseded.fi OR keys.en = superseded.en
    OR keys.ch = superseded.ch OR keys.yue = superseded.yue);

-- 2. Add the missing keys, fill only empty columns, and mirror the served Finnish
--    and English into the normalized table where a row is missing.
WITH authored_keys(lang_key, fi, en, ch, yue, creation_spec) AS (
    VALUES
        -- Heading, actions and status (missing_media_check_panel.js).
        ('missing_media_check',
         'Puuttuvat mediatiedostot',
         'Missing media files',
         '缺失的媒体文件',
         '唔見咗嘅媒體檔案',
         'Missing media files check on the media maintenance screen: heading of the section.'),
        ('missing_media_check_description',
         'Tarkistaa, ovatko rivien käyttämät kuvat ja liitteet yhä levyllä. Ei korjaa eikä poista mitään, vaan kertoo mikä puuttuu.',
         'Checks whether the pictures and attachments that rows use are still on disk. It repairs nothing and deletes nothing; it only reports what is missing.',
         '检查各行所使用的图片和附件是否仍在磁盘上。它不会修复或删除任何内容，只报告缺失的文件。',
         '檢查各行用緊嘅圖片同附件係咪仲喺磁碟上。佢唔會修復或者刪除任何嘢，只係報告咩唔見咗。',
         'Missing media files check on the media maintenance screen: explanation under the heading of what the check does, and that it repairs and deletes nothing.'),
        ('missing_media_check_run_now',
         'Tarkista nyt',
         'Check now',
         '立即检查',
         '即刻檢查',
         'Missing media files check on the media maintenance screen: button that starts a check now.'),
        ('missing_media_check_save_settings',
         'Tallenna asetukset',
         'Save settings',
         '保存设置',
         '儲存設定',
         'Missing media files check on the media maintenance screen: button that saves the settings of the check.'),
        ('missing_media_check_settings_saved',
         'Asetukset tallennettu.',
         'Settings saved.',
         '设置已保存。',
         '設定已儲存。',
         'Missing media files check on the media maintenance screen: status after the settings were saved.'),
        ('missing_media_check_running',
         'Tarkistus on käynnissä…',
         'The check is running…',
         '检查进行中…',
         '檢查進行緊…',
         'Missing media files check on the media maintenance screen: status while a check runs.'),
        ('missing_media_check_never_run',
         'Tarkistusta ei ole vielä ajettu.',
         'The check has not run yet.',
         '检查尚未运行。',
         '檢查仲未執行過。',
         'Missing media files check on the media maintenance screen: shown in place of the result when the check has never run.'),
        ('missing_media_check_disabled',
         'Tarkistus on poistettu käytöstä asetuksista.',
         'The check is switched off in the settings.',
         '该检查已在设置中关闭。',
         '呢個檢查喺設定入面已經閂咗。',
         'Missing media files check on the media maintenance screen: status when a check was asked for while the check is switched off in its settings.'),
        ('missing_media_check_settings_problem',
         'Tallennettuja asetuksia ei voitu lukea, joten näkyvissä ovat oletusarvot eikä tarkistusta ajeta. Asetusten tallentaminen korvaa tallennetun arvon.',
         'The stored settings could not be read, so the shipped defaults are shown and the check does not run. Saving the settings replaces the stored value.',
         '无法读取已保存的设置，因此显示的是默认值，检查也不会运行。保存设置会替换已保存的值。',
         '讀取唔到已儲存嘅設定，所以而家顯示緊預設值，檢查亦唔會執行。儲存設定會取代已儲存嘅值。',
         'Missing media files check on the media maintenance screen: notice that the stored settings cannot be read, so the defaults are shown and the check does not run until the settings are saved again.'),
        -- Every setting of the check, in the order the section shows them.
        ('missing_media_check_enabled_setting',
         'Tarkistus käytössä',
         'Check switched on',
         '启用检查',
         '開啟檢查',
         'Missing media files check on the media maintenance screen: setting that switches the whole check on or off.'),
        ('missing_media_check_max_rows_setting',
         'Rivien yläraja yhdessä ajossa',
         'Row limit for one run',
         '单次运行的行数上限',
         '單次執行嘅行數上限',
         'Missing media files check on the media maintenance screen: setting of the most rows one run checks, shared between the datasets.'),
        ('missing_media_check_min_rows_setting',
         'Tarkistettavia rivejä vähintään kustakin aineistosta',
         'Rows checked at least in each dataset',
         '每个数据集至少检查的行数',
         '每個資料集最少檢查嘅行數',
         'Missing media files check on the media maintenance screen: setting of the fewest rows checked in each dataset while the row limit allows it.'),
        ('missing_media_check_sampling_setting',
         'Miten suuren aineiston rivit valitaan',
         'How rows of a large dataset are picked',
         '如何挑选大型数据集中的行',
         '點樣揀大型資料集入面嘅行',
         'Missing media files check on the media maintenance screen: setting of how the rows of a dataset too large to check completely are picked, also shown with the result.'),
        ('missing_media_check_sampling_even',
         'Tasaisesti vanhimmasta uusimpaan',
         'Evenly from oldest to newest',
         '从最旧到最新均匀挑选',
         '由最舊到最新平均咁揀',
         'Missing media files check on the media maintenance screen: sampling choice that spreads the checked rows evenly from the oldest row to the newest.'),
        ('missing_media_check_sampling_random',
         'Satunnaisesti',
         'At random',
         '随机挑选',
         '隨機揀',
         'Missing media files check on the media maintenance screen: sampling choice that picks the checked rows at random.'),
        ('missing_media_check_max_seconds_setting',
         'Aikaraja sekunteina',
         'Time limit in seconds',
         '时间上限（秒）',
         '時間上限（秒）',
         'Missing media files check on the media maintenance screen: setting of the most seconds one run may take.'),
        ('missing_media_check_run_after_update_setting',
         'Tarkista kerran jokaisen päivityksen jälkeen',
         'Check once after every update',
         '每次更新后检查一次',
         '每次更新之後檢查一次',
         'Missing media files check on the media maintenance screen: setting that runs the check once by itself after an application or database update.'),
        ('missing_media_check_run_on_startup_setting',
         'Tarkista jokaisella palvelimen käynnistyksellä',
         'Check at every server start',
         '每次服务器启动时检查',
         '每次伺服器啟動嗰陣檢查',
         'Missing media files check on the media maintenance screen: setting that runs the check every time the server starts.'),
        ('missing_media_check_startup_delay_setting',
         'Odotus palvelimen käynnistyksen jälkeen sekunteina',
         'Wait after the server starts, in seconds',
         '服务器启动后等待的秒数',
         '伺服器啟動之後等候嘅秒數',
         'Missing media files check on the media maintenance screen: setting of how many seconds an automatic check waits after the server has started.'),
        ('missing_media_check_exact_count_setting',
         'Yhden aineiston rivit lasketaan tarkasti enintään',
         'Rows counted exactly in one dataset, at most',
         '每个数据集最多精确计数的行数',
         '每個資料集最多準確計算嘅行數',
         'Missing media files check on the media maintenance screen: setting of how many rows of one dataset are counted exactly; a larger dataset is estimated.'),
        ('missing_media_check_unused_files_setting',
         'Kerro myös tiedostoista, joihin mikään tunnistettu viittaus ei osoita',
         'Also report files no recognised reference uses',
         '同时报告没有被任何已识别引用使用的文件',
         '同時報告冇任何已識別引用用到嘅檔案',
         'Missing media files check on the media maintenance screen: setting that also lists stored files no recognised reference uses, that is no media row and no picture field.'),
        ('missing_media_check_max_reported_missing_setting',
         'Puuttuvia tiedostoja luetellaan enintään',
         'Missing files listed, at most',
         '最多列出的缺失文件数',
         '最多列出嘅唔見咗檔案數目',
         'Missing media files check on the media maintenance screen: setting of how many missing files the stored result lists at most, also the limit of each list of card pictures.'),
        ('missing_media_check_max_reported_unused_setting',
         'Tiedostoja, joihin mikään tunnistettu viittaus ei osoita, luetellaan enintään',
         'Files no recognised reference uses, listed at most',
         '最多列出的没有被任何已识别引用使用的文件数',
         '最多列出嘅冇任何已識別引用用到嘅檔案數目',
         'Missing media files check on the media maintenance screen: setting of how many files no recognised reference uses the stored result lists at most.'),
        -- Summary of the last check (missing_media_check_result_printer.js).
        ('missing_media_check_last_run',
         'Viimeisin tarkistus',
         'Last check',
         '上次检查',
         '上次檢查',
         'Missing media files check on the media maintenance screen: label of the local time the last check finished.'),
        ('missing_media_check_trigger',
         'Käynnistäjä',
         'Started by',
         '启动方式',
         '啟動方式',
         'Missing media files check on the media maintenance screen: label of what started the last check, followed by an administrator, the server start or an update.'),
        ('missing_media_check_trigger_manual',
         'ylläpitäjä',
         'an administrator',
         '管理员',
         '管理員',
         'Missing media files check on the media maintenance screen: shown after Started by when an administrator started the last check.'),
        ('missing_media_check_trigger_startup',
         'palvelimen käynnistys',
         'the server start',
         '服务器启动',
         '伺服器啟動',
         'Missing media files check on the media maintenance screen: shown after Started by when the server start started the last check.'),
        ('missing_media_check_trigger_update',
         'päivitys',
         'an update',
         '更新',
         '更新',
         'Missing media files check on the media maintenance screen: shown after Started by when an application or database update started the last check.'),
        ('missing_media_check_app_version',
         'Sovelluksen versio',
         'Application version',
         '应用程序版本',
         '應用程式版本',
         'Missing media files check on the media maintenance screen: label of the application version the last check ran on.'),
        ('missing_media_check_db_version',
         'Tietokannan versio',
         'Database version',
         '数据库版本',
         '資料庫版本',
         'Missing media files check on the media maintenance screen: label of the database version the last check ran on.'),
        ('missing_media_check_datasets_checked',
         'Tarkistettuja aineistoja',
         'Datasets checked',
         '已检查的数据集',
         '已檢查嘅資料集',
         'Missing media files check on the media maintenance screen: label of how many of the datasets that hold media the last check reached.'),
        ('missing_media_check_rows_checked',
         'Tarkistettuja rivejä',
         'Rows checked',
         '已检查的行数',
         '已檢查嘅行數',
         'Missing media files check on the media maintenance screen: label of how many of the media rows the last check read.'),
        ('missing_media_check_missing_files',
         'Puuttuvia tiedostoja',
         'Missing files',
         '缺失的文件',
         '唔見咗嘅檔案',
         'Missing media files check on the media maintenance screen: label of how many files the last check found missing.'),
        ('missing_media_check_card_pictures_checked',
         'Tarkistettuja korttikuvia',
         'Card pictures checked',
         '已检查的卡片图片',
         '已檢查嘅卡片圖片',
         'Missing media files check on the media maintenance screen: label of how many values of picture fields the last check read, the card picture and every other field a card can show a picture from.'),
        ('missing_media_check_missing_card_pictures',
         'Puuttuvia korttikuvia',
         'Missing card pictures',
         '缺失的卡片图片',
         '唔見咗嘅卡片圖片',
         'Missing media files check on the media maintenance screen: label of how many pictures of picture fields the last check found missing, also the heading of their list in the details.'),
        ('missing_media_check_unused_files',
         'Tiedostoja, joihin mikään tunnistettu viittaus ei osoita',
         'Files no recognised reference uses',
         '没有被任何已识别引用使用的文件',
         '冇任何已識別引用用到嘅檔案',
         'Missing media files check on the media maintenance screen: label of how many stored files no recognised reference uses, that is no media row and no picture field, also the heading of their list.'),
        ('missing_media_check_all_present',
         'Jokainen tarkistettu tiedosto löytyi levyltä.',
         'Every checked file was found on disk.',
         '所有已检查的文件都在磁盘上找到。',
         '所有已檢查嘅檔案都喺磁碟上搵到。',
         'Missing media files check on the media maintenance screen: result when no checked file was missing and every card picture could be checked.'),
        ('missing_media_check_legacy_filename',
         'vanha tiedostonimimuoto',
         'retired filename form',
         '旧的文件名格式',
         '舊嘅檔案名格式',
         'Missing media files check on the media maintenance screen: tag on a missing file whose row stores the retired flat filename form.'),
        ('missing_media_check_unresolved_reference',
         'viittausta ei voi paikantaa levyltä',
         'the reference cannot be placed on disk',
         '无法在磁盘上定位该引用',
         '喺磁碟上定位唔到呢個引用',
         'Missing media files check on the media maintenance screen: tag on a row whose stored reference names no place in storage.'),
        -- Notices about how far the last check reached.
        ('missing_media_check_run_failed',
         'Viimeisin tarkistus epäonnistui ennen kuin se valmistui. Syyt ovat alla olevissa tiedoissa.',
         'The last check failed before it finished. The reasons are in the details below.',
         '上次检查在完成前失败。原因见下方详情。',
         '上次檢查喺完成之前失敗咗。原因喺下面嘅詳情入面。',
         'Missing media files check on the media maintenance screen: notice that the last check failed before it finished, with the reasons in the details.'),
        ('missing_media_check_datasets_exceed_budget',
         'Aineistoja on enemmän kuin työmäärän yläraja sallii rivejä, joten osa aineistoista jäi kokonaan tarkistamatta. Nosta ylärajaa.',
         'There are more datasets than the work limit allows rows, so some datasets were not checked at all. Raise the limit.',
         '数据集数量超过了工作量上限所允许的行数，因此有些数据集完全没有被检查。请提高上限。',
         '資料集嘅數量多過工作量上限容許嘅行數，所以有啲資料集完全冇檢查過。請調高上限。',
         'Missing media files check on the media maintenance screen: notice that there are more datasets than the row limit allows rows, so some datasets were not checked at all.'),
        ('missing_media_check_minimum_not_met',
         'Rivien yläraja oli liian pieni, jotta jokaisesta aineistosta olisi tarkistettu vähimmäismäärä rivejä.',
         'The row limit was too small to check the minimum number of rows in every dataset.',
         '行数上限太小，无法在每个数据集中检查最少行数。',
         '行數上限太細，冇辦法喺每個資料集檢查最少嘅行數。',
         'Missing media files check on the media maintenance screen: notice that the row limit was too small for the minimum number of rows in every dataset.'),
        ('missing_media_check_time_budget_reached',
         'Aikaraja tuli vastaan, joten tarkistus jäi kesken.',
         'The time limit was reached, so the check stopped early.',
         '已达到时间上限，因此检查提前停止。',
         '已經到咗時間上限，所以檢查提早停咗。',
         'Missing media files check on the media maintenance screen: notice that the time limit stopped the last check early.'),
        ('missing_media_check_row_budget_reached',
         'Työmäärän yläraja tuli vastaan: tarkistettiin otos, ei kaikkia rivejä.',
         'The work limit was reached: a sample was checked instead of every row.',
         '已达到工作量上限：检查的是样本，而不是全部行。',
         '已經到咗工作量上限：檢查嘅係樣本，唔係全部行。',
         'Missing media files check on the media maintenance screen: notice that the row limit made the last check read a sample instead of every row.'),
        ('missing_media_check_row_count_estimated',
         'Osa aineistoista on niin suuria, että niiden rivimäärä arvioitiin laskematta, joten niitä ei koskaan ilmoiteta kokonaan tarkistetuiksi.',
         'Some datasets are so large that their rows were estimated instead of counted, so they are never reported as fully checked.',
         '有些数据集太大，其行数是估算而非计数得出的，因此它们永远不会被报告为已完全检查。',
         '有啲資料集太大，佢哋嘅行數係估算出嚟而唔係數出嚟，所以佢哋永遠唔會被報告為完全檢查過。',
         'Missing media files check on the media maintenance screen: notice that some datasets were estimated instead of counted and are therefore never reported as fully checked.'),
        ('missing_media_check_card_pass_incomplete',
         'Korttikuvien tarkistus pysähtyi ennen kuin se oli lukenut jokaisen kuvakentän, joten osa korttikuvista jäi tarkistamatta. Sen pysäytti rivien yläraja, aikaraja tai alla olevissa tiedoissa näkyvä virhe.',
         'The card picture check stopped before it had read every picture field, so some card pictures were not checked. The row limit, the time limit or an error shown in the details below stopped it.',
         '卡片图片检查在读完每个图片字段之前就停止了，因此有些卡片图片没有被检查。导致停止的是行数上限、时间上限或下方详情中显示的错误。',
         '卡片圖片檢查喺讀晒每個圖片欄位之前已經停咗，所以有啲卡片圖片冇檢查到。令佢停低嘅係行數上限、時間上限，或者下面詳情入面顯示嘅錯誤。',
         'Missing media files check on the media maintenance screen: notice that the check of card pictures and the other picture fields stopped before every field was read, because of the row limit, the time limit or an error.'),
        ('missing_media_check_missing_list_truncated',
         'Puuttuvista tiedostoista luetellaan vain ensimmäiset $count.',
         'Only the first $count missing files are listed.',
         '只列出前 $count 个缺失的文件。',
         '只列出頭 $count 個唔見咗嘅檔案。',
         'Missing media files check on the media maintenance screen: notice that only the first $count missing files are listed; $count is a number.'),
        ('missing_media_check_unused_list_truncated',
         'Tiedostoista, joihin mikään tunnistettu viittaus ei osoita, luetellaan vain ensimmäiset $count.',
         'Only the first $count files no recognised reference uses are listed.',
         '只列出前 $count 个没有被任何已识别引用使用的文件。',
         '只列出頭 $count 個冇任何已識別引用用到嘅檔案。',
         'Missing media files check on the media maintenance screen: notice that only the first $count files no recognised reference uses are listed; $count is a number.'),
        ('missing_media_check_unused_walk_incomplete',
         'Aikaraja loppui kesken sellaisten tiedostojen etsinnän, joihin mikään tunnistettu viittaus ei osoita, joten niiden luettelo on vajaa.',
         'The time limit ran out while files no recognised reference uses were being looked for, so their list is incomplete.',
         '查找没有被任何已识别引用使用的文件期间，时间上限已到，因此该列表不完整。',
         '搵緊冇任何已識別引用用到嘅檔案嗰陣，時間上限已經到咗，所以呢份清單唔完整。',
         'Missing media files check on the media maintenance screen: notice that the time limit ran out while files no recognised reference uses were looked for, so their list is incomplete.'),
        ('missing_media_check_unused_withheld_datasets_incomplete',
         'Tiedostoja, joihin mikään tunnistettu viittaus ei osoita, ei etsitty, koska kaikkia aineistoja ei tarkistettu kokonaan. Minkä tahansa aineiston rivi voi osoittaa mihin tahansa kansioon, joten luettelo edellyttää jokaisen aineiston ja jokaisen kuvakentän lukemista kokonaan.',
         'Files no recognised reference uses were not looked for, because not every dataset was checked completely. A row of any dataset can point into any folder, so that list needs every dataset and every picture field read in full.',
         '本次未查找“没有被任何已识别引用使用的文件”，因为并非每个数据集都已完全检查。任何数据集的行都可能指向任何文件夹，因此必须完整读取每个数据集和每个图片字段，才能列出这些文件。',
         '今次冇去搵「冇任何已識別引用用到嘅檔案」，因為唔係每個資料集都完全檢查過。任何資料集嘅行都可能指向任何資料夾，所以一定要完整讀晒每個資料集同每個圖片欄位，先可以列出呢啲檔案。',
         'Missing media files check on the media maintenance screen: notice that files no recognised reference uses were not looked for because not every dataset was checked completely; a row of any dataset can point into any folder.'),
        ('missing_media_check_unused_withheld_card_pass_incomplete',
         'Tiedostoja, joihin mikään tunnistettu viittaus ei osoita, ei etsitty, koska kaikkia kuvakenttiä ei luettu. Minkä tahansa aineiston rivi voi osoittaa mihin tahansa kansioon, joten luettelo edellyttää jokaisen aineiston ja jokaisen kuvakentän lukemista kokonaan.',
         'Files no recognised reference uses were not looked for, because not every picture field was read. A row of any dataset can point into any folder, so that list needs every dataset and every picture field read in full.',
         '本次未查找“没有被任何已识别引用使用的文件”，因为并非每个图片字段都已读取。任何数据集的行都可能指向任何文件夹，因此必须完整读取每个数据集和每个图片字段，才能列出这些文件。',
         '今次冇去搵「冇任何已識別引用用到嘅檔案」，因為唔係每個圖片欄位都讀過。任何資料集嘅行都可能指向任何資料夾，所以一定要完整讀晒每個資料集同每個圖片欄位，先可以列出呢啲檔案。',
         'Missing media files check on the media maintenance screen: notice that files no recognised reference uses were not looked for because the card picture check did not read every picture field; a row of any dataset can point into any folder.'),
        -- The collapsible details of the last check.
        ('missing_media_check_details',
         'Viimeisimmän tarkistuksen tiedot',
         'Details of the last check',
         '上次检查的详情',
         '上次檢查嘅詳情',
         'Missing media files check on the media maintenance screen: title of the collapsible block with the details of the last check.'),
        ('missing_media_check_errors',
         'Virheet',
         'Errors',
         '错误',
         '錯誤',
         'Missing media files check on the media maintenance screen: heading of the list of errors of the last check.'),
        ('missing_media_check_unreached_datasets',
         'Aineistot, joita ei tarkistettu',
         'Datasets that were not checked',
         '未被检查的数据集',
         '冇檢查到嘅資料集',
         'Missing media files check on the media maintenance screen: heading of the list of datasets of which the last check read no row, each with its reason.'),
        ('missing_media_check_unreached_lookup_failed',
         'sen tallennuskansiota ei löytynyt',
         'its storage folder could not be found',
         '找不到其存储文件夹',
         '搵唔到佢嘅儲存資料夾',
         'Missing media files check on the media maintenance screen: reason a dataset was not checked: the storage folder of the dataset could not be found.'),
        ('missing_media_check_unreached_count_failed',
         'sen rivejä ei voitu laskea',
         'its rows could not be counted',
         '无法统计其行数',
         '數唔到佢嘅行數',
         'Missing media files check on the media maintenance screen: reason a dataset was not checked: its rows could not be counted.'),
        ('missing_media_check_unreached_read_failed',
         'sen rivejä ei voitu lukea',
         'its rows could not be read',
         '无法读取其行',
         '讀取唔到佢嘅行',
         'Missing media files check on the media maintenance screen: reason a dataset was not checked: its rows could not be read.'),
        ('missing_media_check_unreached_time_limit',
         'aikaraja loppui ensin',
         'the time limit ran out first',
         '时间上限先到了',
         '時間上限先到咗',
         'Missing media files check on the media maintenance screen: reason a dataset was not checked: the time limit ran out before it.'),
        ('missing_media_check_unreached_no_budget',
         'rivien yläraja ei jättänyt sille rivejä',
         'the row limit left no rows for it',
         '行数上限没有给它留下任何行',
         '行數上限冇留低任何行畀佢',
         'Missing media files check on the media maintenance screen: reason a dataset was not checked: the row limit left no rows for it.'),
        ('missing_media_check_column_dataset',
         'Aineisto',
         'Dataset',
         '数据集',
         '資料集',
         'Missing media files check on the media maintenance screen: column heading of the dataset name in the table of datasets.'),
        ('missing_media_check_column_rows',
         'Rivejä',
         'Rows',
         '行数',
         '行數',
         'Missing media files check on the media maintenance screen: column heading of the number of media rows of a dataset.'),
        ('missing_media_check_column_planned',
         'Suunniteltu',
         'Planned',
         '计划',
         '計劃',
         'Missing media files check on the media maintenance screen: column heading of how many rows of a dataset the check planned to read.'),
        ('missing_media_check_column_checked',
         'Tarkistettu',
         'Checked',
         '已检查',
         '已檢查',
         'Missing media files check on the media maintenance screen: column heading of how many rows of a dataset were actually checked.'),
        ('missing_media_check_column_missing',
         'Puuttuu',
         'Missing',
         '缺失',
         '唔見咗',
         'Missing media files check on the media maintenance screen: column heading of how many files of a dataset were missing.'),
        ('missing_media_check_column_complete',
         'Kokonaan tarkistettu',
         'Fully checked',
         '已完全检查',
         '完全檢查過',
         'Missing media files check on the media maintenance screen: column heading of whether every row of a dataset was checked.'),
        ('missing_media_check_column_unused',
         'Ei tunnistettua viittausta',
         'No recognised reference',
         '无已识别引用',
         '冇已識別引用',
         'Missing media files check on the media maintenance screen: column heading of how many stored files of a dataset no recognised reference uses.'),
        ('missing_media_check_yes',
         'kyllä',
         'yes',
         '是',
         '係',
         'Missing media files check on the media maintenance screen: table value: every row of the dataset was checked.'),
        ('missing_media_check_no',
         'ei',
         'no',
         '否',
         '唔係',
         'Missing media files check on the media maintenance screen: table value: not every row of the dataset was checked.'),
        ('missing_media_check_estimated',
         'arvio',
         'estimated',
         '估算',
         '估算',
         'Missing media files check on the media maintenance screen: tag after a row count that is an estimate.'),
        ('missing_media_check_unused_skipped',
         'ei etsitty',
         'not looked for',
         '未查找',
         '冇搵',
         'Missing media files check on the media maintenance screen: shown in place of the number of files no recognised reference uses, in the summary and in the table of datasets, when they were not looked for because not every row and picture field that could use them was read.'),
        -- The card picture lists of the last check, in the details.
        ('missing_media_check_kept_card_pictures',
         'Toisen rivin kansiosta säilytetyt korttikuvat',
         'Card pictures kept from another row''s folder',
         '来自其他行文件夹并被保留的卡片图片',
         '嚟自其他行資料夾、仍然保留緊嘅卡片圖片',
         'Missing media files check on the media maintenance screen: heading of the list of card pictures whose file lies in the folder of another row and which the card keeps, followed by how many there are.'),
        ('missing_media_check_kept_card_pictures_explanation',
         'Tällainen korttikuva pysyy kortissa silloinkin, kun rivillä on omia kuvia, kunnes ylläpitäjä tyhjentää korttikuvakentän.',
         'Such a card picture stays on its card, even when the row has pictures of its own, until an administrator clears the card picture field.',
         '这类卡片图片会一直留在卡片上，即使该行有自己的图片也是如此，直到管理员清空卡片图片字段为止。',
         '呢類卡片圖片會一直留喺卡片上，就算嗰行有自己嘅圖片都係噉，直到管理員清空卡片圖片欄位為止。',
         'Missing media files check on the media maintenance screen: explanation under the list of card pictures kept from the folder of another row: such a picture stays until an administrator clears the card picture field.'),
        ('missing_media_check_unchecked_card_pictures',
         'Kuvat, joita ei voitu tarkistaa',
         'Pictures that could not be checked',
         '无法检查的图片',
         '檢查唔到嘅圖片',
         'Missing media files check on the media maintenance screen: label of how many pictures of picture fields the last check could not check, because a disk or permission error hid whether their file exists, shown only when there are any; also the heading of their list in the details, followed by how many there are.'),
        ('missing_media_check_unchecked_files',
         'Tiedostot, joita ei voitu tarkistaa',
         'Files that could not be checked',
         '无法检查的文件',
         '檢查唔到嘅檔案',
         'Missing media files check on the media maintenance screen: label of how many gallery and attachment files the last check could not check, because a disk or permission error hid whether the file exists, shown only when there are any; such files are not reported as missing.'),
        ('missing_media_check_unchecked_card_pictures_explanation',
         'Levy- tai käyttöoikeusvirhe esti selvittämästä, onko tiedosto olemassa, joten näitä kuvia ei ilmoiteta puuttuviksi.',
         'A disk or permission error kept the check from telling whether these files exist, so they are not reported as missing.',
         '磁盘或权限错误使检查无法确定这些文件是否存在，因此它们不会被报告为缺失。',
         '磁碟或者權限錯誤令檢查判斷唔到呢啲檔案係咪存在，所以佢哋唔會被報告為唔見咗。',
         'Missing media files check on the media maintenance screen: explanation under the list of pictures that could not be checked: a disk or permission error hid whether the file exists, so it is not reported as missing.'),
        ('missing_media_check_card_list_truncated',
         'Näistä luetellaan vain ensimmäiset $count.',
         'Only the first $count of these are listed.',
         '这里只列出前 $count 项。',
         '呢度只列出頭 $count 項。',
         'Missing media files check on the media maintenance screen: notice under a list of card pictures that only its first $count are listed; $count is a number.'),
        ('missing_media_check_unused_files_note',
         'Pelkästään vapaassa tekstissä, esimerkiksi kuvauksen sisällä, olevaa kuvalinkkiä ei tunnisteta, joten varmista jokainen luettelon tiedosto ennen kuin poistat sen. Tarkistus itse ei poista mitään.',
         'A picture linked only from free text, for example inside a description, is not recognised, so verify each file on this list before you remove it. The check itself never deletes anything.',
         '仅在自由文本中链接的图片，例如描述中的图片，不会被识别，因此在删除此列表中的文件之前，请先逐一核实。检查本身从不删除任何内容。',
         '只喺自由文字入面連結嘅圖片，例如描述入面嘅圖片，唔會被識別，所以刪除呢個清單入面嘅檔案之前，請先逐個核實。檢查本身從來唔會刪除任何嘢。',
         'Missing media files check on the media maintenance screen: note under the list of files no recognised reference uses: a picture linked only from free text is not recognised, so each file is to be verified before removal, and the check deletes nothing.'),
        ('missing_media_check_sampling_seed',
         'Satunnaisuuden siemen',
         'Random seed',
         '随机种子',
         '隨機種子',
         'Missing media files check on the media maintenance screen: label of the number that repeats the random sample of the last check.')
), written_keys AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, ch, yue, creation_spec)
    SELECT lang_key, fi, en, ch, yue, creation_spec
    FROM authored_keys
    ON CONFLICT (lang_key) DO UPDATE
    SET fi = CASE WHEN NULLIF(btrim(existing.fi), '') IS NULL THEN EXCLUDED.fi ELSE existing.fi END,
        en = CASE WHEN NULLIF(btrim(existing.en), '') IS NULL THEN EXCLUDED.en ELSE existing.en END,
        ch = CASE WHEN NULLIF(btrim(existing.ch), '') IS NULL THEN EXCLUDED.ch ELSE existing.ch END,
        yue = CASE WHEN NULLIF(btrim(existing.yue), '') IS NULL THEN EXCLUDED.yue ELSE existing.yue END,
        creation_spec = CASE WHEN NULLIF(btrim(existing.creation_spec), '') IS NULL
                             THEN EXCLUDED.creation_spec ELSE existing.creation_spec END,
        updated = now()
    WHERE NULLIF(btrim(existing.fi), '') IS NULL
       OR NULLIF(btrim(existing.en), '') IS NULL
       OR NULLIF(btrim(existing.ch), '') IS NULL
       OR NULLIF(btrim(existing.yue), '') IS NULL
       OR NULLIF(btrim(existing.creation_spec), '') IS NULL
    RETURNING existing.id, existing.lang_key, existing.fi, existing.en
), served_keys AS (
    -- One statement does not read its own writes, so the keys as they read
    -- after it are the rows written above plus the rest of the authored keys.
    SELECT id, fi, en FROM written_keys
    UNION ALL
    SELECT keys.id, keys.fi, keys.en
    FROM public.system_lang_keys AS keys
    JOIN authored_keys USING (lang_key)
    WHERE keys.lang_key NOT IN (SELECT lang_key FROM written_keys)
)
INSERT INTO public.system_lang_key_translations (
    lang_key_id, language_code, translation, source_kind, review_status
)
SELECT served.id, copy.language_code, copy.translation, 'manual', 'approved'
FROM served_keys AS served
CROSS JOIN LATERAL (VALUES ('fi', served.fi), ('en', served.en)) AS copy(language_code, translation)
JOIN public.system_languages AS languages ON languages.language_code = copy.language_code
WHERE NULLIF(btrim(copy.translation), '') IS NOT NULL
ON CONFLICT (lang_key_id, language_code) DO NOTHING;
-- 20261005000005_seed_row_actor_language_keys.sql
-- Seeds Finnish and English creator/owner labels and the seven group A refusals.
-- Bridges the protected columns and commit 3's request errors with translated UI copy.
-- Exists so the browser can explain those refusals and replace machine-generated
-- labels without overwriting a site's wording. K175 limits new copy to fi/en; K211
-- moved this seed from 000002. Empty values alone are filled, except the exact
-- generated search/sort values listed below. The same file serves fresh packages.
-- VERSION_DB: 9.10.0
-- VERSION_DB_OWNER: 20261005000099_record_database_release_9_10_0.sql

WITH authored_keys(lang_key, fi, en, generated_fi, generated_en, creation_spec) AS (
    VALUES
        ('created_by', 'Luonut', 'Created by', NULL, NULL, 'WL58 creator/owner column interface copy.'),
        ('owner_id', 'Omistaja', 'Owner', NULL, NULL, 'WL58 creator/owner column interface copy.'),
        ('search_for_created_by', 'Etsi luojan mukaan', 'Search by creator', 'Etsi: Created by', 'Search: Created by', 'WL58 creator/owner column interface copy.'),
        ('created_by_asc', 'Luonut, nouseva', 'Created by, ascending', 'Created by, nouseva', 'Created by, ascending', 'WL58 creator/owner column interface copy.'),
        ('created_by_desc', 'Luonut, laskeva', 'Created by, descending', 'Created by, laskeva', 'Created by, descending', 'WL58 creator/owner column interface copy.'),
        ('search_for_owner_id', 'Etsi omistajan mukaan', 'Search by owner', 'Etsi: Owner ID', 'Search: Owner ID', 'WL58 creator/owner column interface copy.'),
        ('owner_id_asc', 'Omistaja, nouseva', 'Owner, ascending', 'Owner ID, nouseva', 'Owner ID, ascending', 'WL58 creator/owner column interface copy.'),
        ('owner_id_desc', 'Omistaja, laskeva', 'Owner, descending', 'Owner ID, laskeva', 'Owner ID, descending', 'WL58 creator/owner column interface copy.'),
        ('error_creator_column_not_editable', 'Rivin luojaa ei voi muuttaa.', 'The row''s creator cannot be changed.', NULL, NULL, '400 refusal reason shown by the request pipeline.'),
        ('error_owner_column_not_editable', 'Rivin omistajaa ei voi muuttaa muokkaamalla. Omistajan siirto tehdään ylläpitotoimintona.', 'The row''s owner cannot be changed by editing. Ownership is transferred as a maintenance action.', NULL, NULL, '400 refusal reason shown by the request pipeline.'),
        ('error_owner_column_protected', 'Luoja- ja omistajasaraketta ei voi poistaa, nimetä uudelleen eikä muuttaa, eikä niiden käyttäjäviittausta voi poistaa tai lisätä toista.', 'The creator and owner columns cannot be deleted, renamed or changed, and their user reference cannot be removed or duplicated.', NULL, NULL, '400 refusal reason shown by the request pipeline.'),
        ('error_reserved_owner_column', 'Sarakenimet created_by ja owner_id on varattu luojalle ja omistajalle. Jätä ne pois tai anna niille kokonaislukutyyppi ilman oletusarvoa; ne voivat viitata vain käyttäjiin.', 'The column names created_by and owner_id are reserved for the creator and owner. Leave them out, or give them an integer type without a default value; they can only reference users.', NULL, NULL, '400 refusal reason shown by the request pipeline.'),
        ('error_trigger_actor_column', 'Automaatio ei voi asettaa riville luojaa eikä omistajaa; ne tulevat aina pyynnön tekijästä.', 'An automation cannot set a row''s creator or owner; they always come from the person making the request.', NULL, NULL, '400 refusal reason shown by the request pipeline.'),
        ('error_row_owner_setting_fixed', 'Tämän aineiston omistajasarake on kiinnitetty, eikä sitä voi vaihtaa asetuksista.', 'This dataset''s owner column is fixed and cannot be changed in the settings.', NULL, NULL, '400 refusal reason shown by the request pipeline.'),
        ('error_internal_table_not_droppable', 'Tämä on sovelluksen sisäinen taulu, eikä sitä voi poistaa.', 'This is an internal application table and cannot be deleted.', NULL, NULL, '400 refusal reason shown by the request pipeline.')
), written_keys AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, creation_spec)
    SELECT lang_key, fi, en, creation_spec FROM authored_keys
    ON CONFLICT (lang_key) DO UPDATE
    SET fi = CASE WHEN NULLIF(btrim(existing.fi), '') IS NULL OR existing.fi =
                       (SELECT generated_fi FROM authored_keys WHERE lang_key = EXCLUDED.lang_key)
                  THEN EXCLUDED.fi ELSE existing.fi END,
        en = CASE WHEN NULLIF(btrim(existing.en), '') IS NULL OR existing.en =
                       (SELECT generated_en FROM authored_keys WHERE lang_key = EXCLUDED.lang_key)
                  THEN EXCLUDED.en ELSE existing.en END,
        creation_spec = CASE WHEN NULLIF(btrim(existing.creation_spec), '') IS NULL
                             THEN EXCLUDED.creation_spec ELSE existing.creation_spec END,
        updated = now()
    WHERE NULLIF(btrim(existing.fi), '') IS NULL OR NULLIF(btrim(existing.en), '') IS NULL
       OR NULLIF(btrim(existing.creation_spec), '') IS NULL
       OR (existing.fi = (SELECT generated_fi FROM authored_keys WHERE lang_key = EXCLUDED.lang_key) AND existing.fi IS DISTINCT FROM EXCLUDED.fi)
       OR (existing.en = (SELECT generated_en FROM authored_keys WHERE lang_key = EXCLUDED.lang_key) AND existing.en IS DISTINCT FROM EXCLUDED.en)
    RETURNING existing.id, existing.lang_key, existing.fi, existing.en
), served_keys AS (
    -- A statement sees the written rows through RETURNING, not a table re-read.
    SELECT id, lang_key, fi, en FROM written_keys
    UNION ALL
    SELECT keys.id, keys.lang_key, keys.fi, keys.en FROM public.system_lang_keys AS keys
    JOIN authored_keys USING (lang_key) WHERE keys.lang_key NOT IN (SELECT lang_key FROM written_keys)
)
INSERT INTO public.system_lang_key_translations AS existing
    (lang_key_id, language_code, translation, source_kind, review_status)
SELECT served.id, copy.language_code, copy.translation, 'manual', 'approved'
  FROM served_keys AS served
 CROSS JOIN LATERAL (VALUES ('fi', served.fi), ('en', served.en)) AS copy(language_code, translation)
 JOIN public.system_languages AS languages ON languages.language_code = copy.language_code
 WHERE NULLIF(btrim(copy.translation), '') IS NOT NULL
ON CONFLICT (lang_key_id, language_code) DO UPDATE
   SET translation = EXCLUDED.translation, source_kind = 'manual', review_status = 'approved'
 WHERE NULLIF(btrim(existing.translation), '') IS NULL
    OR (existing.translation IS DISTINCT FROM EXCLUDED.translation AND existing.translation = (
        SELECT CASE existing.language_code WHEN 'fi' THEN authored.generated_fi ELSE authored.generated_en END
          FROM authored_keys AS authored JOIN served_keys AS served USING (lang_key)
         WHERE served.id = existing.lang_key_id));
-- Seeds Finnish and English account-name copy (WL132, K175/K203/K205).
-- Connects the account rule, sign-in/profile flows and settings with reviewed translations.
-- Existing reviewed wording is preserved in both translation stores.
-- VERSION_DB: 9.10.0
-- VERSION_DB_OWNER: 20261005000099_record_database_release_9_10_0.sql

WITH authored_keys(lang_key, fi, en) AS (
    VALUES
        ('error_admin_display_name_equals_login_name', 'Ylläpitäjän näyttönimen on oltava eri kuin kirjautumisnimi.', 'An administrator’s display name must differ from the login name.'),
        ('error_user_display_name_equals_login_name', 'Tällä sivustolla näyttönimen on oltava eri kuin kirjautumisnimi.', 'On this site the display name must differ from the login name.'),
        ('username_exists', 'Näyttönimi on jo käytössä.', 'The display name is already in use.'),
        ('error_identity_edit_requires_administrator', 'Vain ylläpitäjä voi muokata käyttäjä- ja oikeustietoja tässä editorissa.', 'Only an administrator may edit account and permission data in this editor.'),
        ('login_name', 'Kirjautumisnimi', 'Login name'),
        ('display_name', 'Näyttönimi', 'Display name'),
        ('login_name_help', 'Kirjautumisnimeä käytetään vain kirjautumiseen. Muut eivät näe sitä.', 'The login name is used only to sign in. Other people cannot see it.'),
        ('display_name_help', 'Näyttönimi näkyy muille käyttäjille.', 'The display name is visible to other people.'),
        ('login_name_exists', 'Kirjautumisnimi on jo käytössä.', 'The login name is already in use.'),
        ('login_name_invalid', 'Kirjautumisnimen on alettava kirjaimella tai numerolla. Käytä vain kirjaimia, numeroita, alaviivaa, pistettä tai yhdysmerkkiä.', 'Start the login name with a letter or number. Use only letters, numbers, underscores, dots or hyphens.'),
        ('login_name_reserved', 'Tämä kirjautumisnimi on varattu järjestelmälle.', 'This login name is reserved for the system.'),
        ('login_name_fixed', 'Tämän ohjelmatilin kirjautumisnimeä ei voi vaihtaa.', 'This program account has a fixed login name.'),
        ('change_login_name', 'Vaihda kirjautumisnimi', 'Change login name'),
        ('new_login_name', 'Uusi kirjautumisnimi', 'New login name'),
        ('current_password', 'Nykyinen salasana', 'Current password'),
        ('current_password_required', 'Anna nykyinen salasana.', 'Enter your current password.'),
        ('profile_password_rate_limited', 'Nykyistä salasanaa on yritetty väärin kolme kertaa viidessä minuutissa. Odota ennen uutta yritystä.', 'The current password was entered incorrectly three times in five minutes. Wait before trying again.'),
        ('current_password_incorrect', 'Nykyinen salasana on väärä.', 'The current password is incorrect.'),
        ('login_name_change_help', 'Anna nykyinen salasana. Muut kirjautumisesi päättyvät nimen vaihdon jälkeen.', 'Enter your current password. Your other sign-ins end after the name changes.'),
        ('login_name_changed', 'Kirjautumisnimi vaihdettu.', 'Login name changed.'),
        ('login_name_change_use_profile', 'Vaihda oma kirjautumisnimesi profiilisivulla nykyisellä salasanallasi.', 'Change your own login name in your profile using your current password.'),
        ('login_name_change_failed', 'Kirjautumisnimeä ei voitu vaihtaa. Yritä uudelleen.', 'The login name could not be changed. Try again.'),
        ('login_name_change_rate_limited', 'Voit yrittää kirjautumisnimen vaihtoa kolme kertaa viidessä minuutissa. Odota ennen uutta yritystä.', 'You may try to change the login name three times in five minutes. Wait before trying again.'),
        ('login_name_change_notice_subject', 'Kirjautumisnimesi on vaihdettu', 'Your login name has changed'),
        ('login_name_change_notice_body', 'Tilisi kirjautumisnimi on vaihdettu. Jos et tehnyt muutosta, ota yhteyttä sivuston ylläpitäjään.', 'Your account’s login name has changed. If you did not make this change, contact the site administrator.'),
        ('notice_email_sent', 'Ilmoitus lähetettiin sähköpostiisi.', 'A notice was sent to your email.'),
        ('notice_email_failed', 'Muutos tallennettiin, mutta sähköpostia ei voitu lähettää.', 'The change was saved, but the email could not be sent.'),
        ('notice_email_not_configured', 'Muutos tallennettiin. Sähköposti-ilmoitus ei ole käytössä.', 'The change was saved. Email notices are not configured.'),
        ('registration_welcome_subject', 'Tervetuloa', 'Welcome'),
        ('registration_welcome_body', 'Tilisi on luotu. Kirjautumisnimesi:', 'Your account has been created. Your login name:'),
        ('registration_email_sent', 'Tili luotiin ja tervetuloviesti lähetettiin sähköpostiisi.', 'The account was created and a welcome email was sent.'),
        ('registration_email_failed', 'Tili luotiin, mutta tervetuloviestiä ei voitu lähettää.', 'The account was created, but the welcome email could not be sent.'),
        ('registration_email_not_configured', 'Tili luotiin ilman tervetuloviestiä.', 'The account was created without a welcome email.'),
        ('login_name_or_email', 'Kirjautumisnimi tai sähköposti', 'Login name or email'),
        ('password_reset_send_attempted', 'Jos tili löytyy, yritämme lähettää palautuskoodin. Voit pyytää uuden koodin.', 'If the account exists, we will try to send a recovery code. You can request a new code.'),
        ('password_reset_login_name', 'Tilisi kirjautumisnimi: $login_name', 'Your account’s login name: $login_name'),
        ('sign_out_other_devices', 'Kirjaudu ulos muilta laitteilta', 'Sign out other devices'),
        ('sign_out_other_devices_help', 'Anna nykyinen salasana. Tämä kirjautuminen jatkuu, ja muut laitteet kirjautuvat ulos seuraavalla pyynnöllä.', 'Enter your current password. This sign-in continues; other devices sign out on their next request.'),
        ('other_devices_signed_out', 'Muut kirjautumisesi on päätetty. Tämä kirjautuminen jatkuu.', 'Your other sign-ins have ended. This sign-in continues.'),
        ('sign_out_other_devices_failed', 'Muita kirjautumisia ei voitu päättää. Yritä uudelleen.', 'Your other sign-ins could not be ended. Try again.'),
        ('display_name_may_equal_login_name', 'Näyttönimi saa olla sama kuin kirjautumisnimi', 'Display name may equal login name'),
        ('display_name_may_equal_login_name_help', 'Koskee tavallisia käyttäjiä. Ylläpitäjän nimet ovat aina eri. Kun asetus poistetaan käytöstä, olemassa olevat samat nimet säilyvät, kunnes käyttäjä muuttaa nimeään.', 'Applies to ordinary users. Administrators always use different names. Turning this off preserves existing equal names until a user changes a name.'),
        ('account_names_may_be_same', 'Saa olla sama', 'May be the same'),
        ('first_run_name_choice_invalid', 'Valitse, saavatko tavallisen käyttäjän nimet olla samat.', 'Choose whether ordinary users may use equal names.'),
        ('account_names_must_differ', 'On oltava eri', 'Must be different')
), written_keys AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, creation_spec)
    SELECT lang_key, fi, en, 'WL132 account name copy.' FROM authored_keys
    ON CONFLICT (lang_key) DO UPDATE
       SET fi = CASE WHEN NULLIF(btrim(existing.fi), '') IS NULL THEN EXCLUDED.fi ELSE existing.fi END,
           en = CASE WHEN NULLIF(btrim(existing.en), '') IS NULL THEN EXCLUDED.en ELSE existing.en END,
           creation_spec = CASE WHEN NULLIF(btrim(existing.creation_spec), '') IS NULL
                                THEN EXCLUDED.creation_spec ELSE existing.creation_spec END,
           updated = now()
     WHERE NULLIF(btrim(existing.fi), '') IS NULL OR NULLIF(btrim(existing.en), '') IS NULL
        OR NULLIF(btrim(existing.creation_spec), '') IS NULL
    RETURNING existing.id, existing.lang_key, existing.fi, existing.en
), served_keys AS (
    SELECT id, lang_key, fi, en FROM written_keys
    UNION ALL
    SELECT keys.id, keys.lang_key, keys.fi, keys.en FROM public.system_lang_keys AS keys
    JOIN authored_keys USING (lang_key) WHERE keys.lang_key NOT IN (SELECT lang_key FROM written_keys)
)
INSERT INTO public.system_lang_key_translations AS existing
    (lang_key_id, language_code, translation, source_kind, review_status)
SELECT served.id, copy.language_code, copy.translation, 'manual', 'approved'
  FROM served_keys AS served
 CROSS JOIN LATERAL (VALUES ('fi', served.fi), ('en', served.en)) AS copy(language_code, translation)
 JOIN public.system_languages AS languages ON languages.language_code = copy.language_code
 WHERE NULLIF(btrim(copy.translation), '') IS NOT NULL
ON CONFLICT (lang_key_id, language_code) DO UPDATE
   SET translation = EXCLUDED.translation, source_kind = 'manual', review_status = 'approved'
 WHERE NULLIF(btrim(existing.translation), '') IS NULL;
-- 20261005000022_seed_favorites_language_keys.sql
-- Seeds Finnish and English personal favorite actions and labels.
-- Connects the administrator quick list and tool stars to translated copy.
-- Exists to keep favorites multilingual without overwriting reviewed site wording.
-- VERSION_DB: 9.10.0
-- VERSION_DB_OWNER: 20261005000099_record_database_release_9_10_0.sql

WITH authored_keys(lang_key, fi, en) AS (
    VALUES
        ('favorites_heading', 'Suosikit', 'Favorites'),
        ('favorite_add', 'Lisää suosikkeihin', 'Add to favorites'),
        ('favorite_remove', 'Poista suosikeista', 'Remove from favorites'),
        ('favorite_save_failed', 'Suosikkia ei voitu tallentaa. Yritä uudelleen.', 'The favorite could not be saved. Try again.'),
        ('system_favorites', 'Suosikit', 'Favorites')
), written_keys AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, creation_spec)
    SELECT lang_key, fi, en, 'WL142 personal favorites copy.' FROM authored_keys
    ON CONFLICT (lang_key) DO UPDATE
       SET fi = CASE WHEN NULLIF(btrim(existing.fi), '') IS NULL THEN EXCLUDED.fi ELSE existing.fi END,
           en = CASE WHEN NULLIF(btrim(existing.en), '') IS NULL THEN EXCLUDED.en ELSE existing.en END,
           creation_spec = CASE WHEN NULLIF(btrim(existing.creation_spec), '') IS NULL
                                THEN EXCLUDED.creation_spec ELSE existing.creation_spec END,
           updated = now()
     WHERE NULLIF(btrim(existing.fi), '') IS NULL OR NULLIF(btrim(existing.en), '') IS NULL
        OR NULLIF(btrim(existing.creation_spec), '') IS NULL
    RETURNING existing.id, existing.lang_key, existing.fi, existing.en
), served_keys AS (
    SELECT id, lang_key, fi, en FROM written_keys
    UNION ALL
    SELECT keys.id, keys.lang_key, keys.fi, keys.en FROM public.system_lang_keys AS keys
    JOIN authored_keys USING (lang_key) WHERE keys.lang_key NOT IN (SELECT lang_key FROM written_keys)
)
INSERT INTO public.system_lang_key_translations AS existing
    (lang_key_id, language_code, translation, source_kind, review_status)
SELECT served.id, copy.language_code, copy.translation, 'manual', 'approved'
  FROM served_keys AS served
 CROSS JOIN LATERAL (VALUES ('fi', served.fi), ('en', served.en)) AS copy(language_code, translation)
 JOIN public.system_languages AS languages ON languages.language_code = copy.language_code
 WHERE NULLIF(btrim(copy.translation), '') IS NOT NULL
ON CONFLICT (lang_key_id, language_code) DO UPDATE
   SET translation = EXCLUDED.translation, source_kind = 'manual', review_status = 'approved'
 WHERE NULLIF(btrim(existing.translation), '') IS NULL;
-- 20261005000033_seed_front_page_language_keys.sql
-- Seeds Finnish and English front page actions and labels.
-- Connects the front page and its administrator editor to translated copy.
-- Exists to keep the front page multilingual without overwriting reviewed site wording.
-- VERSION_DB: 9.10.0
-- VERSION_DB_OWNER: 20261005000099_record_database_release_9_10_0.sql

WITH authored_keys(lang_key, fi, en) AS (
    VALUES
        ('front_page', 'Etusivu', 'Home'),
        ('front_page_settings', 'Etusivun asetukset', 'Home settings'),
        ('front_page_common', 'Yhteinen etusivu', 'Common home'),
        ('front_page_user_scope', 'Käyttäjän etusivu', 'User home'),
        ('front_page_inherits', 'Käyttää yhteistä etusivua', 'Inherits common home'),
        ('front_page_reset', 'Palauta yhteiseen', 'Reset to common'),
        ('front_page_copy_common', 'Kopioi yhteinen', 'Copy common'),
        ('front_page_add_block', 'Lisää lohko', 'Add block'),
        ('front_page_result_limit', 'Rivien määrä', 'Row limit'),
        ('front_page_show_all', 'Näytä kaikki', 'Show all'),
        ('front_page_no_results', 'Ei tuloksia', 'No results'),
        ('front_page_load_failed', 'Etusivua ei voitu ladata. Yritä uudelleen.', 'Home could not be loaded. Try again.'),
        ('front_page_background', 'Taustakuva', 'Background image'),
        ('front_page_remove_background', 'Poista taustakuva', 'Remove background'),
        ('front_page_default_not_saved', 'Oletuslista, ei tallennettu', 'Default list, not saved'),
        ('front_page_hidden_for_user', 'Käyttäjä ei voi lukea tätä aineistoa', 'This user cannot read this dataset'),
        ('front_page_save_conflict', 'Etusivu muuttui. Lataa uudelleen ennen tallennusta.', 'Home changed. Reload before saving.'),
        ('front_page_enabled', 'Erillinen etusivu', 'Separate home page'),
        ('front_page_button_shows_site_name', 'Sivuston nimi etusivupainikkeessa', 'Site name on the Home button'),
        ('front_page_open', 'Avaa etusivu', 'Open Home'),
        ('front_page_reload', 'Lataa uudelleen', 'Reload'),
        ('front_page_loaded', 'Etusivun asetukset ladattu.', 'Home settings loaded.'),
        ('front_page_move_up', 'Siirrä ylös', 'Move up'),
        ('front_page_move_down', 'Siirrä alas', 'Move down'),
        ('front_page_remove_block', 'Poista lohko', 'Remove block'),
        ('front_page_blocks_help', 'Enintään 20 lohkoa. Jokaisessa voi näyttää 1–20 uusinta riviä. Tyhjä lista palauttaa oletuksen.', 'Up to 20 blocks, each showing 1–20 newest rows. An empty list restores the default.'),
        ('front_page_find_user', 'Etsi käyttäjä näyttönimellä', 'Find a user by display name'),
        ('front_page_choose_user', 'Valitse käyttäjä etusivun valikosta.', 'Choose a user from the home scope menu.'),
        ('front_page_no_users', 'Näyttönimellä ei löytynyt käyttäjiä.', 'No users found by that display name.'),
        ('front_page_user_search_failed', 'Käyttäjiä ei voitu hakea. Yritä uudelleen.', 'User search failed. Try again.'),
        ('front_page_limit_invalid', 'Rivien määrän on oltava kokonaisluku 1–20.', 'The row limit must be a whole number from 1 to 20.'),
        ('front_page_blocks_invalid', 'Valitse enintään 20 eri aineistoa, joissa on uusimmat rivit -lajittelu.', 'Choose up to 20 different datasets that support newest-row sorting.'),
        ('front_page_save_failed', 'Etusivun asetuksia ei voitu tallentaa. Muutokset ovat edelleen lomakkeessa.', 'Home settings could not be saved. Your changes are still in the form.'),
        ('front_page_refresh_failed', 'Muutokset tallennettiin, mutta asetuksia ei voitu ladata. Lataa uudelleen ennen seuraavaa tallennusta.', 'Changes were saved, but settings could not be loaded. Reload before saving again.'),
        ('front_page_discard_changes', 'Hylätäänkö tallentamattomat muutokset?', 'Discard unsaved changes?'),
        ('front_page_discard', 'Hylkää muutokset', 'Discard changes'),
        ('front_page_upload_background', 'Valitse taustakuvatiedosto', 'Choose a background image file'),
        ('front_page_background_help', 'Sivuston yhteinen taustakuva. PNG, JPEG tai WebP, alle 10 Mt. Valitse kuvan kohdistuspiste prosentteina.', 'One background for the site. PNG, JPEG or WebP, under 10 MB. Set its focal point as percentages.'),
        ('front_page_background_picker_help', 'Valitse kuva sivuston yhteiseksi etusivun taustaksi liittämällä kuvapalvelun kuvasivun osoite.', 'Paste a provider photo-page URL to choose a shared Home background for the site.'),
        ('front_page_background_error', 'Tallennettu taustakuva-asetus on virheellinen. Vaihda kuva tai poista se.', 'The saved background setting is invalid. Replace or remove it.'),
        ('front_page_background_invalid', 'Valitse PNG-, JPEG- tai WebP-kuva, jonka koko on alle 10 Mt.', 'Choose a PNG, JPEG or WebP image under 10 MB.'),
        ('front_page_background_save_failed', 'Taustakuvaa ei voitu tallentaa. Tarkista kuva ja yritä uudelleen.', 'The background could not be saved. Check the image and try again.'),
        ('front_page_focal_x', 'Kohdistuspiste vasemmalta (%)', 'Focal point from the left (%)'),
        ('front_page_focal_y', 'Kohdistuspiste ylhäältä (%)', 'Focal point from the top (%)'),
        ('front_page_focal_invalid', 'Kohdistuspisteen arvojen on oltava 0–100 prosenttia.', 'Focal point values must be from 0 to 100 percent.'),
        ('system_front_page_blocks', 'Etusivun lohkot', 'Home blocks')
), written_keys AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, creation_spec)
    SELECT lang_key, fi, en, 'WL143 front page copy.' FROM authored_keys
    ON CONFLICT (lang_key) DO UPDATE
       SET fi = CASE WHEN NULLIF(btrim(existing.fi), '') IS NULL THEN EXCLUDED.fi ELSE existing.fi END,
           en = CASE WHEN NULLIF(btrim(existing.en), '') IS NULL THEN EXCLUDED.en ELSE existing.en END,
           creation_spec = CASE WHEN NULLIF(btrim(existing.creation_spec), '') IS NULL
                                THEN EXCLUDED.creation_spec ELSE existing.creation_spec END,
           updated = now()
     WHERE NULLIF(btrim(existing.fi), '') IS NULL OR NULLIF(btrim(existing.en), '') IS NULL
        OR NULLIF(btrim(existing.creation_spec), '') IS NULL
    RETURNING existing.id, existing.lang_key, existing.fi, existing.en
), served_keys AS (
    SELECT id, lang_key, fi, en FROM written_keys
    UNION ALL
    SELECT keys.id, keys.lang_key, keys.fi, keys.en FROM public.system_lang_keys AS keys
    JOIN authored_keys USING (lang_key) WHERE keys.lang_key NOT IN (SELECT lang_key FROM written_keys)
)
INSERT INTO public.system_lang_key_translations AS existing
    (lang_key_id, language_code, translation, source_kind, review_status)
SELECT served.id, copy.language_code, copy.translation, 'manual', 'approved'
  FROM served_keys AS served
 CROSS JOIN LATERAL (VALUES ('fi', served.fi), ('en', served.en)) AS copy(language_code, translation)
 JOIN public.system_languages AS languages ON languages.language_code = copy.language_code
 WHERE NULLIF(btrim(copy.translation), '') IS NOT NULL
ON CONFLICT (lang_key_id, language_code) DO UPDATE
   SET translation = EXCLUDED.translation, source_kind = 'manual', review_status = 'approved'
 WHERE NULLIF(btrim(existing.translation), '') IS NULL;
-- 20261005000036_seed_row_group_classification_language_keys.sql
-- Seeds Finnish and English classification labels and the future administrator window name.
-- Connects the category ribbon and classification types to translated copy.
-- Exists to keep classifications multilingual without overwriting reviewed site wording.
-- VERSION_DB: 9.10.0
-- VERSION_DB_OWNER: 20261005000099_record_database_release_9_10_0.sql

WITH authored_keys(lang_key, fi, en) AS (
    VALUES
        ('row_group_categories', 'Kategoriat', 'Categories'),
        ('row_group_class_single', 'Luokka – yksi arvo', 'Class – one value'),
        ('row_group_category_multiple', 'Kategoria – useita arvoja', 'Category – several values'),
        ('row_group_classes_and_categories', 'Luokat ja kategoriat', 'Classes and categories'),
        ('system_row_group_classifications', 'Luokittelut', 'Classifications')
), written_keys AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, creation_spec)
    SELECT lang_key, fi, en, 'WL103 classification copy; S3 window texts are seeded separately.' FROM authored_keys
    ON CONFLICT (lang_key) DO UPDATE
       SET fi = CASE WHEN NULLIF(btrim(existing.fi), '') IS NULL THEN EXCLUDED.fi ELSE existing.fi END,
           en = CASE WHEN NULLIF(btrim(existing.en), '') IS NULL THEN EXCLUDED.en ELSE existing.en END,
           creation_spec = CASE WHEN NULLIF(btrim(existing.creation_spec), '') IS NULL
                                THEN EXCLUDED.creation_spec ELSE existing.creation_spec END,
           updated = now()
     WHERE NULLIF(btrim(existing.fi), '') IS NULL OR NULLIF(btrim(existing.en), '') IS NULL
        OR NULLIF(btrim(existing.creation_spec), '') IS NULL
    RETURNING existing.id, existing.lang_key, existing.fi, existing.en
), served_keys AS (
    SELECT id, lang_key, fi, en FROM written_keys
    UNION ALL
    SELECT keys.id, keys.lang_key, keys.fi, keys.en FROM public.system_lang_keys AS keys
    JOIN authored_keys USING (lang_key) WHERE keys.lang_key NOT IN (SELECT lang_key FROM written_keys)
)
INSERT INTO public.system_lang_key_translations AS existing
    (lang_key_id, language_code, translation, source_kind, review_status)
SELECT served.id, copy.language_code, copy.translation, 'manual', 'approved'
  FROM served_keys AS served
 CROSS JOIN LATERAL (VALUES ('fi', served.fi), ('en', served.en)) AS copy(language_code, translation)
 JOIN public.system_languages AS languages ON languages.language_code = copy.language_code
 WHERE NULLIF(btrim(copy.translation), '') IS NOT NULL
ON CONFLICT (lang_key_id, language_code) DO UPDATE
   SET translation = EXCLUDED.translation, source_kind = 'manual', review_status = 'approved'
 WHERE NULLIF(btrim(existing.translation), '') IS NULL;
-- 20261005000038_seed_row_group_window_language_keys.sql
-- Seeds Finnish and English administrator classification-window copy.
-- Connects names, assignments and recoverable editor failures to translated copy.
-- Exists to keep classifications multilingual without overwriting reviewed site wording.
-- VERSION_DB: 9.10.0
-- VERSION_DB_OWNER: 20261005000099_record_database_release_9_10_0.sql

WITH authored_keys(lang_key, fi, en) AS (
    VALUES
        ('row_group_window_name_fi', 'Nimi suomeksi', 'Finnish name'),
        ('row_group_window_name_en', 'Nimi englanniksi', 'English name'),
        ('row_group_window_slug', 'Pysyvä tunniste', 'Permanent identifier'),
        ('row_group_window_type', 'Tyyppi', 'Type'),
        ('row_group_window_order', 'Järjestys', 'Order'),
        ('row_group_window_enabled', 'Käytössä', 'Enabled'),
        ('row_group_window_edit_names', 'Muokkaa nimeä ja asetuksia', 'Edit name and settings'),
        ('row_group_window_new_heading', 'Uusi luokittelu', 'New heading'),
        ('row_group_window_new_value', 'Uusi arvo', 'New value'),
        ('row_group_window_without_heading', 'Ilman luokittelua', 'Without a heading'),
        ('row_group_window_names_only', 'Valitse rivejä kohdistamista varten. Voit nyt muokata nimiä ja asetuksia.', 'Select rows to assign values. You can currently edit names and settings.'),
        ('row_group_window_selected_rows', 'Kohdista arvot valituille riveille', 'Assign values to the selected rows'),
        ('row_group_window_mixed', 'Osalla riveistä', 'On some rows'),
        ('row_group_window_clear_assignment', 'Tyhjennä tämän luokan arvot valituilta riveiltä', 'Clear this class on the selected rows'),
        ('row_group_window_maximum_rows', 'Valitse enintään 200 riviä kerralla.', 'Select at most 200 rows at a time.'),
        ('row_group_window_invalid_response', 'Palvelimen vastaus oli puutteellinen. Luokituksia ei voitu vahvistaa.', 'The server response was incomplete. Classifications could not be verified.'),
        ('row_group_window_load_failed', 'Luokkia ja kategorioita ei voitu ladata. Sulje ikkuna ja yritä uudelleen.', 'Classes and categories could not be loaded. Close the window and try again.'),
        ('row_group_window_save_failed', 'Tallennus ei onnistunut. Muokkaukset säilyivät; tarkista nimet ja tunnisteet ja yritä uudelleen. Jo tallennetut muutokset jäävät voimaan.', 'Saving failed. Your draft was kept; check names and identifiers and try again. Changes already saved remain in effect.')
), written_keys AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, creation_spec)
    SELECT lang_key, fi, en, 'WL103 S3 administrator classification window; Finnish and English copy (K175).' FROM authored_keys
    ON CONFLICT (lang_key) DO UPDATE
       SET fi = CASE WHEN NULLIF(btrim(existing.fi), '') IS NULL THEN EXCLUDED.fi ELSE existing.fi END,
           en = CASE WHEN NULLIF(btrim(existing.en), '') IS NULL THEN EXCLUDED.en ELSE existing.en END,
           creation_spec = CASE WHEN NULLIF(btrim(existing.creation_spec), '') IS NULL
                                THEN EXCLUDED.creation_spec ELSE existing.creation_spec END,
           updated = now()
     WHERE NULLIF(btrim(existing.fi), '') IS NULL OR NULLIF(btrim(existing.en), '') IS NULL
        OR NULLIF(btrim(existing.creation_spec), '') IS NULL
    RETURNING existing.id, existing.lang_key, existing.fi, existing.en
), served_keys AS (
    SELECT id, lang_key, fi, en FROM written_keys
    UNION ALL
    SELECT keys.id, keys.lang_key, keys.fi, keys.en FROM public.system_lang_keys AS keys
    JOIN authored_keys USING (lang_key) WHERE keys.lang_key NOT IN (SELECT lang_key FROM written_keys)
)
INSERT INTO public.system_lang_key_translations AS existing
    (lang_key_id, language_code, translation, source_kind, review_status)
SELECT served.id, copy.language_code, copy.translation, 'manual', 'approved'
  FROM served_keys AS served
 CROSS JOIN LATERAL (VALUES ('fi', served.fi), ('en', served.en)) AS copy(language_code, translation)
 JOIN public.system_languages AS languages ON languages.language_code = copy.language_code
 WHERE NULLIF(btrim(copy.translation), '') IS NOT NULL
ON CONFLICT (lang_key_id, language_code) DO UPDATE
   SET translation = EXCLUDED.translation, source_kind = 'manual', review_status = 'approved'
 WHERE NULLIF(btrim(existing.translation), '') IS NULL;
-- 20261005000039_seed_row_group_panel_language_keys.sql
-- Seeds Finnish and English category-panel guidance and shared selected-tag actions.
-- Connects category disclosures and zero-result recovery to served translations.
-- Preserves reviewed site copy; this migration is source only until an authorized upgrade.
-- VERSION_DB: 9.10.0
-- VERSION_DB_OWNER: 20261005000099_record_database_release_9_10_0.sql

WITH authored_keys(lang_key, fi, en) AS (
    VALUES
        ('row_group_categories_hint', 'Saman otsikon valinnat laajentavat hakua, eri otsikoiden valinnat rajaavat sitä.', 'Choices under one heading widen the search; choices under different headings narrow it.'),
        ('row_group_match_any_hint', 'Näytetään rivit, joissa on jokin valituista arvoista.', 'Shows rows that have any of the selected values.'),
        ('row_group_single_value_hint', 'Rivillä on tässä yksi arvo. Voit valita hakuun useita arvoja.', 'A row has one value here. You can select several values to search.'),
        ('row_group_selected_count', 'valittu', 'selected'),
        ('row_group_no_name_matches', 'Ei osumia.', 'No matches.'),
        ('row_group_selection_limit', 'Voit valita enintään 20 kategoria-arvoa. Poista valinta ennen uuden lisäämistä.', 'You can select up to 20 category values. Remove a selection before adding another.'),
        ('row_group_no_results_hint', 'Valinnoillasi ei löytynyt tuloksia. Poista jokin valinta tai tyhjennä kaikki.', 'No results match your selections. Remove a filter or clear all.'),
        ('selected_filters', 'Valitut:', 'Selected:'),
        ('clear_all', 'Tyhjennä kaikki', 'Clear all')
), written_keys AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, creation_spec)
    SELECT lang_key, fi, en, 'WL103 S1/S2 category panel and selected filters copy.' FROM authored_keys
    ON CONFLICT (lang_key) DO UPDATE
       SET fi = CASE WHEN NULLIF(btrim(existing.fi), '') IS NULL THEN EXCLUDED.fi ELSE existing.fi END,
           en = CASE WHEN NULLIF(btrim(existing.en), '') IS NULL THEN EXCLUDED.en ELSE existing.en END,
           creation_spec = CASE WHEN NULLIF(btrim(existing.creation_spec), '') IS NULL
                                THEN EXCLUDED.creation_spec ELSE existing.creation_spec END,
           updated = now()
     WHERE NULLIF(btrim(existing.fi), '') IS NULL OR NULLIF(btrim(existing.en), '') IS NULL
        OR NULLIF(btrim(existing.creation_spec), '') IS NULL
    RETURNING existing.id, existing.lang_key, existing.fi, existing.en
), served_keys AS (
    SELECT id, lang_key, fi, en FROM written_keys
    UNION ALL
    SELECT keys.id, keys.lang_key, keys.fi, keys.en FROM public.system_lang_keys AS keys
    JOIN authored_keys USING (lang_key) WHERE keys.lang_key NOT IN (SELECT lang_key FROM written_keys)
)
INSERT INTO public.system_lang_key_translations AS existing
    (lang_key_id, language_code, translation, source_kind, review_status)
SELECT served.id, copy.language_code, copy.translation, 'manual', 'approved'
  FROM served_keys AS served
 CROSS JOIN LATERAL (VALUES ('fi', served.fi), ('en', served.en)) AS copy(language_code, translation)
 JOIN public.system_languages AS languages ON languages.language_code = copy.language_code
 WHERE NULLIF(btrim(copy.translation), '') IS NOT NULL
ON CONFLICT (lang_key_id, language_code) DO UPDATE
   SET translation = EXCLUDED.translation, source_kind = 'manual', review_status = 'approved'
 WHERE NULLIF(btrim(existing.translation), '') IS NULL;
-- 20261005000051_seed_relation_reference_language_key.sql
-- Seeds the missing stored-reference refusal in Finnish and English.
-- Connects transactional relation readers with the request pipeline's reason key.
-- Exists so a refused save is explained in the reader's language. As with WL58,
-- existing authored translations stay; empty values alone receive the new copy.
-- VERSION_DB: 9.10.0
-- VERSION_DB_OWNER: 20261005000099_record_database_release_9_10_0.sql

WITH written_keys AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, creation_spec)
    VALUES ('error_relation_reference_missing',
            'Viitatulta riviltä puuttuu liitoksen tarvitsema arvo. Mitään rivejä ei tallennettu.',
            'A referenced row is missing the value needed for this link. No rows were saved.',
            'WL144 missing stored-reference refusal.')
    ON CONFLICT (lang_key) DO UPDATE
       SET fi = CASE WHEN nullif(btrim(existing.fi), '') IS NULL THEN EXCLUDED.fi ELSE existing.fi END,
           en = CASE WHEN nullif(btrim(existing.en), '') IS NULL THEN EXCLUDED.en ELSE existing.en END
     WHERE nullif(btrim(existing.fi), '') IS NULL OR nullif(btrim(existing.en), '') IS NULL
    RETURNING id, lang_key, fi, en
), served_keys AS (
    SELECT id, lang_key, fi, en FROM written_keys
    UNION ALL
    SELECT id, lang_key, fi, en FROM public.system_lang_keys
     WHERE lang_key = 'error_relation_reference_missing'
       AND NOT EXISTS (SELECT 1 FROM written_keys)
)
INSERT INTO public.system_lang_key_translations AS existing
    (lang_key_id, language_code, translation, source_kind, review_status)
SELECT served.id, copy.language_code, copy.translation, 'manual', 'approved'
  FROM served_keys AS served
 CROSS JOIN LATERAL (VALUES ('fi', served.fi), ('en', served.en)) AS copy(language_code, translation)
 JOIN public.system_languages AS languages ON languages.language_code = copy.language_code
 WHERE nullif(btrim(copy.translation), '') IS NOT NULL
ON CONFLICT (lang_key_id, language_code) DO UPDATE
   SET translation = EXCLUDED.translation, source_kind = 'manual', review_status = 'approved'
 WHERE nullif(btrim(existing.translation), '') IS NULL;
-- 20261005000055_seed_setting_check_language_keys.sql
-- Seeds Finnish and English setting refusals and seven duration unit names.
-- Connects shared settings checks and the duration input to translated copy.
-- Exists to explain refused saves without overwriting reviewed site wording.
-- VERSION_DB: 9.10.0
-- VERSION_DB_OWNER: 20261005000099_record_database_release_9_10_0.sql

WITH authored_keys(lang_key, fi, en) AS (
    VALUES
        ('error_setting_duration_invalid', 'Anna asetukselle sallittu aikayksikkö ja sen rajojen sisällä oleva kokonaisluku.', 'Enter an allowed time unit and a whole number within its limits.'),
        ('duration_unit_seconds', 'sekuntia', 'seconds'),
        ('duration_unit_minutes', 'minuuttia', 'minutes'),
        ('duration_unit_hours', 'tuntia', 'hours'),
        ('duration_unit_days', 'päivää', 'days'),
        ('duration_unit_weeks', 'viikkoa', 'weeks'),
        ('duration_unit_months', 'kuukautta', 'months'),
        ('duration_unit_years', 'vuotta', 'years')
), written_keys AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, creation_spec)
    SELECT lang_key, fi, en, 'WL119 setting validation and duration input copy.' FROM authored_keys
    ON CONFLICT (lang_key) DO UPDATE
       SET fi = CASE WHEN NULLIF(btrim(existing.fi), '') IS NULL THEN EXCLUDED.fi ELSE existing.fi END,
           en = CASE WHEN NULLIF(btrim(existing.en), '') IS NULL THEN EXCLUDED.en ELSE existing.en END,
           creation_spec = CASE WHEN NULLIF(btrim(existing.creation_spec), '') IS NULL
                                THEN EXCLUDED.creation_spec ELSE existing.creation_spec END,
           updated = now()
     WHERE NULLIF(btrim(existing.fi), '') IS NULL OR NULLIF(btrim(existing.en), '') IS NULL
        OR NULLIF(btrim(existing.creation_spec), '') IS NULL
    RETURNING existing.id, existing.lang_key, existing.fi, existing.en
), served_keys AS (
    SELECT id, lang_key, fi, en FROM written_keys
    UNION ALL
    SELECT keys.id, keys.lang_key, keys.fi, keys.en FROM public.system_lang_keys AS keys
    JOIN authored_keys USING (lang_key) WHERE keys.lang_key NOT IN (SELECT lang_key FROM written_keys)
)
INSERT INTO public.system_lang_key_translations AS existing
    (lang_key_id, language_code, translation, source_kind, review_status)
SELECT served.id, copy.language_code, copy.translation, 'manual', 'approved'
  FROM served_keys AS served
 CROSS JOIN LATERAL (VALUES ('fi', served.fi), ('en', served.en)) AS copy(language_code, translation)
 JOIN public.system_languages AS languages ON languages.language_code = copy.language_code
 WHERE NULLIF(btrim(copy.translation), '') IS NOT NULL
ON CONFLICT (lang_key_id, language_code) DO UPDATE
   SET translation = EXCLUDED.translation, source_kind = 'manual', review_status = 'approved'
 WHERE NULLIF(btrim(existing.translation), '') IS NULL;
-- 20261005000060_seed_shell_boot_recovery_language_keys.sql
-- Seeds Finnish and English document-loading and recovery text.
-- Connects server-rendered notices with the shared served translation model.
-- Fills only empty values so site-owned wording survives upgrades and retries.
-- VERSION_DB: 9.10.0
-- VERSION_DB_OWNER: 20261005000099_record_database_release_9_10_0.sql

WITH authored_keys(lang_key, fi, en) AS (
    VALUES
        ('shell_boot_loading', 'Sivua ladataan…', 'Loading the page…'),
        ('shell_boot_failed_title', 'Sivu ei latautunut.', 'The page could not load.'),
        ('shell_boot_failed_message', 'Kokeile ladata sivu uudelleen.', 'Try reloading the page.'),
        ('shell_boot_reload', 'Lataa sivu uudelleen', 'Reload page'),
        ('shell_boot_javascript_required', 'Sovelluksen käyttö vaatii JavaScriptin. Ota JavaScript käyttöön ja lataa sivu uudelleen.', 'JavaScript is required to use this application. Enable JavaScript and reload the page.'),
        ('shell_boot_browser_unsupported', 'Tätä selainta ei tueta. Avaa sivu ajan tasalla olevalla selaimella.', 'This browser is not supported. Open the page in an up-to-date browser.')
), written_keys AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, creation_spec)
    SELECT lang_key, fi, en, 'WL145 standalone shell boot recovery copy.' FROM authored_keys
    ON CONFLICT (lang_key) DO UPDATE
       SET fi = CASE WHEN NULLIF(btrim(existing.fi), '') IS NULL THEN EXCLUDED.fi ELSE existing.fi END,
           en = CASE WHEN NULLIF(btrim(existing.en), '') IS NULL THEN EXCLUDED.en ELSE existing.en END,
           creation_spec = CASE WHEN NULLIF(btrim(existing.creation_spec), '') IS NULL
                                THEN EXCLUDED.creation_spec ELSE existing.creation_spec END,
           updated = now()
     WHERE NULLIF(btrim(existing.fi), '') IS NULL OR NULLIF(btrim(existing.en), '') IS NULL
        OR NULLIF(btrim(existing.creation_spec), '') IS NULL
    RETURNING existing.id, existing.lang_key, existing.fi, existing.en
), served_keys AS (
    SELECT id, lang_key, fi, en FROM written_keys
    UNION ALL
    SELECT keys.id, keys.lang_key, keys.fi, keys.en FROM public.system_lang_keys AS keys
    JOIN authored_keys USING (lang_key) WHERE keys.lang_key NOT IN (SELECT lang_key FROM written_keys)
)
INSERT INTO public.system_lang_key_translations AS existing
    (lang_key_id, language_code, translation, source_kind, review_status)
SELECT served.id, copy.language_code, copy.translation, 'manual', 'approved'
  FROM served_keys AS served
 CROSS JOIN LATERAL (VALUES ('fi', served.fi), ('en', served.en)) AS copy(language_code, translation)
 JOIN public.system_languages AS languages ON languages.language_code = copy.language_code
 WHERE NULLIF(btrim(copy.translation), '') IS NOT NULL
ON CONFLICT (lang_key_id, language_code) DO UPDATE
   SET translation = EXCLUDED.translation, source_kind = 'manual', review_status = 'approved'
 WHERE NULLIF(btrim(existing.translation), '') IS NULL;
-- 20261005000075_seed_runtime_grant_refusal_language_keys.sql
-- Seeds Finnish and English runtime-grant refusals.
-- Connects transactional permission refusals to translated interface copy.
-- Exists to explain refused saves without overwriting reviewed site wording.
-- VERSION_DB: 9.10.0
-- VERSION_DB_OWNER: 20261005000099_record_database_release_9_10_0.sql

WITH authored_keys(lang_key, fi, en) AS (
    VALUES
        ('error_runtime_grant_policy_blocked', 'Oikeuksia ei voitu tallentaa, koska aineiston tai sen riippuvuuksien oikeussäännöt on tarkistettava.', 'Permissions could not be saved because a dataset or its dependencies need a permission-policy review.'),
        ('error_runtime_grant_privilege_managed', 'Muuta tämän sovelluksen tietokantatilin oikeuksia ryhmien ja aineistojen oikeusasetuksista.', 'Change this runtime role''s permissions through group and dataset rights.'),
        ('error_trigger_source_dataset_missing', 'Automaation lähdeaineistoa ei ole olemassa.', 'The automation source dataset does not exist.'),
        ('error_trigger_target_dataset_missing', 'Automaation kohdeaineistoa ei ole olemassa.', 'The automation target dataset does not exist.')
), written_keys AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, creation_spec)
    SELECT lang_key, fi, en, 'WL124 runtime grant refusal copy.' FROM authored_keys
    ON CONFLICT (lang_key) DO UPDATE
       SET fi = CASE WHEN NULLIF(btrim(existing.fi), '') IS NULL THEN EXCLUDED.fi ELSE existing.fi END,
           en = CASE WHEN NULLIF(btrim(existing.en), '') IS NULL THEN EXCLUDED.en ELSE existing.en END,
           creation_spec = CASE WHEN NULLIF(btrim(existing.creation_spec), '') IS NULL
                                THEN EXCLUDED.creation_spec ELSE existing.creation_spec END,
           updated = now()
     WHERE NULLIF(btrim(existing.fi), '') IS NULL OR NULLIF(btrim(existing.en), '') IS NULL
        OR NULLIF(btrim(existing.creation_spec), '') IS NULL
    RETURNING existing.id, existing.lang_key, existing.fi, existing.en
), served_keys AS (
    SELECT id, lang_key, fi, en FROM written_keys
    UNION ALL
    SELECT keys.id, keys.lang_key, keys.fi, keys.en FROM public.system_lang_keys AS keys
    JOIN authored_keys USING (lang_key) WHERE keys.lang_key NOT IN (SELECT lang_key FROM written_keys)
)
-- Normalized translations require nonblank text. Missing copy is represented
-- by an absent row, never an empty value; preserve every existing served row.
INSERT INTO public.system_lang_key_translations
    (lang_key_id, language_code, translation, source_kind, review_status)
SELECT served.id, copy.language_code, copy.translation, 'manual', 'approved'
  FROM served_keys AS served
 CROSS JOIN LATERAL (VALUES ('fi', served.fi), ('en', served.en)) AS copy(language_code, translation)
 JOIN public.system_languages AS languages ON languages.language_code = copy.language_code
 WHERE NULLIF(btrim(copy.translation), '') IS NOT NULL
ON CONFLICT (lang_key_id, language_code) DO NOTHING;
-- 20261005000086_seed_front_page_hero_language_keys.sql
-- Seeds Finnish and English Home hero settings and video upload guidance.
-- Connects fixed language keys to the shared editor and public Home hero.
-- Replaces only untouched earlier guidance and preserves reviewed site wording.
-- VERSION_DB: 9.10.0
-- VERSION_DB_OWNER: 20261005000099_record_database_release_9_10_0.sql

WITH authored_keys(lang_key, fi, en, old_fi, old_en) AS (
    VALUES
        ('site_front_page_title', '', '', NULL::text, NULL::text),
        ('site_front_page_slogan', '', '', NULL::text, NULL::text),
        ('front_page_show_blocks', 'Näytä etusivun lohkot', 'Show Home boxes', NULL::text, NULL::text),
        ('front_page_hero', 'Etusivun otsikko ja iskulause', 'Home title and slogan', NULL::text, NULL::text),
        ('front_page_hero_help', 'Tyhjä otsikko käyttää sivuston nimeä. Tyhjää iskulausetta ei näytetä.', 'An empty title uses the site name. An empty slogan is hidden.', NULL::text, NULL::text),
        ('error_setting_boolean_invalid', 'Valitse asetukselle totuusarvo: käytössä tai poissa käytöstä.', 'Choose a boolean setting: enabled or disabled.', NULL::text, NULL::text),
        ('front_page_background', 'Taustakuva tai video', 'Background image or video', 'Taustakuva', 'Background image'),
        ('front_page_remove_background', 'Poista tausta', 'Remove background', 'Poista taustakuva', 'Remove background'),
        ('front_page_upload_background', 'Valitse taustakuva tai video', 'Choose a background image or video', 'Valitse taustakuvatiedosto', 'Choose a background image file'),
        ('front_page_background_help', 'Sivuston yhteinen tausta. PNG, JPEG tai WebP, alle 10 Mt; MP4 tai WebM, alle 50 Mt. Valitse kohdistuspiste prosentteina.', 'One background for the site. PNG, JPEG or WebP under 10 MiB; MP4 or WebM under 50 MiB. Set its focal point as percentages.', 'Sivuston yhteinen taustakuva. PNG, JPEG tai WebP, alle 10 Mt. Valitse kuvan kohdistuspiste prosentteina.', 'One background for the site. PNG, JPEG or WebP, under 10 MB. Set its focal point as percentages.'),
        ('front_page_background_invalid', 'Valitse PNG-, JPEG- tai WebP-kuva (alle 10 Mt) tai MP4- tai WebM-video (alle 50 Mt).', 'Choose a PNG, JPEG or WebP image (under 10 MiB) or an MP4 or WebM video (under 50 MiB).', 'Valitse PNG-, JPEG- tai WebP-kuva, jonka koko on alle 10 Mt.', 'Choose a PNG, JPEG or WebP image under 10 MB.'),
        ('front_page_background_error', 'Tallennettu tausta-asetus on virheellinen. Vaihda tausta tai poista se.', 'The saved background setting is invalid. Replace or remove it.', 'Tallennettu taustakuva-asetus on virheellinen. Vaihda kuva tai poista se.', 'The saved background setting is invalid. Replace or remove it.'),
        ('front_page_background_save_failed', 'Taustaa ei voitu tallentaa. Tarkista tiedosto ja yritä uudelleen.', 'The background could not be saved. Check the file and try again.', 'Taustakuvaa ei voitu tallentaa. Tarkista kuva ja yritä uudelleen.', 'The background could not be saved. Check the image and try again.')
), written_keys AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, creation_spec)
    SELECT lang_key, fi, en, 'WL156 Home hero and presentation copy.' FROM authored_keys
    ON CONFLICT (lang_key) DO UPDATE
       SET fi = CASE WHEN NULLIF(btrim(existing.fi), '') IS NULL OR existing.fi = (SELECT old_fi FROM authored_keys WHERE lang_key=existing.lang_key) THEN EXCLUDED.fi ELSE existing.fi END,
           en = CASE WHEN NULLIF(btrim(existing.en), '') IS NULL OR existing.en = (SELECT old_en FROM authored_keys WHERE lang_key=existing.lang_key) THEN EXCLUDED.en ELSE existing.en END,
           creation_spec = CASE WHEN NULLIF(btrim(existing.creation_spec), '') IS NULL
                                THEN EXCLUDED.creation_spec ELSE existing.creation_spec END,
           updated = now()
     WHERE NULLIF(btrim(existing.fi), '') IS NULL OR NULLIF(btrim(existing.en), '') IS NULL
        OR existing.fi = (SELECT old_fi FROM authored_keys WHERE lang_key=existing.lang_key)
        OR existing.en = (SELECT old_en FROM authored_keys WHERE lang_key=existing.lang_key)
        OR NULLIF(btrim(existing.creation_spec), '') IS NULL
    RETURNING existing.id, existing.lang_key, existing.fi, existing.en
), served_keys AS (
    SELECT id, lang_key, fi, en FROM written_keys
    UNION ALL
    SELECT keys.id, keys.lang_key, keys.fi, keys.en FROM public.system_lang_keys AS keys
    JOIN authored_keys USING (lang_key) WHERE keys.lang_key NOT IN (SELECT lang_key FROM written_keys)
)
INSERT INTO public.system_lang_key_translations AS existing
    (lang_key_id, language_code, translation, source_kind, review_status)
SELECT served.id, copy.language_code, copy.translation, 'manual', 'approved'
  FROM served_keys AS served
 JOIN authored_keys authored USING (lang_key)
 CROSS JOIN LATERAL (VALUES ('fi', served.fi), ('en', served.en)) AS copy(language_code, translation)
 JOIN public.system_languages AS languages ON languages.language_code = copy.language_code
 WHERE NULLIF(btrim(copy.translation), '') IS NOT NULL
ON CONFLICT (lang_key_id, language_code) DO UPDATE
   SET translation = EXCLUDED.translation, source_kind = 'manual', review_status = 'approved'
 WHERE NULLIF(btrim(existing.translation), '') IS NULL
    OR existing.translation = (SELECT CASE existing.language_code WHEN 'fi' THEN old_fi ELSE old_en END
        FROM authored_keys WHERE lang_key = (SELECT lang_key FROM public.system_lang_keys WHERE id=existing.lang_key_id));

-- Empty hero copy is intentional; register its use so catalog cleanup retains it.
INSERT INTO public.system_lang_key_sources(lang_key_id,source_type,source_high,source_low,last_seen,usage_explanation)
SELECT id,'front_page_hero',lang_key,'front_page_hero',CURRENT_DATE,
       'Home hero: an empty title uses the site name; an empty slogan is hidden.'
FROM public.system_lang_keys WHERE lang_key IN ('site_front_page_title','site_front_page_slogan')
ON CONFLICT(lang_key_id,source_type,source_high) DO NOTHING;
-- 20261007000001_seed_row_group_match_mode_language_keys.sql
-- Seeds category match controls and guidance for readable zero-hit vocabulary.
-- Connects ANY/ALL filtering and typed API refusals to Finnish/English translations.
-- Preserves reviewed copy; the new general hint has its own key for the changed meaning.
-- VERSION_DB: 9.10.1
-- VERSION_DB_OWNER: 20261007000099_record_database_release_9_10_1.sql

WITH authored_keys(lang_key, fi, en) AS (
    VALUES
        ('row_group_match_mode', 'Hakutapa', 'Match mode'),
        ('row_group_match_any', 'Vähintään yksi', 'At least one'),
        ('row_group_match_all', 'Kaikki valitut', 'All selected'),
        ('row_group_match_all_hint', 'Näytetään rivit, joissa on kaikki valitut arvot. Luvut kertovat osumat, kun arvo lisätään valintoihin.', 'Shows rows that have all selected values. Counts show matches when the value is added to the selection.'),
        ('row_group_categories_modes_hint', 'Valitse otsikosta vähintään yksi tai kaikki valitut arvot. Eri otsikoiden valinnat rajaavat hakua yhdessä. Harmaalla näkyvät arvot voi valita, vaikka osumia ei nyt ole.', 'Match at least one or all selected values under a heading. Selections under different headings narrow the search together. Dimmed values remain selectable when they have no current matches.'),
        ('row_group_invalid_filters', 'Kategoriavalinnat eivät kelpaa.', 'Invalid category filters')
), inserted_keys AS (
    INSERT INTO public.system_lang_keys (lang_key, fi, en, creation_spec)
    SELECT authored.lang_key, authored.fi, authored.en, 'WL103 slice 3a.1 category match controls and scoped zero-hit guidance.'
    FROM authored_keys AS authored
    WHERE NOT EXISTS (SELECT 1 FROM public.system_lang_keys AS existing WHERE existing.lang_key = authored.lang_key)
    RETURNING id, lang_key, fi, en
), served_keys AS (
    SELECT id, lang_key, fi, en FROM inserted_keys
    UNION ALL
    SELECT existing.id, existing.lang_key, existing.fi, existing.en FROM public.system_lang_keys AS existing
    JOIN authored_keys USING (lang_key)
), inserted_translations AS (
    INSERT INTO public.system_lang_key_translations (lang_key_id, language_code, translation, source_kind, review_status)
    SELECT served.id, copy.language_code, copy.translation, 'manual', 'approved'
    FROM served_keys AS served
    CROSS JOIN LATERAL (VALUES ('fi', served.fi), ('en', served.en)) AS copy(language_code, translation)
    JOIN public.system_languages AS languages ON languages.language_code = copy.language_code
    WHERE NULLIF(btrim(copy.translation), '') IS NOT NULL
      AND NOT EXISTS (SELECT 1 FROM public.system_lang_key_translations AS existing
          WHERE existing.lang_key_id = served.id AND existing.language_code = copy.language_code)
    RETURNING lang_key_id
)
SELECT count(*) FROM inserted_translations;
-- 20261007000002_seed_multiselect_language_keys.sql
-- Seeds shared multiselect summaries, search recovery and clear-action copy.
-- Connects the column filter's reusable dropdown to Finnish and English translations.
-- Inserts missing copy only so upgrades and fresh bootstraps preserve reviewed wording.
-- VERSION_DB: 9.10.1
-- VERSION_DB_OWNER: 20261007000099_record_database_release_9_10_1.sql

WITH authored_keys(lang_key, fi, en) AS (
    VALUES
        ('selected', 'valittu', 'selected'),
        ('excluded', 'poissuljettu', 'excluded'),
        ('no_results', 'Ei tuloksia', 'No results'),
        ('clear_selection', 'Tyhjennä valinta', 'Clear selection')
), inserted_keys AS (
    INSERT INTO public.system_lang_keys (lang_key, fi, en, creation_spec)
    SELECT authored.lang_key, authored.fi, authored.en, 'WL103 slice 3b shared multiselect copy.'
    FROM authored_keys AS authored
    WHERE NOT EXISTS (SELECT 1 FROM public.system_lang_keys AS existing WHERE existing.lang_key = authored.lang_key)
    RETURNING id, lang_key, fi, en
), served_keys AS (
    SELECT id, lang_key, fi, en FROM inserted_keys
    UNION ALL
    SELECT existing.id, existing.lang_key, existing.fi, existing.en FROM public.system_lang_keys AS existing
    JOIN authored_keys USING (lang_key)
), inserted_translations AS (
    INSERT INTO public.system_lang_key_translations (lang_key_id, language_code, translation, source_kind, review_status)
    SELECT served.id, copy.language_code, copy.translation, 'manual', 'approved'
    FROM served_keys AS served
    CROSS JOIN LATERAL (VALUES ('fi', served.fi), ('en', served.en)) AS copy(language_code, translation)
    JOIN public.system_languages AS languages ON languages.language_code = copy.language_code
    WHERE NULLIF(btrim(copy.translation), '') IS NOT NULL
      AND NOT EXISTS (SELECT 1 FROM public.system_lang_key_translations AS existing
          WHERE existing.lang_key_id = served.id AND existing.language_code = copy.language_code)
    RETURNING lang_key_id
)
SELECT count(*) FROM inserted_translations;
-- 20261009000001_seed_front_page_description_language_key.sql
-- Seeds separate Home description and three-field editor guidance in Finnish and English.
-- Connects upgrades and fresh installations to the canonical translation stores.
-- Preserves reviewed site copy and registers intentional empty description text.
-- VERSION_DB: 9.11.0
-- VERSION_DB_OWNER: 20261009000099_record_database_release_9_11_0.sql

WITH authored_keys(lang_key, fi, en, old_fi, old_en) AS (
    VALUES
        ('site_front_page_description', '', '', NULL::text, NULL::text),
        ('slogan', 'Iskulause', 'Slogan', NULL::text, NULL::text),
        ('front_page_hero', 'Etusivun otsikko, iskulause ja kuvaus', 'Home title, slogan and description', 'Etusivun otsikko ja iskulause', 'Home title and slogan'),
        ('front_page_hero_help', 'Tyhjä otsikko käyttää sivuston nimeä. Iskulause ja kuvaus voivat olla tyhjiä, monirivisiä tai käytössä yhdessä. Tyhjä teksti piilotetaan.', 'An empty title uses the site name. Slogan and description may be empty, multi-line or used together. Empty text is hidden.', 'Tyhjä otsikko käyttää sivuston nimeä. Tyhjää iskulausetta ei näytetä.', 'An empty title uses the site name. An empty slogan is hidden.')
), written_keys AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, creation_spec)
    SELECT lang_key, fi, en, 'Home title, slogan and description copy.' FROM authored_keys
    ON CONFLICT (lang_key) DO UPDATE
       SET fi = CASE WHEN NULLIF(btrim(existing.fi), '') IS NULL OR existing.fi = (SELECT old_fi FROM authored_keys WHERE lang_key=existing.lang_key) THEN EXCLUDED.fi ELSE existing.fi END,
           en = CASE WHEN NULLIF(btrim(existing.en), '') IS NULL OR existing.en = (SELECT old_en FROM authored_keys WHERE lang_key=existing.lang_key) THEN EXCLUDED.en ELSE existing.en END,
           creation_spec = CASE WHEN NULLIF(btrim(existing.creation_spec), '') IS NULL
                                THEN EXCLUDED.creation_spec ELSE existing.creation_spec END,
           updated = now()
     WHERE NULLIF(btrim(existing.fi), '') IS NULL OR NULLIF(btrim(existing.en), '') IS NULL
        OR existing.fi = (SELECT old_fi FROM authored_keys WHERE lang_key=existing.lang_key)
        OR existing.en = (SELECT old_en FROM authored_keys WHERE lang_key=existing.lang_key)
        OR NULLIF(btrim(existing.creation_spec), '') IS NULL
    RETURNING existing.id, existing.lang_key, existing.fi, existing.en
), served_keys AS (
    SELECT id, lang_key, fi, en FROM written_keys
    UNION ALL
    SELECT keys.id, keys.lang_key, keys.fi, keys.en FROM public.system_lang_keys AS keys
    JOIN authored_keys USING (lang_key) WHERE keys.lang_key NOT IN (SELECT lang_key FROM written_keys)
)
INSERT INTO public.system_lang_key_translations AS existing
    (lang_key_id, language_code, translation, source_kind, review_status)
SELECT served.id, copy.language_code, copy.translation, 'manual', 'approved'
  FROM served_keys AS served
 JOIN authored_keys authored USING (lang_key)
 CROSS JOIN LATERAL (VALUES ('fi', served.fi), ('en', served.en)) AS copy(language_code, translation)
 JOIN public.system_languages AS languages ON languages.language_code = copy.language_code
 WHERE NULLIF(btrim(copy.translation), '') IS NOT NULL
ON CONFLICT (lang_key_id, language_code) DO UPDATE
   SET translation = EXCLUDED.translation, source_kind = 'manual', review_status = 'approved'
 WHERE NULLIF(btrim(existing.translation), '') IS NULL
    OR existing.translation = (SELECT CASE existing.language_code WHEN 'fi' THEN old_fi ELSE old_en END
        FROM authored_keys WHERE lang_key = (SELECT lang_key FROM public.system_lang_keys WHERE id=existing.lang_key_id));

-- Intentional empty text must survive language-catalog cleanup.
INSERT INTO public.system_lang_key_sources(lang_key_id,source_type,source_high,source_low,last_seen,usage_explanation)
SELECT id,'front_page_hero',lang_key,'front_page_hero',CURRENT_DATE,
       'Home description: normal-size text after the title and larger slogan. Blank lines separate paragraphs; single line breaks remain. May be empty or used independently of the slogan.'
FROM public.system_lang_keys WHERE lang_key='site_front_page_description'
ON CONFLICT(lang_key_id,source_type,source_high) DO NOTHING;
-- 20261009000002_seed_admin_version_info_language_keys.sql
-- Seeds truthful release-check actions, timing and running-database requirement copy.
-- Connects upgrades and fresh installations to the administrator's shared language keys.
-- Inserts missing Finnish/English copy only, preserving reviewed site translations.
-- VERSION_DB: 9.11.0
-- VERSION_DB_OWNER: 20261009000099_record_database_release_9_11_0.sql

WITH authored_keys(lang_key, fi, en) AS (
    VALUES
        ('admin_version_info_check_releases', 'Tarkista julkaisut', 'Check releases'),
        ('admin_version_info_required_by_running_app', 'Käynnissä olevan sovelluksen vaatima', 'Required by the running application'),
        ('admin_version_info_last_attempt', 'Viimeisin tarkistusyritys', 'Last check attempt'),
        ('admin_version_info_checked_successfully', 'Tarkistettu onnistuneesti', 'Checked successfully'),
        ('admin_version_info_check_allowed_at', 'Julkaisujen tarkistus sallittu', 'Release check available at'),
        ('admin_version_info_site_operator_updates', 'Päivitykset tekee toistaiseksi sivuston ylläpitäjä palvelimella.', 'Updates are currently performed by the site operator.')
), inserted_keys AS (
    INSERT INTO public.system_lang_keys (lang_key, fi, en, creation_spec)
    SELECT authored.lang_key, authored.fi, authored.en, 'WL157 administrator release-check copy.'
    FROM authored_keys AS authored
    WHERE NOT EXISTS (SELECT 1 FROM public.system_lang_keys AS existing WHERE existing.lang_key = authored.lang_key)
    RETURNING id, lang_key, fi, en
), served_keys AS (
    SELECT id, lang_key, fi, en FROM inserted_keys
    UNION ALL
    SELECT existing.id, existing.lang_key, existing.fi, existing.en FROM public.system_lang_keys AS existing
    JOIN authored_keys USING (lang_key)
), inserted_translations AS (
    INSERT INTO public.system_lang_key_translations (lang_key_id, language_code, translation, source_kind, review_status)
    SELECT served.id, copy.language_code, copy.translation, 'manual', 'approved'
    FROM served_keys AS served
    CROSS JOIN LATERAL (VALUES ('fi', served.fi), ('en', served.en)) AS copy(language_code, translation)
    JOIN public.system_languages AS languages ON languages.language_code = copy.language_code
    WHERE NULLIF(btrim(copy.translation), '') IS NOT NULL
      AND NOT EXISTS (SELECT 1 FROM public.system_lang_key_translations AS existing
          WHERE existing.lang_key_id = served.id AND existing.language_code = copy.language_code)
    RETURNING lang_key_id
)
SELECT count(*) FROM inserted_translations;
-- 20261009000041_seed_dataset_appearance_refusal_keys.sql
-- Seeds actionable appearance save refusals in every bundled language.
-- Connects administrator API reason keys with the canonical translation stores.
-- Preserves reviewed translations on upgrades and replay.
-- VERSION_DB: 9.11.0
-- VERSION_DB_OWNER: 20261009000099_record_database_release_9_11_0.sql
WITH authored(lang_key,fi,en,ch,yue) AS (VALUES
 ('dataset_appearance_conflict','Ulkoasuasetukset ovat muuttuneet. Lataa asetukset uudelleen ja tarkista muutokset ennen tallentamista.','Appearance settings changed. Reload and review before saving.','外观设置已更改。请重新加载并检查后再保存。','外觀設定已更改。請重新載入並檢查後再儲存。'),
 ('dataset_appearance_invalid','Ulkoasuasetus ei kelpaa. Tarkista arvot ja niiden järjestys.','An appearance setting is invalid. Check the values and their order.','外观设置无效。请检查数值及其顺序。','外觀設定無效。請檢查數值同次序。'),
 ('dataset_appearance_not_found','Aineistoa ei enää ole.','The dataset no longer exists.','数据集已不存在。','資料集已不存在。')
), written AS (
 INSERT INTO public.system_lang_keys AS existing(lang_key,fi,en,ch,yue,creation_spec)
 SELECT lang_key,fi,en,ch,yue,'Revision-protected dataset appearance API refusals.' FROM authored
 ON CONFLICT(lang_key) DO UPDATE SET
 fi=COALESCE(NULLIF(existing.fi,''),EXCLUDED.fi),en=COALESCE(NULLIF(existing.en,''),EXCLUDED.en),
 ch=COALESCE(NULLIF(existing.ch,''),EXCLUDED.ch),yue=COALESCE(NULLIF(existing.yue,''),EXCLUDED.yue)
 RETURNING id,lang_key,fi,en,ch,yue
), served AS (
 SELECT * FROM written UNION ALL
 SELECT k.id,k.lang_key,k.fi,k.en,k.ch,k.yue FROM public.system_lang_keys k JOIN authored USING(lang_key)
 WHERE k.lang_key NOT IN(SELECT lang_key FROM written)
)
INSERT INTO public.system_lang_key_translations AS existing(lang_key_id,language_code,translation,source_kind,review_status)
SELECT s.id,c.language_code,c.translation,'manual','approved' FROM served s
CROSS JOIN LATERAL(VALUES('fi',s.fi),('en',s.en),('ch',s.ch),('yue',s.yue)) c(language_code,translation)
JOIN public.system_languages l ON l.language_code=c.language_code
ON CONFLICT(lang_key_id,language_code) DO UPDATE SET translation=EXCLUDED.translation
WHERE NULLIF(existing.translation,'') IS NULL;
-- 20261009000052_seed_application_update_refusal_keys.sql
-- Seeds guarded update admission and decision refusals in all bundled languages.
-- Connects API reason keys to the existing multilingual translation services.
-- Preserves operator-authored translations when upgrading or replaying.
-- VERSION_DB: 9.11.0
-- VERSION_DB_OWNER: 20261009000099_record_database_release_9_11_0.sql
-- COMPLETION_MARKER: wl157_application_update_refusal_keys
-- FINAL_CHECK: public.app_check_application_update_refusal_keys()
WITH authored(lang_key,fi,en,ch,yue) AS (VALUES
 ('error_application_update_invalid_request','Päivityspyyntö ei kelpaa.','The update request is invalid.','更新请求无效。','更新請求無效。'),
 ('error_application_update_executor_unavailable','Päivitysten suorittaja ei ole käytettävissä.','The update executor is unavailable.','更新执行器不可用。','更新執行器無法使用。'),
 ('error_application_update_preflight_refused','Päivityksen ennakkotarkistus ei hyväksynyt julkaisua.','Update preflight refused this release.','更新预检拒绝此版本。','更新預檢拒絕此版本。'),
 ('error_application_update_offer_conflict','Tarjottu julkaisu on muuttunut. Tarkista tiedot uudelleen.','The offered release changed. Review it again.','提供的版本已更改，请重新检查。','提供嘅版本已更改，請重新檢查。'),
 ('error_application_update_active_job_conflict','Toinen päivitys on jo käynnissä.','Another update job is already active.','另一个更新任务正在进行。','另一個更新工作已經進行緊。'),
 ('error_application_update_idempotency_conflict','Samaa pyyntötunnistetta käytettiin eri tiedoilla.','This request key was already used with different details.','此请求标识已用于不同的内容。','此請求識別碼已用於唔同內容。'),
 ('error_application_update_proof_replayed','Vahvistus ei kelpaa tälle toiminnolle tai se on jo käytetty.','The proof is invalid for this action or has already been used.','验证凭证不适用于此操作或已被使用。','驗證憑證唔適用於此操作或已經用過。'),
 ('error_application_update_proof_expired','Vahvistus on vanhentunut. Vahvista henkilöllisyytesi uudelleen.','The proof expired. Authenticate again.','验证凭证已过期，请重新验证身份。','驗證憑證已過期，請重新驗證身份。'),
 ('error_application_update_authorization_revoked','Päivitysoikeus tai kirjautuminen ei enää ole voimassa.','Update permission or sign-in is no longer valid.','更新权限或登录已失效。','更新權限或登入已失效。'),
 ('error_application_update_reauthentication_refused','Salasanan ja määritetyn lisävahvistuksen tarkistus epäonnistui.','Password and configured factor verification failed.','密码和配置的第二因素验证失败。','密碼同設定嘅第二因素驗證失敗。'),
 ('error_application_update_rate_limited','Liian monta vahvistusyritystä. Yritä myöhemmin uudelleen.','Too many authentication attempts. Try again later.','验证尝试过多，请稍后再试。','驗證嘗試過多，請稍後再試。'),
 ('error_application_update_stale_decision','Päivityksen hyväksymistiedot ovat muuttuneet tai vanhentuneet.','Update decision evidence changed or expired.','更新决定的证据已更改或过期。','更新決定嘅證據已更改或過期。'),
 ('error_application_update_decision_conflict','Tälle päivityksen tarkistukselle on jo odottava päätös.','A decision is already queued for this update evidence.','此更新证据已有排队的决定。','此更新證據已經有排隊嘅決定。'),
 ('error_application_update_queue_expired','Odottava pyyntö on vanhentunut. Vahvista uudelleen.','The queued request expired. Authenticate again.','排队的请求已过期，请重新验证身份。','排隊嘅請求已過期，請重新驗證身份。'),
 ('error_application_update_decision_replayed','Tämä päätös on jo käsitelty.','This decision was already consumed.','此决定已被处理。','此決定已經處理過。'),
 ('error_application_update_job_not_found','Päivitystyötä ei löytynyt.','The update job was not found.','未找到更新任务。','搵唔到更新工作。'),
 ('error_application_update_decision_not_found','Päivityspäätöstä ei löytynyt.','The update decision was not found.','未找到更新决定。','搵唔到更新決定。'),
 ('error_application_update_admission_unavailable','Päivityspyyntöä ei voitu tallentaa. Yritä myöhemmin uudelleen.','The update request could not be saved. Try again later.','无法保存更新请求，请稍后再试。','無法儲存更新請求，請稍後再試。'),
 ('error_application_update_self_grant','Et voi myöntää itsellesi sovelluksen päivitysoikeutta.','You cannot grant yourself application-update permission.','您不能为自己授予应用更新权限。','你唔可以畀自己應用更新權限。')), written AS (
 INSERT INTO public.system_lang_keys AS existing(lang_key,fi,en,ch,yue,creation_spec)
 SELECT lang_key,fi,en,ch,yue,'Guarded application-update admission refusals.' FROM authored
 ON CONFLICT(lang_key) DO UPDATE SET
 fi=COALESCE(NULLIF(existing.fi,''),EXCLUDED.fi),en=COALESCE(NULLIF(existing.en,''),EXCLUDED.en),
 ch=COALESCE(NULLIF(existing.ch,''),EXCLUDED.ch),yue=COALESCE(NULLIF(existing.yue,''),EXCLUDED.yue)
 RETURNING id,lang_key,fi,en,ch,yue
), served AS (
 SELECT * FROM written UNION ALL
 SELECT k.id,k.lang_key,k.fi,k.en,k.ch,k.yue FROM public.system_lang_keys k JOIN authored USING(lang_key)
 WHERE k.lang_key NOT IN(SELECT lang_key FROM written)
)
INSERT INTO public.system_lang_key_translations AS existing(lang_key_id,language_code,translation,source_kind,review_status)
SELECT s.id,c.language_code,c.translation,'manual','approved' FROM served s
CROSS JOIN LATERAL(VALUES('fi',s.fi),('en',s.en),('ch',s.ch),('yue',s.yue)) c(language_code,translation)
JOIN public.system_languages l ON l.language_code=c.language_code
ON CONFLICT(lang_key_id,language_code) DO UPDATE SET translation=EXCLUDED.translation
WHERE NULLIF(existing.translation,'') IS NULL;

CREATE OR REPLACE FUNCTION public.app_check_application_update_refusal_keys()
RETURNS SETOF text LANGUAGE sql STABLE SET search_path=pg_catalog,public AS $check$
    SELECT 'application-update refusal translation is missing: ' || expected.key || ':' || language.language_code
    FROM unnest(ARRAY['error_application_update_invalid_request','error_application_update_executor_unavailable','error_application_update_preflight_refused','error_application_update_offer_conflict','error_application_update_active_job_conflict','error_application_update_idempotency_conflict','error_application_update_proof_replayed','error_application_update_proof_expired','error_application_update_authorization_revoked','error_application_update_reauthentication_refused','error_application_update_rate_limited','error_application_update_stale_decision','error_application_update_decision_conflict','error_application_update_queue_expired','error_application_update_decision_replayed','error_application_update_job_not_found','error_application_update_decision_not_found','error_application_update_admission_unavailable','error_application_update_self_grant']) AS expected(key)
    CROSS JOIN public.system_languages language
    WHERE language.language_code IN ('fi','en','ch','yue')
    AND NOT EXISTS (SELECT 1 FROM public.system_lang_keys k JOIN public.system_lang_key_translations t ON t.lang_key_id=k.id
        WHERE k.lang_key=expected.key AND t.language_code=language.language_code AND NULLIF(t.translation,'') IS NOT NULL);
$check$;
DO $acceptance$
DECLARE findings text;
BEGIN
    SELECT string_agg(finding,'; ') INTO findings FROM public.app_check_application_update_refusal_keys() AS finding;
    IF findings IS NOT NULL THEN RAISE EXCEPTION 'application-update translation final check refused: %', findings; END IF;
    INSERT INTO public.system_data_repair_records(migration,action)
    SELECT 'wl157_application_update_refusal_keys','completed'
    WHERE NOT EXISTS (SELECT 1 FROM public.system_data_repair_records WHERE migration='wl157_application_update_refusal_keys' AND action='completed');
END $acceptance$;
-- 20261009000062_seed_three_place_appearance_reload.sql
-- Seeds actionable appearance save refusals in every bundled language.
-- Connects administrator API reason keys with the canonical translation stores.
-- Preserves reviewed translations on upgrades and replay.
-- VERSION_DB: 9.11.0
-- VERSION_DB_OWNER: 20261009000099_record_database_release_9_11_0.sql
WITH authored(lang_key,fi,en,ch,yue) AS (VALUES
 ('dataset_appearance_reload','Ulkoasuasetusten tallennustapa on muuttunut. Lataa sivu uudelleen ennen tallentamista.','The appearance save format changed. Reload the page before saving.','外观设置的保存格式已更改。请重新加载页面后再保存。','外觀設定嘅儲存格式已更改。請重新載入頁面後再儲存。')
), written AS (
 INSERT INTO public.system_lang_keys AS existing(lang_key,fi,en,ch,yue,creation_spec)
 SELECT lang_key,fi,en,ch,yue,'Revision-protected dataset appearance API refusals.' FROM authored
 ON CONFLICT(lang_key) DO UPDATE SET
 fi=COALESCE(NULLIF(existing.fi,''),EXCLUDED.fi),en=COALESCE(NULLIF(existing.en,''),EXCLUDED.en),
 ch=COALESCE(NULLIF(existing.ch,''),EXCLUDED.ch),yue=COALESCE(NULLIF(existing.yue,''),EXCLUDED.yue)
 RETURNING id,lang_key,fi,en,ch,yue
), served AS (
 SELECT * FROM written UNION ALL
 SELECT k.id,k.lang_key,k.fi,k.en,k.ch,k.yue FROM public.system_lang_keys k JOIN authored USING(lang_key)
 WHERE k.lang_key NOT IN(SELECT lang_key FROM written)
)
INSERT INTO public.system_lang_key_translations AS existing(lang_key_id,language_code,translation,source_kind,review_status)
SELECT s.id,c.language_code,c.translation,'manual','approved' FROM served s
CROSS JOIN LATERAL(VALUES('fi',s.fi),('en',s.en),('ch',s.ch),('yue',s.yue)) c(language_code,translation)
JOIN public.system_languages l ON l.language_code=c.language_code
ON CONFLICT(lang_key_id,language_code) DO UPDATE SET translation=EXCLUDED.translation
WHERE NULLIF(existing.translation,'') IS NULL;
-- 20261009000071_seed_publication_language_keys.sql
-- Seeds publication labels and validation copy in the canonical language stores.
-- Connects the Observatory and dedicated API with multilingual reader-facing terms.
-- Adds missing keys and translations while preserving installation-authored values.
-- VERSION_DB: 9.11.0
-- VERSION_DB_OWNER: 20261009000099_record_database_release_9_11_0.sql

WITH authored(lang_key,fi,en,ch,yue) AS (VALUES
 ('workline_publication_goal','Julkaisut','Publications','发布','發佈'),
 ('workline_publication_no_goal','Julkaisuja ei vielä ole','No publications yet','尚无发布','未有發佈'),
 ('workline_publication_release_target','Julkaisut','Publications','发布','發佈'),
 ('workline_publication_new_goal','Suunnittele seuraava julkaisu','Plan the next publication','规划下一次发布','計劃下一次發佈'),
 ('workline_publication_goal_key','Julkaisun tunniste','Publication identity','发布标识','發佈識別'),
 ('workline_publication_goal_revision','Sopimuksen versio','Contract revision','契约修订','契約修訂'),
 ('workline_publication_goal_title','Julkaisun nimi','Publication name','发布名称','發佈名稱'),
 ('workline_publication_goal_outcome','Tavoite ja suunnitelma','Outcome and plan','目标与计划','目標同計劃'),
 ('workline_publication_create_goal','Luo julkaisu','Create publication','创建发布','建立發佈'),
 ('workline_publication_lock_goal','Lukitse julkaisusopimus','Lock publication contract','锁定发布契约','鎖定發佈契約'),
 ('workline_publication_publication_version','Julkaistava versio','Publication version','发布版本','發佈版本'),
 ('workline_publication_target_date','Tavoitepäivä','Target date','目标日期','目標日期'),
 ('workline_publication_reader_description','Mitä julkaisu tuo lukijalle (desktop ja mobiili)','What readers gain (desktop and mobile)','读者获得的功能（桌面和移动端）','讀者得到嘅功能（桌面同手機）'),
 ('workline_publication_published','Julkaistu','Published','已发布','已發佈'),
 ('workline_publication_unpublished','Julkaisematon','Unpublished','未发布','未發佈'),
 ('workline_publication_published_at','Julkaisuhetki','Publication time','发布时间','發佈時間'),
 ('workline_publication_current_publication','Uusin julkaisematon','Newest unpublished','最新未发布计划','最新未發佈計劃'),
 ('workline_publication_publication_history','Valitse julkaisu','Choose publication','选择发布','揀選發佈'),
 ('workline_publication_save_publication','Tallenna julkaisu','Save publication','保存发布','儲存發佈'),
 ('workline_publication_publication_conflict','Julkaisu muuttui. Tarkista päivitetty tila ja yritä uudelleen.','This publication changed. Review the refreshed state and try again.','此发布已更改。请检查刷新后的状态并重试。','呢次發佈已經改咗。請檢查更新後嘅狀態再試。'),
 ('publication_revision_required','Julkaisun muutosversio puuttuu. Lataa julkaisut uudelleen.','Publication revision is required. Reload Publications.','发布修订号缺失。请重新加载发布列表。','發佈修訂號未填。請重新載入發佈清單。'),
 ('publication_revision_conflict','Julkaisu muuttui. Tarkista päivitetty tila ja yritä uudelleen.','This publication changed. Review the refreshed state and try again.','此发布已更改。请检查刷新后的状态并重试。','呢次發佈已經改咗。請檢查更新後嘅狀態再試。'),
 ('invalid_publication_details','Tarkista julkaisun versio ja kuvauksen pituus.','Check the publication version and description length.','请检查发布版本和说明长度。','請檢查發佈版本同說明長度。'),
 ('invalid_publication_target_date','Tavoitepäivän on oltava kelvollinen päivämäärä.','The target date must be a valid calendar date.','目标日期必须是有效的日历日期。','目標日期必須係有效嘅日曆日期。'),
 ('invalid_publication_time','Julkaisuhetki tarvitsee aikavyöhykkeen ja julkaistun tilan.','Publication time requires a timezone and published state.','发布时间需要时区及已发布状态。','發佈時間需要時區同已發佈狀態。')
), written AS (
 INSERT INTO public.system_lang_keys(lang_key,fi,en,ch,yue,creation_spec)
 SELECT lang_key,fi,en,ch,yue,'Publications in the Workline Observatory.' FROM authored
 WHERE NOT EXISTS (SELECT 1 FROM public.system_lang_keys existing WHERE existing.lang_key=authored.lang_key)
 RETURNING id,lang_key,fi,en,ch,yue
), served AS (
 SELECT * FROM written UNION ALL
 SELECT k.id,k.lang_key,k.fi,k.en,k.ch,k.yue FROM public.system_lang_keys k JOIN authored USING(lang_key)
 WHERE k.lang_key NOT IN(SELECT lang_key FROM written)
)
INSERT INTO public.system_lang_key_translations(lang_key_id,language_code,translation,source_kind,review_status)
SELECT s.id,c.language_code,c.translation,'manual',c.review_status FROM served s
JOIN authored a USING(lang_key)
-- Legacy Chinese and Cantonese columns map like the field-assignment seeds:
-- canonical Chinese locales are candidates needing review, never approved copy.
CROSS JOIN LATERAL(VALUES
 ('fi',CASE WHEN NULLIF(btrim(s.fi),'') IS NULL THEN a.fi ELSE s.fi END,'approved'),
 ('en',CASE WHEN NULLIF(btrim(s.en),'') IS NULL THEN a.en ELSE s.en END,'approved'),
 ('zh-CN',CASE WHEN NULLIF(btrim(s.ch),'') IS NULL THEN a.ch ELSE s.ch END,'needs_review'),
 ('zh-TW',CASE WHEN NULLIF(btrim(s.yue),'') IS NULL THEN a.yue ELSE s.yue END,'needs_review'),
 ('zh-HK',CASE WHEN NULLIF(btrim(s.yue),'') IS NULL THEN a.yue ELSE s.yue END,'needs_review')
) c(language_code,translation,review_status)
JOIN public.system_languages l ON l.language_code=c.language_code
WHERE NULLIF(btrim(c.translation),'') IS NOT NULL AND NOT EXISTS (
 SELECT 1 FROM public.system_lang_key_translations existing
 WHERE existing.lang_key_id=s.id AND existing.language_code=c.language_code
);
-- 20261009000073_repair_publication_translations.sql
-- Repairs canonical publication copy on instances that already applied the old 71.
-- Connects the same nonblank defaults with the new translated text refusal.
-- Applied filenames are skipped, so this repair must carry its own seed values.
-- Adds only missing translations; legacy fields and authored served text stay untouched.
-- VERSION_DB: 9.11.0
-- VERSION_DB_OWNER: 20261009000099_record_database_release_9_11_0.sql

WITH authored(lang_key,fi,en,ch,yue) AS (VALUES
 ('workline_publication_goal','Julkaisut','Publications','发布','發佈'),
 ('workline_publication_no_goal','Julkaisuja ei vielä ole','No publications yet','尚无发布','未有發佈'),
 ('workline_publication_release_target','Julkaisut','Publications','发布','發佈'),
 ('workline_publication_new_goal','Suunnittele seuraava julkaisu','Plan the next publication','规划下一次发布','計劃下一次發佈'),
 ('workline_publication_goal_key','Julkaisun tunniste','Publication identity','发布标识','發佈識別'),
 ('workline_publication_goal_revision','Sopimuksen versio','Contract revision','契约修订','契約修訂'),
 ('workline_publication_goal_title','Julkaisun nimi','Publication name','发布名称','發佈名稱'),
 ('workline_publication_goal_outcome','Tavoite ja suunnitelma','Outcome and plan','目标与计划','目標同計劃'),
 ('workline_publication_create_goal','Luo julkaisu','Create publication','创建发布','建立發佈'),
 ('workline_publication_lock_goal','Lukitse julkaisusopimus','Lock publication contract','锁定发布契约','鎖定發佈契約'),
 ('workline_publication_publication_version','Julkaistava versio','Publication version','发布版本','發佈版本'),
 ('workline_publication_target_date','Tavoitepäivä','Target date','目标日期','目標日期'),
 ('workline_publication_reader_description','Mitä julkaisu tuo lukijalle (desktop ja mobiili)','What readers gain (desktop and mobile)','读者获得的功能（桌面和移动端）','讀者得到嘅功能（桌面同手機）'),
 ('workline_publication_published','Julkaistu','Published','已发布','已發佈'),
 ('workline_publication_unpublished','Julkaisematon','Unpublished','未发布','未發佈'),
 ('workline_publication_published_at','Julkaisuhetki','Publication time','发布时间','發佈時間'),
 ('workline_publication_current_publication','Uusin julkaisematon','Newest unpublished','最新未发布计划','最新未發佈計劃'),
 ('workline_publication_publication_history','Valitse julkaisu','Choose publication','选择发布','揀選發佈'),
 ('workline_publication_save_publication','Tallenna julkaisu','Save publication','保存发布','儲存發佈'),
 ('workline_publication_publication_conflict','Julkaisu muuttui. Tarkista päivitetty tila ja yritä uudelleen.','This publication changed. Review the refreshed state and try again.','此发布已更改。请检查刷新后的状态并重试。','呢次發佈已經改咗。請檢查更新後嘅狀態再試。'),
 ('publication_revision_required','Julkaisun muutosversio puuttuu. Lataa julkaisut uudelleen.','Publication revision is required. Reload Publications.','发布修订号缺失。请重新加载发布列表。','發佈修訂號未填。請重新載入發佈清單。'),
 ('publication_revision_conflict','Julkaisu muuttui. Tarkista päivitetty tila ja yritä uudelleen.','This publication changed. Review the refreshed state and try again.','此发布已更改。请检查刷新后的状态并重试。','呢次發佈已經改咗。請檢查更新後嘅狀態再試。'),
 ('invalid_publication_details','Tarkista julkaisun versio ja kuvauksen pituus.','Check the publication version and description length.','请检查发布版本和说明长度。','請檢查發佈版本同說明長度。'),
 ('invalid_publication_target_date','Tavoitepäivän on oltava kelvollinen päivämäärä.','The target date must be a valid calendar date.','目标日期必须是有效的日历日期。','目標日期必須係有效嘅日曆日期。'),
 ('invalid_publication_text','Poista julkaisun tekstistä NUL-ohjausmerkki (U+0000).','Remove the NUL control character (U+0000) from the publication text.','请从发布文本中移除 NUL 控制字符（U+0000）。','請移除發佈文字入面嘅 NUL 控制字元（U+0000）。'),
 ('invalid_publication_time','Julkaisuhetki tarvitsee aikavyöhykkeen ja julkaistun tilan.','Publication time requires a timezone and published state.','发布时间需要时区及已发布状态。','發佈時間需要時區同已發佈狀態。')
), written AS (
 INSERT INTO public.system_lang_keys(lang_key,fi,en,ch,yue,creation_spec)
 SELECT lang_key,fi,en,ch,yue,'Publications in the Workline Observatory.' FROM authored
 WHERE NOT EXISTS (SELECT 1 FROM public.system_lang_keys existing WHERE existing.lang_key=authored.lang_key)
 RETURNING id,lang_key,fi,en,ch,yue
), served AS (
 SELECT * FROM written UNION ALL
 SELECT k.id,k.lang_key,k.fi,k.en,k.ch,k.yue FROM public.system_lang_keys k JOIN authored USING(lang_key)
 WHERE k.lang_key NOT IN(SELECT lang_key FROM written)
)
INSERT INTO public.system_lang_key_translations(lang_key_id,language_code,translation,source_kind,review_status)
SELECT s.id,c.language_code,c.translation,'manual',c.review_status FROM served s
JOIN authored a USING(lang_key)
-- Legacy Chinese and Cantonese columns map like the field-assignment seeds:
-- canonical Chinese locales are candidates needing review, never approved copy.
CROSS JOIN LATERAL(VALUES
 ('fi',CASE WHEN NULLIF(btrim(s.fi),'') IS NULL THEN a.fi ELSE s.fi END,'approved'),
 ('en',CASE WHEN NULLIF(btrim(s.en),'') IS NULL THEN a.en ELSE s.en END,'approved'),
 ('zh-CN',CASE WHEN NULLIF(btrim(s.ch),'') IS NULL THEN a.ch ELSE s.ch END,'needs_review'),
 ('zh-TW',CASE WHEN NULLIF(btrim(s.yue),'') IS NULL THEN a.yue ELSE s.yue END,'needs_review'),
 ('zh-HK',CASE WHEN NULLIF(btrim(s.yue),'') IS NULL THEN a.yue ELSE s.yue END,'needs_review')
) c(language_code,translation,review_status)
JOIN public.system_languages l ON l.language_code=c.language_code
WHERE NULLIF(btrim(c.translation),'') IS NOT NULL AND NOT EXISTS (
 SELECT 1 FROM public.system_lang_key_translations existing
 WHERE existing.lang_key_id=s.id AND existing.language_code=c.language_code
);
-- 20261009000074_seed_filterbar_style_language_key.sql
-- Seeds the filter-panel appearance title and phone search toggle in every UI language.
-- Connects filterbar disclosures and accessible controls to both translation stores.
-- Fills blank served translations while preserving installation-authored bytes.
-- VERSION_DB: 9.11.0
-- VERSION_DB_OWNER: 20261009000099_record_database_release_9_11_0.sql

WITH copy(lang_key, fi, en, ch, tw, yue) AS (VALUES
    ('filterbar_style_and_colors', 'Tyyli- ja väriasetukset', 'Style and color settings',
        '样式和颜色设置', '樣式與色彩設定', '樣式及顏色設定'),
    ('filterbar_show_search', 'Näytä haku', 'Show search', '显示搜索', '顯示搜尋', '顯示搜尋'),
    ('filterbar_hide_search', 'Piilota haku', 'Hide search', '隐藏搜索', '隱藏搜尋', '隱藏搜尋')
), written AS (
    INSERT INTO public.system_lang_keys (lang_key, fi, en, ch, yue, creation_spec)
    SELECT lang_key, fi, en, ch, yue, 'Tickets #901b/#902: filterbar appearance and phone search controls.'
    FROM copy
    WHERE NOT EXISTS (SELECT 1 FROM public.system_lang_keys existing WHERE existing.lang_key = copy.lang_key)
    RETURNING id, lang_key, fi, en, ch, yue
), served AS (
    SELECT * FROM written UNION ALL
    SELECT k.id, k.lang_key, k.fi, k.en, k.ch, k.yue
    FROM public.system_lang_keys k JOIN copy USING (lang_key)
    WHERE k.lang_key NOT IN (SELECT lang_key FROM written)
)
INSERT INTO public.system_lang_key_translations AS existing
    (lang_key_id, language_code, translation, source_kind, review_status)
SELECT s.id, translated.language_code, translated.translation, 'manual', 'approved'
FROM served s JOIN copy USING (lang_key)
-- Trim only to detect blanks: space, tab, LF, CR, form feed and vertical tab.
-- Return the original nonblank value, including its surrounding whitespace.
CROSS JOIN LATERAL (VALUES
    ('fi', CASE WHEN NULLIF(btrim(s.fi, E' \t\n\r\f' || chr(11)), '') IS NULL THEN copy.fi ELSE s.fi END),
    ('en', CASE WHEN NULLIF(btrim(s.en, E' \t\n\r\f' || chr(11)), '') IS NULL THEN copy.en ELSE s.en END),
    ('ch', CASE WHEN NULLIF(btrim(s.ch, E' \t\n\r\f' || chr(11)), '') IS NULL THEN copy.ch ELSE s.ch END),
    ('yue', CASE WHEN NULLIF(btrim(s.yue, E' \t\n\r\f' || chr(11)), '') IS NULL THEN copy.yue ELSE s.yue END),
    ('zh-CN', CASE WHEN NULLIF(btrim(s.ch, E' \t\n\r\f' || chr(11)), '') IS NULL THEN copy.ch ELSE s.ch END),
    ('zh-TW', copy.tw),
    ('zh-HK', CASE WHEN NULLIF(btrim(s.yue, E' \t\n\r\f' || chr(11)), '') IS NULL THEN copy.yue ELSE s.yue END)
) AS translated(language_code, translation)
JOIN public.system_languages AS language ON language.language_code = translated.language_code
WHERE NULLIF(btrim(translated.translation, E' \t\n\r\f' || chr(11)), '') IS NOT NULL
AND NOT EXISTS (
    SELECT 1 FROM public.system_lang_key_translations retained
    WHERE retained.lang_key_id = s.id AND retained.language_code = translated.language_code
    AND NULLIF(btrim(retained.translation, E' \t\n\r\f' || chr(11)), '') IS NOT NULL
)
ON CONFLICT (lang_key_id, language_code) DO UPDATE SET translation = EXCLUDED.translation
WHERE NULLIF(btrim(existing.translation, E' \t\n\r\f' || chr(11)), '') IS NULL;
-- 20261009000076_seed_dataset_kind_language_keys.sql
-- Labels kind metadata and evidence-read errors in every bundled language.
-- Connects registry inspection and API refusals to the existing translation stores.
-- Preserves authored site translations on upgrades and replay.
-- VERSION_DB: 9.11.0
-- VERSION_DB_OWNER: 20261009000099_record_database_release_9_11_0.sql
WITH authored(lang_key,fi,en,ch,yue) AS (VALUES
 ('table_kind','Tietoaineiston laji','Dataset kind','数据集类型','資料集類型'),
 ('kind_version','Lajisopimuksen versio','Kind contract version','类型契约版本','類型契約版本'),
 ('kind_config','Lajin suhteet ja asetukset','Kind relationships and settings','类型关系与设置','類型關係與設定'),
 ('dataset_kind_evidence_unavailable','Tietoaineiston rakennetta ei voitu tarkistaa. Yritä uudelleen.','The dataset structure could not be checked. Try again.','无法检查数据集结构。请重试。','無法檢查資料集結構。請再試。')
), inserted AS (
 INSERT INTO public.system_lang_keys(lang_key,fi,en,ch,yue,creation_spec)
 SELECT lang_key,fi,en,ch,yue,'WL163 dataset kind contracts.' FROM authored
 WHERE NOT EXISTS (SELECT 1 FROM public.system_lang_keys k WHERE k.lang_key=authored.lang_key)
 RETURNING id,lang_key,fi,en,ch,yue
), served AS (
 SELECT * FROM inserted UNION ALL
 SELECT k.id,k.lang_key,k.fi,k.en,k.ch,k.yue
 FROM public.system_lang_keys k JOIN authored a USING(lang_key)
 WHERE k.lang_key NOT IN (SELECT lang_key FROM inserted)
)
INSERT INTO public.system_lang_key_translations(lang_key_id,language_code,translation,source_kind,review_status)
SELECT s.id,c.language_code,c.translation,'manual',c.review_status FROM served s
JOIN authored a USING(lang_key)
-- Like migration 74, trim only for blank detection; keep nonblank authored bytes.
-- Canonical Chinese candidates follow migrations 71/73's review states.
CROSS JOIN LATERAL(VALUES
 ('fi',CASE WHEN NULLIF(btrim(s.fi,E' \t\n\r\f' || chr(11)),'') IS NULL THEN a.fi ELSE s.fi END,'approved'),
 ('en',CASE WHEN NULLIF(btrim(s.en,E' \t\n\r\f' || chr(11)),'') IS NULL THEN a.en ELSE s.en END,'approved'),
 ('zh-CN',CASE WHEN NULLIF(btrim(s.ch,E' \t\n\r\f' || chr(11)),'') IS NULL THEN a.ch ELSE s.ch END,'needs_review'),
 ('zh-TW',CASE WHEN NULLIF(btrim(s.yue,E' \t\n\r\f' || chr(11)),'') IS NULL THEN a.yue ELSE s.yue END,'needs_review'),
 ('zh-HK',CASE WHEN NULLIF(btrim(s.yue,E' \t\n\r\f' || chr(11)),'') IS NULL THEN a.yue ELSE s.yue END,'needs_review')
) c(language_code,translation,review_status)
JOIN public.system_languages l ON l.language_code=c.language_code
WHERE NULLIF(btrim(c.translation,E' \t\n\r\f' || chr(11)),'') IS NOT NULL
AND NOT EXISTS (SELECT 1 FROM public.system_lang_key_translations t
                  WHERE t.lang_key_id=s.id AND t.language_code=c.language_code);
-- 20261009000081_seed_runtime_grant_policy_wait_language_key.sql
-- Seeds the bounded policy-lock wait refusal in every bundled language.
-- Connects permission mutation refusals to legacy and normalized copy.
-- Preserves site-authored wording on upgrades and replay.
-- VERSION_DB: 9.11.0
-- VERSION_DB_OWNER: 20261009000099_record_database_release_9_11_0.sql

WITH authored(lang_key, fi, en, ch, yue, zh_tw, zh_hk) AS (VALUES
    ('error_runtime_grant_policy_busy',
     'Toista oikeusmuutosta tallennetaan vielä. Yritä hetken kuluttua uudelleen.',
     'Another permission change is still being saved. Try again in a moment.',
     '另一个权限更改仍在保存中。请稍后再试。',
     '另一項權限更改仲儲存緊。請稍後再試。',
     '另一項權限變更仍在儲存中。請稍後再試。',
     '另一項權限更改仍在儲存中。請稍後再試。')
), written AS (
    INSERT INTO public.system_lang_keys AS existing(lang_key, fi, en, ch, yue, creation_spec)
    SELECT lang_key, fi, en, ch, yue, 'Ticket 919 bounded permission-policy wait refusal.' FROM authored
    ON CONFLICT (lang_key) DO UPDATE SET
        -- Legacy columns win in the language reader. Fill their gaps from the
        -- same locale's normalized wording before considering shipped defaults.
        fi = CASE WHEN NULLIF(btrim(existing.fi), '') IS NULL THEN COALESCE((
            SELECT t.translation FROM public.system_lang_key_translations t
            WHERE t.lang_key_id = existing.id AND t.language_code = 'fi'
        ), EXCLUDED.fi) ELSE existing.fi END,
        en = CASE WHEN NULLIF(btrim(existing.en), '') IS NULL THEN COALESCE((
            SELECT t.translation FROM public.system_lang_key_translations t
            WHERE t.lang_key_id = existing.id AND t.language_code = 'en'
        ), EXCLUDED.en) ELSE existing.en END,
        ch = CASE WHEN NULLIF(btrim(existing.ch), '') IS NULL THEN COALESCE((
            SELECT t.translation FROM public.system_lang_key_translations t
            WHERE t.lang_key_id = existing.id AND t.language_code = 'ch'
        ), EXCLUDED.ch) ELSE existing.ch END,
        yue = CASE WHEN NULLIF(btrim(existing.yue), '') IS NULL THEN COALESCE((
            SELECT t.translation FROM public.system_lang_key_translations t
            WHERE t.lang_key_id = existing.id AND t.language_code = 'yue'
        ), EXCLUDED.yue) ELSE existing.yue END
    WHERE NULLIF(btrim(existing.fi), '') IS NULL OR NULLIF(btrim(existing.en), '') IS NULL
       OR NULLIF(btrim(existing.ch), '') IS NULL OR NULLIF(btrim(existing.yue), '') IS NULL
    RETURNING existing.id, existing.lang_key, existing.fi, existing.en, existing.ch, existing.yue
), served AS (
    SELECT * FROM written UNION ALL
    SELECT k.id, k.lang_key, k.fi, k.en, k.ch, k.yue FROM public.system_lang_keys k
    JOIN authored USING(lang_key) WHERE k.lang_key NOT IN (SELECT lang_key FROM written)
)
INSERT INTO public.system_lang_key_translations(lang_key_id, language_code, translation, source_kind, review_status)
SELECT s.id, c.language_code, c.translation, 'manual', c.review_status FROM served s
JOIN authored a USING(lang_key)
-- Chinese locales have their own copy; Cantonese remains the legacy yue copy.
-- Keep the catalogue's existing review policy without enabling new selectors.
CROSS JOIN LATERAL (VALUES
    ('fi', s.fi, 'approved'), ('en', s.en, 'approved'),
    ('zh-CN', s.ch, 'needs_review'), ('zh-TW', a.zh_tw, 'needs_review'), ('zh-HK', a.zh_hk, 'needs_review'),
    ('ch', s.ch, 'needs_review'), ('yue', s.yue, 'needs_review')
) c(language_code, translation, review_status)
JOIN public.system_languages l ON l.language_code=c.language_code
WHERE NULLIF(btrim(c.translation), '') IS NOT NULL AND NOT EXISTS (
    SELECT 1 FROM public.system_lang_key_translations t
    WHERE t.lang_key_id=s.id AND t.language_code=c.language_code
);
-- 20261013000002_seed_card_and_filterbar_language_keys.sql
-- Seeds card and filterbar copy through the shared interface dictionaries.
-- Connects upgrades and fresh bootstrap to all four legacy UI language codes and canonical locales.
-- Preserves nonblank site copy, repairing only missing copy and exact English fallbacks in other languages.
-- VERSION_DB: 9.11.1
-- VERSION_DB_OWNER: 20261013000099_record_database_release_9_11_1.sql

-- Count labels have their own namespace: result/results may be site headings,
-- whose wording and grammatical form must survive this migration unchanged.
WITH copy(lang_key, fi, en, ch, tw, yue) AS (VALUES
    ('sort_newest', 'Uusimmat ensin', 'Newest first', '最新优先', '最新優先', '最新先'),
    ('sort_oldest', 'Vanhimmat ensin', 'Oldest first', '最旧优先', '最舊優先', '最舊先'),
    ('sort_updated_newest', 'Viimeksi päivitetyt ensin', 'Recently updated first', '最近更新优先', '最近更新優先', '最近更新先'),
    ('sort_updated_oldest', 'Vanhimmin päivitetyt ensin', 'Least recently updated first', '最早更新优先', '最早更新優先', '最耐冇更新先'),
    ('search_relevance', 'Hakurelevanssi', 'Search relevance', '搜索相关度', '搜尋相關度', '搜尋相關度'),
    ('sort_images_first', 'Kuvalliset ensin', 'Rows with images first', '有图片的行优先', '有圖片的資料列優先', '有圖片嘅資料列優先'),
    ('results_count_singular', 'tulos', 'result', '个结果', '個結果', '個結果'),
    ('results_count_plural', 'tulosta', 'results', '个结果', '個結果', '個結果'),
    ('results_count_text_search_singular', 'tulos tekstihaulla', 'result in text search', '个文本搜索结果', '個文字搜尋結果', '個文字搜尋結果'),
    ('results_count_text_search_plural', 'tulosta tekstihaulla', 'results in text search', '个文本搜索结果', '個文字搜尋結果', '個文字搜尋結果'),
    ('results_count_ai_search_singular', 'tulos tekoälyhaulla', 'result in AI search', '个人工智能搜索结果', '個人工智能搜尋結果', '個 AI 搜尋結果'),
    ('results_count_ai_search_plural', 'tulosta tekoälyhaulla', 'results in AI search', '个人工智能搜索结果', '個人工智能搜尋結果', '個 AI 搜尋結果'),
    ('edit_fields_view', 'Muokkaa kenttänäkymää', 'Edit fields view', '编辑字段视图', '編輯欄位檢視', '編輯欄位檢視'),
    ('add_row_to_dataset', 'Lisää rivi: $table_name', 'Add row: $table_name', '添加行：$table_name', '新增資料列：$table_name', '新增資料列：$table_name'),
    ('unknown', 'Tuntematon', 'Unknown', '未知', '未知', '未知道'),
    ('created_by_name', 'Luojan nimi', 'Created by name', '创建者姓名', '建立者姓名', '建立者姓名'),
    ('owner_name (ln)', 'Omistajan nimi', 'Owner name (ln)', '所有者姓名', '擁有者姓名', '擁有者姓名'),
    ('search_for_created_by_name', 'Hae luojan nimellä', 'Search for created by name', '按创建者姓名搜索', '按建立者姓名搜尋', '按建立者姓名搜尋'),
    ('search_for_owner_name (ln)', 'Hae omistajan nimellä', 'Search for owner name (ln)', '按所有者姓名搜索', '按擁有者姓名搜尋', '按擁有者姓名搜尋'),
    ('created_by_name_asc', 'Luojan nimi, nouseva', 'Created by name, ascending', '创建者姓名，升序', '建立者姓名，升序', '建立者姓名，升序'),
    ('created_by_name_desc', 'Luojan nimi, laskeva', 'Created by name, descending', '创建者姓名，降序', '建立者姓名，降序', '建立者姓名，降序'),
    ('owner_name (ln)_asc', 'Omistajan nimi, nouseva', 'Owner name (ln), ascending', '所有者姓名，升序', '擁有者姓名，升序', '擁有者姓名，升序'),
    ('owner_name (ln)_desc', 'Omistajan nimi, laskeva', 'Owner name (ln), descending', '所有者姓名，降序', '擁有者姓名，降序', '擁有者姓名，降序')
), written AS (
    INSERT INTO public.system_lang_keys (lang_key, fi, en, ch, yue, creation_spec)
    SELECT lang_key, fi, en, ch, yue, 'Owner-approved card/filterbar interface copy, 12 October 2026.'
    FROM copy
    WHERE NOT EXISTS (SELECT 1 FROM public.system_lang_keys existing WHERE existing.lang_key = copy.lang_key)
    RETURNING id, lang_key, fi, en, ch, yue
), repaired AS (
    -- lang.go prefers nonblank legacy columns. Repair them too, and return their
    -- new values: sibling CTEs otherwise read the statement's pre-update snapshot.
    UPDATE public.system_lang_keys AS existing
    SET fi = CASE WHEN NULLIF(btrim(existing.fi, E' \t\n\r\f' || chr(11)), '') IS NULL
                   OR existing.fi COLLATE "C" = copy.en COLLATE "C" THEN copy.fi ELSE existing.fi END,
        en = CASE WHEN NULLIF(btrim(existing.en, E' \t\n\r\f' || chr(11)), '') IS NULL THEN copy.en ELSE existing.en END,
        ch = CASE WHEN NULLIF(btrim(existing.ch, E' \t\n\r\f' || chr(11)), '') IS NULL
                   OR existing.ch COLLATE "C" = copy.en COLLATE "C" THEN copy.ch ELSE existing.ch END,
        yue = CASE WHEN NULLIF(btrim(existing.yue, E' \t\n\r\f' || chr(11)), '') IS NULL
                    OR existing.yue COLLATE "C" = copy.en COLLATE "C" THEN copy.yue ELSE existing.yue END
    FROM copy
    WHERE existing.lang_key = copy.lang_key
      AND (NULLIF(btrim(existing.fi, E' \t\n\r\f' || chr(11)), '') IS NULL OR existing.fi COLLATE "C" = copy.en COLLATE "C"
        OR NULLIF(btrim(existing.en, E' \t\n\r\f' || chr(11)), '') IS NULL
        OR NULLIF(btrim(existing.ch, E' \t\n\r\f' || chr(11)), '') IS NULL OR existing.ch COLLATE "C" = copy.en COLLATE "C"
        OR NULLIF(btrim(existing.yue, E' \t\n\r\f' || chr(11)), '') IS NULL OR existing.yue COLLATE "C" = copy.en COLLATE "C")
    RETURNING existing.id, existing.lang_key, existing.fi, existing.en, existing.ch, existing.yue
), served AS (
    SELECT * FROM written UNION ALL SELECT * FROM repaired UNION ALL
    SELECT k.id, k.lang_key, k.fi, k.en, k.ch, k.yue
    FROM public.system_lang_keys k JOIN copy USING (lang_key)
    WHERE k.id NOT IN (SELECT id FROM written UNION ALL SELECT id FROM repaired)
)
INSERT INTO public.system_lang_key_translations AS existing
    (lang_key_id, language_code, translation, source_kind, review_status)
SELECT s.id, translated.language_code, translated.translation, 'manual', 'approved'
FROM served s JOIN copy USING (lang_key)
CROSS JOIN LATERAL (VALUES
    ('fi', s.fi),
    ('en', s.en),
    ('ch', s.ch),
    ('yue', s.yue),
    ('zh-CN', s.ch),
    ('zh-TW', copy.tw),
    ('zh-HK', s.yue)
 ) AS translated(language_code, translation)
JOIN public.system_languages AS language ON language.language_code = translated.language_code
WHERE NULLIF(btrim(translated.translation, E' \t\n\r\f' || chr(11)), '') IS NOT NULL
AND NOT EXISTS (
    SELECT 1 FROM public.system_lang_key_translations retained
    WHERE retained.lang_key_id = s.id AND retained.language_code = translated.language_code
      AND NULLIF(btrim(retained.translation, E' \t\n\r\f' || chr(11)), '') IS NOT NULL
      AND NOT (retained.language_code <> 'en' AND retained.translation COLLATE "C" = copy.en COLLATE "C")
)
ON CONFLICT (lang_key_id, language_code) DO UPDATE
SET translation = EXCLUDED.translation, source_kind = 'manual', review_status = 'approved'
WHERE NULLIF(btrim(existing.translation, E' \t\n\r\f' || chr(11)), '') IS NULL
   OR (existing.language_code <> 'en' AND existing.translation COLLATE "C" = (
       SELECT copy.en FROM copy JOIN served USING (lang_key) WHERE served.id = existing.lang_key_id) COLLATE "C"
       AND existing.translation IS DISTINCT FROM EXCLUDED.translation);
-- 20261014000001_seed_article_view_access_language_keys.sql
-- Seeds explanations for missing article routes and field-settings group warnings.
-- Connects upgrades and the public bootstrap to the same reviewed multilingual copy.
-- Preserves every nonblank site translation; does not change any permission.
-- VERSION_DB: 9.11.2
-- VERSION_DB_OWNER: 20261014000099_record_database_release_9_11_2.sql

WITH copy(lang_key, fi, en, ch, tw, yue) AS (VALUES
    ('article_view_permission_missing', 'Artikkelia ei voi avata, koska sinulta puuttuu artikkelinäkymän käyttöoikeus.', 'You cannot open this article because you do not have permission to use the article view.', '你没有文章视图的使用权限，无法打开此文章。', '你沒有文章視圖的使用權限，無法開啟此文章。', '你冇文章視圖嘅使用權限，無法開啟呢篇文章。'),
    ('view_group_permission_missing', 'Ryhmällä ei ole tämän näkymän käyttöoikeutta. Kenttien valinta ei anna käyttöoikeutta.', 'This group does not have permission to open this view. Field selection does not grant access.', '此用户组没有打开此视图的权限。选择字段不会授予访问权限。', '此使用者群組沒有開啟此視圖的權限。選擇欄位不會授予存取權限。', '呢個用戶群組冇開啟呢個檢視嘅權限。揀選欄位唔會授予存取權限。'),
    ('view_group_open_permissions', 'Avaa Käyttöoikeudet', 'Open Permissions', '打开权限管理', '開啟權限管理', '開啟權限管理'),
    ('view_group_permissions_unavailable', 'Näkymän käyttöoikeuksia ei voitu tarkistaa.', 'View permissions could not be checked.', '无法检查视图权限。', '無法檢查視圖權限。', '未能檢查檢視權限。')
), written AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, ch, yue, creation_spec)
    SELECT lang_key, fi, en, ch, yue, 'Article-view permission explanations, owner decision K379.' FROM copy
    ON CONFLICT (lang_key) DO UPDATE
    SET fi = CASE WHEN NULLIF(btrim(existing.fi), '') IS NULL THEN EXCLUDED.fi ELSE existing.fi END,
        en = CASE WHEN NULLIF(btrim(existing.en), '') IS NULL THEN EXCLUDED.en ELSE existing.en END,
        ch = CASE WHEN NULLIF(btrim(existing.ch), '') IS NULL THEN EXCLUDED.ch ELSE existing.ch END,
        yue = CASE WHEN NULLIF(btrim(existing.yue), '') IS NULL THEN EXCLUDED.yue ELSE existing.yue END
    WHERE NULLIF(btrim(existing.fi), '') IS NULL OR NULLIF(btrim(existing.en), '') IS NULL
       OR NULLIF(btrim(existing.ch), '') IS NULL OR NULLIF(btrim(existing.yue), '') IS NULL
    RETURNING id, lang_key, fi, en, ch, yue
), served AS (
    SELECT * FROM written UNION ALL
    SELECT k.id, k.lang_key, k.fi, k.en, k.ch, k.yue FROM public.system_lang_keys k JOIN copy USING (lang_key)
    WHERE k.id NOT IN (SELECT id FROM written)
)
INSERT INTO public.system_lang_key_translations AS existing
    (lang_key_id, language_code, translation, source_kind, review_status)
SELECT s.id, translated.language_code, translated.translation, 'manual', 'approved'
FROM served s JOIN copy USING (lang_key)
CROSS JOIN LATERAL (VALUES
    ('fi', s.fi), ('en', s.en), ('ch', s.ch), ('yue', s.yue),
    ('zh-CN', s.ch), ('zh-TW', copy.tw), ('zh-HK', s.yue)
) AS translated(language_code, translation)
JOIN public.system_languages language ON language.language_code = translated.language_code
ON CONFLICT (lang_key_id, language_code) DO UPDATE
SET translation = EXCLUDED.translation, source_kind = EXCLUDED.source_kind, review_status = EXCLUDED.review_status
WHERE NULLIF(btrim(existing.translation), '') IS NULL;

INSERT INTO public.system_lang_key_sources
    (lang_key_id, source_type, source_high, source_low, usage_explanation, last_seen)
SELECT id, 'code', CASE WHEN lang_key = 'article_view_permission_missing'
    THEN 'frontend/core_components/table_views/card_view/article_view_access.js'
    ELSE 'frontend/core_components/admin_tools/view_group_permission_warnings.js' END,
    '', 'Article-view permission explanations, owner decision K379.', CURRENT_DATE
FROM public.system_lang_keys
WHERE lang_key IN ('article_view_permission_missing', 'view_group_permission_missing', 'view_group_open_permissions', 'view_group_permissions_unavailable')
ON CONFLICT (lang_key_id, source_type, source_high) DO NOTHING;
-- 20261015000001_seed_record_title_language_keys.sql
-- Seeds generated record names and the new-dataset automatic role choice.
-- Connects all card/article renderers and creation to existing UI dictionaries.
-- Preserves authored translations on upgrades and in fresh bootstrap.
-- VERSION_DB: 9.12.0
-- VERSION_DB_OWNER: 20261015000099_record_database_release_9_12_0.sql

WITH copy(lang_key, fi, en, ch, yue) AS (VALUES
    ('record_title_with_id', 'Tietue {id}', 'Record {id}', '记录 {id}', '記錄 {id}'),
    ('record_title_without_id', 'Tietue', 'Record', '记录', '記錄'),
    ('card_role_automatic', 'Automaattinen', 'Automatic', '自动', '自動')
)
INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, ch, yue, creation_spec)
SELECT lang_key, fi, en, ch, yue, 'Record titles and creation defaults, ticket 962'
FROM copy
ON CONFLICT (lang_key) DO UPDATE SET
    fi = COALESCE(NULLIF(existing.fi, ''), EXCLUDED.fi),
    en = COALESCE(NULLIF(existing.en, ''), EXCLUDED.en),
    ch = COALESCE(NULLIF(existing.ch, ''), EXCLUDED.ch),
    yue = COALESCE(NULLIF(existing.yue, ''), EXCLUDED.yue);

INSERT INTO public.system_lang_key_translations AS existing
    (lang_key_id, language_code, translation, source_kind, review_status)
SELECT keys.id, copy.language_code, copy.translation, 'manual', 'approved'
FROM public.system_lang_keys keys
CROSS JOIN LATERAL (VALUES
    ('fi', keys.fi), ('en', keys.en), ('ch', keys.ch), ('yue', keys.yue),
    ('zh-CN', keys.ch), ('zh-TW', CASE keys.lang_key
        WHEN 'record_title_with_id' THEN '記錄 {id}' WHEN 'record_title_without_id' THEN '記錄' ELSE '自動' END),
    ('zh-HK', keys.yue)
) copy(language_code, translation)
JOIN public.system_languages languages ON languages.language_code = copy.language_code
WHERE keys.lang_key IN ('record_title_with_id', 'record_title_without_id', 'card_role_automatic')
ON CONFLICT (lang_key_id, language_code) DO UPDATE
SET translation = EXCLUDED.translation
WHERE NULLIF(btrim(existing.translation), '') IS NULL;
-- 20261015000003_seed_dataset_default_view_language_keys.sql
-- Seeds the administrator filterbar default-view label, checkbox and failure message.
-- Connects upgrades and fresh bootstrap to the same multilingual interface keys.
-- Preserves authored translations and changes no route or group permissions.
-- VERSION_DB: 9.12.0
-- VERSION_DB_OWNER: 20261015000099_record_database_release_9_12_0.sql

WITH copy(lang_key, fi, en, ch, tw, yue) AS (VALUES
    ('dataset_default_view_for', 'Oletusnäkymä aineistolle', 'Default view for', '数据集默认视图', '資料集預設視圖', '資料集預設檢視'),
    ('dataset_default_view_saved', 'Oletusnäkymä', 'Default', '默认', '預設', '預設'),
    ('dataset_default_view_error', 'Oletusnäkymää ei voitu tallentaa. Yritä uudelleen.', 'The default view could not be saved. Try again.', '无法保存默认视图。请重试。', '無法儲存預設視圖。請重試。', '未能儲存預設檢視。請再試。')
), written AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, ch, yue, creation_spec)
    SELECT lang_key, fi, en, ch, yue, 'Dataset default view control, WL162.' FROM copy
    ON CONFLICT (lang_key) DO UPDATE
    SET fi = CASE WHEN NULLIF(btrim(existing.fi), '') IS NULL THEN EXCLUDED.fi ELSE existing.fi END,
        en = CASE WHEN NULLIF(btrim(existing.en), '') IS NULL THEN EXCLUDED.en ELSE existing.en END,
        ch = CASE WHEN NULLIF(btrim(existing.ch), '') IS NULL THEN EXCLUDED.ch ELSE existing.ch END,
        yue = CASE WHEN NULLIF(btrim(existing.yue), '') IS NULL THEN EXCLUDED.yue ELSE existing.yue END
    WHERE NULLIF(btrim(existing.fi), '') IS NULL OR NULLIF(btrim(existing.en), '') IS NULL
       OR NULLIF(btrim(existing.ch), '') IS NULL OR NULLIF(btrim(existing.yue), '') IS NULL
    RETURNING id, lang_key, fi, en, ch, yue
), served AS (
    SELECT * FROM written UNION ALL
    SELECT k.id, k.lang_key, k.fi, k.en, k.ch, k.yue FROM public.system_lang_keys k JOIN copy USING (lang_key)
    WHERE k.id NOT IN (SELECT id FROM written)
)
INSERT INTO public.system_lang_key_translations AS existing
    (lang_key_id, language_code, translation, source_kind, review_status)
SELECT s.id, translated.language_code, translated.translation, 'manual', 'approved'
FROM served s JOIN copy USING (lang_key)
CROSS JOIN LATERAL (VALUES
    ('fi', s.fi), ('en', s.en), ('ch', s.ch), ('yue', s.yue),
    ('zh-CN', s.ch), ('zh-TW', copy.tw), ('zh-HK', s.yue)
) AS translated(language_code, translation)
JOIN public.system_languages language ON language.language_code = translated.language_code
ON CONFLICT (lang_key_id, language_code) DO UPDATE
SET translation = EXCLUDED.translation, source_kind = EXCLUDED.source_kind, review_status = EXCLUDED.review_status
WHERE NULLIF(btrim(existing.translation), '') IS NULL;

-- 20261015000004_seed_lang_key_archiving_paused_language_keys.sql
-- Seeds Finnish/English copy for report-only language-key orphan maintenance.
-- Connects upgrades and the public bootstrap to the same translated pause notice.
-- Preserves nonblank site copy and leaves all other languages untouched (K175).
-- VERSION_DB: 9.12.0
-- VERSION_DB_OWNER: 20261015000099_record_database_release_9_12_0.sql

WITH copy(lang_key, fi, en) AS (VALUES
    ('consistency_orphan_archiving_paused', 'Orpo kieliavain. Arkistointi on keskeytetty; avain on vain raportoitavana.', 'Orphan language key. Archiving is paused; this key is report-only.'),
    ('consistency_synthetic_key_archiving_paused', 'Synteettinen testiavain. Arkistointi on keskeytetty; avain on vain raportoitavana.', 'Synthetic test language key. Archiving is paused; this key is report-only.'),
    ('consistency_orphan_age_days', 'Orpona $count päivää.', 'Orphan for $count day(s).'),
    ('consistency_lang_key_counting_source', 'Avaimella on käytöksi laskettava lähde, joten se säilytetään.', 'This key has a counting source and is kept.')
), written AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, creation_spec)
    SELECT lang_key, fi, en, 'Language-key archiving pause, owner decision K423 (WO-J35 B1).' FROM copy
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
ON CONFLICT (lang_key_id, language_code) DO UPDATE
SET translation = EXCLUDED.translation, source_kind = EXCLUDED.source_kind, review_status = EXCLUDED.review_status
WHERE NULLIF(btrim(existing.translation), '') IS NULL;

INSERT INTO public.system_lang_key_sources
    (lang_key_id, source_type, source_high, source_low, usage_explanation, last_seen)
SELECT id, 'code', 'backend/core_components/system_table_tools/lang_key_consistency_checks.go',
    '', 'Language-key archiving pause, owner decision K423 (WO-J35 B1).', CURRENT_DATE
FROM public.system_lang_keys
WHERE lang_key IN ('consistency_orphan_archiving_paused', 'consistency_synthetic_key_archiving_paused',
    'consistency_orphan_age_days', 'consistency_lang_key_counting_source')
ON CONFLICT (lang_key_id, source_type, source_high) DO NOTHING;
-- 20261015000005_seed_row_group_match_selector_language_keys.sql
-- Seeds the category selector legend, direction tags and expandable help.
-- Connects upgrade and bootstrap copy to the owning category-card catalogue.
-- Replaces only exact old seed wording and keeps every other site translation.
-- VERSION_DB: 9.12.0
-- VERSION_DB_OWNER: 20261015000099_record_database_release_9_12_0.sql

-- 1. Withdraw only the exact superseded seed text, independently in each store.
WITH superseded_copy(lang_key, fi, en) AS (VALUES
    ('row_group_match_any', 'Vähintään yksi', 'At least one'),
    ('row_group_match_all', 'Kaikki valitut', 'All selected')
), withdrawn_translations AS (
    DELETE FROM public.system_lang_key_translations AS stored
    USING public.system_lang_keys AS keys, superseded_copy AS superseded
    WHERE keys.id = stored.lang_key_id AND keys.lang_key = superseded.lang_key
      AND ((stored.language_code = 'fi' AND stored.translation = superseded.fi)
        OR (stored.language_code = 'en' AND stored.translation = superseded.en))
    RETURNING stored.lang_key_id
)
UPDATE public.system_lang_keys AS keys
SET fi = CASE WHEN keys.fi = superseded.fi THEN NULL ELSE keys.fi END,
    en = CASE WHEN keys.en = superseded.en THEN NULL ELSE keys.en END,
    updated = now()
FROM superseded_copy AS superseded
WHERE keys.lang_key = superseded.lang_key
  AND (keys.fi = superseded.fi OR keys.en = superseded.en);

-- 2. Fill empty columns, retaining authored normalized-only copy, then mirror
-- the served Finnish/English values into missing or blank normalized rows.
WITH authored_keys(lang_key, fi, en) AS (VALUES
    ('row_group_match_legend', 'Kun valitset useita', 'When you select several'),
    ('row_group_match_any_effect', 'Enemmän tuloksia', 'More results'),
    ('row_group_match_all_effect', 'Vähemmän tuloksia', 'Fewer results'),
    ('row_group_match_help_label', 'Selitä valintojen yhdistäminen', 'Explain how selections combine'),
    ('row_group_match_headings_hint', 'Eri otsikoiden valinnat rajaavat hakua aina yhdessä.', 'Selections under different headings always narrow the search together.'),
    ('row_group_match_any', 'Mikä tahansa käy', 'Accept any'),
    ('row_group_match_all', 'Kaikki vaaditaan', 'Require all')
), resolved AS (
    SELECT copy.lang_key,
        COALESCE(CASE WHEN NULLIF(btrim(keys.fi), '') IS NOT NULL THEN keys.fi END,
            CASE WHEN NULLIF(btrim(fi.translation), '') IS NOT NULL THEN fi.translation END, copy.fi) AS fi,
        COALESCE(CASE WHEN NULLIF(btrim(keys.en), '') IS NOT NULL THEN keys.en END,
            CASE WHEN NULLIF(btrim(en.translation), '') IS NOT NULL THEN en.translation END, copy.en) AS en
    FROM authored_keys copy
    LEFT JOIN public.system_lang_keys keys USING (lang_key)
    LEFT JOIN public.system_lang_key_translations fi ON fi.lang_key_id = keys.id AND fi.language_code = 'fi'
    LEFT JOIN public.system_lang_key_translations en ON en.lang_key_id = keys.id AND en.language_code = 'en'
), written AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, creation_spec)
    SELECT lang_key, fi, en, 'Category match selector copy, owner decision K416 (WO26).' FROM resolved
    ON CONFLICT (lang_key) DO UPDATE
    SET fi = CASE WHEN NULLIF(btrim(existing.fi), '') IS NULL THEN EXCLUDED.fi ELSE existing.fi END,
        en = CASE WHEN NULLIF(btrim(existing.en), '') IS NULL THEN EXCLUDED.en ELSE existing.en END
    WHERE NULLIF(btrim(existing.fi), '') IS NULL OR NULLIF(btrim(existing.en), '') IS NULL
    RETURNING id, lang_key, fi, en
), served AS (
    SELECT * FROM written UNION ALL
    SELECT k.id, k.lang_key, k.fi, k.en FROM public.system_lang_keys k JOIN authored_keys USING (lang_key)
    WHERE k.id NOT IN (SELECT id FROM written)
)
INSERT INTO public.system_lang_key_translations AS existing
    (lang_key_id, language_code, translation, source_kind, review_status)
SELECT s.id, translated.language_code, translated.translation, 'manual', 'approved'
FROM served s
CROSS JOIN LATERAL (VALUES ('fi', s.fi), ('en', s.en)) AS translated(language_code, translation)
JOIN public.system_languages language ON language.language_code = translated.language_code
ON CONFLICT (lang_key_id, language_code) DO UPDATE
SET translation = EXCLUDED.translation, source_kind = EXCLUDED.source_kind, review_status = EXCLUDED.review_status
WHERE NULLIF(btrim(existing.translation), '') IS NULL;

-- 3. Give each key translation context; the module catalogue renews code use.
INSERT INTO public.system_lang_key_sources
    (lang_key_id, source_type, source_high, source_low, usage_explanation, last_seen)
SELECT keys.id, 'code', 'frontend/core_components/filterbar/filter_list/row_group_facet_card_builder.js',
    '', copy.usage_explanation, CURRENT_DATE
FROM public.system_lang_keys keys
JOIN (VALUES
    ('row_group_match_legend', 'Legend for combining several selected values under one category heading.'),
    ('row_group_match_any_effect', 'Fixed direction tag beside Accept any; gives at least as many results as Require all.'),
    ('row_group_match_all_effect', 'Fixed direction tag beside Require all; gives at most as many results as Accept any.'),
    ('row_group_match_help_label', 'Accessible name of the button that expands category matching explanations.'),
    ('row_group_match_headings_hint', 'Third help line: selections under different headings always combine together.'),
    ('row_group_match_any', 'Native radio label and help heading: accept any selected value under this heading.'),
    ('row_group_match_all', 'Native radio label and help heading: require every selected value under this heading.')
) copy(lang_key, usage_explanation) USING (lang_key)
ON CONFLICT (lang_key_id, source_type, source_high) DO NOTHING;
-- 20261015000007_seed_client_error_notice_language_key.sql
-- Seeds the generic browser-error notice for visitors and ordinary users.
-- Connects upgraded and fresh installs to the runtime monitor translation key.
-- Preserves authored site copy in both translation stores on repeat runs.
-- VERSION_DB: 9.12.0
-- VERSION_DB_OWNER: 20261015000099_record_database_release_9_12_0.sql

WITH authored_keys(lang_key, fi, en) AS (VALUES
    ('client_error_notice', 'Sovelluksessa tapahtui virhe. Kokeile ladata sivu uudelleen.', 'The application ran into an error. Try reloading the page.')
), resolved AS (
    SELECT copy.lang_key,
        COALESCE(CASE WHEN NULLIF(btrim(keys.fi), '') IS NOT NULL THEN keys.fi END,
            CASE WHEN NULLIF(btrim(fi.translation), '') IS NOT NULL THEN fi.translation END, copy.fi) AS fi,
        COALESCE(CASE WHEN NULLIF(btrim(keys.en), '') IS NOT NULL THEN keys.en END,
            CASE WHEN NULLIF(btrim(en.translation), '') IS NOT NULL THEN en.translation END, copy.en) AS en
    FROM authored_keys copy
    LEFT JOIN public.system_lang_keys keys USING (lang_key)
    LEFT JOIN public.system_lang_key_translations fi ON fi.lang_key_id = keys.id AND fi.language_code = 'fi'
    LEFT JOIN public.system_lang_key_translations en ON en.lang_key_id = keys.id AND en.language_code = 'en'
), written AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, creation_spec)
    SELECT lang_key, fi, en, 'Generic own-client-error notice, owner-approved WO35; technical detail belongs in the console.' FROM resolved
    ON CONFLICT (lang_key) DO UPDATE
    SET fi = CASE WHEN NULLIF(btrim(existing.fi), '') IS NULL THEN EXCLUDED.fi ELSE existing.fi END,
        en = CASE WHEN NULLIF(btrim(existing.en), '') IS NULL THEN EXCLUDED.en ELSE existing.en END
    WHERE NULLIF(btrim(existing.fi), '') IS NULL OR NULLIF(btrim(existing.en), '') IS NULL
    RETURNING id, lang_key, fi, en
), served AS (
    SELECT * FROM written UNION ALL
    SELECT k.id, k.lang_key, k.fi, k.en FROM public.system_lang_keys k JOIN authored_keys USING (lang_key)
    WHERE k.id NOT IN (SELECT id FROM written)
)
INSERT INTO public.system_lang_key_translations AS existing
    (lang_key_id, language_code, translation, source_kind, review_status)
SELECT s.id, translated.language_code, translated.translation, 'manual', 'approved'
FROM served s
CROSS JOIN LATERAL (VALUES ('fi', s.fi), ('en', s.en)) AS translated(language_code, translation)
JOIN public.system_languages language ON language.language_code = translated.language_code
ON CONFLICT (lang_key_id, language_code) DO UPDATE
SET translation = EXCLUDED.translation, source_kind = EXCLUDED.source_kind, review_status = EXCLUDED.review_status
WHERE NULLIF(btrim(existing.translation), '') IS NULL;

-- Register translation context for startup source scanning and retirement safety.
INSERT INTO public.system_lang_key_sources
    (lang_key_id, source_type, source_high, source_low, usage_explanation, last_seen)
SELECT id, 'code', 'frontend/core_components/error_and_status_handling/client_error_notice.js',
    '', 'Persistent generic notice for an application-owned JavaScript error; visitors never see technical text.', CURRENT_DATE
FROM public.system_lang_keys WHERE lang_key = 'client_error_notice'
ON CONFLICT (lang_key_id, source_type, source_high) DO NOTHING;
-- 20261015000014_seed_redirect_notice_language_keys.sql
-- Seeds missing and deleted dataset redirect notices in Finnish and English.
-- Connects upgraded and fresh installs to the root redirect translation nodes.
-- Preserves authored site copy in both translation stores on repeat runs.
-- VERSION_DB: 9.12.0
-- VERSION_DB_OWNER: 20261015000099_record_database_release_9_12_0.sql

WITH authored_keys(lang_key, fi, en) AS (VALUES
    ('dataset_redirect_missing_named', 'Näkymää $table_name ei löytynyt. Siirryttiin oletusnäkymään.', 'View $table_name was not found. Switched to the default view.'),
    ('dataset_redirect_missing', 'Valittua näkymää ei löytynyt. Siirryttiin oletusnäkymään.', 'The selected view was not found. Switched to the default view.'),
    ('dataset_redirect_deleted_named', 'Taulu $table_name on poistettu. Siirryttiin oletusnäkymään.', 'Dataset $table_name has been deleted. Switched to the default view.'),
    ('dataset_redirect_deleted', 'Taulu on poistettu. Siirryttiin oletusnäkymään.', 'The dataset has been deleted. Switched to the default view.')
), resolved AS (
    SELECT copy.lang_key,
        COALESCE(CASE WHEN NULLIF(btrim(keys.fi), '') IS NOT NULL THEN keys.fi END,
            CASE WHEN NULLIF(btrim(fi.translation), '') IS NOT NULL THEN fi.translation END, copy.fi) AS fi,
        COALESCE(CASE WHEN NULLIF(btrim(keys.en), '') IS NOT NULL THEN keys.en END,
            CASE WHEN NULLIF(btrim(en.translation), '') IS NOT NULL THEN en.translation END, copy.en) AS en
    FROM authored_keys copy
    LEFT JOIN public.system_lang_keys keys USING (lang_key)
    LEFT JOIN public.system_lang_key_translations fi ON fi.lang_key_id = keys.id AND fi.language_code = 'fi'
    LEFT JOIN public.system_lang_key_translations en ON en.lang_key_id = keys.id AND en.language_code = 'en'
), written AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, creation_spec)
    SELECT lang_key, fi, en, 'Dataset redirect toast after a missing or deleted dataset; $table_name comes from data-lang-variable.' FROM resolved
    ON CONFLICT (lang_key) DO UPDATE
    SET fi = CASE WHEN NULLIF(btrim(existing.fi), '') IS NULL THEN EXCLUDED.fi ELSE existing.fi END,
        en = CASE WHEN NULLIF(btrim(existing.en), '') IS NULL THEN EXCLUDED.en ELSE existing.en END
    WHERE NULLIF(btrim(existing.fi), '') IS NULL OR NULLIF(btrim(existing.en), '') IS NULL
    RETURNING id, lang_key, fi, en
), served AS (
    SELECT * FROM written UNION ALL
    SELECT k.id, k.lang_key, k.fi, k.en FROM public.system_lang_keys k JOIN authored_keys USING (lang_key)
    WHERE k.id NOT IN (SELECT id FROM written)
)
INSERT INTO public.system_lang_key_translations AS existing
    (lang_key_id, language_code, translation, source_kind, review_status)
SELECT s.id, translated.language_code, translated.translation, 'manual', 'approved'
FROM served s
CROSS JOIN LATERAL (VALUES ('fi', s.fi), ('en', s.en)) AS translated(language_code, translation)
JOIN public.system_languages language ON language.language_code = translated.language_code
ON CONFLICT (lang_key_id, language_code) DO UPDATE
SET translation = EXCLUDED.translation, source_kind = EXCLUDED.source_kind, review_status = EXCLUDED.review_status
WHERE NULLIF(btrim(existing.translation), '') IS NULL;

-- Register translation context for startup source scanning and retirement safety.
INSERT INTO public.system_lang_key_sources
    (lang_key_id, source_type, source_high, source_low, usage_explanation, last_seen)
SELECT id, 'code', 'frontend/core_components/navigation/root_redirect_handler.js',
    '', 'Startup notice after a missing or deleted dataset redirects to the default view; the name stays a separate value.', CURRENT_DATE
FROM public.system_lang_keys WHERE lang_key IN ('dataset_redirect_missing_named', 'dataset_redirect_missing', 'dataset_redirect_deleted_named', 'dataset_redirect_deleted')
ON CONFLICT (lang_key_id, source_type, source_high) DO NOTHING;
-- 20261015000015_seed_cancel_changes_language_key.sql
-- Seeds explicit labels for actions that discard unsaved form changes.
-- Connects upgraded and fresh installs to the reviewed form Cancel actions.
-- Preserves authored site copy in both translation stores on repeat runs.
-- VERSION_DB: 9.12.0
-- VERSION_DB_OWNER: 20261015000099_record_database_release_9_12_0.sql

WITH authored_keys(lang_key, fi, en) AS (VALUES
    ('cancel_changes', 'Peruuta muutokset', 'Cancel changes')
), resolved AS (
    SELECT copy.lang_key,
        COALESCE(CASE WHEN NULLIF(btrim(keys.fi), '') IS NOT NULL THEN keys.fi END,
            CASE WHEN NULLIF(btrim(fi.translation), '') IS NOT NULL THEN fi.translation END, copy.fi) AS fi,
        COALESCE(CASE WHEN NULLIF(btrim(keys.en), '') IS NOT NULL THEN keys.en END,
            CASE WHEN NULLIF(btrim(en.translation), '') IS NOT NULL THEN en.translation END, copy.en) AS en
    FROM authored_keys copy
    LEFT JOIN public.system_lang_keys keys USING (lang_key)
    LEFT JOIN public.system_lang_key_translations fi ON fi.lang_key_id = keys.id AND fi.language_code = 'fi'
    LEFT JOIN public.system_lang_key_translations en ON en.lang_key_id = keys.id AND en.language_code = 'en'
), written AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, creation_spec)
    SELECT lang_key, fi, en, 'WL169 J8 (#873, K403): explicit discard of unsaved form edits; plain close and abort keep cancel.' FROM resolved
    ON CONFLICT (lang_key) DO UPDATE
    SET fi = CASE WHEN NULLIF(btrim(existing.fi), '') IS NULL THEN EXCLUDED.fi ELSE existing.fi END,
        en = CASE WHEN NULLIF(btrim(existing.en), '') IS NULL THEN EXCLUDED.en ELSE existing.en END
    WHERE NULLIF(btrim(existing.fi), '') IS NULL OR NULLIF(btrim(existing.en), '') IS NULL
    RETURNING id, lang_key, fi, en
), served AS (
    SELECT * FROM written UNION ALL
    SELECT k.id, k.lang_key, k.fi, k.en FROM public.system_lang_keys k JOIN authored_keys USING (lang_key)
    WHERE k.id NOT IN (SELECT id FROM written)
)
INSERT INTO public.system_lang_key_translations AS existing
    (lang_key_id, language_code, translation, source_kind, review_status)
SELECT s.id, translated.language_code, translated.translation, 'manual', 'approved'
FROM served s
CROSS JOIN LATERAL (VALUES ('fi', s.fi), ('en', s.en)) AS translated(language_code, translation)
JOIN public.system_languages language ON language.language_code = translated.language_code
ON CONFLICT (lang_key_id, language_code) DO UPDATE
SET translation = EXCLUDED.translation, source_kind = EXCLUDED.source_kind, review_status = EXCLUDED.review_status
WHERE NULLIF(btrim(existing.translation), '') IS NULL;

-- Register one file source per changed frontend consumer, preserving site context on replay.
INSERT INTO public.system_lang_key_sources
    (lang_key_id, source_type, source_high, source_low, usage_explanation, last_seen)
SELECT keys.id, 'code', source.path, '', source.explanation, CURRENT_DATE
FROM public.system_lang_keys keys
CROSS JOIN (VALUES
    ('frontend/core_components/admin_tools/asset_linking/asset_linking_view.js', 'Discard the selected dataset and typed file-size limit in the new asset-link form.'),
    ('frontend/core_components/admin_tools/card_visibility_view.js', 'Reset unsaved field settings or discard the settings draft before changing datasets.'),
    ('frontend/core_components/admin_tools/field_view_editor.js', 'Close the global field editor and discard unsaved field visibility and order changes.'),
    ('frontend/core_components/admin_tools/foreign_keys_view.js', 'Discard the unsaved relation definition in the new foreign-key form.'),
    ('frontend/core_components/admin_tools/row_access_editor.js', 'Discard pending row-permission actions, principals and the typed reason.'),
    ('frontend/core_components/admin_tools/row_group_assignment_editor.js', 'Discard unsaved classification names, new values and row assignments.'),
    ('frontend/core_components/admin_tools/permission_editor.js', 'Reset either permission table or discard unsaved permissions before navigation.'),
    ('frontend/core_components/admin_tools/child_tab_config_view.js', 'Discard child-tab settings when leaving edit mode or changing the selected dataset.'),
    ('frontend/core_components/general_tables/gt_1_row_crud/gt_1_1_row_create/row_submission_handler.js', 'Clear the add-row draft and close its form without saving.'),
    ('frontend/core_components/general_tables/dataset_form/dataset_form.js', 'Close the dataset editor and discard its unsaved settings and column draft.'),
    ('frontend/core_components/general_tables/dataset_form/dataset_form_translation_fallbacks.js', 'Finnish and English fallback copy for discarding the dataset form draft.'),
    ('frontend/core_components/table_views/article_view/article_language_editor.js', 'Clear unsaved text in the article language-version editor.'),
    ('frontend/core_components/table_views/card_view/row_article_attachment_list.js', 'Restore the saved attachment title and description and close the editor.'),
    ('frontend/core_components/table_views/card_view/row_article_image_metadata_editor.js', 'Restore saved image title and description values in the open editor.'),
    ('frontend/core_components/table_views/card_view/row_article_opener.js', 'Cancel article editing and restore the original field values.'),
    ('frontend/core_components/vanilla_tree/van_tr_components/tree_node_rename_editor.js', 'Discard edited technical, Finnish and English names in the rename form.'),
    ('frontend/core_components/lang/dev_lang_key_editor.js', 'Close the translation editor and discard unsaved translations and context.')
) AS source(path, explanation)
WHERE keys.lang_key = 'cancel_changes'
ON CONFLICT (lang_key_id, source_type, source_high) DO NOTHING;
-- 20261015000018_seed_article_presentations_language_keys.sql
-- Seeds the combined editor and recovery outcomes without overwriting site copy.
-- Connects upgrades and bootstrap to the article-family adapter language keys.
-- VERSION_DB: 9.12.0
-- VERSION_DB_OWNER: 20261015000099_record_database_release_9_12_0.sql
WITH copy(lang_key, fi, en, ch, tw, yue) AS (VALUES
    ('article_presentations_title', 'Artikkelin esitystavat', 'Article presentations', '文章展示方式', '文章展示方式', '文章展示方式'),
    ('article_presentations_article', 'Artikkeli', 'Article', '文章', '文章', '文章'),
    ('article_presentations_image', 'Kuvapainotteinen artikkeli (IFAV)', 'Image-first article (IFAV)', '图片优先文章 (IFAV)', '圖片優先文章 (IFAV)', '圖片優先文章 (IFAV)'),
    ('article_presentations_page', 'Sivukokoinen kuvapainotteinen artikkeli', 'Page-sized image-first article', '页面大小的图片优先文章', '頁面大小嘅圖片優先文章', '頁面大小嘅圖片優先文章'),
    ('article_presentations_select_all', 'Valitse kaikki', 'Select all', '全选', '全選', '全選'),
    ('article_presentations_visible', 'Näkyvissä', 'Visible', '可见', '顯示', '顯示'),
    ('article_presentations_open', 'Auki aluksi', 'Open at start', '初始展开', '初始展開', '初始展開'),
    ('article_presentations_fields', 'Kentät', 'Fields', '字段', '欄位', '欄位'),
    ('article_presentations_blocks', 'Avauslohkot', 'Opening blocks', '开篇区块', '開篇區塊', '開篇區塊'),
    ('article_presentations_identity', 'Kentän nimi ja UID', 'Field name and UID', '字段名称和 UID', '欄位名稱同 UID', '欄位名稱同 UID'),
    ('article_presentations_dash', '—', '—', '—', '—', '—'),
    ('article_presentations_unsupported', 'Ei tuettu tässä esitystavassa', 'Not supported in this presentation', '此展示方式不支持', '呢個展示方式唔支援', '呢個展示方式唔支援'),
    ('article_presentations_read_only', 'Aineiston yhteiset avauslohkot. Vain luku ryhmä- ja henkilökohtaisissa asetuksissa.', 'Dataset-wide opening blocks. Read-only in group and personal settings.', '数据集共用的开篇区块。在组和个人设置中只读。', '資料集共用嘅開篇區塊。喺群組同個人設定中唯讀。', '資料集共用嘅開篇區塊。喺群組同個人設定中唯讀。'),
    ('article_presentations_mixed', 'Valituilla kohteilla on eri arvot. Viiva säilyttää nykyiset arvot.', 'Selected targets have different values. A dash preserves each current value.', '所选目标的值不同。横线保留每个当前值。', '所選目標嘅值唔同。橫線會保留每個而家嘅值。', '所選目標嘅值唔同。橫線會保留每個而家嘅值。'),
    ('article_presentations_orders', 'Kohteilla on eri järjestykset. Vain kentän siirtäminen ottaa käyttöön yhteisen järjestyksen.', 'Targets have different orders. Only an explicit move adopts one shared order.', '目标顺序不同。只有明确移动才会采用统一顺序。', '目標嘅次序唔同。只有明確移動先會採用統一次序。', '目標嘅次序唔同。只有明確移動先會採用統一次序。'),
    ('article_presentations_unchanged', 'Ei muutosta', 'Unchanged', '不变', '唔更改', '唔更改'),
    ('article_presentations_position', '{name}: sijainti {position}/{count}', '{name}: position {position} of {count}', '{name}：第 {position} 项，共 {count} 项', '{name}：第 {position} 項，共 {count} 項', '{name}：第 {position} 項，共 {count} 項'),
    ('article_presentations_cell', '{group}, {name}, {presentation}, {target}: {meaning}', '{group}, {name}, {presentation}, {target}: {meaning}', '{group}，{name}，{presentation}，{target}：{meaning}', '{group}，{name}，{presentation}，{target}：{meaning}', '{group}，{name}，{presentation}，{target}：{meaning}'),
    ('article_presentations_up', 'Siirrä ylös', 'Move up', '上移', '上移', '上移'),
    ('article_presentations_down', 'Siirrä alas', 'Move down', '下移', '下移', '下移'),
    ('article_presentations_filtered', 'Tyhjennä haku ennen siirtämistä', 'Clear the search before moving fields', '移动字段前请清除搜索', '移動欄位前請清除搜尋', '移動欄位前請清除搜尋'),
    ('article_presentations_save', 'Tallenna', 'Save', '保存', '儲存', '儲存'),
    ('article_presentations_cancel', 'Peruuta', 'Cancel', '取消', '取消', '取消'),
    ('article_presentations_defaults', 'Palauta oletukset', 'Restore defaults', '恢复默认值', '還原預設值', '還原預設值'),
    ('article_presentations_saved', 'Artikkelin esitystavat tallennettu ja varmistettu.', 'Article presentations saved and verified.', '文章展示方式已保存并验证。', '文章展示方式已儲存並驗證。', '文章展示方式已儲存並驗證。'),
    ('article_presentations_failed', 'Tallennus epäonnistui. Luonnos säilytettiin.', 'Save failed. The draft was kept.', '保存失败。草稿已保留。', '儲存失敗。草稿已保留。', '儲存失敗。草稿已保留。'),
    ('article_presentations_verification', 'Tallennuksen tulosta ei voitu varmistaa. Luonnos säilytettiin. Lataa nykyinen tila uudelleen ennen uutta tallennusta.', 'The save result could not be verified. The draft was kept. Reload the current state before saving again.', '无法验证保存结果。草稿已保留。请重新加载当前状态后再保存。', '未能驗證儲存結果。草稿已保留。請重新載入而家嘅狀態再儲存。', '未能驗證儲存結果。草稿已保留。請重新載入而家嘅狀態再儲存。'),
    ('article_presentations_conflict', 'Asetukset ovat muuttuneet. Luonnosta ei toistettu. Lataa nykyinen tila uudelleen ja tarkista muutokset.', 'Settings changed. The draft was not replayed. Reload the current state and review the changes.', '设置已更改。未重放草稿。请重新加载当前状态并检查更改。', '設定已更改。草稿冇重播。請重新載入而家嘅狀態並檢查更改。', '設定已更改。草稿冇重播。請重新載入而家嘅狀態並檢查更改。'),
    ('article_presentations_recovered', 'Luonnos palautettu. Tarkista muutokset ennen tallentamista.', 'Draft recovered. Review the changes before saving.', '草稿已恢复。保存前请检查更改。', '草稿已還原。儲存前請檢查更改。', '草稿已還原。儲存前請檢查更改。'),
    ('article_presentations_recovery', 'Luonnosta ei voitu palauttaa tähän kohteeseen. Peruuta hylätäksesi luonnoksen.', 'The draft could not be recovered for this target. Cancel to discard it.', '无法为此目标恢复草稿。取消以丢弃草稿。', '未能為呢個目標還原草稿。取消以捨棄草稿。', '未能為呢個目標還原草稿。取消以捨棄草稿。'),
    ('article_presentations_loading', 'Ladataan artikkelin esitystapoja…', 'Loading article presentations…', '正在加载文章展示方式…', '載入緊文章展示方式…', '載入緊文章展示方式…'),
    ('article_presentations_details', 'Tiedot', 'Details', '详情', '詳情', '詳情'),
    ('article_presentations_images', 'Kuvat', 'Images', '图片', '圖片', '圖片'),
    ('article_presentations_attachments', 'Liitteet', 'Attachments', '附件', '附件', '附件'),
    ('article_presentations_related_rows', 'Liittyvät kohteet', 'Related items', '相关项目', '相關項目', '相關項目'),
    ('article_presentations_task_progress', 'Tehtävän eteneminen', 'Task progress', '任务进度', '工作進度', '工作進度'),
    ('article_presentations_target_site', 'Sivusto', 'Site', '站点', '網站', '網站'),
    ('article_presentations_target_group', 'Ryhmä', 'Group', '用户组', '用戶群組', '用戶群組'),
    ('article_presentations_target_personal', 'Henkilökohtainen', 'Personal', '个人', '個人', '個人')
), written AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, ch, yue, creation_spec)
    SELECT lang_key, fi, en, ch, yue, 'Article presentations editor, K383.' FROM copy
    ON CONFLICT (lang_key) DO UPDATE
    SET fi = CASE WHEN NULLIF(btrim(existing.fi), '') IS NULL THEN EXCLUDED.fi ELSE existing.fi END,
        en = CASE WHEN NULLIF(btrim(existing.en), '') IS NULL THEN EXCLUDED.en ELSE existing.en END,
        ch = CASE WHEN NULLIF(btrim(existing.ch), '') IS NULL THEN EXCLUDED.ch ELSE existing.ch END,
        yue = CASE WHEN NULLIF(btrim(existing.yue), '') IS NULL THEN EXCLUDED.yue ELSE existing.yue END
    WHERE NULLIF(btrim(existing.fi), '') IS NULL OR NULLIF(btrim(existing.en), '') IS NULL
       OR NULLIF(btrim(existing.ch), '') IS NULL OR NULLIF(btrim(existing.yue), '') IS NULL
    RETURNING id, lang_key, fi, en, ch, yue
), served AS (
    SELECT * FROM written UNION ALL
    SELECT k.id, k.lang_key, k.fi, k.en, k.ch, k.yue FROM public.system_lang_keys k JOIN copy USING (lang_key)
    WHERE k.id NOT IN (SELECT id FROM written)
)
INSERT INTO public.system_lang_key_translations AS existing
    (lang_key_id, language_code, translation, source_kind, review_status)
SELECT s.id, translated.language_code, translated.translation, 'manual', 'approved'
FROM served s JOIN copy USING (lang_key)
CROSS JOIN LATERAL (VALUES
    ('fi', s.fi), ('en', s.en), ('ch', s.ch), ('yue', s.yue),
    ('zh', s.ch), ('zh-CN', s.ch), ('zh-TW', copy.tw), ('zh-HK', s.yue)
) AS translated(language_code, translation)
JOIN public.system_languages language ON language.language_code = translated.language_code
ON CONFLICT (lang_key_id, language_code) DO UPDATE
SET translation = EXCLUDED.translation, source_kind = EXCLUDED.source_kind, review_status = EXCLUDED.review_status
WHERE NULLIF(btrim(existing.translation), '') IS NULL;

INSERT INTO public.system_lang_key_sources
    (lang_key_id, source_type, source_high, source_low, usage_explanation, last_seen)
SELECT id, 'code', 'frontend/core_components/admin_tools/article_presentations_copy.js',
    '', 'Article presentations editor, K383.', CURRENT_DATE
FROM public.system_lang_keys
WHERE lang_key IN ('article_presentations_title', 'article_presentations_article', 'article_presentations_image', 'article_presentations_page', 'article_presentations_select_all', 'article_presentations_visible', 'article_presentations_open', 'article_presentations_fields', 'article_presentations_blocks', 'article_presentations_identity', 'article_presentations_dash', 'article_presentations_unsupported', 'article_presentations_read_only', 'article_presentations_mixed', 'article_presentations_orders', 'article_presentations_unchanged', 'article_presentations_position', 'article_presentations_cell', 'article_presentations_up', 'article_presentations_down', 'article_presentations_filtered', 'article_presentations_save', 'article_presentations_cancel', 'article_presentations_defaults', 'article_presentations_saved', 'article_presentations_failed', 'article_presentations_verification', 'article_presentations_conflict', 'article_presentations_recovered', 'article_presentations_recovery', 'article_presentations_loading', 'article_presentations_details', 'article_presentations_images', 'article_presentations_attachments', 'article_presentations_related_rows', 'article_presentations_task_progress', 'article_presentations_target_site', 'article_presentations_target_group', 'article_presentations_target_personal')
ON CONFLICT (lang_key_id, source_type, source_high) DO NOTHING;
-- 20261015000021_seed_filterbar_display_and_clear_language_keys.sql
-- Renames the display disclosure and seeds the singular selected-filter action.
-- Connects the existing filter bar consumers to upgrade and fresh-install copy.
-- Preserves site-authored values and leaves other languages for reviewed translation.
-- VERSION_DB: 9.12.0
-- VERSION_DB_OWNER: 20261015000099_record_database_release_9_12_0.sql
-- COMPLETION_MARKER: wo46_filterbar_display_and_clear

-- Replace only the exact shipped defaults, independently in each store/language.
-- Whitespace, blank values and administrator edits are deliberately left alone.
WITH copy(fi, en, old_fi, old_en) AS (VALUES
    ('Näyttöasetukset', 'Display settings', 'Tyyli- ja väriasetukset', 'Style and color settings')
), renamed AS (
    UPDATE public.system_lang_keys keys
    SET fi = CASE WHEN keys.fi = copy.old_fi THEN copy.fi ELSE keys.fi END,
        en = CASE WHEN keys.en = copy.old_en THEN copy.en ELSE keys.en END
    FROM copy
    WHERE keys.lang_key = 'filterbar_style_and_colors'
        AND (keys.fi = copy.old_fi OR keys.en = copy.old_en)
    RETURNING keys.id
)
UPDATE public.system_lang_key_translations translated
SET translation = changed.value
FROM public.system_lang_keys keys, copy,
    LATERAL (VALUES ('fi', copy.old_fi, copy.fi), ('en', copy.old_en, copy.en))
        AS changed(language_code, old_value, value)
WHERE translated.lang_key_id = keys.id AND keys.lang_key = 'filterbar_style_and_colors'
    AND translated.language_code = changed.language_code AND translated.translation = changed.old_value;

WITH authored_keys(lang_key, fi, en) AS (VALUES
    ('clear', 'Tyhjennä', 'Clear')
), resolved AS (
    SELECT copy.lang_key,
        COALESCE(CASE WHEN NULLIF(btrim(keys.fi), '') IS NOT NULL THEN keys.fi END,
            CASE WHEN NULLIF(btrim(fi.translation), '') IS NOT NULL THEN fi.translation END, copy.fi) AS fi,
        COALESCE(CASE WHEN NULLIF(btrim(keys.en), '') IS NOT NULL THEN keys.en END,
            CASE WHEN NULLIF(btrim(en.translation), '') IS NOT NULL THEN en.translation END, copy.en) AS en
    FROM authored_keys copy
    LEFT JOIN public.system_lang_keys keys USING (lang_key)
    LEFT JOIN public.system_lang_key_translations fi ON fi.lang_key_id = keys.id AND fi.language_code = 'fi'
    LEFT JOIN public.system_lang_key_translations en ON en.lang_key_id = keys.id AND en.language_code = 'en'
), written AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, creation_spec)
    SELECT lang_key, fi, en, 'WO46: remove exactly one selected search or filter chip; multiple chips use clear_all.' FROM resolved
    WHERE NOT EXISTS (SELECT 1 FROM public.system_lang_keys k WHERE k.lang_key = resolved.lang_key
        AND NULLIF(btrim(k.fi), '') IS NOT NULL AND NULLIF(btrim(k.en), '') IS NOT NULL)
    ON CONFLICT (lang_key) DO UPDATE
    SET fi = CASE WHEN NULLIF(btrim(existing.fi), '') IS NULL THEN EXCLUDED.fi ELSE existing.fi END,
        en = CASE WHEN NULLIF(btrim(existing.en), '') IS NULL THEN EXCLUDED.en ELSE existing.en END
    WHERE NULLIF(btrim(existing.fi), '') IS NULL OR NULLIF(btrim(existing.en), '') IS NULL
    RETURNING id, lang_key, fi, en
), served AS (
    SELECT * FROM written UNION ALL
    SELECT k.id, k.lang_key, k.fi, k.en FROM public.system_lang_keys k JOIN authored_keys USING (lang_key)
    WHERE k.id NOT IN (SELECT id FROM written)
)
INSERT INTO public.system_lang_key_translations AS existing
    (lang_key_id, language_code, translation, source_kind, review_status)
SELECT s.id, translated.language_code, translated.translation, 'manual', 'approved'
FROM served s
CROSS JOIN LATERAL (VALUES ('fi', s.fi), ('en', s.en)) AS translated(language_code, translation)
JOIN public.system_languages language ON language.language_code = translated.language_code
ON CONFLICT (lang_key_id, language_code) DO UPDATE
SET translation = EXCLUDED.translation, source_kind = EXCLUDED.source_kind, review_status = EXCLUDED.review_status
WHERE NULLIF(btrim(existing.translation), '') IS NULL;

-- Register the new key's exact frontend context; existing display sources stay intact.
INSERT INTO public.system_lang_key_sources
    (lang_key_id, source_type, source_high, source_low, usage_explanation, last_seen)
SELECT id, 'code', 'frontend/core_components/filterbar/filter_list/active_filter_tag_printer.js',
    '', 'Remove the one selected filter or search chip; multiple selections use clear_all.', CURRENT_DATE
FROM public.system_lang_keys WHERE lang_key = 'clear'
ON CONFLICT (lang_key_id, source_type, source_high) DO NOTHING;

INSERT INTO public.system_data_repair_records (migration, action, detail)
SELECT 'wo46_filterbar_display_and_clear', 'completed', '{"file":"20261015000021_seed_filterbar_display_and_clear_language_keys.sql"}'::jsonb
WHERE NOT EXISTS (SELECT 1 FROM public.system_data_repair_records
    WHERE migration = 'wo46_filterbar_display_and_clear' AND action = 'completed');
-- 20261022000301_seed_home_phone_search_language_keys.sql
-- Seeds reviewed Finnish and English phone Home search copy in both stores.
-- Connects the accessible sheet and its request status with editable translations.
-- Preserves site-authored copy and leaves other languages for the coordinator.
-- VERSION_DB: 9.13.0
-- VERSION_DB_OWNER: 20261022000399_record_database_release_9_13_0.sql

WITH authored_keys(lang_key, fi, en) AS (VALUES
    ('front_page_search_site', 'Hae sivustolta', 'Search the site'),
    ('front_page_search_title', 'Haku', 'Search'),
    ('front_page_search_close', 'Sulje haku', 'Close search'),
    ('front_page_search_searching', 'Haetaan…', 'Searching…'),
    ('front_page_search_no_results', 'Ei osumia', 'No results'),
    ('front_page_search_failed', 'Hakua ei voitu suorittaa. Yritä uudelleen.', 'Search could not be completed. Try again.')
), resolved AS (
    SELECT copy.lang_key,
        COALESCE(CASE WHEN NULLIF(btrim(keys.fi), '') IS NOT NULL THEN keys.fi END,
            CASE WHEN NULLIF(btrim(fi.translation), '') IS NOT NULL THEN fi.translation END, copy.fi) AS fi,
        COALESCE(CASE WHEN NULLIF(btrim(keys.en), '') IS NOT NULL THEN keys.en END,
            CASE WHEN NULLIF(btrim(en.translation), '') IS NOT NULL THEN en.translation END, copy.en) AS en
    FROM authored_keys copy
    LEFT JOIN public.system_lang_keys keys USING (lang_key)
    LEFT JOIN public.system_lang_key_translations fi ON fi.lang_key_id = keys.id AND fi.language_code = 'fi'
    LEFT JOIN public.system_lang_key_translations en ON en.lang_key_id = keys.id AND en.language_code = 'en'
), written AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, creation_spec)
    SELECT lang_key, fi, en, 'WO88 K477: phone Home search dialog and bounded ordinary text search.' FROM resolved
    ON CONFLICT (lang_key) DO UPDATE
    SET fi = CASE WHEN NULLIF(btrim(existing.fi), '') IS NULL THEN EXCLUDED.fi ELSE existing.fi END,
        en = CASE WHEN NULLIF(btrim(existing.en), '') IS NULL THEN EXCLUDED.en ELSE existing.en END
    WHERE NULLIF(btrim(existing.fi), '') IS NULL OR NULLIF(btrim(existing.en), '') IS NULL
    RETURNING id, lang_key, fi, en
), served AS (
    SELECT * FROM written UNION ALL
    SELECT k.id, k.lang_key, k.fi, k.en FROM public.system_lang_keys k JOIN authored_keys USING (lang_key)
    WHERE k.id NOT IN (SELECT id FROM written)
)
INSERT INTO public.system_lang_key_translations AS existing
    (lang_key_id, language_code, translation, source_kind, review_status)
SELECT s.id, translated.language_code, translated.translation, 'manual', 'approved'
FROM served s
CROSS JOIN LATERAL (VALUES ('fi', s.fi), ('en', s.en)) AS translated(language_code, translation)
JOIN public.system_languages language ON language.language_code = translated.language_code
ON CONFLICT (lang_key_id, language_code) DO UPDATE
SET translation = EXCLUDED.translation, source_kind = EXCLUDED.source_kind, review_status = EXCLUDED.review_status
WHERE NULLIF(btrim(existing.translation), '') IS NULL;

INSERT INTO public.system_lang_key_sources
    (lang_key_id, source_type, source_high, source_low, usage_explanation, last_seen)
SELECT keys.id, 'code', source.path, '', source.explanation, CURRENT_DATE
FROM public.system_lang_keys keys
JOIN (VALUES
    ('front_page_search_site', 'frontend/core_components/front_page/front_page_search_sheet.js', 'Accessible name of the phone Home magnifier that opens site search.'),
    ('front_page_search_title', 'frontend/core_components/front_page/front_page_search_sheet.js', 'Accessible dialog and input name for phone Home search.'),
    ('front_page_search_close', 'frontend/core_components/front_page/front_page_search_sheet.js', 'Close phone Home search and return focus to its magnifier.'),
    ('front_page_search_searching', 'frontend/core_components/front_page/front_page_search_runner.js', 'Live status while readable dataset text searches are pending.'),
    ('front_page_search_no_results', 'frontend/core_components/front_page/front_page_search_runner.js', 'Single empty-state line after every readable dataset has no matches.'),
    ('front_page_search_failed', 'frontend/core_components/front_page/front_page_search_runner.js', 'Search could not complete; do not mistake a transport error for no matches.')
) AS source(lang_key, path, explanation) ON source.lang_key = keys.lang_key
ON CONFLICT (lang_key_id, source_type, source_high) DO NOTHING;
-- 20261029000001_seed_hero_sort_language_keys.sql
-- Replaces automatic English key-name defaults with reviewed hero sort labels.
-- Connects existing Finnish/English dictionaries to upgrades and fresh bootstrap.
-- Preserves administrator copy, blanks, whitespace and all other languages.
-- VERSION_DB: 9.13.2
-- VERSION_DB_OWNER: 20261029000099_record_database_release_9_13_2.sql
-- COMPLETION_MARKER: wo50_hero_sort_language_keys

-- The reviewed 9.11.1 seed already has this wording. Older installations may
-- retain automatically humanized key names in either store, including Finnish.
-- Match those exact defaults only; never strip a prefix from site-authored text.
WITH copy(lang_key, old_default, fi, en) AS (VALUES
    ('sort_newest', 'Sort newest', 'Uusimmat ensin', 'Newest first'),
    ('sort_oldest', 'Sort oldest', 'Vanhimmat ensin', 'Oldest first'),
    ('sort_updated_newest', 'Sort updated newest', 'Viimeksi päivitetyt ensin', 'Recently updated first'),
    ('sort_updated_oldest', 'Sort updated oldest', 'Vanhimmin päivitetyt ensin', 'Least recently updated first'),
    ('sort_images_first', 'Sort images first', 'Kuvalliset ensin', 'Rows with images first')
), renamed AS (
    UPDATE public.system_lang_keys keys
    SET fi = CASE WHEN keys.fi COLLATE "C" = copy.old_default COLLATE "C" THEN copy.fi ELSE keys.fi END,
        en = CASE WHEN keys.en COLLATE "C" = copy.old_default COLLATE "C" THEN copy.en ELSE keys.en END
    FROM copy
    WHERE keys.lang_key = copy.lang_key
        AND (keys.fi COLLATE "C" = copy.old_default COLLATE "C"
            OR keys.en COLLATE "C" = copy.old_default COLLATE "C")
    RETURNING keys.id
)
UPDATE public.system_lang_key_translations translated
SET translation = changed.value
FROM public.system_lang_keys keys, copy,
    LATERAL (VALUES ('fi', copy.fi), ('en', copy.en)) AS changed(language_code, value)
WHERE translated.lang_key_id = keys.id AND keys.lang_key = copy.lang_key
    AND translated.language_code = changed.language_code
    AND translated.translation COLLATE "C" = copy.old_default COLLATE "C";

INSERT INTO public.system_data_repair_records (migration, action, detail)
SELECT 'wo50_hero_sort_language_keys', 'completed', '{"file":"20261029000001_seed_hero_sort_language_keys.sql"}'::jsonb
WHERE NOT EXISTS (SELECT 1 FROM public.system_data_repair_records
    WHERE migration = 'wo50_hero_sort_language_keys' AND action = 'completed');
-- 20261029000002_replace_legacy_finnish_sort_labels.sql
-- Replaces four imported legacy Finnish sort labels with the reviewed hero sort wording.
-- Connects long-lived installations' Finnish dictionaries with the WO50 labels in both stores.
-- Exact matches only: site-authored Finnish, English and all other languages stay unchanged.
-- VERSION_DB: 9.13.2
-- VERSION_DB_OWNER: 20261029000099_record_database_release_9_13_2.sql
-- COMPLETION_MARKER: wo50_legacy_finnish_sort_labels

-- These exact texts are old imported product labels ("Lajittele ..." = "Sort ..."), never administrator copy;
-- fresh installations already ship the reviewed wording. Any other Finnish value is left alone.
WITH copy(lang_key, legacy_fi, fi) AS (VALUES
    ('sort_newest', 'Lajittele uusimmat', 'Uusimmat ensin'),
    ('sort_oldest', 'Lajittele vanhimmat', 'Vanhimmat ensin'),
    ('sort_updated_newest', 'Lajittele päivitetyt uusimmat', 'Viimeksi päivitetyt ensin'),
    ('sort_updated_oldest', 'Lajittele päivitetyt vanhimmat', 'Vanhimmin päivitetyt ensin')
), renamed AS (
    UPDATE public.system_lang_keys keys
    SET fi = copy.fi
    FROM copy
    WHERE keys.lang_key = copy.lang_key
        AND keys.fi COLLATE "C" = copy.legacy_fi COLLATE "C"
    RETURNING keys.id
)
UPDATE public.system_lang_key_translations translated
SET translation = copy.fi
FROM public.system_lang_keys keys, copy
WHERE translated.lang_key_id = keys.id AND keys.lang_key = copy.lang_key
    AND translated.language_code = 'fi'
    AND translated.translation COLLATE "C" = copy.legacy_fi COLLATE "C";

INSERT INTO public.system_data_repair_records (migration, action, detail)
SELECT 'wo50_legacy_finnish_sort_labels', 'completed', '{"file":"20261029000002_replace_legacy_finnish_sort_labels.sql"}'::jsonb
WHERE NOT EXISTS (SELECT 1 FROM public.system_data_repair_records
    WHERE migration = 'wo50_legacy_finnish_sort_labels' AND action = 'completed');
-- 20261105000986_seed_row_presentation_default_language_keys.sql
-- Seeds localized site and dataset control labels and the tab preference reset.
-- Preserve previously authored nonblank translations on update and replay.
-- VERSION_DB: 9.13.6
-- VERSION_DB_OWNER: 20261105000999_record_database_release_row_article_default.sql
WITH copy(lang_key, fi, en, ch, tw, yue) AS (VALUES
    ('row_article_default_presentation', 'Rivin avaustapa', 'Open rows as', '行打开方式', '資料列開啟方式', '資料列開啟方式'),
    ('row_presentation_use_default', 'Käytä oletusta', 'Use default', '使用默认设置', '使用預設', '使用預設')
), written AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, ch, yue, creation_spec)
    SELECT lang_key, fi, en, ch, yue, 'Row-opening presentation preference and inheritance.' FROM copy
    ON CONFLICT (lang_key) DO UPDATE
    SET fi = CASE WHEN NULLIF(btrim(existing.fi), '') IS NULL THEN EXCLUDED.fi ELSE existing.fi END,
        en = CASE WHEN NULLIF(btrim(existing.en), '') IS NULL THEN EXCLUDED.en ELSE existing.en END,
        ch = CASE WHEN NULLIF(btrim(existing.ch), '') IS NULL THEN EXCLUDED.ch ELSE existing.ch END,
        yue = CASE WHEN NULLIF(btrim(existing.yue), '') IS NULL THEN EXCLUDED.yue ELSE existing.yue END
    WHERE NULLIF(btrim(existing.fi), '') IS NULL OR NULLIF(btrim(existing.en), '') IS NULL
       OR NULLIF(btrim(existing.ch), '') IS NULL OR NULLIF(btrim(existing.yue), '') IS NULL
    RETURNING id, lang_key, fi, en, ch, yue
), served AS (
    SELECT * FROM written UNION ALL
    SELECT k.id, k.lang_key, k.fi, k.en, k.ch, k.yue FROM public.system_lang_keys k JOIN copy USING (lang_key)
    WHERE k.id NOT IN (SELECT id FROM written)
)
INSERT INTO public.system_lang_key_translations AS existing
    (lang_key_id, language_code, translation, source_kind, review_status)
SELECT s.id, translated.language_code, translated.translation, 'manual', 'approved'
FROM served s JOIN copy USING (lang_key)
CROSS JOIN LATERAL (VALUES
    ('fi', s.fi), ('en', s.en), ('ch', s.ch), ('yue', s.yue),
    ('zh', s.ch), ('zh-CN', s.ch), ('zh-TW', copy.tw), ('zh-HK', s.yue)
) AS translated(language_code, translation)
JOIN public.system_languages language ON language.language_code = translated.language_code
ON CONFLICT (lang_key_id, language_code) DO UPDATE
SET translation = EXCLUDED.translation, source_kind = EXCLUDED.source_kind, review_status = EXCLUDED.review_status
WHERE NULLIF(btrim(existing.translation), '') IS NULL;

INSERT INTO public.system_lang_key_sources
    (lang_key_id, source_type, source_high, source_low, usage_explanation, last_seen)
SELECT keys.id, 'code', source.path, '', source.explanation, CURRENT_DATE
FROM public.system_lang_keys keys
JOIN (VALUES
    ('row_article_default_presentation', 'frontend/shared/dataset_appearance/definition.json', 'Site default and dataset override for opening a row.'),
    ('row_presentation_use_default', 'frontend/core_components/table_views/row_presentation/row_presentation_split_button.js', 'Remove this tab’s preference and inherit the applicable row-opening presentation.')
) AS source(lang_key, path, explanation) ON source.lang_key = keys.lang_key
ON CONFLICT (lang_key_id, source_type, source_high) DO NOTHING;
-- 20261119000175_seed_public_article_language_keys.sql
-- Seeds the words of the plain article pages and the menu's "All articles" link (WL175).
-- Preserve previously authored nonblank translations on update and replay.
-- VERSION_DB: 9.13.8
-- VERSION_DB_OWNER: 20261119000199_record_database_release_public_articles.sql
WITH copy(lang_key, fi, en, ch, tw, yue) AS (VALUES
    ('public_articles_all', 'Kaikki artikkelit', 'All articles', '全部文章', '全部文章', '全部文章'),
    ('public_articles_newest', 'Uusimmat artikkelit', 'Newest articles', '最新文章', '最新文章', '最新文章'),
    ('public_articles_more', 'Lisää artikkeleita', 'More articles', '更多文章', '更多文章', '更多文章'),
    ('public_articles_next_page', 'Seuraava sivu', 'Next page', '下一页', '下一頁', '下一頁'),
    ('public_articles_previous_page', 'Edellinen sivu', 'Previous page', '上一页', '上一頁', '上一頁'),
    ('public_articles_page_number', 'Sivu {page}', 'Page {page}', '第 {page} 页', '第 {page} 頁', '第 {page} 頁'),
    ('public_articles_none', 'Täällä ei ole vielä artikkeleita.', 'There are no articles here yet.', '这里还没有文章。', '這裡還沒有文章。', '呢度仲未有文章。')
), written AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, ch, yue, creation_spec)
    SELECT lang_key, fi, en, ch, yue, 'Plain article pages and the All articles link (WL175).' FROM copy
    ON CONFLICT (lang_key) DO UPDATE
    SET fi = CASE WHEN NULLIF(btrim(existing.fi), '') IS NULL THEN EXCLUDED.fi ELSE existing.fi END,
        en = CASE WHEN NULLIF(btrim(existing.en), '') IS NULL THEN EXCLUDED.en ELSE existing.en END,
        ch = CASE WHEN NULLIF(btrim(existing.ch), '') IS NULL THEN EXCLUDED.ch ELSE existing.ch END,
        yue = CASE WHEN NULLIF(btrim(existing.yue), '') IS NULL THEN EXCLUDED.yue ELSE existing.yue END
    WHERE NULLIF(btrim(existing.fi), '') IS NULL OR NULLIF(btrim(existing.en), '') IS NULL
       OR NULLIF(btrim(existing.ch), '') IS NULL OR NULLIF(btrim(existing.yue), '') IS NULL
    RETURNING id, lang_key, fi, en, ch, yue
), served AS (
    SELECT * FROM written UNION ALL
    SELECT k.id, k.lang_key, k.fi, k.en, k.ch, k.yue FROM public.system_lang_keys k JOIN copy USING (lang_key)
    WHERE k.id NOT IN (SELECT id FROM written)
)
INSERT INTO public.system_lang_key_translations AS existing
    (lang_key_id, language_code, translation, source_kind, review_status)
SELECT s.id, translated.language_code, translated.translation, 'manual', 'approved'
FROM served s JOIN copy USING (lang_key)
CROSS JOIN LATERAL (VALUES
    ('fi', s.fi), ('en', s.en), ('ch', s.ch), ('yue', s.yue),
    ('zh', s.ch), ('zh-CN', s.ch), ('zh-TW', copy.tw), ('zh-HK', s.yue)
) AS translated(language_code, translation)
JOIN public.system_languages language ON language.language_code = translated.language_code
ON CONFLICT (lang_key_id, language_code) DO UPDATE
SET translation = EXCLUDED.translation, source_kind = EXCLUDED.source_kind, review_status = EXCLUDED.review_status
WHERE NULLIF(btrim(existing.translation), '') IS NULL;

INSERT INTO public.system_lang_key_sources
    (lang_key_id, source_type, source_high, source_low, usage_explanation, last_seen)
SELECT keys.id, 'code', source.path, '', source.explanation, CURRENT_DATE
FROM public.system_lang_keys keys
JOIN (VALUES
    ('public_articles_all', 'backend/core_components/router/public_articles_page.go', 'Heading of the plain list of all published articles, and the link to it under a readable article.'),
    ('public_articles_all', 'frontend/core_components/navigation/navbar/navbar_all_articles_link.js', 'The menu link under the dataset tabs that opens the plain list of all published articles.'),
    ('public_articles_newest', 'backend/core_components/router/public_articles_page.go', 'Heading above a dataset''s newest articles on a plain page.'),
    ('public_articles_more', 'backend/core_components/router/public_articles_page.go', 'Link from the plain index to the full list of one dataset''s articles.'),
    ('public_articles_next_page', 'backend/core_components/router/public_articles_page.go', 'Link to the next page of a plain article list.'),
    ('public_articles_previous_page', 'backend/core_components/router/public_articles_page.go', 'Link to the previous page of a plain article list.'),
    ('public_articles_page_number', 'backend/core_components/router/public_articles_page.go', 'The page number of a plain article list; {page} is the number.'),
    ('public_articles_none', 'backend/core_components/router/public_articles_page.go', 'Shown on a plain article list when a visitor can read no article there.')
) AS source(lang_key, path, explanation) ON source.lang_key = keys.lang_key
ON CONFLICT (lang_key_id, source_type, source_high) DO NOTHING;
-- 20261121000175_seed_bar_surface_language_keys.sql
-- Seeds the label of the frosted-bars experiment switch in the menu's administration tools (WL182).
-- Preserve previously authored nonblank translations on update and replay.
-- VERSION_DB: 9.13.9
-- VERSION_DB_OWNER: 20261121000199_record_database_release_bar_surface.sql
WITH copy(lang_key, fi, en, ch, tw, yue) AS (VALUES
    ('bar_surface_frosted_experiment', 'Huurretut palkit (kokeilu)', 'Frosted bars (experiment)', '毛玻璃栏（实验）', '毛玻璃欄（實驗）', '毛玻璃欄（實驗）')
), written AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, ch, yue, creation_spec)
    SELECT lang_key, fi, en, ch, yue, 'Menu administration tools: the switch that turns the frosted-bars experiment on in this browser (WL182).' FROM copy
    ON CONFLICT (lang_key) DO UPDATE
    SET fi = CASE WHEN NULLIF(btrim(existing.fi), '') IS NULL THEN EXCLUDED.fi ELSE existing.fi END,
        en = CASE WHEN NULLIF(btrim(existing.en), '') IS NULL THEN EXCLUDED.en ELSE existing.en END,
        ch = CASE WHEN NULLIF(btrim(existing.ch), '') IS NULL THEN EXCLUDED.ch ELSE existing.ch END,
        yue = CASE WHEN NULLIF(btrim(existing.yue), '') IS NULL THEN EXCLUDED.yue ELSE existing.yue END
    WHERE NULLIF(btrim(existing.fi), '') IS NULL OR NULLIF(btrim(existing.en), '') IS NULL
       OR NULLIF(btrim(existing.ch), '') IS NULL OR NULLIF(btrim(existing.yue), '') IS NULL
    RETURNING id, lang_key, fi, en, ch, yue
), served AS (
    SELECT * FROM written UNION ALL
    SELECT k.id, k.lang_key, k.fi, k.en, k.ch, k.yue FROM public.system_lang_keys k JOIN copy USING (lang_key)
    WHERE k.id NOT IN (SELECT id FROM written)
)
INSERT INTO public.system_lang_key_translations AS existing
    (lang_key_id, language_code, translation, source_kind, review_status)
SELECT s.id, translated.language_code, translated.translation, 'manual', 'approved'
FROM served s JOIN copy USING (lang_key)
CROSS JOIN LATERAL (VALUES
    ('fi', s.fi), ('en', s.en), ('ch', s.ch), ('yue', s.yue),
    ('zh', s.ch), ('zh-CN', s.ch), ('zh-TW', copy.tw), ('zh-HK', s.yue)
) AS translated(language_code, translation)
JOIN public.system_languages language ON language.language_code = translated.language_code
ON CONFLICT (lang_key_id, language_code) DO UPDATE
SET translation = EXCLUDED.translation, source_kind = EXCLUDED.source_kind, review_status = EXCLUDED.review_status
WHERE NULLIF(btrim(existing.translation), '') IS NULL;

INSERT INTO public.system_lang_key_sources
    (lang_key_id, source_type, source_high, source_low, usage_explanation, last_seen)
SELECT keys.id, 'code', source.path, '', source.explanation, CURRENT_DATE
FROM public.system_lang_keys keys
JOIN (VALUES
    ('public_articles_all', 'backend/core_components/router/public_articles_page.go', 'Heading of the plain list of all published articles, and the link to it under a readable article.'),
    ('public_articles_all', 'frontend/core_components/navigation/navbar/navbar_all_articles_link.js', 'The menu link under the dataset tabs that opens the plain list of all published articles.'),
    ('public_articles_newest', 'backend/core_components/router/public_articles_page.go', 'Heading above a dataset''s newest articles on a plain page.'),
    ('public_articles_more', 'backend/core_components/router/public_articles_page.go', 'Link from the plain index to the full list of one dataset''s articles.'),
    ('public_articles_next_page', 'backend/core_components/router/public_articles_page.go', 'Link to the next page of a plain article list.'),
    ('public_articles_previous_page', 'backend/core_components/router/public_articles_page.go', 'Link to the previous page of a plain article list.'),
    ('public_articles_page_number', 'backend/core_components/router/public_articles_page.go', 'The page number of a plain article list; {page} is the number.'),
    ('public_articles_none', 'backend/core_components/router/public_articles_page.go', 'Shown on a plain article list when a visitor can read no article there.')
) AS source(lang_key, path, explanation) ON source.lang_key = keys.lang_key
ON CONFLICT (lang_key_id, source_type, source_high) DO NOTHING;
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
-- Preserves any site-authored copy for the private row AI chat.
-- VERSION_DB: 9.13.21
-- VERSION_DB_OWNER: 20261211012509_record_database_release_row_ai_conversations.sql
WITH authored_keys(lang_key, fi, en) AS (VALUES
    ('row_ai_chat_title', 'Rivin tekoälykeskustelu', 'Row AI conversation'),
    ('row_ai_chat_question', 'Kysymys tästä rivistä', 'Question about this row'),
    ('row_ai_chat_you', 'Sinä', 'You'),
    ('row_ai_chat_assistant', 'Tekoälyavustaja', 'AI assistant'),
    ('row_ai_chat_data_notice', 'Tekoälypalveluun lähetetään vain kirjoittamasi teksti ja tämä keskustelu. Älä kirjoita henkilötietoja tai luottamuksellisia tietoja.', 'Only what you type and this conversation are sent to the AI service. Do not enter personal or confidential information.'),
    ('row_ai_chat_changed', 'Tämä rivi tai keskustelu muuttui. Avaa rivi uudelleen ennen uutta yritystä.', 'This row or conversation changed. Reopen the row before trying again.'),
    ('row_ai_chat_unavailable', 'Tekoälykeskustelu ei ole käytettävissä. Yritä myöhemmin uudelleen.', 'The AI conversation is unavailable. Try again later.')
), resolved AS (
    SELECT copy.lang_key,
        COALESCE(CASE WHEN NULLIF(btrim(keys.fi), '') IS NOT NULL THEN keys.fi END,
            CASE WHEN NULLIF(btrim(fi.translation), '') IS NOT NULL THEN fi.translation END, copy.fi) AS fi,
        COALESCE(CASE WHEN NULLIF(btrim(keys.en), '') IS NOT NULL THEN keys.en END,
            CASE WHEN NULLIF(btrim(en.translation), '') IS NOT NULL THEN en.translation END, copy.en) AS en
    FROM authored_keys copy
    LEFT JOIN public.system_lang_keys keys USING (lang_key)
    LEFT JOIN public.system_lang_key_translations fi ON fi.lang_key_id = keys.id AND fi.language_code = 'fi'
    LEFT JOIN public.system_lang_key_translations en ON en.lang_key_id = keys.id AND en.language_code = 'en'
), written AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, creation_spec)
    SELECT lang_key, fi, en, 'Private row AI conversation tab: title, composer, transcript roles, privacy notice and unavailable or changed conversation states.' FROM resolved
    ON CONFLICT (lang_key) DO UPDATE
    SET fi = CASE WHEN NULLIF(btrim(existing.fi), '') IS NULL THEN EXCLUDED.fi ELSE existing.fi END,
        en = CASE WHEN NULLIF(btrim(existing.en), '') IS NULL THEN EXCLUDED.en ELSE existing.en END
    WHERE NULLIF(btrim(existing.fi), '') IS NULL OR NULLIF(btrim(existing.en), '') IS NULL
    RETURNING id, lang_key, fi, en
), served AS (
    SELECT * FROM written UNION ALL
    SELECT k.id, k.lang_key, k.fi, k.en FROM public.system_lang_keys k JOIN authored_keys USING (lang_key)
    WHERE k.id NOT IN (SELECT id FROM written)
)
INSERT INTO public.system_lang_key_translations AS existing
    (lang_key_id, language_code, translation, source_kind, review_status)
SELECT s.id, translated.language_code, translated.translation, 'manual', 'approved'
FROM served s
CROSS JOIN LATERAL (VALUES ('fi', s.fi), ('en', s.en)) AS translated(language_code, translation)
JOIN public.system_languages language ON language.language_code = translated.language_code
ON CONFLICT (lang_key_id, language_code) DO UPDATE
SET translation = EXCLUDED.translation, source_kind = EXCLUDED.source_kind, review_status = EXCLUDED.review_status
WHERE NULLIF(btrim(existing.translation), '') IS NULL;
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
-- 20261227000102_seed_sort_column_time_language_keys.sql
-- Seeds time direction templates for the Sort by menu.
-- Connects legacy language columns and canonical locales on upgrades and fresh installs.
-- Keeps authored translations and repairs only blanks and exact English seed copies.
-- VERSION_DB: 9.13.26
-- VERSION_DB_OWNER: 20261227000109_record_database_release_sort_default_unset.sql

WITH copy(lang_key, fi, en, ch, tw, yue) AS (VALUES
    ('sort_column_newest_first', '{column}, uusimmat ensin', '{column}, newest first', '{column}，最新优先', '{column}，最新優先', '{column}，最新先'),
    ('sort_column_oldest_first', '{column}, vanhimmat ensin', '{column}, oldest first', '{column}，最旧优先', '{column}，最舊優先', '{column}，最舊先')
), written AS (
    INSERT INTO public.system_lang_keys (lang_key, fi, en, ch, yue, creation_spec)
    SELECT lang_key, fi, en, ch, yue, 'Sort by time direction. Keep {column} as the localized column name.'
    FROM copy
    WHERE NOT EXISTS (SELECT 1 FROM public.system_lang_keys existing WHERE existing.lang_key = copy.lang_key)
    RETURNING id, lang_key, fi, en, ch, yue
), repaired AS (
    -- lang.go prefers nonblank legacy columns. Repair them too, and return their
    -- new values: sibling CTEs otherwise read the snapshot before the update.
    UPDATE public.system_lang_keys AS existing
    SET fi = CASE WHEN NULLIF(btrim(existing.fi, E' \t\n\r\f' || chr(11)), '') IS NULL
                   OR existing.fi COLLATE "C" = copy.en COLLATE "C" THEN copy.fi ELSE existing.fi END,
        en = CASE WHEN NULLIF(btrim(existing.en, E' \t\n\r\f' || chr(11)), '') IS NULL THEN copy.en ELSE existing.en END,
        ch = CASE WHEN NULLIF(btrim(existing.ch, E' \t\n\r\f' || chr(11)), '') IS NULL
                   OR existing.ch COLLATE "C" = copy.en COLLATE "C" THEN copy.ch ELSE existing.ch END,
        yue = CASE WHEN NULLIF(btrim(existing.yue, E' \t\n\r\f' || chr(11)), '') IS NULL
                    OR existing.yue COLLATE "C" = copy.en COLLATE "C" THEN copy.yue ELSE existing.yue END
    FROM copy
    WHERE existing.lang_key = copy.lang_key
      AND (NULLIF(btrim(existing.fi, E' \t\n\r\f' || chr(11)), '') IS NULL OR existing.fi COLLATE "C" = copy.en COLLATE "C"
        OR NULLIF(btrim(existing.en, E' \t\n\r\f' || chr(11)), '') IS NULL
        OR NULLIF(btrim(existing.ch, E' \t\n\r\f' || chr(11)), '') IS NULL OR existing.ch COLLATE "C" = copy.en COLLATE "C"
        OR NULLIF(btrim(existing.yue, E' \t\n\r\f' || chr(11)), '') IS NULL OR existing.yue COLLATE "C" = copy.en COLLATE "C")
    RETURNING existing.id, existing.lang_key, existing.fi, existing.en, existing.ch, existing.yue
), served AS (
    SELECT * FROM written UNION ALL SELECT * FROM repaired UNION ALL
    SELECT k.id, k.lang_key, k.fi, k.en, k.ch, k.yue
    FROM public.system_lang_keys k JOIN copy USING (lang_key)
    WHERE k.id NOT IN (SELECT id FROM written UNION ALL SELECT id FROM repaired)
)
INSERT INTO public.system_lang_key_translations AS existing
    (lang_key_id, language_code, translation, source_kind, review_status)
SELECT s.id, translated.language_code, translated.translation, 'manual', 'approved'
FROM served s JOIN copy USING (lang_key)
CROSS JOIN LATERAL (VALUES
    ('fi', s.fi),
    ('en', s.en),
    ('ch', s.ch),
    ('yue', s.yue),
    ('zh-CN', s.ch),
    ('zh-TW', copy.tw),
    ('zh-HK', s.yue)
 ) AS translated(language_code, translation)
JOIN public.system_languages AS language ON language.language_code = translated.language_code
WHERE NULLIF(btrim(translated.translation, E' \t\n\r\f' || chr(11)), '') IS NOT NULL
AND NOT EXISTS (
    SELECT 1 FROM public.system_lang_key_translations retained
    WHERE retained.lang_key_id = s.id AND retained.language_code = translated.language_code
      AND NULLIF(btrim(retained.translation, E' \t\n\r\f' || chr(11)), '') IS NOT NULL
      AND NOT (retained.language_code <> 'en' AND retained.translation COLLATE "C" = copy.en COLLATE "C")
)
ON CONFLICT (lang_key_id, language_code) DO UPDATE
SET translation = EXCLUDED.translation, source_kind = 'manual', review_status = 'approved'
WHERE NULLIF(btrim(existing.translation, E' \t\n\r\f' || chr(11)), '') IS NULL
   OR (existing.language_code <> 'en' AND existing.translation COLLATE "C" = (
       SELECT copy.en FROM copy JOIN served USING (lang_key) WHERE served.id = existing.lang_key_id) COLLATE "C"
       AND existing.translation IS DISTINCT FROM EXCLUDED.translation);
-- Schema above is imported before registry seeds. This copy follows the
-- language seeds; upgrades run the complete migration in one transaction.
WITH authored(lang_key,fi,en,ch,yue) AS (VALUES
 ('dataset_namespace_conflict', 'Nimi kuuluu jo toiselle aineistolle tai varatulle osoitteelle. Valitse toinen nimi.', 'This name already belongs to another dataset or a reserved route. Choose another name.', '此名称已属于其他数据集或保留网址。请选择其他名称。', '呢個名稱已屬於另一個資料集或保留網址。請揀另一個名稱。'),
 ('dataset_namespace_invalid', 'Valitse kelvollinen aineiston nimi tai alias.', 'Choose a valid dataset name or alias.', '请选择有效的数据集名称或别名。', '請揀有效嘅資料集名稱或別名。'),
 ('dataset_namespace_retry', 'Aineistojen nimet muuttuivat toiminnon aikana. Yritä uudelleen.', 'Dataset names changed during this operation. Please retry.', '操作期间数据集名称发生了变化。请重试。', '操作期間資料集名稱有變。請再試。'),
 ('dataset_namespace_real_name_conflict', 'Alias on poistettu käytöstä, koska nimi kuuluu varsinaiselle aineistolle. Aliastiedot on säilytetty.', 'This alias was disabled because a real dataset owns the name. The alias record was preserved.', '此别名因名称属于真实数据集而被停用。别名记录已保留。', '呢個別名因名稱屬於真實資料集而停用。別名記錄已保留。'),
 ('dataset_namespace_automatic_conflict', 'Alias on poistettu käytöstä, koska nimi kuuluu toisen aineiston automaattiselle aliakselle. Aliastiedot on säilytetty.', 'This alias was disabled because another dataset reserves the automatic name. The alias record was preserved.', '此别名因名称被另一数据集自动保留而被停用。记录已保留。', '呢個別名因名稱被另一資料集自動保留而停用。記錄已保留。'),
 ('dataset_namespace_alias_conflict', 'Alias on poistettu käytöstä, koska useampi aliastieto käyttää samaa nimeä. Aliastiedot on säilytetty.', 'This alias was disabled because several alias records use the same name. The records were preserved.', '此别名因多条别名记录使用同一名称而被停用。记录已保留。', '呢個別名因多條別名記錄用同一名稱而停用。記錄已保留。'),
 ('dataset_alias_saved', 'Aineiston alias tallennettu.', 'Dataset alias saved', '数据集别名已保存。', '資料集別名已儲存。'),
 ('dataset_alias_cleared', 'Aineiston alias poistettu.', 'Dataset alias cleared', '数据集别名已清除。', '資料集別名已清除。')
), written AS (
 INSERT INTO public.system_lang_keys AS existing(lang_key,fi,en,ch,yue,creation_spec)
 SELECT lang_key,fi,en,ch,yue,'Dataset namespace refusals and preserved collision-audit notices.' FROM authored
 ON CONFLICT(lang_key) DO UPDATE SET
 fi=COALESCE(NULLIF(existing.fi,''),EXCLUDED.fi),en=COALESCE(NULLIF(existing.en,''),EXCLUDED.en),
 ch=COALESCE(NULLIF(existing.ch,''),EXCLUDED.ch),yue=COALESCE(NULLIF(existing.yue,''),EXCLUDED.yue)
 RETURNING id,lang_key,fi,en,ch,yue
), served AS (
 SELECT * FROM written UNION ALL
 SELECT k.id,k.lang_key,k.fi,k.en,k.ch,k.yue FROM public.system_lang_keys k JOIN authored USING(lang_key)
 WHERE k.lang_key NOT IN(SELECT lang_key FROM written)
)
INSERT INTO public.system_lang_key_translations AS existing(lang_key_id,language_code,translation,source_kind,review_status)
SELECT s.id,c.language_code,c.translation,'manual','approved' FROM served s
CROSS JOIN LATERAL(VALUES('fi',s.fi),('en',s.en),('ch',s.ch),('yue',s.yue)) c(language_code,translation)
JOIN public.system_languages l ON l.language_code=c.language_code
ON CONFLICT(lang_key_id,language_code) DO UPDATE SET
 translation=COALESCE(NULLIF(existing.translation,''),EXCLUDED.translation);
-- Registry metadata is seeded after the account table exists in fresh installs.
INSERT INTO public.system_column_details (table_uid, column_name, data_type, co_number, editable_in_ui)
SELECT registry.table_uid, cols.column_name, cols.data_type, cols.ordinal_position, false
FROM public.system_db_tables registry JOIN information_schema.columns cols
    ON cols.table_name=registry.table_name AND cols.table_schema='public'
WHERE registry.table_name='system_user_visual_preferences'
    AND COALESCE(NULLIF(registry.schema_name,''),'public')='public'
    AND cols.column_name IN ('filterbar_order_mode','filterbar_section_order','filterbar_visibility_memory')
    AND NOT EXISTS (SELECT 1 FROM public.system_column_details existing
        WHERE existing.table_uid=registry.table_uid AND existing.column_name=cols.column_name);

INSERT INTO public.system_config (key, value_type, json_value, creation_spec)
SELECT 'filterbar_section_layout', 5, '{"section_order":[],"section_collapsed":{},"allow_own_order":false}'::jsonb,
    'Shared filter bar order and policy. Edit through the filter bar settings controls.'
WHERE NOT EXISTS (SELECT 1 FROM public.system_config WHERE key='filterbar_section_layout');

WITH authored_keys(lang_key, fi, en) AS (VALUES
    ('filterbar_preferences', 'Suodatinpalkin asetukset', 'Filter bar settings'),
    ('filterbar_order_title', 'Osioiden järjestys', 'Section order'),
    ('filterbar_order_shared', 'Yhteinen järjestys', 'Shared order'),
    ('filterbar_order_own', 'Oma järjestys', 'Own order'),
    ('filterbar_order_help', 'Yhteinen järjestys näkyy kaikille. Oma järjestys koskee kaikkia aineistojasi tällä sivustolla. Yhteinen järjestys kopioidaan vain, kun valitset oman järjestyksen. Tavallisen käyttäjän oma järjestys edellyttää sivuston lupaa.', 'Everyone sees the shared order. Your own order applies to all your datasets on this site. The shared order is copied only when you choose your own order. An ordinary user''s own order requires the site''s permission.'),
    ('filterbar_own_allow', 'Salli tavallisten käyttäjien oma järjestys', 'Allow ordinary users to use their own order'),
    ('filterbar_own_allow_help', 'Ylläpitäjät voivat aina käyttää omaa järjestystä. Yhteistä järjestystä muuttaa vain ylläpitäjä tai erikseen oikeutettu käyttäjä.', 'Administrators can always use their own order. Only administrators or explicitly authorized users can change the shared order.'),
    ('filterbar_visibility_title', 'Näkyvyyden muisti', 'Visibility memory'),
    ('filterbar_visibility_shared', 'Yhteinen kaikille aineistoille', 'Shared for all datasets'),
    ('filterbar_visibility_dataset', 'Muista aineistoittain', 'Remember per dataset'),
    ('filterbar_visibility_help', 'Yhteinen muisti alkaa käytössä olevasta palkista ja säilyttää näkyvyyden aineistoa vaihdettaessa. Aineistokohtainen muisti palauttaa aineiston valinnan yhdellä siirtymällä. Ilman muistia käytetään nykytilaa tai ensimmäisellä käynnillä aineiston oletusta.', 'Shared memory starts from the bar in use and keeps its visibility when you change datasets. Per-dataset memory restores that dataset’s choice in one transition. Without memory, the current state is kept, or the dataset default on a first visit.'),
    ('filterbar_move_up', 'Siirrä ylemmäs', 'Move up'),
    ('filterbar_move_down', 'Siirrä alemmas', 'Move down')
), resolved AS (
    SELECT copy.lang_key,
        COALESCE(CASE WHEN NULLIF(btrim(keys.fi), '') IS NOT NULL THEN keys.fi END,
            CASE WHEN NULLIF(btrim(fi.translation), '') IS NOT NULL THEN fi.translation END, copy.fi) AS fi,
        COALESCE(CASE WHEN NULLIF(btrim(keys.en), '') IS NOT NULL THEN keys.en END,
            CASE WHEN NULLIF(btrim(en.translation), '') IS NOT NULL THEN en.translation END, copy.en) AS en
    FROM authored_keys copy
    LEFT JOIN public.system_lang_keys keys USING (lang_key)
    LEFT JOIN public.system_lang_key_translations fi ON fi.lang_key_id = keys.id AND fi.language_code = 'fi'
    LEFT JOIN public.system_lang_key_translations en ON en.lang_key_id = keys.id AND en.language_code = 'en'
), written AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, creation_spec)
    SELECT lang_key, fi, en, 'WO77 shared and personal filter bar choices; Finnish and English.' FROM resolved
    ON CONFLICT (lang_key) DO UPDATE
    SET fi = CASE WHEN NULLIF(btrim(existing.fi), '') IS NULL THEN EXCLUDED.fi ELSE existing.fi END,
        en = CASE WHEN NULLIF(btrim(existing.en), '') IS NULL THEN EXCLUDED.en ELSE existing.en END
    WHERE NULLIF(btrim(existing.fi), '') IS NULL OR NULLIF(btrim(existing.en), '') IS NULL
    RETURNING id, lang_key, fi, en
), served AS (
    SELECT * FROM written UNION ALL
    SELECT k.id, k.lang_key, k.fi, k.en FROM public.system_lang_keys k JOIN authored_keys USING (lang_key)
    WHERE k.id NOT IN (SELECT id FROM written)
)
INSERT INTO public.system_lang_key_translations AS existing
    (lang_key_id, language_code, translation, source_kind, review_status)
SELECT s.id, translated.language_code, translated.translation, 'manual', 'approved'
FROM served s
CROSS JOIN LATERAL (VALUES ('fi', s.fi), ('en', s.en)) AS translated(language_code, translation)
JOIN public.system_languages language ON language.language_code = translated.language_code
ON CONFLICT (lang_key_id, language_code) DO UPDATE
SET translation = EXCLUDED.translation, source_kind = EXCLUDED.source_kind, review_status = EXCLUDED.review_status
WHERE NULLIF(btrim(existing.translation), '') IS NULL;

INSERT INTO public.system_lang_key_sources
    (lang_key_id, source_type, source_high, source_low, usage_explanation, last_seen)
SELECT id, 'code', 'frontend/core_components/filterbar/filterbar_preferences_controls.js',
    '', 'Filter bar order and visibility choices.', CURRENT_DATE
FROM public.system_lang_keys WHERE lang_key IN ('filterbar_preferences', 'filterbar_order_title', 'filterbar_order_shared', 'filterbar_order_own', 'filterbar_order_help', 'filterbar_own_allow', 'filterbar_own_allow_help', 'filterbar_visibility_title', 'filterbar_visibility_shared', 'filterbar_visibility_dataset', 'filterbar_visibility_help', 'filterbar_move_up', 'filterbar_move_down')
ON CONFLICT (lang_key_id, source_type, source_high) DO NOTHING;
-- Schema runs before synthetic users; copy runs after supported languages exist.
WITH authored_keys(lang_key, fi, en) AS (VALUES
    ('first_run_setup_code', 'Käyttöönottokoodi', 'Setup code'),
    ('first_run_setup_code_help', 'Syötä palvelimen lokissa tai asennuksen tai palautuksen tulosteessa näkyvä käyttöönottokoodi.', 'Enter the setup code from the server log or the installation or recovery output.')
), resolved AS (
    SELECT copy.lang_key,
        COALESCE(CASE WHEN NULLIF(btrim(keys.fi), '') IS NOT NULL THEN keys.fi END,
            CASE WHEN NULLIF(btrim(fi.translation), '') IS NOT NULL THEN fi.translation END, copy.fi) AS fi,
        COALESCE(CASE WHEN NULLIF(btrim(keys.en), '') IS NOT NULL THEN keys.en END,
            CASE WHEN NULLIF(btrim(en.translation), '') IS NOT NULL THEN en.translation END, copy.en) AS en
    FROM authored_keys copy
    LEFT JOIN public.system_lang_keys keys USING (lang_key)
    LEFT JOIN public.system_lang_key_translations fi ON fi.lang_key_id = keys.id AND fi.language_code = 'fi'
    LEFT JOIN public.system_lang_key_translations en ON en.lang_key_id = keys.id AND en.language_code = 'en'
), written AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, creation_spec)
    SELECT lang_key, fi, en, 'WO41 A2 first-run setup-code form.' FROM resolved
    ON CONFLICT (lang_key) DO UPDATE
    SET fi = CASE WHEN NULLIF(btrim(existing.fi), '') IS NULL THEN EXCLUDED.fi ELSE existing.fi END,
        en = CASE WHEN NULLIF(btrim(existing.en), '') IS NULL THEN EXCLUDED.en ELSE existing.en END
    WHERE NULLIF(btrim(existing.fi), '') IS NULL OR NULLIF(btrim(existing.en), '') IS NULL
    RETURNING id, lang_key, fi, en
), served AS (
    SELECT * FROM written UNION ALL
    SELECT k.id, k.lang_key, k.fi, k.en FROM public.system_lang_keys k JOIN authored_keys USING (lang_key)
    WHERE k.id NOT IN (SELECT id FROM written)
)
INSERT INTO public.system_lang_key_translations AS existing
    (lang_key_id, language_code, translation, source_kind, review_status)
SELECT s.id, translated.language_code, translated.translation, 'manual', 'approved'
FROM served s
CROSS JOIN LATERAL (VALUES ('fi', s.fi), ('en', s.en)) AS translated(language_code, translation)
JOIN public.system_languages language ON language.language_code = translated.language_code
ON CONFLICT (lang_key_id, language_code) DO UPDATE
SET translation = EXCLUDED.translation, source_kind = EXCLUDED.source_kind, review_status = EXCLUDED.review_status
WHERE NULLIF(btrim(existing.translation), '') IS NULL;

INSERT INTO public.system_lang_key_sources
    (lang_key_id, source_type, source_high, source_low, usage_explanation, last_seen)
SELECT id, 'code', 'frontend/templates/first_run_admin.html', '',
    'Setup-code label and operator instructions on the first-run form.', CURRENT_DATE
FROM public.system_lang_keys WHERE lang_key IN ('first_run_setup_code', 'first_run_setup_code_help')
ON CONFLICT (lang_key_id, source_type, source_high) DO NOTHING;
WITH copy(lang_key, fi, en, ch, tw, yue) AS (VALUES
    ('translations', 'Käännökset', 'Translations', '翻译', '翻譯', '翻譯')
), written AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, ch, yue, creation_spec)
    SELECT lang_key, fi, en, ch, yue, 'Column of the language-key archive that keeps every language row of an archived key (#937).' FROM copy
    ON CONFLICT (lang_key) DO UPDATE
    SET fi = CASE WHEN NULLIF(btrim(existing.fi), '') IS NULL THEN EXCLUDED.fi ELSE existing.fi END,
        en = CASE WHEN NULLIF(btrim(existing.en), '') IS NULL THEN EXCLUDED.en ELSE existing.en END,
        ch = CASE WHEN NULLIF(btrim(existing.ch), '') IS NULL THEN EXCLUDED.ch ELSE existing.ch END,
        yue = CASE WHEN NULLIF(btrim(existing.yue), '') IS NULL THEN EXCLUDED.yue ELSE existing.yue END
    WHERE NULLIF(btrim(existing.fi), '') IS NULL OR NULLIF(btrim(existing.en), '') IS NULL
       OR NULLIF(btrim(existing.ch), '') IS NULL OR NULLIF(btrim(existing.yue), '') IS NULL
    RETURNING id, lang_key, fi, en, ch, yue
), served AS (
    SELECT * FROM written UNION ALL
    SELECT k.id, k.lang_key, k.fi, k.en, k.ch, k.yue FROM public.system_lang_keys k JOIN copy USING (lang_key)
    WHERE k.id NOT IN (SELECT id FROM written)
)
INSERT INTO public.system_lang_key_translations AS existing
    (lang_key_id, language_code, translation, source_kind, review_status)
SELECT s.id, translated.language_code, translated.translation, 'manual', 'approved'
FROM served s JOIN copy USING (lang_key)
CROSS JOIN LATERAL (VALUES
    ('fi', s.fi), ('en', s.en), ('ch', s.ch), ('yue', s.yue),
    ('zh', s.ch), ('zh-CN', s.ch), ('zh-TW', copy.tw), ('zh-HK', s.yue)
) AS translated(language_code, translation)
JOIN public.system_languages language ON language.language_code = translated.language_code
ON CONFLICT (lang_key_id, language_code) DO UPDATE
SET translation = EXCLUDED.translation, source_kind = EXCLUDED.source_kind, review_status = EXCLUDED.review_status
WHERE NULLIF(btrim(existing.translation), '') IS NULL;

-- 20260927000001_add_absolute_sign_in_limit.sql
-- Adds the setting that decides how long one sign-in may last at the very most.
-- Bridges the administrator's settings view and the deadline stamped into every
-- new sign-in, which the shared authentication boundary then enforces.
-- Exists because a sign-in had no ceiling at all: it was renewed on every visit,
-- so one used daily never ended, and a cookie copied elsewhere could be signed
-- afresh through any of the routes that write a session -- several of them
-- reachable without signing in -- and so outlive the record of its own sign-out.
-- A deadline stamped once at sign-in cannot be pushed forward by any of them.
--
-- The three fields are one row rather than three because none of them means
-- anything alone: an amount without a unit is not a length of time, and neither
-- matters while the limit is switched off. One row also changes as one act.
-- A site that already has the setting keeps its own value; only its description
-- is refreshed. The public bootstrap seeds the same row, so a new site is born
-- with it.
-- VERSION_DB: 9.9.0
-- VERSION_DB_OWNER: 20260926000002_record_system_foreign_key_release.sql

INSERT INTO public.system_config (key, json_value, text_value, value_type, creation_spec)
SELECT
    'absolute_sign_in_limit',
    -- Thirty days, chosen by the owner: long enough that an ordinary person
    -- meets it about once a month, short enough that a stolen cookie cannot be
    -- kept alive indefinitely. Changing it here governs sign-ins made after the
    -- change; a deadline already given to a sign-in is never revised, because a
    -- setting that could revise it would be a way to extend a sign-in.
    jsonb_build_object(
        'limit_enabled', TRUE,
        'limit_unit', 'days',
        'limit_amount', 30
    ),
    NULL,
    -- 5 is the JSON editor in the settings view. The text editor would let a
    -- malformed policy be saved as a string.
    5,
    'How long one sign-in may last at the most, counted from the moment it began and never extended. limit_unit is hours or days; limit_amount is a whole number above zero. Setting limit_enabled to false removes the ceiling, and sign-outs then have to be remembered indefinitely.'
WHERE NOT EXISTS (
    SELECT 1 FROM public.system_config WHERE key = 'absolute_sign_in_limit'
);

-- A site that already had the row keeps its policy and gets the current wording.
UPDATE public.system_config
   SET creation_spec = 'How long one sign-in may last at the most, counted from the moment it began and never extended. limit_unit is hours or days; limit_amount is a whole number above zero. Setting limit_enabled to false removes the ceiling, and sign-outs then have to be remembered indefinitely.',
       value_type = 5,
       updated = now()
 WHERE key = 'absolute_sign_in_limit'
   AND (creation_spec IS DISTINCT FROM 'How long one sign-in may last at the most, counted from the moment it began and never extended. limit_unit is hours or days; limit_amount is a whole number above zero. Setting limit_enabled to false removes the ceiling, and sign-outs then have to be remembered indefinitely.'
        OR value_type IS DISTINCT FROM 5);

-- A sign-in with no ceiling still has to be refusable after it is signed out, and
-- there is no honest date on which that refusal may be dropped. The column takes
-- PostgreSQL's infinity for exactly that case; every finite record is unaffected.
COMMENT ON COLUMN public.system_revoked_sign_ins.expires_at IS
    'When this record stops refusing; the row is removed by the next sign-out. It is the deadline the sign-in was given, so the record lasts exactly as long as that sign-in could still be admitted -- not as long as its cookie stays readable, which nothing here promises -- and infinity when that sign-in was given no deadline at all.';
-- 20260929000004_add_missing_media_check_setting.sql
-- Adds the settings row of the missing media files check, or brings an existing row
-- to its second shape.
-- Bridges the settings view with the check, which reads the row through
-- missing_media_check.LoadSettings and runs by itself after an update.
-- Exists because the check created the row only the first time it ran, without an
-- editor type, so a site could not see or edit the setting before that, and the
-- choices of this release had no stored value at all: how a large dataset is
-- sampled, whether the check runs after an update, and how many rows of one dataset
-- are counted exactly before the count is estimated.
-- A new installation receives the defaults, in which the check runs after an update
-- and not at every start. A site that already has the row keeps every other value it
-- stores and gains the keys it lacks, but its two run choices become those of the
-- defaults: every site runs the check after an update and not at every start, the
-- owner's decision K122 of 30.9.2026. A site that switched the whole check off keeps
-- it off. A stored value that is not a JSON object is left for the administrator to
-- replace; the check does not run on it. Running the file again changes nothing,
-- because the stamp merged last is the same in the value and in the condition. The
-- defaults and the description are those of missing_media_check.DefaultSettings and
-- settingsCreationSpec, and a Go test keeps them and the stamp equal. The public
-- bootstrap runs this same file, so a new installation is born with the row. No
-- result row is written here: the first run writes it.
-- VERSION_DB: 9.9.2
-- VERSION_DB_OWNER: 20260929000006_record_database_release_9_9_2.sql

WITH defaults(value, description) AS (
    VALUES (
        '{"schema_version": 2, "enabled": true, "max_total_rows_checked": 10000, "min_rows_per_dataset": 50, "sampling": "even", "max_run_seconds": 120, "run_on_startup": false, "run_after_update": true, "startup_delay_seconds": 30, "exact_count_max_rows": 100000, "report_unused_files": false, "max_reported_missing": 200, "max_reported_unused_files": 200}'::jsonb,
        'Settings of the missing media files check, which reports pictures and attachments that rows use but storage no longer has. It only reports: it never repairs, moves or deletes anything. enabled switches the whole check off. It runs by itself once after an application or database update when run_after_update is true, and at every server start when run_on_startup is true, startup_delay_seconds after the start. max_total_rows_checked and max_run_seconds bound one run; min_rows_per_dataset is the smallest sample of each dataset; sampling is even or random. A dataset with more than exact_count_max_rows rows is estimated instead of counted and is never reported as fully checked. report_unused_files also lists stored files that no row uses; max_reported_missing and max_reported_unused_files bound the stored lists.'
    )
), created AS (
    -- 5 is the JSON editor of the settings view: the whole object is edited at once
    -- and cannot be saved as a string.
    INSERT INTO public.system_config (key, json_value, text_value, value_type, creation_spec)
    SELECT 'missing_media_check', defaults.value, NULL, 5, defaults.description
    FROM defaults
    WHERE NOT EXISTS (
        SELECT 1 FROM public.system_config WHERE key = 'missing_media_check'
    )
    RETURNING key
)
-- One statement does not read its own writes, so a row inserted above is not
-- updated here: it already has its final value.
UPDATE public.system_config AS setting
   SET json_value = CASE
           WHEN jsonb_typeof(setting.json_value) = 'object'
           THEN defaults.value || setting.json_value || '{"schema_version": 2, "run_on_startup": false, "run_after_update": true}'::jsonb
           ELSE setting.json_value
       END,
       value_type = 5,
       creation_spec = defaults.description,
       updated = now()
  FROM defaults
 WHERE setting.key = 'missing_media_check'
   AND (setting.value_type IS DISTINCT FROM 5
        OR setting.creation_spec IS DISTINCT FROM defaults.description
        OR (jsonb_typeof(setting.json_value) = 'object'
            AND setting.json_value IS DISTINCT FROM
                defaults.value || setting.json_value || '{"schema_version": 2, "run_on_startup": false, "run_after_update": true}'::jsonb));
-- 20261005000032_add_front_page_settings.sql
-- Adds the two site-wide front page switches, disabled by default.
-- Connects the public bootstrap and administrator settings editor to the same stored defaults.
-- Exists so new and upgraded sites preserve today's opening view until explicitly enabled.
-- VERSION_DB: 9.10.0
-- VERSION_DB_OWNER: 20261005000099_record_database_release_9_10_0.sql

WITH settings(key, description) AS (
    VALUES ('separate_front_page', 'Open the optional front page at the site root instead of the first dataset.'),
           ('front_page_button_shows_site_name', 'Use the configured site name on the Home button; an empty name uses the translated label.')
)
INSERT INTO public.system_config (key, boolean_value, json_value, text_value, value_type, creation_spec)
SELECT key, false, '{"value":false}'::jsonb, 'false', 2, description FROM settings
WHERE NOT EXISTS (SELECT 1 FROM public.system_config existing WHERE existing.key = settings.key);
-- 20261005000085_add_front_page_show_blocks.sql
-- Adds the site-wide Home box switch with the existing visible-box default.
-- Connects the dedicated Home editor and registered generic boolean validation.
-- Preserves an administrator's value on upgrades and repeated imports.
-- VERSION_DB: 9.10.0
-- VERSION_DB_OWNER: 20261005000099_record_database_release_9_10_0.sql

INSERT INTO public.system_config(key,boolean_value,json_value,text_value,value_type,creation_spec)
SELECT 'front_page_show_blocks',true,'{"value":true}'::jsonb,'true',2,
       'Show Home dataset boxes; missing configuration also means enabled.'
WHERE NOT EXISTS (SELECT 1 FROM public.system_config WHERE key='front_page_show_blocks');
-- 20261009000077_retire_global_dataset_alias_catalogue.sql
-- Retires the global alias catalogue now that navigation uses readable name pools.
-- Connects removed HTTP registration and public bootstrap with stored capability grants.
-- Keeps the separate administrator alias editor while revoking the retired read surface.
-- VERSION_DB: 9.11.0
-- VERSION_DB_OWNER: 20261009000099_record_database_release_9_11_0.sql

DELETE FROM public.system_group_table_func_rights
WHERE function_id IN (
    SELECT id FROM public.system_functions
    WHERE url_route_endpoint = '/api/dataset-aliases'
       OR name = 'router.GetDatasetAliasesHandler'
);

UPDATE public.system_functions
SET disabled = true
WHERE url_route_endpoint = '/api/dataset-aliases'
   OR name = 'router.GetDatasetAliasesHandler';
-- 20261015000008_seed_table_cell_max_lines.sql
-- Seeds the owner-approved three-line table-cell default and administrator copy.
-- Connects fresh installs and upgrades to one site-wide integer setting.
-- Preserves existing configured values and authored copy in both language stores.
-- VERSION_DB: 9.12.0
-- VERSION_DB_OWNER: 20261015000099_record_database_release_9_12_0.sql

-- Previously the CSS used 15; existing sites now start at the approved default 3.
INSERT INTO public.system_config (key, int_value, value_type, creation_spec)
SELECT 'table_cell_max_lines', 3, 1, 'Site-wide table cell line limit (1–30); longer cells scroll internally.'
WHERE NOT EXISTS (SELECT 1 FROM public.system_config WHERE key = 'table_cell_max_lines');

WITH authored_keys(lang_key, fi, en) AS (VALUES
    ('table_view_settings', 'Taulukkonäkymän asetukset', 'Table view settings'),
    ('table_cell_max_lines_label', 'Taulukon solun rivimäärä', 'Table cell line limit'),
    ('table_cell_max_lines_help', 'Pidemmät solut vierivät solun sisällä.', 'Longer cells scroll inside the cell.'),
    ('table_cell_max_lines_invalid', 'Anna kokonaisluku väliltä 1–30.', 'Enter a whole number from 1 to 30.')
), resolved AS (
    SELECT copy.lang_key,
        COALESCE(CASE WHEN NULLIF(btrim(keys.fi), '') IS NOT NULL THEN keys.fi END,
            CASE WHEN NULLIF(btrim(fi.translation), '') IS NOT NULL THEN fi.translation END, copy.fi) AS fi,
        COALESCE(CASE WHEN NULLIF(btrim(keys.en), '') IS NOT NULL THEN keys.en END,
            CASE WHEN NULLIF(btrim(en.translation), '') IS NOT NULL THEN en.translation END, copy.en) AS en
    FROM authored_keys copy
    LEFT JOIN public.system_lang_keys keys USING (lang_key)
    LEFT JOIN public.system_lang_key_translations fi ON fi.lang_key_id = keys.id AND fi.language_code = 'fi'
    LEFT JOIN public.system_lang_key_translations en ON en.lang_key_id = keys.id AND en.language_code = 'en'
), written AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, creation_spec)
    SELECT lang_key, fi, en, 'Site-wide table cell line limit, owner-approved WO30.' FROM resolved
    ON CONFLICT (lang_key) DO UPDATE
    SET fi = CASE WHEN NULLIF(btrim(existing.fi), '') IS NULL THEN EXCLUDED.fi ELSE existing.fi END,
        en = CASE WHEN NULLIF(btrim(existing.en), '') IS NULL THEN EXCLUDED.en ELSE existing.en END
    WHERE NULLIF(btrim(existing.fi), '') IS NULL OR NULLIF(btrim(existing.en), '') IS NULL
    RETURNING id, lang_key, fi, en
), served AS (
    SELECT * FROM written UNION ALL
    SELECT k.id, k.lang_key, k.fi, k.en FROM public.system_lang_keys k JOIN authored_keys USING (lang_key)
    WHERE k.id NOT IN (SELECT id FROM written)
)
INSERT INTO public.system_lang_key_translations AS existing
    (lang_key_id, language_code, translation, source_kind, review_status)
SELECT s.id, translated.language_code, translated.translation, 'manual', 'approved'
FROM served s
CROSS JOIN LATERAL (VALUES ('fi', s.fi), ('en', s.en)) AS translated(language_code, translation)
JOIN public.system_languages language ON language.language_code = translated.language_code
ON CONFLICT (lang_key_id, language_code) DO UPDATE
SET translation = EXCLUDED.translation, source_kind = EXCLUDED.source_kind, review_status = EXCLUDED.review_status
WHERE NULLIF(btrim(existing.translation), '') IS NULL;

-- Keep context visible to startup language-key scanning.
INSERT INTO public.system_lang_key_sources
    (lang_key_id, source_type, source_high, source_low, usage_explanation, last_seen)
SELECT id, 'code', CASE WHEN lang_key = 'table_cell_max_lines_invalid'
    THEN 'backend/core_components/system_config_checks/system_config_checks.go'
    ELSE 'frontend/core_components/admin_tools/table_view_settings_view.js' END,
    '', 'Site-wide table view settings and integer range validation.', CURRENT_DATE
FROM public.system_lang_keys WHERE lang_key IN
    ('table_view_settings', 'table_cell_max_lines_label', 'table_cell_max_lines_help', 'table_cell_max_lines_invalid')
ON CONFLICT (lang_key_id, source_type, source_high) DO NOTHING;
-- 20261029000100_add_home_top_bar_setting.sql
-- Adds the site-wide Home top-bar opt-in and its Finnish/English editor label.
-- Connects upgraded sites and fresh bootstrap to the same false default.
-- Replay preserves administrator choices and reviewed copy in both stores.
-- VERSION_DB: 9.13.3
-- VERSION_DB_OWNER: 20261029000199_record_database_release_9_13_3.sql

INSERT INTO public.system_config (key, boolean_value, json_value, text_value, value_type, creation_spec)
SELECT 'show_home_button_in_top_bar_on_wide_screens', false, '{"value":false}'::jsonb, 'false', 2,
    'Show the Home button in the top bar only above the phone breakpoint; site-wide, opt-in.'
WHERE NOT EXISTS (SELECT 1 FROM public.system_config WHERE key = 'show_home_button_in_top_bar_on_wide_screens');

WITH authored_keys(lang_key, fi, en) AS (VALUES
    ('show_home_button_in_top_bar_on_wide_screens', 'Näytä Etusivu-painike yläpalkissa leveillä näytöillä', 'Show the Home button in the top bar on wide screens')
), resolved AS (
    SELECT copy.lang_key,
        COALESCE(CASE WHEN NULLIF(btrim(keys.fi), '') IS NOT NULL THEN keys.fi END,
            CASE WHEN NULLIF(btrim(fi.translation), '') IS NOT NULL THEN fi.translation END, copy.fi) AS fi,
        COALESCE(CASE WHEN NULLIF(btrim(keys.en), '') IS NOT NULL THEN keys.en END,
            CASE WHEN NULLIF(btrim(en.translation), '') IS NOT NULL THEN en.translation END, copy.en) AS en
    FROM authored_keys copy
    LEFT JOIN public.system_lang_keys keys USING (lang_key)
    LEFT JOIN public.system_lang_key_translations fi ON fi.lang_key_id = keys.id AND fi.language_code = 'fi'
    LEFT JOIN public.system_lang_key_translations en ON en.lang_key_id = keys.id AND en.language_code = 'en'
), written AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, creation_spec)
    SELECT lang_key, fi, en, 'WO109 K529: site-wide Home top-bar opt-in; never shown on phones.' FROM resolved
    ON CONFLICT (lang_key) DO UPDATE
    SET fi = CASE WHEN NULLIF(btrim(existing.fi), '') IS NULL THEN EXCLUDED.fi ELSE existing.fi END,
        en = CASE WHEN NULLIF(btrim(existing.en), '') IS NULL THEN EXCLUDED.en ELSE existing.en END
    WHERE NULLIF(btrim(existing.fi), '') IS NULL OR NULLIF(btrim(existing.en), '') IS NULL
    RETURNING id, lang_key, fi, en
), served AS (
    SELECT * FROM written UNION ALL
    SELECT k.id, k.lang_key, k.fi, k.en FROM public.system_lang_keys k JOIN authored_keys USING (lang_key)
    WHERE k.id NOT IN (SELECT id FROM written)
)
INSERT INTO public.system_lang_key_translations AS existing
    (lang_key_id, language_code, translation, source_kind, review_status)
SELECT s.id, translated.language_code, translated.translation, 'manual', 'approved'
FROM served s
CROSS JOIN LATERAL (VALUES ('fi', s.fi), ('en', s.en)) AS translated(language_code, translation)
JOIN public.system_languages language ON language.language_code = translated.language_code
ON CONFLICT (lang_key_id, language_code) DO UPDATE
SET translation = EXCLUDED.translation, source_kind = EXCLUDED.source_kind, review_status = EXCLUDED.review_status
WHERE NULLIF(btrim(existing.translation), '') IS NULL;

INSERT INTO public.system_lang_key_sources
    (lang_key_id, source_type, source_high, source_low, usage_explanation, last_seen)
SELECT keys.id, 'code', source.path, '', source.explanation, CURRENT_DATE
FROM public.system_lang_keys keys
JOIN (VALUES
    ('show_home_button_in_top_bar_on_wide_screens', 'frontend/core_components/admin_tools/front_page_settings_view.js', 'Site-wide Home settings: opt in to the Home button above the phone breakpoint, disabled while Home is off.')
) AS source(lang_key, path, explanation) ON source.lang_key = keys.lang_key
ON CONFLICT (lang_key_id, source_type, source_high) DO NOTHING;
-- 20261030000346_add_category_filter_button_width_mode.sql
-- Adds the site-wide category button width setting with the fill-row default.
-- Connects upgraded sites and fresh bootstrap to the same text setting.
-- Replay preserves an administrator's existing choice without changing it.
-- VERSION_DB: 9.13.4
-- VERSION_DB_OWNER: 20261030000399_record_database_release_category_button_width.sql

INSERT INTO public.system_config (key, boolean_value, json_value, text_value, value_type, creation_spec)
SELECT 'category_filter_button_width_mode', NULL, '{"value":"fill_row_with_centered_label"}'::jsonb, 'fill_row_with_centered_label', NULL,
    'Choose site-wide category buttons that fill each row with centred labels or fit their labels.'
WHERE NOT EXISTS (SELECT 1 FROM public.system_config WHERE key = 'category_filter_button_width_mode');
-- 20261105000001_add_app_log_search_terms.sql
-- Adds an explicit opt-in to visitor search terms in application diagnostics.
-- Connects upgrades and fresh bootstrap to the same privacy-preserving default.
-- Replay only inserts a missing setting and preserves every existing site choice.
-- VERSION_DB: 9.13.5
-- VERSION_DB_OWNER: 20261105000099_record_database_release_app_log_search_terms.sql

INSERT INTO public.system_config (key, boolean_value, json_value, text_value, value_type, creation_spec)
SELECT 'app_log_search_terms', false, '{"value":false}'::jsonb, 'false', 2,
    'Include search terms and full request URLs in application diagnostics. Off by default; cached for up to five minutes.'
WHERE NOT EXISTS (SELECT 1 FROM public.system_config WHERE key = 'app_log_search_terms');

-- Drain article events before the next data migration without changing other constraints.
DO $article_bundle_seed_boundary$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_catalog.pg_constraint
               WHERE conrelid = 'public.system_db_tables'::regclass
                 AND conname = 'article_bundle_invariant') THEN
        SET CONSTRAINTS public.article_bundle_invariant IMMEDIATE;
        SET CONSTRAINTS public.article_bundle_invariant DEFERRED;
    END IF;
END $article_bundle_seed_boundary$;
-- 20261005000004_add_row_actor_columns.sql
-- Gives registered content datasets their creator and owner, keeping a site's proven
-- owner column and filling old rows only from the approved creator sources.
-- Bridges the support functions of 000001/000002 and existing datasets: the same
-- physical and metadata definitions serve upgrades, the package and dataset creation.
-- Exists because an existing owner is a rights decision, not a value to guess from a
-- column name. All preflight findings are collected before the first write. The one
-- statement also rolls back fills, trigger suspension and history together on error.
-- Repair records contain identifiers only. Table completion protects intentional NULLs
-- on a rerun; ensuring steps record only actual changes. K211 requires table_uid.
-- VERSION_DB: 9.10.0
-- VERSION_DB_OWNER: 20261005000099_record_database_release_9_10_0.sql
-- COMPLETION_MARKER: wl58_row_actor_columns
-- FINAL_CHECK: public.app_check_row_actor_marks()

DO $row_actors$
DECLARE
    migration_id constant text := 'wl58_row_actor_columns';
    file_detail constant jsonb := '{"file":"20261005000004_add_row_actor_columns.sql"}';
    examples constant text[] := ARRAY['palvelukatalogi', 'riskienhallinta', 'dokumentaatio', 'tiketit'];
    fill_sources constant text[] := ARRAY['palvelukatalogi', 'riskienhallinta', 'dokumentaatio', 'tiketit', 'app_autojen_vanteet'];
    decisions jsonb := '[]';
    findings text[] := ARRAY[]::text[];
    excluded_datasets jsonb;
    item record;
    actor record;
    reference record;
    target regclass;
    owner_column text;
    reason text;
    marked_owner text;
    owner_used boolean;
    table_done boolean;
    different_count bigint;
    empty_count bigint;
    reference_count integer;
    users_id smallint := (SELECT attnum FROM pg_catalog.pg_attribute
                          WHERE attrelid = 'public.system_users'::regclass AND attname = 'id');
    folder integer;
    admins integer;
    repair_uid integer;
    saved jsonb;
    changes jsonb;
    change jsonb;
    started timestamptz;
    affected bigint;
    filled bigint;
    cleared bigint;
    total_filled bigint := 0;
    total_cleared bigint := 0;
    total_tables integer := 0;
    user_number smallint;
    clear_condition text;
BEGIN
    PERFORM set_config('lock_timeout', '5s', true);

    -- Preflight is read only, including on a completed run. A broken mark must stop
    -- a rerun, not be hidden by the ensuring functions recreating its missing column.
    SELECT coalesce(array_agg(finding), ARRAY[]::text[]) INTO findings
      FROM public.app_check_row_actor_marks() AS finding;
    SELECT json_value INTO excluded_datasets FROM public.system_config
     WHERE key = 'row_owner_column_excluded_datasets';
    IF excluded_datasets IS NOT NULL AND (jsonb_typeof(excluded_datasets) <> 'array'
        OR jsonb_path_exists(excluded_datasets, '$[*] ? (@.type() != "string")')) THEN
        findings := array_append(findings, 'system_config: row_owner_column_excluded_datasets must be an array of table names');
    END IF;
    SELECT id INTO folder FROM public.system_table_folders WHERE folder_name = 'logs' ORDER BY id LIMIT 1;
    IF folder IS NULL THEN
        SELECT folder_id INTO folder FROM public.system_db_tables
         WHERE table_name = 'system_audit_log' AND coalesce(schema_name, 'public') = 'public';
    END IF;
    SELECT id INTO admins FROM public.system_user_groups WHERE name = 'admins';
    IF folder IS NULL THEN
        findings := array_append(findings, 'system_data_repair_records: neither logs folder nor system_audit_log folder exists');
    END IF;
    IF admins IS NULL THEN
        findings := array_append(findings, 'system_data_repair_records: admins group is missing');
    END IF;

    FOR item IN
        SELECT registry.table_uid, registry.table_name, registry.row_policy_owner_column,
               coalesce(registry.schema_name, 'public') AS schema_name,
               relation.oid, relation.relkind, relation.relowner
          FROM public.system_db_tables AS registry
          LEFT JOIN pg_catalog.pg_namespace AS namespace ON namespace.nspname = coalesce(registry.schema_name, 'public')
          LEFT JOIN pg_catalog.pg_class AS relation ON relation.relnamespace = namespace.oid AND relation.relname = registry.table_name
         ORDER BY registry.table_uid
    LOOP
        target := item.oid;
        reason := public.app_row_actor_side_table_reason(item.table_name);
        IF reason IS NULL THEN
            reason := CASE
                WHEN item.schema_name <> 'public' THEN 'not a public table'
                WHEN target IS NULL OR item.relkind <> 'r' OR item.table_name = 'spatial_ref_sys' THEN 'R7: extension or not an ordinary table'
                WHEN NOT EXISTS (SELECT 1 FROM pg_catalog.pg_constraint AS key
                                  JOIN pg_catalog.pg_attribute AS attribute ON attribute.attrelid = key.conrelid AND attribute.attnum = key.conkey[1]
                                 WHERE key.conrelid = target AND key.contype = 'p' AND cardinality(key.conkey) = 1 AND attribute.attname = 'id')
                    THEN 'not a single-column id primary key'
                WHEN EXISTS (SELECT 1 FROM public.system_foreign_key_relations_m_m WHERE bridging_table_uid = item.table_uid)
                    THEN 'R4: registered bridge'
                WHEN NOT EXISTS (
                    SELECT 1 FROM pg_catalog.pg_attribute AS attribute
                     WHERE attribute.attrelid = target AND attribute.attnum > 0 AND NOT attribute.attisdropped
                       AND attribute.attname NOT IN ('id', 'created', 'updated', 'sort_order', 'search_vector_simple')
                       AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_constraint AS key WHERE key.conrelid = target
                                        AND key.contype = 'f' AND key.conkey = ARRAY[attribute.attnum]))
                 AND (SELECT count(DISTINCT key.conkey[1]) FROM pg_catalog.pg_constraint AS key
                       JOIN pg_catalog.pg_class AS other ON other.oid = key.confrelid
                      WHERE key.conrelid = target AND key.contype = 'f' AND cardinality(key.conkey) = 1
                        AND other.relname NOT LIKE 'system\_%') >= 2 THEN 'R4: pure link table'
                WHEN EXISTS (SELECT 1 FROM pg_catalog.pg_constraint AS key
                              JOIN pg_catalog.pg_attribute AS attribute ON attribute.attrelid = target AND attribute.attnum = key.conkey[1]
                             WHERE key.conrelid = target AND key.contype = 'f' AND key.confrelid = 'public.system_users'::regclass
                               AND key.confkey = ARRAY[users_id] AND cardinality(key.conkey) = 1 AND attribute.attnotnull)
                    THEN 'R6: required user reference'
                WHEN excluded_datasets ? item.table_name THEN 'R8: site exclusion'
            END;
        END IF;
        IF reason IS NOT NULL THEN
            decisions := decisions || jsonb_build_object('table_uid', item.table_uid, 'table_name', item.table_name, 'reason', reason);
            CONTINUE;
        END IF;
        IF NOT pg_has_role(current_user, item.relowner, 'MEMBER') THEN
            findings := array_append(findings, format('%s: migration role is not a member of table owner role %s', item.table_name, item.relowner));
            CONTINUE;
        END IF;
        IF item.table_uid IS NULL THEN
            findings := array_append(findings, format('%s: registry table_uid is missing', item.table_name));
        END IF;

        -- Decision A keeps a validated site owner. The pilot's owner is fixed by its
        -- database policies; it alone may have dangling owners cleared below.
        owner_column := CASE WHEN item.table_name = 'app_service_catalog' THEN 'user_id'
                             WHEN coalesce(btrim(item.row_policy_owner_column), '') IN ('', 'created_by', 'owner_id') THEN 'owner_id'
                             ELSE btrim(item.row_policy_owner_column) END;
        marked_owner := public.app_row_actor_column(target, 'owner');
        IF marked_owner IS NOT NULL AND marked_owner IS DISTINCT FROM owner_column THEN
            findings := array_append(findings, format('%s: selected owner %s differs from owner mark %s', item.table_name, owner_column, marked_owner));
        END IF;
        owner_used := FALSE;
        FOR actor IN
            SELECT wanted.column_name, attribute.attnum, attribute.atttypid, attribute.attgenerated
              FROM unnest(ARRAY['created_by', owner_column]) AS wanted(column_name)
              LEFT JOIN pg_catalog.pg_attribute AS attribute ON attribute.attrelid = target
                AND attribute.attname = wanted.column_name AND attribute.attnum > 0 AND NOT attribute.attisdropped
        LOOP
            IF actor.attnum IS NULL AND actor.column_name NOT IN ('created_by', 'owner_id') THEN
                findings := array_append(findings, format('%s.%s: kept owner column does not exist', item.table_name, actor.column_name));
            END IF;
            IF actor.attnum IS NOT NULL AND (actor.atttypid NOT IN ('integer'::regtype, 'bigint'::regtype) OR actor.attgenerated <> '') THEN
                findings := array_append(findings, format('%s.%s: must be integer or bigint and not generated', item.table_name, actor.column_name));
            END IF;
            SELECT count(*) INTO reference_count FROM pg_catalog.pg_constraint
             WHERE conrelid = target AND contype = 'f' AND actor.attnum = ANY(conkey);
            FOR reference IN SELECT *, pg_get_constraintdef(oid) AS definition FROM pg_catalog.pg_constraint
                              WHERE conrelid = target AND contype = 'f' AND actor.attnum = ANY(conkey)
            LOOP
                IF reference_count > 1 OR reference.conkey <> ARRAY[actor.attnum]
                    OR reference.confrelid <> 'public.system_users'::regclass OR reference.confkey <> ARRAY[users_id]
                    OR reference.confdeltype <> 'n' OR reference.confmatchtype <> 's' OR reference.condeferrable THEN
                    findings := array_append(findings, format('%s.%s: incompatible foreign key %s: %s', item.table_name, actor.column_name, reference.conname, reference.definition));
                END IF;
            END LOOP;
            IF reference_count = 0 AND EXISTS (SELECT 1 FROM pg_catalog.pg_constraint WHERE conrelid = target
                AND conname = public.app_row_actor_object_name('fk', item.table_name, actor.column_name)) THEN
                findings := array_append(findings, format('%s.%s: same-name constraint has another definition', item.table_name, actor.column_name));
            END IF;
            IF actor.column_name = owner_column AND actor.attnum IS NOT NULL THEN
                EXECUTE format('SELECT EXISTS (SELECT 1 FROM %s WHERE %I IS NOT NULL)', target, owner_column) INTO owner_used;
                IF (owner_column <> 'owner_id' AND item.table_name <> 'app_service_catalog') OR (owner_column = 'owner_id' AND owner_used) THEN
                    IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_constraint WHERE conrelid = target AND contype = 'f'
                                    AND conkey = ARRAY[actor.attnum] AND confrelid = 'public.system_users'::regclass
                                    AND confkey = ARRAY[users_id] AND convalidated) THEN
                        findings := array_append(findings, format('%s.%s: owner has no validated single-column foreign key to system_users(id)', item.table_name, owner_column));
                    END IF;
                END IF;
            END IF;
        END LOOP;
        -- Decision B never fills an owner column already in use, even its NULLs.
        IF owner_column = 'owner_id' AND owner_used AND btrim(item.row_policy_owner_column) = 'created_by'
           AND EXISTS (SELECT 1 FROM pg_catalog.pg_attribute WHERE attrelid = target AND attname = 'created_by' AND NOT attisdropped) THEN
            EXECUTE format('SELECT count(*) FILTER (WHERE owner_id IS NOT NULL AND owner_id::text IS DISTINCT FROM created_by::text), '
                           'count(*) FILTER (WHERE owner_id IS NULL AND created_by IS NOT NULL) FROM %s', target)
               INTO different_count, empty_count;
            IF different_count + empty_count > 0 THEN
                findings := array_append(findings, format('%s: creator/owner conflict: different=%s, empty_owner=%s', item.table_name, different_count, empty_count));
            END IF;
        END IF;
        IF EXISTS (SELECT 1 FROM pg_catalog.pg_trigger WHERE tgrelid = target
                    AND tgname = public.app_row_actor_object_name('protect', item.table_name, 'creator')
                    AND (tgfoid <> 'public.protect_row_creator()'::regprocedure OR tgenabled NOT IN ('O', 'A'))) THEN
            findings := array_append(findings, format('%s: existing creator guard has another function or does not fire on ordinary writes', item.table_name));
        END IF;
        decisions := decisions || jsonb_build_object('table_uid', item.table_uid, 'table_name', item.table_name,
                                                     'owner_column', owner_column, 'owner_used', owner_used);
    END LOOP;
    IF cardinality(findings) > 0 THEN
        RAISE EXCEPTION USING ERRCODE = 'check_violation',
            MESSAGE = 'wl58_row_actor_columns preflight refused: ' || array_to_string(findings, E'\n');
    END IF;

    -- 0. Adopt automatic registration if present. Dataset rights are limited to the
    -- admins group; row security remains the independent database-level read boundary.
    INSERT INTO public.system_db_tables (table_name, schema_name, folder_id, is_removable, creation_spec)
    SELECT 'system_data_repair_records', 'public', folder, FALSE, 'WL58 immutable repair history'
     WHERE NOT EXISTS (SELECT 1 FROM public.system_db_tables WHERE table_name = 'system_data_repair_records' AND coalesce(schema_name, 'public') = 'public');
    SELECT table_uid INTO repair_uid FROM public.system_db_tables
     WHERE table_name = 'system_data_repair_records' AND coalesce(schema_name, 'public') = 'public';
    UPDATE public.system_db_tables SET folder_id = folder, is_removable = FALSE
     WHERE table_uid = repair_uid AND (folder_id IS DISTINCT FROM folder OR is_removable IS DISTINCT FROM FALSE);
    INSERT INTO public.system_column_details (table_uid, column_name, data_type, co_number, lang_key, insertable, editable_in_ui, creation_spec)
    SELECT repair_uid, attname, format_type(atttypid, atttypmod), attnum, attname, FALSE, FALSE, 'WL58 immutable repair history'
      FROM pg_catalog.pg_attribute AS attribute WHERE attrelid = 'public.system_data_repair_records'::regclass AND attnum > 0 AND NOT attisdropped
       AND NOT EXISTS (SELECT 1 FROM public.system_column_details WHERE table_uid = repair_uid AND column_name = attribute.attname);
    UPDATE public.system_column_details SET insertable = FALSE, editable_in_ui = FALSE
     WHERE table_uid = repair_uid AND (insertable IS DISTINCT FROM FALSE OR editable_in_ui IS DISTINCT FROM FALSE);
    DELETE FROM public.system_group_table_func_rights WHERE target_table_uid = repair_uid AND user_group_id <> admins;
    INSERT INTO public.system_group_table_func_rights (user_group_id, function_id, target_schema_name, target_table_uid, creation_spec)
    SELECT admins, functions.id, 'public', repair_uid, 'WL58 repair history: administrators only'
      FROM public.system_functions AS functions
     WHERE functions.name IN ('dtt_1_row_read.GetResultsHandlerWrapper', 'dtt_1_row_read.GetRowCountHandlerWrapper',
                              'dtt_1_row_read.GetFilterOptionsHandler', 'dtt_3_table_read.GetTableViewHandlerWrapper',
                              'dtt_2_column_crud.GetTableColumnsHandler')
       AND NOT EXISTS (SELECT 1 FROM public.system_group_table_func_rights WHERE target_table_uid = repair_uid
                        AND user_group_id = admins AND function_id = functions.id);

    INSERT INTO public.system_data_repair_records (migration, table_name, action, detail)
    SELECT migration_id, 'system_data_repair_records', 'excluded', file_detail || jsonb_build_object('reason', 'R1: system table')
     WHERE NOT EXISTS (SELECT 1 FROM public.system_data_repair_records WHERE migration = migration_id
                        AND table_name = 'system_data_repair_records' AND action = 'excluded');

    FOR item IN SELECT * FROM jsonb_to_recordset(decisions)
        AS chosen(table_uid integer, table_name text, reason text, owner_column text, owner_used boolean)
    LOOP
        IF item.reason IS NOT NULL THEN
            INSERT INTO public.system_data_repair_records (migration, table_name, action, detail)
            SELECT migration_id, item.table_name, 'excluded', file_detail || jsonb_build_object('reason', item.reason)
             WHERE NOT EXISTS (SELECT 1 FROM public.system_data_repair_records WHERE migration = migration_id AND table_name = item.table_name AND action = 'excluded');
            CONTINUE;
        END IF;
        target := format('public.%I', item.table_name)::regclass;
        started := clock_timestamp();
        filled := 0;
        cleared := 0;
        -- 1-2. Completion only skips one-time work; the common functions still ensure.
        SELECT EXISTS (SELECT 1 FROM public.system_data_repair_records WHERE migration = migration_id
                        AND table_name = item.table_name AND action = 'table_completed') INTO table_done;
        changes := public.app_ensure_row_actor_columns(target, item.owner_column);
        IF NOT table_done THEN
            -- 3-5. No audit/timestamp/history trigger observes these repairs. Each
            -- invalid creator (and each dangling pilot owner) is recorded by row id.
            saved := public.app_suspend_row_triggers(target);
            IF item.table_name = ANY(fill_sources) AND EXISTS (SELECT 1 FROM pg_catalog.pg_attribute
                WHERE attrelid = target AND attname = 'user_id' AND NOT attisdropped) THEN
                EXECUTE format('UPDATE %s AS row SET created_by = row.user_id WHERE row.created_by IS NULL AND row.user_id > 1 '
                               'AND EXISTS (SELECT 1 FROM public.system_users WHERE id = row.user_id)', target);
                GET DIAGNOSTICS affected = ROW_COUNT;
                filled := filled + affected;
                changes := changes || jsonb_build_object('action', 'backfilled', 'column', 'created_by', 'count', affected);
            END IF;
            FOR actor IN SELECT 'created_by' AS column_name UNION ALL SELECT 'user_id' WHERE item.table_name = 'app_service_catalog' LOOP
                clear_condition := format('row.%I IS NOT NULL AND (NOT EXISTS (SELECT 1 FROM public.system_users WHERE id = row.%I)',
                                          actor.column_name, actor.column_name);
                IF actor.column_name = 'created_by' THEN
                    clear_condition := clear_condition || format(' OR row.%I <= 1', actor.column_name);
                END IF;
                clear_condition := clear_condition || ')';
                EXECUTE format('INSERT INTO public.system_data_repair_records (migration, table_name, row_id, column_name, old_value, action, detail) '
                    'SELECT $1, $2, row.id::text, $3, row.%1$I::text, CASE WHEN $3 = ''user_id'' THEN ''value_cleared_dangling'' WHEN row.%1$I = 1 THEN ''value_cleared_guest'' '
                    'WHEN row.%1$I = 0 THEN ''value_cleared_zero'' WHEN row.%1$I < 0 THEN ''value_cleared_negative'' ELSE ''value_cleared_dangling'' END, $4 '
                    'FROM %2$s AS row WHERE %3$s', actor.column_name, target, clear_condition)
                    USING migration_id, item.table_name, actor.column_name, file_detail;
                GET DIAGNOSTICS affected = ROW_COUNT;
                cleared := cleared + affected;
                EXECUTE format('UPDATE %s AS row SET %I = NULL WHERE %s', target, actor.column_name, clear_condition);
            END LOOP;
            IF item.owner_column = 'owner_id' AND NOT item.owner_used THEN
                EXECUTE format('UPDATE %s SET owner_id = created_by WHERE owner_id IS NULL AND created_by IS NOT NULL', target);
                GET DIAGNOSTICS affected = ROW_COUNT;
                filled := filled + affected;
                changes := changes || jsonb_build_object('action', 'owner_filled_from_creator', 'column', 'owner_id', 'count', affected);
            ELSIF item.owner_column = 'owner_id' THEN
                changes := changes || jsonb_build_object('action', 'owner_column_adopted', 'column', 'owner_id');
            ELSE
                changes := changes || jsonb_build_object('action', 'kept_site_owner_setting', 'column', item.owner_column);
            END IF;
            -- Existing keys are adopted once; ensure reports additions/validations.
            FOR reference IN SELECT attribute.attname, key.conname FROM pg_catalog.pg_constraint AS key
                JOIN pg_catalog.pg_attribute AS attribute ON attribute.attrelid = target AND key.conkey = ARRAY[attribute.attnum]
                WHERE key.conrelid = target AND key.contype = 'f' AND attribute.attname IN ('created_by', item.owner_column)
            LOOP
                changes := changes || jsonb_build_object('action', 'fk_adopted', 'column', reference.attname, 'constraint', reference.conname);
            END LOOP;
        END IF;
        -- 6-12. Physical keys, indexes, defaults and guard precede metadata and marks.
        changes := changes || public.app_ensure_row_actor_constraints(target, item.owner_column);
        changes := changes || public.app_register_row_actor_columns(item.table_uid, item.owner_column);
        IF NOT table_done THEN
            -- 13. Keep the example's old column whenever a registry, relation, stamp,
            -- view/rule or incoming database dependency still names it. Never CASCADE.
            SELECT attnum INTO user_number FROM pg_catalog.pg_attribute
             WHERE attrelid = target AND attname = 'user_id' AND NOT attisdropped;
            IF item.table_name = ANY(examples) AND user_number IS NOT NULL THEN
                reason := NULL;
                IF item.owner_column = 'user_id' OR EXISTS (SELECT 1 FROM public.system_db_tables
                    WHERE table_uid = item.table_uid AND (row_policy_owner_column = 'user_id' OR fk_display_column = 'user_id')) THEN
                    reason := 'registry owner or foreign-key display column';
                ELSIF EXISTS (SELECT 1 FROM pg_catalog.pg_depend WHERE refclassid = 'pg_class'::regclass AND refobjid = target
                               AND refobjsubid = user_number AND deptype = 'n' AND classid <> 'pg_attrdef'::regclass) THEN
                    reason := 'database dependency (including view, rule or incoming foreign key)';
                ELSIF EXISTS (SELECT 1 FROM public.system_foreign_key_relations_1_m AS relation WHERE
                       (source_table_uid = item.table_uid AND (source_column_name = 'user_id' OR cached_name_col_in_src = 'user_id'))
                    OR (target_table_uid = item.table_uid AND (target_column_name = 'user_id' OR name_col_in_tgt = 'user_id'))
                    OR ((source_table_uid = item.table_uid OR target_table_uid = item.table_uid
                         OR coalesce(source_insert_specs::text, '') LIKE '%' || item.table_name || '%'
                         OR coalesce(target_insert_specs::text, '') LIKE '%' || item.table_name || '%')
                        AND (coalesce(source_insert_specs::text, '') ~ '"user_id"' OR coalesce(target_insert_specs::text, '') ~ '"user_id"')))
                    OR EXISTS (SELECT 1 FROM public.system_foreign_key_relations_m_m WHERE
                       (table_a_uid = item.table_uid AND table_a_column = 'user_id')
                    OR (table_b_uid = item.table_uid AND table_b_column = 'user_id')
                    OR (bridging_table_uid = item.table_uid AND 'user_id' IN (bridging_col_a, bridging_col_b))) THEN
                    reason := 'relation or insertion specification';
                END IF;
                IF reason IS NULL THEN
                    DELETE FROM public.system_column_details WHERE table_uid = item.table_uid AND column_name = 'user_id';
                    EXECUTE format('ALTER TABLE %s DROP COLUMN user_id', target);
                    changes := changes || jsonb_build_object('action', 'example_user_column_dropped', 'column', 'user_id');
                ELSE
                    changes := changes || jsonb_build_object('action', 'example_user_column_kept', 'column', 'user_id', 'reason', reason);
                END IF;
            END IF;
            -- 14. The new creator trigger was not in saved; existing O/R/A/D states
            -- return exactly, including a previously disabled timestamp trigger.
            PERFORM public.app_restore_row_triggers(target, saved);
            changes := changes || jsonb_build_object('action', 'timing_ms', 'milliseconds', extract(epoch FROM clock_timestamp() - started) * 1000)
                               || jsonb_build_object('action', 'table_completed');
        END IF;
        FOR change IN SELECT value FROM jsonb_array_elements(changes) LOOP
            INSERT INTO public.system_data_repair_records (migration, table_name, column_name, old_value, new_value, action, detail)
            VALUES (migration_id, item.table_name, change->>'column', change->>'old_value', change->>'new_value', change->>'action', file_detail || change);
        END LOOP;
        total_tables := total_tables + 1;
        total_filled := total_filled + filled;
        total_cleared := total_cleared + cleared;
        RAISE NOTICE 'wl58_row_actor_columns: %, filled %, cleared %, already completed %', item.table_name, filled, cleared, table_done;
    END LOOP;
    -- 15. The current checker is 000002 on upgrade, and 000006 in the package.
    -- The later schema-only migration strengthens trigger-definition verification.
    SELECT array_agg(finding) INTO findings FROM public.app_check_row_actor_marks() AS finding;
    IF cardinality(findings) > 0 THEN
        RAISE EXCEPTION USING ERRCODE = 'check_violation', MESSAGE = 'wl58_row_actor_columns final check refused: ' || array_to_string(findings, E'\n');
    END IF;
    INSERT INTO public.system_data_repair_records (migration, action, detail)
    SELECT migration_id, 'completed', file_detail WHERE NOT EXISTS (
        SELECT 1 FROM public.system_data_repair_records WHERE migration = migration_id AND action = 'completed');
    RAISE NOTICE 'wl58_row_actor_columns: % tables, % filled values, % cleared values', total_tables, total_filled, total_cleared;
END $row_actors$;

-- Drain article events before the next data migration without changing other constraints.
DO $article_bundle_seed_boundary$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_catalog.pg_constraint
               WHERE conrelid = 'public.system_db_tables'::regclass
                 AND conname = 'article_bundle_invariant') THEN
        SET CONSTRAINTS public.article_bundle_invariant IMMEDIATE;
        SET CONSTRAINTS public.article_bundle_invariant DEFERRED;
    END IF;
END $article_bundle_seed_boundary$;
-- 20261005000023_register_system_favorites.sql
-- Registers favorites as a protected system dataset after folders and metadata exist.
-- Connects upgrades and fresh installations with the same registry and column definitions.
-- Exists so favorites cannot be dropped or changed through generic dataset tools.
-- VERSION_DB: 9.10.0
-- VERSION_DB_OWNER: 20261005000099_record_database_release_9_10_0.sql
-- COMPLETION_MARKER: system_favorites_registry

DO $favorites_registry$
DECLARE
    system_folder integer;
    registered_uid integer;
BEGIN
    SELECT id INTO system_folder FROM public.system_table_folders
     WHERE folder_name = 'system' ORDER BY id LIMIT 1;
    IF system_folder IS NULL THEN
        RAISE EXCEPTION 'system_favorites registration requires the system folder';
    END IF;
    INSERT INTO public.system_db_tables
        (table_name, schema_name, folder_id, is_removable, description, cached_oid,
         fk_display_column, filterbar_visible_by_default, display_name, sql_dump_policy)
    SELECT 'system_favorites', 'public', system_folder, FALSE, 'Account-owned typed favorites',
           'public.system_favorites'::regclass::oid::integer, 'target_key', FALSE, 'Favorites', 'all'
     WHERE NOT EXISTS (SELECT 1 FROM public.system_db_tables
        WHERE table_name = 'system_favorites' AND coalesce(NULLIF(schema_name, ''), 'public') = 'public');
    SELECT table_uid INTO STRICT registered_uid FROM public.system_db_tables
     WHERE table_name = 'system_favorites' AND coalesce(NULLIF(schema_name, ''), 'public') = 'public';
    UPDATE public.system_db_tables
       SET folder_id = system_folder, is_removable = FALSE,
           cached_oid = 'public.system_favorites'::regclass::oid::integer
     WHERE table_uid = registered_uid
       AND (folder_id IS DISTINCT FROM system_folder OR is_removable IS DISTINCT FROM FALSE
            OR cached_oid IS DISTINCT FROM 'public.system_favorites'::regclass::oid::integer);
    INSERT INTO public.system_column_details
        (table_uid, column_name, data_type, co_number, lang_key, insertable, editable_in_ui)
    SELECT registered_uid, columns.column_name, columns.data_type, columns.ordinal_position,
           columns.column_name, FALSE, FALSE
      FROM information_schema.columns AS columns
     WHERE columns.table_schema = 'public' AND columns.table_name = 'system_favorites'
       AND NOT EXISTS (SELECT 1 FROM public.system_column_details AS existing
            WHERE existing.table_uid = registered_uid AND existing.column_name = columns.column_name)
     ORDER BY columns.ordinal_position;
    UPDATE public.system_column_details SET insertable = FALSE, editable_in_ui = FALSE
     WHERE table_uid = registered_uid AND (insertable IS DISTINCT FROM FALSE OR editable_in_ui IS DISTINCT FROM FALSE);
    INSERT INTO public.system_data_repair_records (migration, action, detail)
    SELECT 'system_favorites_registry', 'completed',
           jsonb_build_object('file', '20261005000023_register_system_favorites.sql')
     WHERE NOT EXISTS (SELECT 1 FROM public.system_data_repair_records
        WHERE migration = 'system_favorites_registry' AND action = 'completed');
END
$favorites_registry$;

-- Drain article events before the next data migration without changing other constraints.
DO $article_bundle_seed_boundary$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_catalog.pg_constraint
               WHERE conrelid = 'public.system_db_tables'::regclass
                 AND conname = 'article_bundle_invariant') THEN
        SET CONSTRAINTS public.article_bundle_invariant IMMEDIATE;
        SET CONSTRAINTS public.article_bundle_invariant DEFERRED;
    END IF;
END $article_bundle_seed_boundary$;
-- 20261005000034_register_system_front_page_blocks.sql
-- Registers front page blocks as a protected system dataset after folders and metadata exist.
-- Connects upgrades and fresh installations with the same registry and column definitions.
-- Exists so front page blocks cannot be dropped or changed through generic dataset tools.
-- VERSION_DB: 9.10.0
-- VERSION_DB_OWNER: 20261005000099_record_database_release_9_10_0.sql
-- COMPLETION_MARKER: system_front_page_blocks_registry

DO $front_page_registry$
DECLARE
    system_folder integer;
    registered_uid integer;
BEGIN
    SELECT id INTO system_folder FROM public.system_table_folders
     WHERE folder_name = 'system' ORDER BY id LIMIT 1;
    IF system_folder IS NULL THEN
        RAISE EXCEPTION 'system_front_page_blocks registration requires the system folder';
    END IF;
    INSERT INTO public.system_db_tables
        (table_name, schema_name, folder_id, is_removable, description, cached_oid,
         fk_display_column, filterbar_visible_by_default, display_name, sql_dump_policy)
    SELECT 'system_front_page_blocks', 'public', system_folder, FALSE, 'Common and account-specific front page blocks',
           'public.system_front_page_blocks'::regclass::oid::integer, 'table_uid', FALSE, 'Home blocks', 'all'
     WHERE NOT EXISTS (SELECT 1 FROM public.system_db_tables
        WHERE table_name = 'system_front_page_blocks' AND coalesce(NULLIF(schema_name, ''), 'public') = 'public');
    SELECT table_uid INTO STRICT registered_uid FROM public.system_db_tables
     WHERE table_name = 'system_front_page_blocks' AND coalesce(NULLIF(schema_name, ''), 'public') = 'public';
    UPDATE public.system_db_tables
       SET folder_id = system_folder, is_removable = FALSE,
           cached_oid = 'public.system_front_page_blocks'::regclass::oid::integer
     WHERE table_uid = registered_uid
       AND (folder_id IS DISTINCT FROM system_folder OR is_removable IS DISTINCT FROM FALSE
            OR cached_oid IS DISTINCT FROM 'public.system_front_page_blocks'::regclass::oid::integer);
    INSERT INTO public.system_column_details
        (table_uid, column_name, data_type, co_number, lang_key, insertable, editable_in_ui)
    SELECT registered_uid, columns.column_name, columns.data_type, columns.ordinal_position,
           columns.column_name, FALSE, FALSE
      FROM information_schema.columns AS columns
     WHERE columns.table_schema = 'public' AND columns.table_name = 'system_front_page_blocks'
       AND NOT EXISTS (SELECT 1 FROM public.system_column_details AS existing
            WHERE existing.table_uid = registered_uid AND existing.column_name = columns.column_name)
     ORDER BY columns.ordinal_position;
    UPDATE public.system_column_details SET insertable = FALSE, editable_in_ui = FALSE
     WHERE table_uid = registered_uid AND (insertable IS DISTINCT FROM FALSE OR editable_in_ui IS DISTINCT FROM FALSE);
    INSERT INTO public.system_data_repair_records (migration, action, detail)
    SELECT 'system_front_page_blocks_registry', 'completed',
           jsonb_build_object('file', '20261005000034_register_system_front_page_blocks.sql')
     WHERE NOT EXISTS (SELECT 1 FROM public.system_data_repair_records
        WHERE migration = 'system_front_page_blocks_registry' AND action = 'completed');
END
$front_page_registry$;

-- Drain article events before the next data migration without changing other constraints.
DO $article_bundle_seed_boundary$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_catalog.pg_constraint
               WHERE conrelid = 'public.system_db_tables'::regclass
                 AND conname = 'article_bundle_invariant') THEN
        SET CONSTRAINTS public.article_bundle_invariant IMMEDIATE;
        SET CONSTRAINTS public.article_bundle_invariant DEFERRED;
    END IF;
END $article_bundle_seed_boundary$;
-- 20261005000037_register_row_group_classifications.sql
-- Registers classification headings as a protected system dataset after folders and metadata exist.
-- Connects upgrades and fresh installations with the same registry and column definitions.
-- Exists so headings cannot be dropped or changed through generic dataset tools.
-- VERSION_DB: 9.10.0
-- VERSION_DB_OWNER: 20261005000099_record_database_release_9_10_0.sql
-- COMPLETION_MARKER: wl103_row_group_classifications_registry

DO $classifications_registry$
DECLARE
    system_folder integer;
    registered_uid integer;
BEGIN
    SELECT id INTO system_folder FROM public.system_table_folders
     WHERE folder_name = 'system' ORDER BY id LIMIT 1;
    IF system_folder IS NULL THEN
        RAISE EXCEPTION 'system_row_group_classifications registration requires the system folder';
    END IF;
    INSERT INTO public.system_db_tables
        (table_name, schema_name, folder_id, is_removable, description, cached_oid,
         fk_display_column, filterbar_visible_by_default, display_name, sql_dump_policy)
    SELECT 'system_row_group_classifications', 'public', system_folder, FALSE, 'Multilingual row-group classification headings',
           'public.system_row_group_classifications'::regclass::oid::integer, 'slug', FALSE, 'Classifications', 'all'
     WHERE NOT EXISTS (SELECT 1 FROM public.system_db_tables
        WHERE table_name = 'system_row_group_classifications' AND coalesce(NULLIF(schema_name, ''), 'public') = 'public');
    SELECT table_uid INTO STRICT registered_uid FROM public.system_db_tables
     WHERE table_name = 'system_row_group_classifications' AND coalesce(NULLIF(schema_name, ''), 'public') = 'public';
    UPDATE public.system_db_tables
       SET folder_id = system_folder, is_removable = FALSE,
           cached_oid = 'public.system_row_group_classifications'::regclass::oid::integer
     WHERE table_uid = registered_uid
       AND (folder_id IS DISTINCT FROM system_folder OR is_removable IS DISTINCT FROM FALSE
            OR cached_oid IS DISTINCT FROM 'public.system_row_group_classifications'::regclass::oid::integer);
    INSERT INTO public.system_column_details
        (table_uid, column_name, data_type, co_number, lang_key, insertable, editable_in_ui)
    SELECT registered_uid, columns.column_name, columns.data_type, columns.ordinal_position,
           columns.column_name, FALSE, FALSE
      FROM information_schema.columns AS columns
     WHERE columns.table_schema = 'public' AND columns.table_name = 'system_row_group_classifications'
       AND NOT EXISTS (SELECT 1 FROM public.system_column_details AS existing
            WHERE existing.table_uid = registered_uid AND existing.column_name = columns.column_name)
     ORDER BY columns.ordinal_position;
    UPDATE public.system_column_details SET insertable = FALSE, editable_in_ui = FALSE
     WHERE table_uid = registered_uid AND (insertable IS DISTINCT FROM FALSE OR editable_in_ui IS DISTINCT FROM FALSE);
    INSERT INTO public.system_column_details
        (table_uid, column_name, data_type, co_number, lang_key, insertable, editable_in_ui)
    SELECT tables.table_uid, 'classification_id', columns.data_type, columns.ordinal_position,
           'system_row_group_classifications', FALSE, FALSE
      FROM public.system_db_tables AS tables
      JOIN information_schema.columns AS columns ON columns.table_schema = 'public'
       AND columns.table_name = 'system_row_groups' AND columns.column_name = 'classification_id'
     WHERE tables.table_name = 'system_row_groups'
       AND coalesce(NULLIF(tables.schema_name, ''), 'public') = 'public'
       AND NOT EXISTS (SELECT 1 FROM public.system_column_details AS existing
            WHERE existing.table_uid = tables.table_uid AND existing.column_name = 'classification_id');
    -- A fresh bootstrap may already have described this additive physical column.
    -- Give that row the same protected metadata as the upgrade inserts above.
    UPDATE public.system_column_details AS columns
       SET lang_key = 'system_row_group_classifications', insertable = FALSE, editable_in_ui = FALSE
      FROM public.system_db_tables AS tables
     WHERE columns.table_uid = tables.table_uid AND columns.column_name = 'classification_id'
       AND tables.table_name = 'system_row_groups'
       AND coalesce(NULLIF(tables.schema_name, ''), 'public') = 'public'
       AND (columns.lang_key IS DISTINCT FROM 'system_row_group_classifications'
            OR columns.insertable IS DISTINCT FROM FALSE OR columns.editable_in_ui IS DISTINCT FROM FALSE);
    INSERT INTO public.system_data_repair_records (migration, action, detail)
    SELECT 'wl103_row_group_classifications_registry', 'completed',
           jsonb_build_object('file', '20261005000037_register_row_group_classifications.sql')
     WHERE NOT EXISTS (SELECT 1 FROM public.system_data_repair_records
        WHERE migration = 'wl103_row_group_classifications_registry' AND action = 'completed');
END
$classifications_registry$;

-- Drain article events before the next data migration without changing other constraints.
DO $article_bundle_seed_boundary$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_catalog.pg_constraint
               WHERE conrelid = 'public.system_db_tables'::regclass
                 AND conname = 'article_bundle_invariant') THEN
        SET CONSTRAINTS public.article_bundle_invariant IMMEDIATE;
        SET CONSTRAINTS public.article_bundle_invariant DEFERRED;
    END IF;
END $article_bundle_seed_boundary$;
-- 20261005000050_require_registry_reference_key.sql
-- Requires the dataset registry's integer reference key and protects it in the UI.
-- Bridges stored dataset references with the registry's own column metadata.
-- Exists because a registry row number is not a dataset reference. The precheck
-- refuses missing keys before changing schema or metadata, including on a rerun.
-- VERSION_DB: 9.10.0
-- VERSION_DB_OWNER: 20261005000099_record_database_release_9_10_0.sql
-- COMPLETION_MARKER: wl144_registry_reference_key
-- FINAL_CHECK: public.app_check_registry_reference_key()

DO $registry_key_precheck$
DECLARE
    missing_rows text;
BEGIN
    PERFORM set_config('lock_timeout', '5s', true);
    -- Held until the migration runner's transaction ends, across all later DDL.
    LOCK TABLE public.system_db_tables IN ACCESS EXCLUSIVE MODE;
    SELECT string_agg(id::text, ', ' ORDER BY id) INTO missing_rows
      FROM public.system_db_tables WHERE table_uid IS NULL;
    IF missing_rows IS NOT NULL THEN
        RAISE EXCEPTION 'registry reference-key precheck refused: system_db_tables rows % have no table_uid; repair the registry before upgrading', missing_rows;
    END IF;
END $registry_key_precheck$;

CREATE OR REPLACE FUNCTION public.app_check_registry_reference_key()
RETURNS SETOF text
LANGUAGE sql STABLE
SET search_path = pg_catalog, public
AS $check$
    SELECT 'system_db_tables.table_uid must be NOT NULL'
     WHERE NOT EXISTS (SELECT 1 FROM pg_catalog.pg_attribute
                        WHERE attrelid = 'public.system_db_tables'::regclass
                          AND attname = 'table_uid' AND attnotnull AND NOT attisdropped)
    UNION ALL
    SELECT 'system_db_tables contains a missing table_uid'
     WHERE EXISTS (SELECT 1 FROM public.system_db_tables WHERE table_uid IS NULL)
    UNION ALL
    -- A fresh installation has no metadata row for this column, and the generic
    -- row editor refuses a column without one, so only an editable row is a finding.
    SELECT 'the registry reference key must not be editable in the UI'
     WHERE EXISTS (
         SELECT 1 FROM public.system_column_details AS column_detail
         JOIN public.system_db_tables AS registry ON registry.table_uid = column_detail.table_uid
          WHERE registry.table_name = 'system_db_tables'
            AND coalesce(nullif(registry.schema_name, ''), 'public') = 'public'
            AND column_detail.column_name = 'table_uid'
            AND column_detail.editable_in_ui IS DISTINCT FROM false
     );
$check$;

DO $registry_key$
DECLARE
    findings text;
BEGIN
    ALTER TABLE public.system_db_tables ALTER COLUMN table_uid SET NOT NULL;
    UPDATE public.system_column_details AS column_detail SET editable_in_ui = false
      FROM public.system_db_tables AS registry
     WHERE column_detail.table_uid = registry.table_uid
       AND registry.table_name = 'system_db_tables'
       AND coalesce(nullif(registry.schema_name, ''), 'public') = 'public'
       AND column_detail.column_name = 'table_uid'
       AND column_detail.editable_in_ui IS DISTINCT FROM false;

    SELECT string_agg(finding, '; ') INTO findings
      FROM public.app_check_registry_reference_key() AS finding;
    IF findings IS NOT NULL THEN
        RAISE EXCEPTION 'registry reference-key final check refused: %', findings;
    END IF;
    INSERT INTO public.system_data_repair_records (migration, action, detail)
    SELECT 'wl144_registry_reference_key', 'completed',
           '{"file":"20261005000050_require_registry_reference_key.sql"}'::jsonb
     WHERE NOT EXISTS (SELECT 1 FROM public.system_data_repair_records
                        WHERE migration = 'wl144_registry_reference_key' AND action = 'completed');
END $registry_key$;

-- Drain article events before the next data migration without changing other constraints.
DO $article_bundle_seed_boundary$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_catalog.pg_constraint
               WHERE conrelid = 'public.system_db_tables'::regclass
                 AND conname = 'article_bundle_invariant') THEN
        SET CONSTRAINTS public.article_bundle_invariant IMMEDIATE;
        SET CONSTRAINTS public.article_bundle_invariant DEFERRED;
    END IF;
END $article_bundle_seed_boundary$;
-- 20261005000080_add_dataset_media_hidden.sql
-- Adds independent visibility to stored dataset cover and background images (WL153).
-- Connects the media registry and header editor with upgrade and bootstrap metadata.
-- Keeps files and links intact; the browser suppresses hidden images at display time.
-- VERSION_DB: 9.10.0
-- VERSION_DB_OWNER: 20261005000099_record_database_release_9_10_0.sql
-- COMPLETION_MARKER: dataset_media_hidden

ALTER TABLE public.system_dataset_media
    ADD COLUMN IF NOT EXISTS hidden BOOLEAN NOT NULL DEFAULT FALSE;
COMMENT ON COLUMN public.system_dataset_media.hidden IS
    'Suppresses presentation loading without removing the stored image or its link. Admin previews remain visible.';

-- Run after the registry exists, including in the fresh-install bootstrap seed.
DO $media_hidden_metadata$
DECLARE
    registered_table_uid INTEGER;
BEGIN
    SELECT table_uid INTO STRICT registered_table_uid
    FROM public.system_db_tables
    WHERE table_name = 'system_dataset_media'
      AND COALESCE(NULLIF(schema_name, ''), 'public') = 'public';

    INSERT INTO public.system_column_details (
        table_uid, column_name, data_type, co_number, editable_in_ui, created, updated
    )
    SELECT registered_table_uid, columns.column_name, columns.data_type,
           columns.ordinal_position, FALSE, now(), now()
    FROM information_schema.columns AS columns
    WHERE columns.table_schema = 'public'
      AND columns.table_name = 'system_dataset_media'
      AND columns.column_name = 'hidden'
      AND NOT EXISTS (
          SELECT 1 FROM public.system_column_details AS existing
          WHERE existing.table_uid = registered_table_uid
            AND existing.column_name = columns.column_name
      );
    UPDATE public.system_column_details SET editable_in_ui = FALSE
    WHERE table_uid = registered_table_uid AND column_name = 'hidden'
      AND editable_in_ui IS DISTINCT FROM FALSE;
END
$media_hidden_metadata$;

-- Finnish and English only (owner K175). Preserve reviewed installation copy,
-- and mirror the served columns into the normalized translations as in the
-- dataset header language-key seed of 20260922000007.
WITH authored_keys(lang_key, fi, en, creation_spec) AS (
    VALUES
        ('dataset_header_config_hide_cover_image', 'Piilota kansikuva', 'Hide cover image',
         'Dataset header settings: hide the cover without deleting its file or link.'),
        ('dataset_header_config_hide_background_image', 'Piilota taustakuva', 'Hide background image',
         'Dataset header settings: hide the content background without deleting its file or link.'),
        ('dataset_header_config_image_hidden', 'Piilotettu', 'Hidden',
         'Dataset header settings: badge on the preview of an image hidden from dataset pages.')
), written_keys AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, creation_spec)
    SELECT lang_key, fi, en, creation_spec FROM authored_keys
    ON CONFLICT (lang_key) DO UPDATE
    SET fi = CASE WHEN NULLIF(btrim(existing.fi), '') IS NULL THEN EXCLUDED.fi ELSE existing.fi END,
        en = CASE WHEN NULLIF(btrim(existing.en), '') IS NULL THEN EXCLUDED.en ELSE existing.en END,
        creation_spec = CASE WHEN NULLIF(btrim(existing.creation_spec), '') IS NULL
                             THEN EXCLUDED.creation_spec ELSE existing.creation_spec END,
        updated = now()
    WHERE NULLIF(btrim(existing.fi), '') IS NULL OR NULLIF(btrim(existing.en), '') IS NULL
       OR NULLIF(btrim(existing.creation_spec), '') IS NULL
    RETURNING existing.id, existing.lang_key, existing.fi, existing.en
), served_keys AS (
    SELECT id, fi, en FROM written_keys
    UNION ALL
    SELECT keys.id, keys.fi, keys.en FROM public.system_lang_keys AS keys
    JOIN authored_keys USING (lang_key)
    WHERE keys.lang_key NOT IN (SELECT lang_key FROM written_keys)
)
INSERT INTO public.system_lang_key_translations (
    lang_key_id, language_code, translation, source_kind, review_status
)
SELECT served.id, copy.language_code, copy.translation, 'manual', 'approved'
FROM served_keys AS served
CROSS JOIN LATERAL (VALUES ('fi', served.fi), ('en', served.en)) AS copy(language_code, translation)
JOIN public.system_languages AS languages ON languages.language_code = copy.language_code
WHERE NULLIF(btrim(copy.translation), '') IS NOT NULL
ON CONFLICT (lang_key_id, language_code) DO NOTHING;

INSERT INTO public.system_data_repair_records (migration, action, detail)
SELECT 'dataset_media_hidden', 'completed',
       jsonb_build_object('file', '20261005000080_add_dataset_media_hidden.sql')
WHERE NOT EXISTS (SELECT 1 FROM public.system_data_repair_records
    WHERE migration = 'dataset_media_hidden' AND action = 'completed');

-- Drain article events before the next data migration without changing other constraints.
DO $article_bundle_seed_boundary$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_catalog.pg_constraint
               WHERE conrelid = 'public.system_db_tables'::regclass
                 AND conname = 'article_bundle_invariant') THEN
        SET CONSTRAINTS public.article_bundle_invariant IMMEDIATE;
        SET CONSTRAINTS public.article_bundle_invariant DEFERRED;
    END IF;
END $article_bundle_seed_boundary$;
-- 20261009000051_register_application_update_capability.sql
-- Registers the explicit-only update capability and the guarded administrator APIs.
-- Connects existing group permission editing to durable admission and decisions.
-- Never grants the sensitive capability, including to the initial administrator.
-- VERSION_DB: 9.11.0
-- VERSION_DB_OWNER: 20261009000099_record_database_release_9_11_0.sql
-- COMPLETION_MARKER: wl157_application_update_capability
-- FINAL_CHECK: public.app_check_application_update_capability()

INSERT INTO public.system_functions (name,"package",disabled,specific_table_related,url_route_endpoint,ui_only,rate_limit_amount,rate_limit_minutes,creation_spec)
VALUES ('capability.application_update','capability',FALSE,FALSE,'/capabilities/application-update',TRUE,5,5,
        'Explicit application-update right: excluded from every automatic grant and protected against self-granting.')
ON CONFLICT(name) DO NOTHING;

WITH desired(name,endpoint,amount) AS (VALUES
    ('application_updates.StatusHandler','/api/admin/application-update',60),
    ('application_updates.RequestHandler','/api/admin/application-update/requests',10),
    ('application_updates.JobHandler','/api/admin/application-update/jobs/{id}',60),
    ('application_updates.DecisionHandler','/api/admin/application-update/jobs/{id}/decisions',10),
    ('application_updates.ReauthenticationHandler','/api/admin/application-update/reauthentication',10)
)
INSERT INTO public.system_functions(name,"package",disabled,specific_table_related,url_route_endpoint,ui_only,rate_limit_amount,rate_limit_minutes,creation_spec)
SELECT name,'application_updates',FALSE,FALSE,endpoint,FALSE,amount,5,'Administrator update admission; mutations additionally require the separate explicit capability.' FROM desired
ON CONFLICT(name) DO NOTHING;

-- Ordinary API visibility is shared with all administrators; mutation handlers
-- additionally check the capability in their locked transaction.
INSERT INTO public.system_group_table_func_rights(user_group_id,function_id,target_schema_name,target_table_uid)
SELECT g.id,f.id,'public',NULL FROM public.system_user_groups g CROSS JOIN public.system_functions f
WHERE g.name='admins' AND f.name IN ('application_updates.StatusHandler','application_updates.RequestHandler',
    'application_updates.JobHandler','application_updates.DecisionHandler','application_updates.ReauthenticationHandler')
AND NOT EXISTS (SELECT 1 FROM public.system_group_table_func_rights r WHERE r.user_group_id=g.id AND r.function_id=f.id AND r.target_table_uid IS NULL AND r.target_schema_name='public');

CREATE OR REPLACE FUNCTION public.app_check_application_update_capability()
RETURNS SETOF text LANGUAGE sql STABLE SET search_path=pg_catalog,public AS $check$
    SELECT 'application-update capability identity or scope is invalid'
    WHERE (SELECT count(*) FROM public.system_functions WHERE name='capability.application_update'
        AND url_route_endpoint='/capabilities/application-update' AND ui_only IS TRUE
        AND disabled IS FALSE AND specific_table_related IS FALSE) <> 1;
$check$;
DO $acceptance$
DECLARE findings text;
BEGIN
    SELECT string_agg(finding,'; ') INTO findings FROM public.app_check_application_update_capability() AS finding;
    IF findings IS NOT NULL THEN RAISE EXCEPTION 'application-update capability final check refused: %', findings; END IF;
    INSERT INTO public.system_data_repair_records(migration,action)
    SELECT 'wl157_application_update_capability','completed'
    WHERE NOT EXISTS (SELECT 1 FROM public.system_data_repair_records WHERE migration='wl157_application_update_capability' AND action='completed');
END $acceptance$;

-- Drain article events before the next data migration without changing other constraints.
DO $article_bundle_seed_boundary$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_catalog.pg_constraint
               WHERE conrelid = 'public.system_db_tables'::regclass
                 AND conname = 'article_bundle_invariant') THEN
        SET CONSTRAINTS public.article_bundle_invariant IMMEDIATE;
        SET CONSTRAINTS public.article_bundle_invariant DEFERRED;
    END IF;
END $article_bundle_seed_boundary$;
-- 20261009000061_backfill_dataset_appearance_three_places.sql
-- Activates owned tab appearance_values and sparse default overrides without shared cover writes.
-- Connects upgrades and fresh bootstrap with the reviewed version-two definition.
-- VERSION_DB: 9.11.0
-- VERSION_DB_OWNER: 20261009000099_record_database_release_9_11_0.sql
-- COMPLETION_MARKER: dataset_appearance_three_place_backfill
-- FINAL_CHECK: public.app_check_dataset_appearance_three_places()

-- Reproduces config.go:NormalizeStoredConfig, including absent/null fields,
-- legacy shared blur, label-layout normalization and whole-config fallback.
-- Preserve development-only auto in storage; production readers retain their
-- existing stacked projection without discarding a development installation's value.
CREATE OR REPLACE FUNCTION public.app_normalize_legacy_dataset_appearance(raw jsonb)
RETURNS jsonb LANGUAGE plpgsql IMMUTABLE SET search_path=pg_catalog,public AS $normal$
DECLARE defaults jsonb; appearance_values jsonb; item record; parts text[]; blur jsonb; theme text;
BEGIN
    SELECT jsonb_object_agg(key,value->'default') INTO defaults FROM jsonb_each(public.app_dataset_appearance_v2_rules());
    appearance_values := defaults;
    IF raw IS NULL OR jsonb_typeof(raw) <> 'object' THEN RETURN defaults; END IF;
    FOREACH theme IN ARRAY ARRAY['light','dark','shared'] LOOP
        IF raw ? theme AND jsonb_typeof(raw->theme) NOT IN ('null','object') THEN RETURN defaults; END IF;
    END LOOP;
    FOR item IN SELECT * FROM jsonb_each(defaults) LOOP
        parts := string_to_array(item.key,'.');
        -- The legacy typed Go integer decoder refuses decimal JSON, even 2.0.
        IF public.app_dataset_appearance_v2_rules()->item.key->>'type'='integer'
           AND raw #> parts IS NOT NULL AND raw #> parts <> 'null'
           AND (raw #> parts)::text !~ '^-?[0-9]+$' THEN RETURN defaults; END IF;
        appearance_values := jsonb_set(appearance_values,ARRAY[item.key],COALESCE(NULLIF(raw #> parts,'null'),item.value));
    END LOOP;
    blur := COALESCE(NULLIF(raw #> '{shared,image_blur}','null'),'1');
    IF jsonb_typeof(blur) <> 'number' OR blur::text::numeric NOT BETWEEN 0 AND 24 THEN RETURN defaults; END IF;
    FOREACH theme IN ARRAY ARRAY['light','dark'] LOOP
        IF NOT COALESCE(raw->theme ? 'image_blur',false) THEN appearance_values := jsonb_set(appearance_values,ARRAY[theme||'.image_blur'],blur); END IF;
    END LOOP;
    IF jsonb_typeof(appearance_values->'shared.label_value_layout') <> 'string' THEN RETURN defaults; END IF;
    IF NOT (appearance_values->'shared.label_value_layout') IN ('"stacked"','"inline"','"auto"') THEN
        appearance_values := jsonb_set(appearance_values,'{shared.label_value_layout}','"stacked"');
    END IF;
    FOR theme IN SELECT DISTINCT value->>'place' FROM jsonb_each(public.app_dataset_appearance_v2_rules()) LOOP
        IF NOT public.app_valid_dataset_appearance_v2((SELECT jsonb_object_agg(v.key,v.value) FROM jsonb_each(appearance_values) v
            JOIN jsonb_each(public.app_dataset_appearance_v2_rules()) r USING(key) WHERE r.value->>'place'=theme),theme,true) THEN RETURN defaults; END IF;
    END LOOP;
    RETURN appearance_values;
END $normal$;

DO $backfill$
DECLARE normalized jsonb; tab jsonb; site jsonb; defaults jsonb; findings text;
BEGIN
    PERFORM pg_advisory_xact_lock(hashtextextended('dataset_appearance_shared',0));
    LOCK TABLE public.system_db_tables IN SHARE ROW EXCLUSIVE MODE;
    LOCK TABLE public.system_dataset_appearance IN SHARE ROW EXCLUSIVE MODE;
    IF NOT EXISTS (SELECT 1 FROM public.system_data_repair_records WHERE migration='dataset_appearance_three_place_backfill' AND action='completed') THEN
        -- Only the two cut-over card leaves may exist in version-one overrides.
        IF EXISTS (SELECT 1 FROM public.system_dataset_appearance a, LATERAL jsonb_each(a.overrides) v
            WHERE a.schema_version=1 AND v.key NOT IN ('shared.card_style_variant','shared.card_detail_columns'))
           OR EXISTS (SELECT 1 FROM public.system_dataset_appearance WHERE schema_version=1
            AND NOT public.app_valid_dataset_appearance_v2(overrides,'site_default',false)) THEN
            RAISE EXCEPTION 'unexpected non-card or invalid legacy appearance overrides; preflight refused';
        END IF;
        SELECT public.app_normalize_legacy_dataset_appearance(json_value) INTO normalized FROM public.system_config WHERE key='dataset_cover_theme_config' FOR UPDATE;
        normalized := COALESCE(normalized,public.app_normalize_legacy_dataset_appearance(NULL));
        SELECT jsonb_object_agg(v.key,v.value) FILTER(WHERE r.value->>'place'='tab_only'),
               jsonb_object_agg(v.key,v.value) FILTER(WHERE r.value->>'place'='site_only'),
               jsonb_object_agg(v.key,v.value) FILTER(WHERE r.value->>'place'='site_default') INTO tab,site,defaults
            FROM jsonb_each(normalized) v JOIN jsonb_each(public.app_dataset_appearance_v2_rules()) r USING(key);
        CREATE TEMP TABLE wl160_appearance_before ON COMMIT DROP AS
            SELECT d.table_uid,COALESCE(a.revision,0) AS revision,COALESCE(a.schema_version,1) AS schema_version,
                CASE WHEN a.schema_version=2 THEN a.tab_values||site||defaults||a.overrides
                     ELSE normalized||COALESCE(a.overrides,'{}') END AS effective
            FROM public.system_db_tables d LEFT JOIN public.system_dataset_appearance a USING(table_uid);
        UPDATE public.system_dataset_appearance SET tab_values=tab,schema_version=2,revision=revision+1 WHERE schema_version=1;
        INSERT INTO public.system_dataset_appearance(table_uid,schema_version,tab_values,overrides,revision)
            SELECT d.table_uid,2,tab,'{}',1 FROM public.system_db_tables d
            WHERE NOT EXISTS (SELECT 1 FROM public.system_dataset_appearance a WHERE a.table_uid=d.table_uid);
        IF EXISTS (SELECT 1 FROM wl160_appearance_before b JOIN public.system_dataset_appearance a USING(table_uid)
            WHERE a.tab_values||site||defaults||a.overrides IS DISTINCT FROM b.effective
               OR a.revision <> b.revision + CASE WHEN b.schema_version=2 THEN 0 ELSE 1 END) THEN
            RAISE EXCEPTION 'effective appearance or one-time revision preservation failed';
        END IF;
        -- Remove the active cover only after every UID has its complete copy.
        UPDATE public.system_config SET json_value=jsonb_build_object('schema_version',2,'site_values',site,'defaults',defaults),updated=clock_timestamp()
            WHERE key='dataset_cover_theme_config';
        INSERT INTO public.system_config(key,json_value,creation_spec,updated)
            SELECT 'dataset_cover_theme_config',jsonb_build_object('schema_version',2,'site_values',site,'defaults',defaults),
                'Admin-managed site appearance_values and overridable appearance defaults.',clock_timestamp()
            WHERE NOT EXISTS (SELECT 1 FROM public.system_config WHERE key='dataset_cover_theme_config');
        ALTER TABLE public.system_dataset_appearance DROP CONSTRAINT ck_system_dataset_appearance_schema_version;
        ALTER TABLE public.system_dataset_appearance ADD CONSTRAINT ck_system_dataset_appearance_schema_version CHECK(schema_version=2);
    END IF;
END $backfill$;

CREATE OR REPLACE FUNCTION public.app_check_dataset_appearance_three_places()
RETURNS SETOF text LANGUAGE sql STABLE SET search_path=pg_catalog,public AS $check$
    SELECT 'dataset appearance does not cover every registry UID'
    WHERE EXISTS (SELECT 1 FROM public.system_db_tables d LEFT JOIN public.system_dataset_appearance a USING(table_uid) WHERE a.table_uid IS NULL)
    UNION ALL
    SELECT 'dataset appearance has incomplete tab appearance_values, invalid masks, forbidden overrides or revisions'
    WHERE EXISTS (SELECT 1 FROM public.system_dataset_appearance WHERE schema_version<>2 OR revision<1
        OR NOT public.app_valid_dataset_appearance_v2(tab_values,'tab_only',true)
        OR NOT public.app_valid_dataset_appearance_v2(overrides,'site_default',false))
    UNION ALL
    SELECT 'site storage must contain only seven site appearance_values and nine defaults'
    WHERE NOT EXISTS (SELECT 1 FROM public.system_config WHERE key='dataset_cover_theme_config'
        AND json_value->'schema_version'='2' AND (SELECT count(*) FROM jsonb_object_keys(json_value))=3
        AND public.app_valid_dataset_appearance_v2(json_value->'site_values','site_only',true)
        AND public.app_valid_dataset_appearance_v2(json_value->'defaults','site_default',true))
    UNION ALL
    SELECT 'dataset schema must be restricted to version two'
    WHERE NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid='public.system_dataset_appearance'::regclass AND convalidated
        AND conname='ck_system_dataset_appearance_schema_version' AND pg_get_constraintdef(oid)='CHECK ((schema_version = 2))');
$check$;
DO $acceptance$
DECLARE findings text;
BEGIN
    SELECT string_agg(finding,'; ') INTO findings FROM (
        SELECT * FROM public.app_check_dataset_appearance_storage() UNION ALL SELECT * FROM public.app_check_dataset_appearance_three_places()) AS checks(finding);
    IF findings IS NOT NULL THEN RAISE EXCEPTION 'three-place appearance final check refused: %',findings; END IF;
    INSERT INTO public.system_data_repair_records(migration,action,detail)
    SELECT 'dataset_appearance_three_place_backfill','completed',jsonb_build_object('file','20261009000061_backfill_dataset_appearance_three_places.sql')
    WHERE NOT EXISTS(SELECT 1 FROM public.system_data_repair_records WHERE migration='dataset_appearance_three_place_backfill' AND action='completed');
END $acceptance$;

-- Drain article events before the next data migration without changing other constraints.
DO $article_bundle_seed_boundary$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_catalog.pg_constraint
               WHERE conrelid = 'public.system_db_tables'::regclass
                 AND conname = 'article_bundle_invariant') THEN
        SET CONSTRAINTS public.article_bundle_invariant IMMEDIATE;
        SET CONSTRAINTS public.article_bundle_invariant DEFERRED;
    END IF;
END $article_bundle_seed_boundary$;
-- 20261009000072_register_publication_columns.sql
-- Registers publication columns with the existing release-goal dataset metadata.
-- Connects upgraded installations and fresh seeds to the same discovered fields.
-- Preserves administrator-authored metadata and creates no publication content.
-- VERSION_DB: 9.11.0
-- VERSION_DB_OWNER: 20261009000099_record_database_release_9_11_0.sql
-- COMPLETION_MARKER: wl164_publication_column_metadata

DO $publication_metadata$
DECLARE registered_table_uid integer;
BEGIN
    SELECT table_uid INTO registered_table_uid FROM public.system_db_tables
    WHERE table_name='dev_agent_release_goals'
      AND COALESCE(NULLIF(schema_name,''),'public')='public';
    IF registered_table_uid IS NULL THEN
        RAISE EXCEPTION 'release-goal dataset metadata is missing';
    END IF;
    INSERT INTO public.system_column_details(table_uid,column_name,data_type,co_number,created,updated)
    SELECT registered_table_uid,columns.column_name,columns.data_type,columns.ordinal_position,now(),now()
    FROM information_schema.columns columns
    WHERE columns.table_schema='public' AND columns.table_name='dev_agent_release_goals'
      AND columns.column_name IN ('publication_version','target_date','reader_description',
                                  'published','published_at','publication_revision')
      AND NOT EXISTS (SELECT 1 FROM public.system_column_details existing
          WHERE existing.table_uid=registered_table_uid AND existing.column_name=columns.column_name);
    INSERT INTO public.system_data_repair_records(migration,action)
    SELECT 'wl164_publication_column_metadata','completed'
    WHERE NOT EXISTS (SELECT 1 FROM public.system_data_repair_records
                      WHERE migration='wl164_publication_column_metadata' AND action='completed');
END $publication_metadata$;

-- Drain article events before the next data migration without changing other constraints.
DO $article_bundle_seed_boundary$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_catalog.pg_constraint
               WHERE conrelid = 'public.system_db_tables'::regclass
                 AND conname = 'article_bundle_invariant') THEN
        SET CONSTRAINTS public.article_bundle_invariant IMMEDIATE;
        SET CONSTRAINTS public.article_bundle_invariant DEFERRED;
    END IF;
END $article_bundle_seed_boundary$;
-- 20261009000082_complete_registered_column_metadata.sql
-- Completes column metadata before a registered dataset reaches a generic editor.
-- Connects fresh bootstrap and upgraded registries to the same structural defaults.
-- Keeps creation scoped to its own relation without depending on incidental global repair.
-- VERSION_DB: 9.11.0
-- VERSION_DB_OWNER: 20261009000099_record_database_release_9_11_0.sql
-- COMPLETION_MARKER: t919_registered_column_metadata

DO $registered_columns$
BEGIN
    -- These are the defaults of UpdateColumnMetadata, with the registry's
    -- immutable reference key protected even when its metadata was absent.
    -- Existing permission flags, presentation choices and diagnostics stay intact.
    INSERT INTO public.system_column_details
        (table_uid, column_name, data_type, co_number, card_element, show_key_on_card, editable_in_ui)
    SELECT registry.table_uid, attribute.attname,
           pg_catalog.format_type(attribute.atttypid, attribute.atttypmod),
           attribute.attnum, 'details', NULL,
           NOT (COALESCE(NULLIF(registry.schema_name, ''), 'public') = 'public'
                AND registry.table_name = 'system_db_tables' AND attribute.attname = 'table_uid')
      FROM public.system_db_tables AS registry
      JOIN pg_catalog.pg_attribute AS attribute
        ON attribute.attrelid = CASE WHEN NULLIF(registry.table_name, '') IS NOT NULL
             THEN to_regclass(format('%I.%I',
                 COALESCE(NULLIF(registry.schema_name, ''), 'public'), registry.table_name)) END
     WHERE registry.table_uid IS NOT NULL
       AND attribute.attnum > 0 AND NOT attribute.attisdropped
       AND NOT EXISTS (
           SELECT 1 FROM public.system_column_details AS existing
            WHERE existing.table_uid = registry.table_uid
              AND existing.column_name = attribute.attname
       )
     ORDER BY registry.table_uid, attribute.attnum;

    INSERT INTO public.system_data_repair_records (migration, action, detail)
    SELECT 't919_registered_column_metadata', 'completed',
           '{"file":"20261009000082_complete_registered_column_metadata.sql"}'::jsonb
     WHERE NOT EXISTS (SELECT 1 FROM public.system_data_repair_records
                        WHERE migration = 't919_registered_column_metadata' AND action = 'completed');
END $registered_columns$;

-- Drain article events before the next data migration without changing other constraints.
DO $article_bundle_seed_boundary$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_catalog.pg_constraint
               WHERE conrelid = 'public.system_db_tables'::regclass
                 AND conname = 'article_bundle_invariant') THEN
        SET CONSTRAINTS public.article_bundle_invariant IMMEDIATE;
        SET CONSTRAINTS public.article_bundle_invariant DEFERRED;
    END IF;
END $article_bundle_seed_boundary$;
-- 20261009000083_add_automatic_log_retention.sql
-- Adds owner decision K353's 90-day log defaults to fresh and existing settings.
-- Connects the public bootstrap and upgrades to the existing daily retention loop.
-- Preserves private migration rows and operator policies without duplicate keys.
-- VERSION_DB: 9.11.0
-- VERSION_DB_OWNER: 20261009000099_record_database_release_9_11_0.sql
-- COMPLETION_MARKER: t750_automatic_log_retention

-- One identity rule for policy tables and generated names. PostgreSQL's default
-- btrim/locale whitespace differs from Go strings.TrimSpace. The explicit set
-- is Go's Unicode White_Space set; the translate also covers every Unicode
-- uppercase rune Go maps to ASCII (including dotted I and the Kelvin sign).
-- Retention table identities and generated names are ASCII. The Go regression
-- checks the entire rune space and the PostgreSQL proof checks actual upgrades.
CREATE OR REPLACE FUNCTION pg_temp.normalize_data_retention_identity(value TEXT)
RETURNS TEXT LANGUAGE SQL IMMUTABLE STRICT AS $identity$
    SELECT translate(btrim(value, chr(9) || chr(10) || chr(11) || chr(12) || chr(13) || chr(32) ||
                             chr(133) || chr(160) || chr(5760) || chr(8192) || chr(8193) || chr(8194) ||
                             chr(8195) || chr(8196) || chr(8197) || chr(8198) || chr(8199) || chr(8200) ||
                             chr(8201) || chr(8202) || chr(8232) || chr(8233) || chr(8239) || chr(8287) ||
                             chr(12288)),
                     'ABCDEFGHIJKLMNOPQRSTUVWXYZ' || chr(304) || chr(8490),
                     'abcdefghijklmnopqrstuvwxyzik');
$identity$;

-- Do not reproduce encoding/json's case folding or duplicate-member rules.
-- Only exact reader JSON tags are safe to inspect; all other stored settings
-- remain byte-for-byte untouched. The Go contract test checks this member list
-- against the reader's tags, and the PostgreSQL proof exercises this predicate.
CREATE OR REPLACE FUNCTION pg_temp.data_retention_policies_are_canonical(value JSONB)
RETURNS BOOLEAN LANGUAGE plpgsql IMMUTABLE AS $canonical$
BEGIN
    IF jsonb_typeof(value) IS DISTINCT FROM 'array' THEN
        RETURN FALSE;
    END IF;
    IF EXISTS (SELECT 1 FROM jsonb_array_elements(value) AS policy
               WHERE jsonb_typeof(policy) IS DISTINCT FROM 'object') THEN
        RETURN FALSE;
    END IF;
    RETURN NOT EXISTS (
        SELECT 1 FROM jsonb_array_elements(value) AS policy
        CROSS JOIN LATERAL jsonb_object_keys(policy) AS member(name)
        WHERE member.name COLLATE "C" NOT IN (
            'name', 'enabled', 'table_name', 'timestamp_column', 'filter_column',
            'filter_value', 'mode', 'keep_years', 'keep_days', 'description')
    );
END $canonical$;

DO $log_retention$
DECLARE
    target RECORD;
    policies JSONB;
    policies_are_canonical BOOLEAN;
    policy_name TEXT;
    name_suffix INTEGER;
BEGIN
    INSERT INTO public.system_config (key, boolean_value, value_type, creation_spec)
    SELECT 'automatic_data_retention_enabled', TRUE, 2,
           'Run configured retention daily, starting 90 seconds after server startup. Existing operator choices are preserved.'
    WHERE NOT EXISTS (SELECT 1 FROM public.system_config WHERE key = 'automatic_data_retention_enabled');

    INSERT INTO public.system_config (key, json_value, value_type, creation_spec)
    SELECT 'data_retention_policies', '[]'::jsonb, 5,
           'Retention policies: rolling_days uses keep_days (default log history: 90); rolling_years and calendar_years_plus_current use keep_years. Each policy can be disabled with enabled=false. See the public maintenance guide.'
    WHERE NOT EXISTS (SELECT 1 FROM public.system_config WHERE key = 'data_retention_policies');

    SELECT json_value
      INTO policies FROM public.system_config WHERE key = 'data_retention_policies' FOR UPDATE;
    policies_are_canonical := pg_temp.data_retention_policies_are_canonical(policies);
    IF NOT policies_are_canonical THEN
        RAISE NOTICE 'data_retention_policies is not in canonical form; default log policies were not added and the stored configuration was left untouched. Add missing log policies through the Settings dataset as described in the runtime contract.';
    END IF;

    -- deletion_log contains anti-resurrection tombstones, not disposable history.
    -- Agent runs are pruned only after completion; the worker also retains pending reviews.
    FOR target IN SELECT * FROM (VALUES
        ('system_audit_log', 'created_at'),
        ('system_transaction_log', 'created_at'),
        ('system_log', 'created'),
        ('dev_agent_task_runs', 'started_at'),
        ('ai_usage_logs', 'created_at'),
        ('mcp_query_log', 'created_at')
    ) AS logs(table_name, timestamp_column) LOOP
        -- Table identity, rather than a private migration's policy name, decides
        -- whether a policy exists. Disabled and custom-duration policies survive.
        IF policies_are_canonical THEN
            IF NOT EXISTS (SELECT 1 FROM jsonb_array_elements(policies) AS policy
                           WHERE pg_temp.normalize_data_retention_identity(policy->>'table_name') = target.table_name) THEN
                policy_name := 'log-retention-' || target.table_name;
                name_suffix := 1;
                WHILE EXISTS (SELECT 1 FROM jsonb_array_elements(policies) AS policy
                              WHERE pg_temp.normalize_data_retention_identity(policy->>'name') = policy_name) LOOP
                    name_suffix := name_suffix + 1;
                    policy_name := 'log-retention-' || target.table_name || '-' || name_suffix;
                END LOOP;
                policies := policies || jsonb_build_array(jsonb_build_object(
                    'name', policy_name,
                    'enabled', TRUE, 'table_name', target.table_name,
                    'timestamp_column', target.timestamp_column,
                    'mode', 'rolling_days', 'keep_days', 90));
            END IF;
        END IF;

        -- Optional log tables need no placeholder schema. Index only real clocks;
        -- the migration runs under startup admission before requests are served.
        IF EXISTS (SELECT 1 FROM information_schema.columns
                   WHERE table_schema = 'public' AND table_name = target.table_name
                     AND column_name = target.timestamp_column) THEN
            EXECUTE format('CREATE INDEX IF NOT EXISTS %I ON public.%I (%I)',
                           'idx_retention_' || target.table_name, target.table_name, target.timestamp_column);
        END IF;
    END LOOP;

    IF policies_are_canonical THEN
        UPDATE public.system_config SET json_value = policies
         WHERE key = 'data_retention_policies' AND json_value IS DISTINCT FROM policies;
    END IF;

    INSERT INTO public.system_data_repair_records (migration, action, detail)
    SELECT 't750_automatic_log_retention', 'completed',
           '{"file":"20261009000083_add_automatic_log_retention.sql"}'::jsonb
    WHERE NOT EXISTS (SELECT 1 FROM public.system_data_repair_records
                       WHERE migration = 't750_automatic_log_retention' AND action = 'completed');
END $log_retention$;

-- Drain article events before the next data migration without changing other constraints.
DO $article_bundle_seed_boundary$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_catalog.pg_constraint
               WHERE conrelid = 'public.system_db_tables'::regclass
                 AND conname = 'article_bundle_invariant') THEN
        SET CONSTRAINTS public.article_bundle_invariant IMMEDIATE;
        SET CONSTRAINTS public.article_bundle_invariant DEFERRED;
    END IF;
END $article_bundle_seed_boundary$;
-- 20261015000002_set_exceptional_record_headers.sql
-- Gives two system datasets intentional names where inference is ambiguous.
-- Connects audit handler names and authorized language-key aliases to card roles.
-- Changes only untouched visible metadata and preserves administrator choices.
-- VERSION_DB: 9.12.0
-- VERSION_DB_OWNER: 20261015000099_record_database_release_9_12_0.sql
-- COMPLETION_MARKER: record_title_headers_962

DO $record_title_headers$
BEGIN
    UPDATE public.system_column_details details
    SET card_element = 'header', updated = now()
    FROM public.system_db_tables dataset
    WHERE details.table_uid = dataset.table_uid AND dataset.schema_name = 'public'
      AND (dataset.table_name, details.column_name) IN (
          ('system_audit_log', 'handler_name'), ('system_lang_key_translations', 'lang_key_id'))
      AND COALESCE(btrim(details.card_element), '') IN ('', 'details')
      AND COALESCE(details.hide_everywhere, false) = false
      AND COALESCE(details.hide_on_small_card, false) = false
      AND COALESCE(details.show_value_on_card, false) = true
      AND COALESCE(details.client_delivery_mode, 'include') = 'include'
      AND NOT EXISTS (
          SELECT 1 FROM public.system_column_details configured
          WHERE configured.table_uid = dataset.table_uid
            AND configured.card_element ~ '(^|,)\s*header(\s*\+[^,]+)?\s*(,|$)'
      );

    INSERT INTO public.system_data_repair_records (migration, action, detail)
    SELECT 'record_title_headers_962', 'completed',
           '{"file":"20261015000002_set_exceptional_record_headers.sql"}'::jsonb
    WHERE NOT EXISTS (SELECT 1 FROM public.system_data_repair_records
                       WHERE migration = 'record_title_headers_962' AND action = 'completed');
END $record_title_headers$;

-- Drain article events before the next data migration without changing other constraints.
DO $article_bundle_seed_boundary$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_catalog.pg_constraint
               WHERE conrelid = 'public.system_db_tables'::regclass
                 AND conname = 'article_bundle_invariant') THEN
        SET CONSTRAINTS public.article_bundle_invariant IMMEDIATE;
        SET CONSTRAINTS public.article_bundle_invariant DEFERRED;
    END IF;
END $article_bundle_seed_boundary$;
-- 20261015000006_backfill_translation_object_sources.sql
-- Associates existing dataset, column and folder labels before scoped serving.
-- Connects upgrades and fresh installs to the runtime label creators' ownership.
-- Adds provenance only; retains every existing source and translation (WO-SEC2).
-- VERSION_DB: 9.12.0
-- VERSION_DB_OWNER: 20261015000099_record_database_release_9_12_0.sql
-- COMPLETION_MARKER: translation_object_sources_sec2

DO $translation_object_sources$
DECLARE
    before_count bigint;
    after_count bigint;
    unresolved record;
BEGIN
    SELECT count(DISTINCT lang_key_id) INTO before_count
    FROM public.system_lang_key_sources
    WHERE source_type IN ('table', 'column', 'folder', 'dataset_header', 'column_value', 'foreign_key');

    WITH datasets AS (
        SELECT DISTINCT table_name FROM public.system_db_tables
        WHERE COALESCE(NULLIF(schema_name, ''), 'public') = 'public'
    ), columns AS (
        SELECT DISTINCT dataset.table_name, col.column_name
        FROM datasets dataset
        JOIN information_schema.columns col
          ON col.table_schema = 'public' AND col.table_name = dataset.table_name
    ), objects(source_type, source_high, source_low) AS (
        SELECT 'table', table_name, table_name FROM datasets
        UNION
        SELECT 'column', table_name, column_name FROM columns
    ), requested AS (
        SELECT names.lang_key, object.source_type, object.source_high, object.source_low
        FROM objects object CROSS JOIN LATERAL (VALUES
            (object.source_low),
            ('add_row_' || object.source_low),
            ('search_for_' || object.source_low),
            ('search_slogan_' || object.source_low),
            (object.source_low || '_front_page'),
            (object.source_low || '_asc'),
            (object.source_low || '_desc')
        ) names(lang_key)
        UNION
        SELECT folder_name, 'folder', folder_name, folder_name
        FROM public.system_table_folders WHERE NULLIF(btrim(folder_name), '') IS NOT NULL
    )
    INSERT INTO public.system_lang_key_sources
        (lang_key_id, source_type, source_high, source_low, usage_explanation, last_seen)
    SELECT DISTINCT ON (keys.id, requested.source_type, requested.source_high)
           keys.id, requested.source_type, requested.source_high, requested.source_low,
           'Object label association repaired by WO-SEC2.', CURRENT_DATE
    FROM requested JOIN public.system_lang_keys keys USING (lang_key)
    ORDER BY keys.id, requested.source_type, requested.source_high, requested.source_low
    ON CONFLICT (lang_key_id, source_type, source_high) DO NOTHING;

    SELECT count(DISTINCT lang_key_id) INTO after_count
    FROM public.system_lang_key_sources
    WHERE source_type IN ('table', 'column', 'folder', 'dataset_header', 'column_value', 'foreign_key');
    RAISE NOTICE 'WO-SEC2 associated keys before=%, after=%', before_count, after_count;

    FOR unresolved IN
        SELECT keys.lang_key FROM public.system_lang_keys keys
        WHERE (keys.lang_key ~ '^(add_row_|search_for_|search_slogan_)'
               OR keys.lang_key ~ '(_asc|_desc|_front_page)$'
               OR keys.creation_spec = 'Interface label derived from dataset schema names.')
          AND NOT EXISTS (
              SELECT 1 FROM public.system_lang_key_sources source
              WHERE source.lang_key_id = keys.id
                AND source.source_type IN ('table', 'column', 'folder', 'dataset_header', 'column_value', 'foreign_key')
                -- Storage provenance does not resolve an object's owner. This
                -- reviewed list mirrors translationStorageTable in the reader;
                -- unknown system tables remain restrictive, never prefix-guessed.
                AND NOT (source.source_type = 'foreign_key'
                    AND split_part(source.source_high, '.', 1) = 'public'
                    AND split_part(source.source_high, '.', 2) IN (
                        'system_lang_keys', 'system_lang_keys_archive', 'system_lang_key_sources',
                        'system_lang_key_translations', 'system_lang_key_types', 'system_languages'))
          )
        ORDER BY keys.lang_key
    LOOP
        RAISE WARNING 'WO-SEC2 unresolved object key (withheld from non-admin translations): %', unresolved.lang_key;
    END LOOP;

    INSERT INTO public.system_data_repair_records (migration, action, detail)
    SELECT 'translation_object_sources_sec2', 'completed',
           jsonb_build_object('file', '20261015000006_backfill_translation_object_sources.sql',
                              'associated_before', before_count, 'associated_after', after_count)
    WHERE NOT EXISTS (SELECT 1 FROM public.system_data_repair_records
                      WHERE migration = 'translation_object_sources_sec2' AND action = 'completed');
END $translation_object_sources$;

-- Drain article events before the next data migration without changing other constraints.
DO $article_bundle_seed_boundary$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_catalog.pg_constraint
               WHERE conrelid = 'public.system_db_tables'::regclass
                 AND conname = 'article_bundle_invariant') THEN
        SET CONSTRAINTS public.article_bundle_invariant IMMEDIATE;
        SET CONSTRAINTS public.article_bundle_invariant DEFERRED;
    END IF;
END $article_bundle_seed_boundary$;
-- 20261015000009_add_card_image_usage_presentation.sql
-- Stores presentation and a focal point on each image use, never on library assets.
-- The same installer serves upgrades, fresh bootstrap and newly enabled galleries.
-- VERSION_DB: 9.12.0
-- VERSION_DB_OWNER: 20261015000099_record_database_release_9_12_0.sql
-- COMPLETION_MARKER: wl69_card_image_usage_storage

CREATE OR REPLACE FUNCTION public.app_ensure_card_image_storage(dataset_uid integer)
RETURNS void LANGUAGE plpgsql AS $storage$
DECLARE dataset_name text; field_name text;
BEGIN
    SELECT table_name INTO STRICT dataset_name FROM public.system_db_tables
    WHERE table_uid=dataset_uid AND COALESCE(NULLIF(schema_name,''),'public')='public';
    EXECUTE format('ALTER TABLE public.%I
        ADD COLUMN IF NOT EXISTS card_image_presentation text,
        ADD COLUMN IF NOT EXISTS card_image_focal_x numeric(5,4),
        ADD COLUMN IF NOT EXISTS card_image_focal_y numeric(5,4)', dataset_name);
    IF NOT EXISTS (SELECT 1 FROM pg_constraint
        WHERE conrelid=to_regclass(format('public.%I',dataset_name))
          AND conname='card_image_usage_valid') THEN
        EXECUTE format('ALTER TABLE public.%I ADD CONSTRAINT card_image_usage_valid CHECK (
            (card_image_presentation IS NULL OR card_image_presentation IN (''cover'',''contain'',''contain_blur''))
            AND ((card_image_focal_x IS NULL) = (card_image_focal_y IS NULL))
            AND (card_image_focal_x IS NULL OR card_image_focal_x BETWEEN 0 AND 1)
            AND (card_image_focal_y IS NULL OR card_image_focal_y BETWEEN 0 AND 1))',dataset_name);
    END IF;
    FOREACH field_name IN ARRAY ARRAY['card_image_presentation','card_image_focal_x','card_image_focal_y'] LOOP
        INSERT INTO public.system_column_details(table_uid,column_name,data_type,co_number,
            editable_in_ui,insertable,card_element,hide_in_filter_panel,show_value_on_card,hide_everywhere)
        SELECT dataset_uid,field_name,c.data_type,c.ordinal_position,true,false,'hidden',true,false,true
        FROM information_schema.columns c WHERE c.table_schema='public' AND c.table_name=dataset_name
          AND c.column_name=field_name AND NOT EXISTS (
            SELECT 1 FROM public.system_column_details d WHERE d.table_uid=dataset_uid AND d.column_name=field_name);
    END LOOP;
END $storage$;

DO $upgrade$
DECLARE gallery record;
    -- Go's strings.TrimSpace includes these Unicode spaces as well as ASCII whitespace.
    trim_space constant text := E' \t\n\r\f' || chr(11) || chr(133) || chr(160) || chr(5760)
        || chr(8192) || chr(8193) || chr(8194) || chr(8195) || chr(8196) || chr(8197)
        || chr(8198) || chr(8199) || chr(8200) || chr(8201) || chr(8202)
        || chr(8232) || chr(8233) || chr(8239) || chr(8287) || chr(12288);
BEGIN
    -- Mirrors the registered image-profile discovery, including legacy image relations.
    FOR gallery IN SELECT DISTINCT c.table_uid
        FROM public.system_foreign_key_relations_1_m r
        JOIN public.system_db_tables c ON c.table_uid=r.source_table_uid
        WHERE COALESCE(NULLIF(c.schema_name,''),'public')='public'
          AND (r.target_insert_specs->'file_upload'->'profiles' ? 'image'
            OR lower(btrim(r.target_insert_specs->'file_upload'->>'profile_key',trim_space))='image'
            OR EXISTS (SELECT 1 FROM jsonb_array_elements_text(CASE
                WHEN jsonb_typeof(r.target_insert_specs->'file_upload'->'asset_kinds')='array'
                THEN r.target_insert_specs->'file_upload'->'asset_kinds' ELSE '[]'::jsonb END) AS kinds(kind)
                WHERE lower(btrim(kind,trim_space))='image')
            OR lower(btrim(r.target_insert_specs->'file_upload'->>'target_directory',trim_space))='media'
            OR EXISTS (SELECT 1 FROM jsonb_array_elements(CASE
                WHEN jsonb_typeof(r.target_insert_specs->'file_upload'->'cache_targets')='array'
                THEN r.target_insert_specs->'file_upload'->'cache_targets' ELSE '[]'::jsonb END) AS targets(target)
                WHERE lower(btrim(target->>'column',trim_space))='cached_image')
            OR ((r.target_insert_specs->'file_upload' IS NULL OR r.target_insert_specs->'file_upload'='null'::jsonb)
              AND EXISTS (SELECT 1 FROM information_schema.columns a WHERE a.table_schema='public'
                AND a.table_name=c.table_name AND a.column_name='asset_kind')
              AND EXISTS (SELECT 1 FROM information_schema.columns f WHERE f.table_schema='public'
                AND f.table_name=c.table_name AND f.column_name IN ('filename','stored_filename','original_name'))))
    LOOP
        PERFORM public.app_ensure_card_image_storage(gallery.table_uid);
    END LOOP;
    INSERT INTO public.system_data_repair_records(migration,action)
    SELECT 'wl69_card_image_usage_storage','completed' WHERE NOT EXISTS (
        SELECT 1 FROM public.system_data_repair_records WHERE migration='wl69_card_image_usage_storage' AND action='completed');
END $upgrade$;
-- The historical three-place seed uses the current rules' defaults. Run this
-- canonicalization after it on fresh installs, and normally on upgrades/replay.
-- Absent/default sites are untouched; no default is inserted or timestamp changed.
UPDATE public.system_config
SET json_value=jsonb_set(json_value,'{site_values}',(json_value->'site_values')-'shared.row_group_heading_order')
WHERE key='dataset_cover_theme_config' AND json_value->>'schema_version'='2'
  AND json_value->'site_values'->>'shared.row_group_heading_order'='manual';

INSERT INTO public.system_data_repair_records(migration,action,detail)
SELECT 'row_group_heading_order_appearance_field','completed',jsonb_build_object('file','20261015000020_add_row_group_heading_order_appearance_field.sql')
WHERE NOT EXISTS(SELECT 1 FROM public.system_data_repair_records WHERE migration='row_group_heading_order_appearance_field' AND action='completed');
INSERT INTO public.system_column_details
    (table_uid, column_name, data_type, co_number, lang_key, insertable, editable_in_ui)
SELECT registry.table_uid, col.column_name, col.data_type, col.ordinal_position, col.column_name, false, false
FROM information_schema.columns col JOIN public.system_db_tables registry
    ON registry.table_name=col.table_name AND COALESCE(NULLIF(registry.schema_name,''),'public')='public'
WHERE col.table_schema='public' AND col.table_name='system_front_page_blocks'
    AND col.column_name IN ('title','query','category_links')
    AND NOT EXISTS (SELECT 1 FROM public.system_column_details existing
        WHERE existing.table_uid=registry.table_uid AND existing.column_name=col.column_name);

INSERT INTO public.system_data_repair_records(migration, action, detail)
SELECT 'saved_home_boxes', 'completed', jsonb_build_object('file','20261024000001_add_saved_home_boxes.sql')
WHERE NOT EXISTS (SELECT 1 FROM public.system_data_repair_records WHERE migration='saved_home_boxes' AND action='completed');
-- Fresh bootstrap assembles defaults from current rules. Canonicalize only this site key.
UPDATE public.system_config
SET json_value=jsonb_set(json_value,'{defaults}',(json_value->'defaults')-'shared.row_article_default_presentation')
WHERE key='dataset_cover_theme_config' AND json_value->>'schema_version'='2'
  AND json_value->'defaults'->>'shared.row_article_default_presentation'='article_view';

INSERT INTO public.system_data_repair_records(migration,action,detail)
SELECT 'row_article_default_presentation','completed',jsonb_build_object('file','20261105000985_add_row_article_default_presentation.sql')
WHERE NOT EXISTS(SELECT 1 FROM public.system_data_repair_records WHERE migration='row_article_default_presentation' AND action='completed');
INSERT INTO public.system_data_repair_records (migration, action, detail)
SELECT 'payment_receipt_access', 'completed', jsonb_build_object('file','20261129001005_add_payment_receipt_access.sql')
WHERE NOT EXISTS (
    SELECT 1 FROM public.system_data_repair_records WHERE migration='payment_receipt_access' AND action='completed'
);
INSERT INTO public.system_column_details
    (table_uid, column_name, data_type, co_number, lang_key, insertable, editable_in_ui)
SELECT registry.table_uid, col.column_name, col.data_type, col.ordinal_position, col.column_name, false, false
FROM information_schema.columns col JOIN public.system_db_tables registry
    ON registry.table_name = col.table_name AND COALESCE(NULLIF(registry.schema_name, ''), 'public') = 'public'
WHERE col.table_schema = 'public' AND col.table_name = 'system_lang_keys_archive'
    AND col.column_name = 'translations'
    AND NOT EXISTS (SELECT 1 FROM public.system_column_details existing
        WHERE existing.table_uid = registry.table_uid AND existing.column_name = col.column_name);

INSERT INTO public.system_data_repair_records(migration, action, detail)
SELECT 'lossless_lang_key_archive', 'completed', jsonb_build_object('file', '20261129009370_keep_every_language_in_lang_key_archive.sql')
WHERE NOT EXISTS (SELECT 1 FROM public.system_data_repair_records
    WHERE migration = 'lossless_lang_key_archive' AND action = 'completed');
-- A new installation runs this part after every bootstrap step that seeds interface keys.
INSERT INTO public.system_languages (
    language_code,
    english_name,
    native_name,
    script_code,
    region_code,
    is_enabled,
    is_default,
    fallback_language_code,
    coverage_status,
    review_status,
    public_selector_ready,
    sort_order
) VALUES
  ('ja', 'Japanese', '日本語', 'Jpan', NULL, FALSE, FALSE, 'en', 'complete', 'machine_translated', FALSE, 60)
ON CONFLICT (language_code) DO NOTHING;

WITH copy(lang_key, source_en, ja) AS (VALUES
    ('about', 'About', '概要'),
    ('account', 'Account', 'アカウント'),
    ('account_names_may_be_same', 'May be the same', '同じでも構いません'),
    ('account_names_must_differ', 'Must be different', '別の名前にする必要があります'),
    ('actions', 'Actions', '操作'),
    ('add_notification_trigger', 'Add notification trigger', '通知トリガーを追加'),
    ('add_row_dokumentaatio', 'Add document', 'ドキュメントを追加'),
    ('add_row_palvelukatalogi', 'Add service', 'サービスを追加'),
    ('add_row_riskienhallinta', 'Add risk', 'リスクを追加'),
    ('add_row_tiketit', 'Add ticket', 'チケットを追加'),
    ('add_row_to_dataset', 'Add row: $table_name', '行を追加：$table_name'),
    ('admin_access_allowed', 'Admin eligible', '管理者に指定可能'),
    ('admin_and_development_tools', 'Admin and development tools', '管理・開発ツール'),
    ('admin_approved', 'Approved', '承認済み'),
    ('admin_tools', 'Admin tools', '管理ツール'),
    ('admin_user_id', 'Admin user ID', '管理者ユーザーID'),
    ('admin_version_info_check_allowed_at', 'Release check available at', 'リリース確認が可能になる日時'),
    ('admin_version_info_check_releases', 'Check releases', 'リリースを確認'),
    ('admin_version_info_checked_successfully', 'Checked successfully', '正常に確認済み'),
    ('admin_version_info_last_attempt', 'Last check attempt', '前回の確認試行'),
    ('admin_version_info_required_by_running_app', 'Required by the running application', '実行中のアプリケーションで必要'),
    ('admin_version_info_site_operator_updates', 'Updates are currently performed by the site operator.', '現在、更新はサイト運営者が行っています。'),
    ('ai_chat_conversations', 'AI chat conversations', 'AIチャットの会話'),
    ('ai_chat_conversations_front_page', 'AI chat conversations', 'AIチャットの会話'),
    ('alentamistoimet', 'Mitigation', '軽減策'),
    ('amount_cents', 'Amount (cents)', '金額（セント）'),
    ('app_name', 'App name', 'アプリ名'),
    ('app_travel_deals', 'Travel deals', '旅行のお得情報'),
    ('app_travel_info', 'Travel info', '旅行情報'),
    ('applied_at', 'Applied at', '適用日時'),
    ('apps', 'Apps', 'アプリ'),
    ('archived_at', 'Archived at', 'アーカイブ日時'),
    ('article_edit_languages', 'Edit language versions', '言語版を編集'),
    ('article_language_field', 'Field', '項目'),
    ('article_language_help', 'Edit one field across languages. Drag the lower edge of a text area to resize it. Other languages are preserved.', '1つの項目を複数の言語で編集します。テキストエリアの下端をドラッグするとサイズを変更できます。他の言語の内容は保持されます。'),
    ('article_language_load_failed', 'The field could not be loaded. Try again.', '項目を読み込めませんでした。もう一度お試しください。'),
    ('article_language_save_failed', 'Saving failed. Your changes are still here; retry or cancel.', '保存に失敗しました。変更内容はそのまま残っています。再試行するか、キャンセルしてください。'),
    ('article_presentations_article', 'Article', '記事'),
    ('article_presentations_attachments', 'Attachments', '添付ファイル'),
    ('article_presentations_blocks', 'Opening blocks', '開閉ブロック'),
    ('article_presentations_cancel', 'Cancel', 'キャンセル'),
    ('article_presentations_cell', '{group}, {name}, {presentation}, {target}: {meaning}', '{group}、{name}、{presentation}、{target}：{meaning}'),
    ('article_presentations_conflict', 'Settings changed. The draft was not replayed. Reload the current state and review the changes.', '設定が変更されました。下書きは再適用されていません。現在の状態を再読み込みして、変更内容を確認してください。'),
    ('article_presentations_dash', '—', '—'),
    ('article_presentations_defaults', 'Restore defaults', '既定値に戻す'),
    ('article_presentations_details', 'Details', '詳細'),
    ('article_presentations_down', 'Move down', '下へ移動'),
    ('article_presentations_failed', 'Save failed. The draft was kept.', '保存に失敗しました。下書きは保持されています。'),
    ('article_presentations_fields', 'Fields', '項目'),
    ('article_presentations_filtered', 'Clear the search before moving fields', '項目を移動する前に検索をクリアしてください'),
    ('article_presentations_identity', 'Field name and UID', '項目名とUID'),
    ('article_presentations_image', 'Image-first article (IFAV)', '画像優先の記事（IFAV）'),
    ('article_presentations_images', 'Images', '画像'),
    ('article_presentations_loading', 'Loading article presentations…', '記事の表示形式を読み込み中…'),
    ('article_presentations_mixed', 'Selected targets have different values. A dash preserves each current value.', '選択した対象の値が異なります。ダッシュのままにすると、それぞれの現在の値が保持されます。'),
    ('article_presentations_open', 'Open at start', '初期状態で開く'),
    ('article_presentations_orders', 'Targets have different orders. Only an explicit move adopts one shared order.', '対象ごとに並び順が異なります。明示的に移動した場合にのみ、共通の並び順が適用されます。'),
    ('article_presentations_page', 'Page-sized image-first article', 'ページサイズの画像優先記事'),
    ('article_presentations_position', '{name}: position {position} of {count}', '{name}：{count}件中{position}番目'),
    ('article_presentations_read_only', 'Dataset-wide opening blocks. Read-only in group and personal settings.', 'データセット全体の開閉ブロックです。グループ設定と個人設定では読み取り専用です。'),
    ('article_presentations_recovered', 'Draft recovered. Review the changes before saving.', '下書きを復元しました。保存する前に変更内容を確認してください。'),
    ('article_presentations_recovery', 'The draft could not be recovered for this target. Cancel to discard it.', 'この対象の下書きを復元できませんでした。破棄するにはキャンセルしてください。'),
    ('article_presentations_related_rows', 'Related items', '関連アイテム'),
    ('article_presentations_save', 'Save', '保存'),
    ('article_presentations_saved', 'Article presentations saved and verified.', '記事の表示形式を保存し、検証しました。'),
    ('article_presentations_select_all', 'Select all', 'すべて選択'),
    ('article_presentations_target_group', 'Group', 'グループ'),
    ('article_presentations_target_personal', 'Personal', '個人'),
    ('article_presentations_target_site', 'Site', 'サイト'),
    ('article_presentations_task_progress', 'Task progress', 'タスクの進捗'),
    ('article_presentations_title', 'Article presentations', '記事の表示形式'),
    ('article_presentations_unchanged', 'Unchanged', '変更なし'),
    ('article_presentations_unsupported', 'Not supported in this presentation', 'この表示形式では非対応'),
    ('article_presentations_up', 'Move up', '上へ移動'),
    ('article_presentations_verification', 'The save result could not be verified. The draft was kept. Reload the current state before saving again.', '保存結果を検証できませんでした。下書きは保持されています。もう一度保存する前に、現在の状態を再読み込みしてください。'),
    ('article_presentations_visible', 'Visible', '表示'),
    ('article_records', 'Article records', '記事のレコード'),
    ('article_view_permission_missing', 'You cannot open this article because you do not have permission to use the article view.', '記事表示を使用する権限がないため、この記事を開けません。'),
    ('asset_linking', 'Asset linking', 'アセットのリンク'),
    ('asset_linking_remove_attachments_confirm', 'Permanently remove attachment linking for "$table_name"? The shared asset table below is deleted if no other asset profile still uses it.', '「$table_name」の添付ファイルのリンクを完全に削除しますか？下の共有アセットテーブルは、他のアセットプロファイルで使用されていなければ削除されます。'),
    ('asset_linking_remove_images_confirm', 'Permanently remove image assets for "$table_name"? The image table below and ALL uploaded images are deleted.', '「$table_name」の画像アセットを完全に削除しますか？下の画像テーブルと、アップロードされたすべての画像が削除されます。'),
    ('assoc_t_name_cached', 'Association type name', '関連タイプ名'),
    ('association_type_id', 'Association type id', '関連タイプID'),
    ('attempt_count', 'Attempt count', '試行回数'),
    ('auth_name', 'Authority name', '機関名'),
    ('auth_srid', 'Authority SRID', '機関SRID'),
    ('authenticator_confirmation_code', 'Enter the current 6-digit code to confirm setup', '設定を確定するには、現在の6桁のコードを入力してください'),
    ('authenticator_setup_key', 'Add this setup key to your authenticator app:', 'この設定キーを認証アプリに追加してください：'),
    ('available_at', 'Available at', '処理可能日時'),
    ('back', 'Back', '戻る'),
    ('back_to_login', 'Back to login', 'ログインに戻る'),
    ('bar_surface_frosted_experiment', 'Frosted bars (experiment)', 'すりガラス風バー（試験的）'),
    ('bio_social_medias', 'Bio', '自己紹介'),
    ('boolean_value', 'Boolean value', '真偽値'),
    ('bridging_col_a', 'Bridging column A', '連結列A'),
    ('bridging_col_b', 'Bridging column B', '連結列B'),
    ('bridging_table_name', 'Bridging table name', '中間テーブル名'),
    ('bridging_table_uid', 'Bridging table UID', '中間テーブルUID'),
    ('cached_image', 'Image', '画像'),
    ('cached_name_col_in_src', '@name column in source', 'ソース内の@name列'),
    ('cached_oid', 'Cached OID', 'キャッシュOID'),
    ('cached_username', 'Username', 'ユーザー名'),
    ('calendar_agenda', 'Agenda', '予定一覧'),
    ('calendar_day', 'Day', '日'),
    ('calendar_month', 'Month', '月'),
    ('calendar_no_date_column', 'No calendar date column found', 'カレンダー用の日付列が見つかりません'),
    ('calendar_no_events', 'No events', '予定なし'),
    ('calendar_today', 'Today', '今日'),
    ('calendar_week', 'Week', '週'),
    ('cancel', 'Cancel', 'キャンセル'),
    ('cancel_changes', 'Cancel changes', '変更を取り消す'),
    ('card_detail_capitalization', 'Card detail capitalization', 'カード詳細の大文字表記'),
    ('card_detail_icon_key', 'Card detail icon key', 'カード詳細のアイコンキー'),
    ('card_detail_icon_svg', 'Card detail icon SVG', 'カード詳細のアイコンSVG'),
    ('card_detail_label_mode', 'Card detail label mode', 'カード詳細のラベル表示モード'),
    ('card_details_layout', 'Card details layout', 'カード詳細のレイアウト'),
    ('card_element', 'Card element', 'カード要素'),
    ('card_role_automatic', 'Automatic', '自動'),
    ('card_style_variant', 'Card style variant', 'カードのスタイルバリエーション'),
    ('card_visibility', 'Card visibility', 'カードの表示設定'),
    ('ch', 'Chinese', '中国語'),
    ('change_login_name', 'Change login name', 'ログイン名を変更'),
    ('chat_for_table', 'Chat – $table_name', 'チャット – $table_name'),
    ('chat_welcome_message', 'How can I help with this table?', 'このテーブルについて、どのようなお手伝いができますか？'),
    ('check_all_media_subfolders', 'Check all datasets', 'すべてのデータセットを確認'),
    ('check_and_fix_all_datasets', 'Check & fix all datasets', 'すべてのデータセットを確認・修正'),
    ('check_json_columns', 'Check JSON columns', 'JSON列を確認'),
    ('child_tab_config', 'Child tab configuration', '子タブの設定'),
    ('clear', 'Clear', 'クリア'),
    ('clear_all', 'Clear all', 'すべてクリア'),
    ('clear_selection', 'Clear selection', '選択をクリア'),
    ('clear_selections', 'Clear selections', '選択をクリア'),
    ('client_delivery_include', 'Include in client data', 'クライアントデータに含める'),
    ('client_delivery_mode', 'Client delivery', 'クライアントへの配信'),
    ('client_delivery_server_only', 'Server only', 'サーバーのみ'),
    ('client_error_notice', 'The application ran into an error. Try reloading the page.', 'アプリケーションでエラーが発生しました。ページを再読み込みしてみてください。'),
    ('close', 'Close', '閉じる'),
    ('co_number', 'CO number', 'CO番号'),
    ('coding_agent_answered_by', 'Answered by', '回答元'),
    ('coding_agent_checking', 'Checking availability…', '利用可能かどうかを確認中…'),
    ('coding_agent_code_workspace_context', 'Codex is reading the chat and this machine''s code.', 'Codexがチャットとこのマシンのコードを読み込んでいます。'),
    ('coding_agent_code_workspace_duration', 'Long code work may take up to 40 minutes. A server restart does not interrupt it.', '長時間のコード作業は最大40分かかることがあります。サーバーを再起動しても中断されません。'),
    ('coding_agent_code_workspace_scope', 'Code workspace may edit this machine''s code, run tests and restart the development server.', 'コードワークスペースは、このマシンのコードの編集、テストの実行、開発サーバーの再起動を行うことができます。'),
    ('coding_agent_code_workspace_started', 'Code workspace started working.', 'コードワークスペースが作業を開始しました。'),
    ('coding_agent_code_workspace_working', 'Code workspace is still working.', 'コードワークスペースは引き続き作業中です。'),
    ('coding_agent_dev_only', 'Coding agent is restricted to development.', 'コーディングエージェントは開発環境でのみ使用できます。'),
    ('coding_agent_job_failed', 'The job stopped or failed. Its log remains available to the administrator.', 'ジョブが停止したか、失敗しました。ログは引き続き管理者が確認できます。'),
    ('coding_agent_job_pending', 'A job is still running. Reopening this chat resumes its status.', 'ジョブはまだ実行中です。このチャットを再度開くと、状態の確認が再開されます。'),
    ('coding_agent_mode_code_workspace', 'Code workspace (Codex)', 'コードワークスペース（Codex）'),
    ('coding_agent_mode_site_assistant', 'Site assistant (Codex)', 'サイトアシスタント（Codex）'),
    ('coding_agent_not_ready', 'Coding agent is not ready. An administrator must finish its setup.', 'コーディングエージェントの準備ができていません。管理者がセットアップを完了する必要があります。'),
    ('coding_agent_not_running', 'The coding agent runner is not running. On the development machine, start it with ./ctl agent start.', 'コーディングエージェントのランナーが起動していません。開発マシンで ./ctl agent start を実行して起動してください。'),
    ('coding_agent_service_api', 'API AI', 'API AI'),
    ('coding_agent_service_label', 'AI service', 'AIサービス'),
    ('coding_agent_sign_in_required', 'Codex is not signed in on this machine. Sign in with codex login, then run ./ctl agent check.', 'このマシンでCodexにログインしていません。codex login でログインしてから、./ctl agent check を実行してください。'),
    ('column_label', 'Column label', '列ラベル'),
    ('column_name', 'Column name', '列名'),
    ('column_uid', 'Column UID', '列UID'),
    ('column_width_px', 'Column width (px)', '列幅（px）'),
    ('columns', 'Columns', '列'),
    ('comments', 'Comments', 'コメント'),
    ('common', 'Common', '共通'),
    ('confirm', 'Confirm', '確認'),
    ('confirm_archive_unknown_storage_roots', 'Archive all unknown storage root folders into the storage_deleted folder?', '不明なストレージのルートフォルダーをすべて storage_deleted フォルダーにアーカイブしますか？'),
    ('confirm_current_password_message', 'Enter your current password to confirm this change.', 'この変更を確定するには、現在のパスワードを入力してください。'),
    ('confirm_delete_attachment', 'Delete this attachment?', 'この添付ファイルを削除しますか？'),
    ('confirm_delete_folder', 'Delete this folder? Only empty folders can be deleted.', 'このフォルダーを削除しますか？削除できるのは空のフォルダーのみです。'),
    ('confirm_delete_foreign_key', 'Delete the selected foreign key?', '選択した外部キーを削除しますか？'),
    ('confirm_delete_image', 'Delete this image?', 'この画像を削除しますか？'),
    ('confirm_delete_rows', 'Delete $count rows?', '$count 行を削除しますか？'),
    ('confirm_fix_all_issues', 'Fix all fixable issues? This cannot be undone.', '修正可能な問題をすべて修正しますか？この操作は元に戻せません。'),
    ('confirm_fixed_pin', 'Confirm fixed PIN', '固定PINの確認'),
    ('confirm_password', 'Confirm password', 'パスワードの確認'),
    ('confirm_purge_archived_storage_roots', 'Permanently delete all archived storage_deleted root folders that no longer have a live dataset?', '有効なデータセットがなくなった、アーカイブ済みの storage_deleted ルートフォルダーをすべて完全に削除しますか？'),
    ('confirm_save_card_visibility', 'Save changes before switching tables?', 'テーブルを切り替える前に変更を保存しますか？'),
    ('confirm_save_child_tab_config', 'Save changes before switching tables?', 'テーブルを切り替える前に変更を保存しますか？'),
    ('confirm_save_child_tab_config_on_exit', 'Save changes before you stop editing?', '編集を終了する前に変更を保存しますか？'),
    ('confirm_save_permissions', 'Save the changed permissions?', '変更した権限を保存しますか？'),
    ('connect_two_fields', 'Connect two fields', '2つの項目を連結'),
    ('connect_two_fields_choose_column', 'Choose a column', '列を選択'),
    ('connect_two_fields_explain', 'What does connecting two fields mean?', '2つの項目の連結とは何ですか？'),
    ('connect_two_fields_explanation', 'A row of this dataset points at a row of another dataset, so the other row''s information can be shown here and the value stays valid. The link runs from the referencing column of this dataset to the referenced column of the other one. Also known as a foreign key.', 'このデータセットの行が別のデータセットの行を参照することで、参照先の行の情報をここに表示でき、値の有効性も保たれます。リンクは、このデータセットの参照元の列から、もう一方のデータセットの参照先の列へと張られます。外部キーとも呼ばれます。'),
    ('connect_two_fields_referenced_column', 'Referenced column', '参照先の列'),
    ('connect_two_fields_referenced_dataset', 'Referenced dataset', '参照先のデータセット'),
    ('connect_two_fields_referencing_column', 'Referencing column', '参照元の列'),
    ('consistency_lang_key_counting_source', 'This key has a counting source and is kept.', 'このキーには使用としてカウントされるソースがあるため、保持されます。'),
    ('consistency_orphan_age_days', 'Orphan for $count day(s).', '$count 日間、孤立状態です。'),
    ('consistency_orphan_archiving_paused', 'Orphan language key. Archiving is paused; this key is report-only.', '孤立した言語キーです。アーカイブは一時停止中のため、このキーは報告のみ行われます。'),
    ('consistency_synthetic_key_archiving_paused', 'Synthetic test language key. Archiving is paused; this key is report-only.', '合成テスト用の言語キーです。アーカイブは一時停止中のため、このキーは報告のみ行われます。'),
    ('contact_details', 'Contact details', '連絡先'),
    ('continue', 'Continue', '続行'),
    ('coverage_status', 'Translation coverage', '翻訳カバー率'),
    ('create', 'Create', '作成'),
    ('create_table', 'Create table', 'テーブルを作成'),
    ('created', 'Created', '作成日時'),
    ('created_at', 'Created at', '作成日時'),
    ('created_by', 'Created by', '作成者'),
    ('created_by_asc', 'Created by, ascending', '作成者（昇順）'),
    ('created_by_desc', 'Created by, descending', '作成者（降順）'),
    ('created_by_name', 'Created by name', '作成者名'),
    ('created_by_name_asc', 'Created by name, ascending', '作成者名（昇順）'),
    ('created_by_name_desc', 'Created by name, descending', '作成者名（降順）'),
    ('creation_spec', 'Creation specification', '作成仕様'),
    ('currency', 'Currency', '通貨'),
    ('current_password', 'Current password', '現在のパスワード'),
    ('current_password_incorrect', 'The current password is incorrect.', '現在のパスワードが正しくありません。'),
    ('current_password_required', 'Enter your current password.', '現在のパスワードを入力してください。'),
    ('customer_email', 'Customer email', '顧客のメールアドレス'),
    ('data_type', 'Data type', 'データ型'),
    ('database', 'Database', 'データベース'),
    ('database_consistency', 'Database consistency', 'データベースの整合性'),
    ('dataset', 'Dataset', 'データセット'),
    ('dataset_alias_cleared', 'Dataset alias cleared', 'データセットのエイリアスをクリアしました'),
    ('dataset_alias_management', 'Dataset alias management', 'データセットのエイリアス管理'),
    ('dataset_alias_saved', 'Dataset alias saved', 'データセットのエイリアスを保存しました'),
    ('dataset_appearance_conflict', 'Appearance settings changed. Reload and review before saving.', '外観の設定が変更されました。保存する前に再読み込みして確認してください。'),
    ('dataset_appearance_invalid', 'An appearance setting is invalid. Check the values and their order.', '外観の設定に無効な値があります。値とその順序を確認してください。'),
    ('dataset_appearance_not_found', 'The dataset no longer exists.', 'このデータセットはもう存在しません。'),
    ('dataset_appearance_reload', 'The appearance save format changed. Reload the page before saving.', '外観設定の保存形式が変更されました。保存する前にページを再読み込みしてください。'),
    ('dataset_column_type_parameters', 'Length / precision', '長さ / 精度'),
    ('dataset_created_in_folder', 'Dataset {dataset} was created in the folder {folder}.', 'データセット {dataset} をフォルダー {folder} に作成しました。'),
    ('dataset_created_outside_navigation', 'It will not appear in the site navigation, which lists only the datasets directly in the current project''s folder. You can move it in the dataset''s Manage table dialog.', 'サイトのナビゲーションには現在のプロジェクトのフォルダー直下にあるデータセットのみが表示されるため、このデータセットは表示されません。データセットの「テーブルの管理」ダイアログで移動できます。'),
    ('dataset_created_settings_need_attention', 'The dataset was created, but one of its settings was not saved — see the message in the form. You can save it in the dataset''s Manage table dialog.', 'データセットは作成されましたが、設定の1つが保存されませんでした。フォームのメッセージを確認してください。データセットの「テーブルの管理」ダイアログで保存できます。'),
    ('dataset_default_view_error', 'The default view could not be saved. Try again.', '既定の表示を保存できませんでした。もう一度お試しください。'),
    ('dataset_default_view_for', 'Default view for', '既定の表示の対象'),
    ('dataset_default_view_saved', 'Default', '既定'),
    ('dataset_deletion_protection_unavailable', 'The deletion protection could not be read.', '削除保護の設定を読み取れませんでした。'),
    ('dataset_folder_for_new_dataset', 'Choose a folder for the new dataset', '新しいデータセットのフォルダーを選択'),
    ('dataset_folder_move_anyway', 'Move anyway', 'それでも移動'),
    ('dataset_folder_option_current_project', '{folder} (current project)', '{folder}（現在のプロジェクト）'),
    ('dataset_folder_save_failed', 'The folder could not be saved.', 'フォルダーを保存できませんでした。'),
    ('dataset_folder_unavailable', 'The folders could not be read.', 'フォルダーを読み取れませんでした。'),
    ('dataset_foreign_key_save_failed', 'The link could not be added.', 'リンクを追加できませんでした。'),
    ('dataset_foreign_keys_none', 'This dataset has no links yet.', 'このデータセットにはまだリンクがありません。'),
    ('dataset_foreign_keys_title', 'Links to other datasets', '他のデータセットへのリンク'),
    ('dataset_foreign_keys_unavailable', 'The links could not be read.', 'リンクを読み取れませんでした。'),
    ('dataset_header_config', 'Dataset header configuration', 'データセットのヘッダー設定'),
    ('dataset_header_config_background_hint', 'Shown subtly behind the result count and dataset content, independently of the hero cover.', 'カバー画像とは別に、結果件数とデータセットの内容の背後に控えめに表示されます。'),
    ('dataset_header_config_background_title', 'Dataset content background', 'データセット内容の背景'),
    ('dataset_header_config_cover_hint', 'Shown behind the dataset hero. The image belongs only to the selected dataset.', 'データセットのヒーロー領域の背後に表示されます。この画像は選択したデータセット専用です。'),
    ('dataset_header_config_cover_title', 'Dataset cover image', 'データセットのカバー画像'),
    ('dataset_header_config_hide_background_image', 'Hide background image', '背景画像を非表示'),
    ('dataset_header_config_hide_cover_image', 'Hide cover image', 'カバー画像を非表示'),
    ('dataset_header_config_image_hidden', 'Hidden', '非表示'),
    ('dataset_header_config_intro', 'Edit the dataset''s own texts here: its title, slogan and search placeholder.', 'ここでは、データセット固有のテキスト（タイトル、スローガン、検索欄のプレースホルダー）を編集します。'),
    ('dataset_header_config_no_datasets', 'No datasets available for header configuration.', 'ヘッダーを設定できるデータセットがありません。'),
    ('dataset_header_config_no_image', 'No image uploaded yet.', 'まだ画像がアップロードされていません。'),
    ('dataset_header_config_not_loaded', 'This dataset''s settings did not load, so saving is off to keep another dataset''s texts from overwriting them. Choose the dataset again to retry.', 'このデータセットの設定を読み込めなかったため、別のデータセットのテキストで上書きされないよう保存を無効にしています。再試行するには、もう一度データセットを選択してください。'),
    ('dataset_header_config_remove_image', 'Remove current image on save', '保存時に現在の画像を削除'),
    ('dataset_header_config_replace_image', 'Replace image', '画像を差し替え'),
    ('dataset_header_config_slogan', 'Slogan', 'スローガン'),
    ('dataset_header_config_text_keys', 'Dataset texts', 'データセットのテキスト'),
    ('dataset_header_config_text_keys_hint', 'Each text has a ready-made language key, shown below. Save its translations and the usage explanation for AI translation here; the dataset view keeps using these keys.', '各テキストには用意済みの言語キーがあり、下に表示されています。翻訳と、AI翻訳用の使用方法の説明をここに保存してください。データセット表示では引き続きこれらのキーが使用されます。'),
    ('dataset_header_config_usage_placeholder', 'Explain what this key means and where it is used, so AI translation gets it right.', 'AI翻訳が正しく行われるよう、このキーの意味と使用場所を説明してください。'),
    ('dataset_images_save_failed', 'The picture setting could not be saved.', '画像の設定を保存できませんでした。'),
    ('dataset_images_unavailable', 'The picture setting could not be read.', '画像の設定を読み取れませんでした。'),
    ('dataset_kind_evidence_unavailable', 'The dataset structure could not be checked. Try again.', 'データセットの構造を確認できませんでした。もう一度お試しください。'),
    ('dataset_namespace_alias_conflict', 'This alias was disabled because several alias records use the same name. The records were preserved.', '複数のエイリアスレコードが同じ名前を使用しているため、このエイリアスは無効になりました。レコードは保持されています。'),
    ('dataset_namespace_automatic_conflict', 'This alias was disabled because another dataset reserves the automatic name. The alias record was preserved.', '別のデータセットがこの自動名を予約しているため、このエイリアスは無効になりました。エイリアスレコードは保持されています。'),
    ('dataset_namespace_conflict', 'This name already belongs to another dataset or a reserved route. Choose another name.', 'この名前は、すでに別のデータセットまたは予約済みのルートで使用されています。別の名前を選択してください。'),
    ('dataset_namespace_invalid', 'Choose a valid dataset name or alias.', '有効なデータセット名またはエイリアスを選択してください。'),
    ('dataset_namespace_real_name_conflict', 'This alias was disabled because a real dataset owns the name. The alias record was preserved.', '実際のデータセットがこの名前を使用しているため、このエイリアスは無効になりました。エイリアスレコードは保持されています。'),
    ('dataset_namespace_retry', 'Dataset names changed during this operation. Please retry.', 'この操作中にデータセット名が変更されました。もう一度お試しください。'),
    ('dataset_new_folder_cancel', 'Don''t create a new folder', '新しいフォルダーを作成しない'),
    ('dataset_new_folder_name_required', 'Name the new folder, or choose not to create one.', '新しいフォルダーの名前を入力するか、作成しないことを選択してください。'),
    ('dataset_new_folder_open', 'New folder…', '新しいフォルダー…'),
    ('dataset_new_folder_parent', 'Parent folder of the new folder', '新しいフォルダーの親フォルダー'),
    ('dataset_open', 'Open dataset', 'データセットを開く'),
    ('dataset_permissions_loading', 'Reading the rights…', '権限を読み込み中…'),
    ('dataset_permissions_save_failed', 'The rights could not be saved.', '権限を保存できませんでした。'),
    ('dataset_permissions_unavailable', 'The rights could not be read.', '権限を読み取れませんでした。'),
    ('dataset_redirect_deleted', 'The dataset has been deleted. Switched to the default view.', 'データセットは削除されました。既定の表示に切り替えました。'),
    ('dataset_redirect_deleted_named', 'Dataset $table_name has been deleted. Switched to the default view.', 'データセット $table_name は削除されました。既定の表示に切り替えました。'),
    ('dataset_redirect_missing', 'The selected view was not found. Switched to the default view.', '選択した表示が見つかりませんでした。既定の表示に切り替えました。'),
    ('dataset_redirect_missing_named', 'View $table_name was not found. Switched to the default view.', '表示 $table_name が見つかりませんでした。既定の表示に切り替えました。'),
    ('dataset_select_target', 'Choose a dataset', 'データセットを選択'),
    ('default_language', 'Default language', '既定の言語'),
    ('default_view_id', 'Default view ID', '既定の表示ID'),
    ('delete', 'Delete', '削除'),
    ('delete_field_set', 'Delete field set', '項目セットを削除'),
    ('delete_history', 'Delete chat history', 'チャット履歴を削除'),
    ('delete_selected', 'Delete selected', '選択したものを削除'),
    ('delete_selected_foreign_key', 'Delete selected foreign key', '選択した外部キーを削除'),
    ('description', 'Description', '説明'),
    ('details', 'Details', '詳細'),
    ('dev_agent_handover_report_items', 'Agent handover report items', 'エージェント引き継ぎレポートのアイテム'),
    ('dev_agent_handover_reports', 'Agent handover reports', 'エージェント引き継ぎレポート'),
    ('dev_agent_release_goal_contracts', 'Agent release goal contracts', 'エージェントのリリース目標の条件'),
    ('dev_agent_release_goals', 'Agent release goals', 'エージェントのリリース目標'),
    ('dev_agent_task_group_relations', 'Agent task group relations', 'エージェントのタスクグループの関係'),
    ('dev_agent_task_groups', 'Agent task groups', 'エージェントのタスクグループ'),
    ('dev_agent_task_queues', 'Agent task queues', 'エージェントのタスクキュー'),
    ('dev_agent_task_runs', 'Agent task runs', 'エージェントのタスク実行'),
    ('dev_agent_task_status_aborted', 'Aborted', '中止'),
    ('dev_agent_task_status_archived', 'Archived', 'アーカイブ済み'),
    ('dev_agent_task_status_awaiting_human_decision', 'Awaiting Human Decision', '人による判断待ち'),
    ('dev_agent_task_status_backlog', 'Backlog', 'バックログ'),
    ('dev_agent_task_status_backlog_later', 'Backlog / Later', 'バックログ / 後で'),
    ('dev_agent_task_status_backlog_nice_to_have', 'Backlog / Nice To Have', 'バックログ / できれば対応'),
    ('dev_agent_task_status_done', 'Done', '完了'),
    ('dev_agent_task_status_in_progress', 'In Progress', '進行中'),
    ('dev_agent_task_status_new', 'New', '新規'),
    ('dev_agent_task_status_on_hold', 'On Hold', '保留中'),
    ('dev_agent_task_status_rejected', 'Rejected', '却下'),
    ('dev_agent_task_status_to_be_deleted', 'To Be Deleted', '削除予定'),
    ('dev_agent_task_statuses', 'Agent task statuses', 'エージェントタスクのステータス'),
    ('dev_agent_task_todo_status_done', 'Done', '完了'),
    ('dev_agent_task_todo_status_needs_review', 'Needs Review', '要レビュー'),
    ('dev_agent_task_todo_status_not_applicable', 'Not Applicable', '該当なし'),
    ('dev_agent_task_todo_status_partially_done', 'Partially Done', '一部完了'),
    ('dev_agent_task_todo_status_todo', 'Todo', '未着手'),
    ('dev_agent_task_todo_statuses', 'Agent task todo statuses', 'エージェントタスクのToDoステータス'),
    ('dev_agent_task_todos', 'Agent task todos', 'エージェントタスクのToDo'),
    ('dev_agent_tasks', 'Agent tasks', 'エージェントタスク'),
    ('dev_agent_tasks_assets', 'Agent task assets', 'エージェントタスクの添付ファイル'),
    ('dev_agent_workline_reports', 'Agent workline reports', 'エージェントのワークラインレポート'),
    ('dev_agent_workline_tasks', 'Agent workline tasks', 'エージェントのワークラインタスク'),
    ('dev_agent_worklines', 'Agent worklines', 'エージェントのワークライン'),
    ('development', 'Development', '開発'),
    ('disabled', 'Disabled', '無効'),
    ('display_name', 'Display name', '表示名'),
    ('display_name_help', 'The display name is visible to other people.', '表示名は他のユーザーに表示されます。'),
    ('display_name_may_equal_login_name', 'Display name may equal login name', '表示名とログイン名の一致を許可'),
    ('display_name_may_equal_login_name_help', 'Applies to ordinary users. Administrators always use different names. Turning this off preserves existing equal names until a user changes a name.', '一般ユーザーに適用されます。管理者は常に異なる名前を使用します。この設定をオフにしても、既存の同一の名前はユーザーが名前を変更するまで維持されます。'),
    ('dokumentaatio', 'Documentation', 'ドキュメント'),
    ('dokumentaatio_assets', 'Documentation images', 'ドキュメントの画像'),
    ('dokumentaatio_assets_front_page', 'Documentation images', 'ドキュメントの画像'),
    ('dokumentaatio_front_page', 'Documentation', 'ドキュメント'),
    ('dokumentaatio_id', 'Document id', 'ドキュメントID'),
    ('dokumentaatio_name', 'Document name', 'ドキュメント名'),
    ('dokumentaatio_name (ln)', 'Document name', 'ドキュメント名'),
    ('dokumentaatio_tiketit_relation', 'Document and ticket relations', 'ドキュメントとチケットの関連'),
    ('dokumentaatio_tiketit_relation_front_page', 'Document and ticket relations', 'ドキュメントとチケットの関連'),
    ('duration_ms', 'Duration (ms)', '所要時間（ms）'),
    ('duration_unit_days', 'days', '日'),
    ('duration_unit_hours', 'hours', '時間'),
    ('duration_unit_minutes', 'minutes', '分'),
    ('duration_unit_months', 'months', 'か月'),
    ('duration_unit_seconds', 'seconds', '秒'),
    ('duration_unit_weeks', 'weeks', '週間'),
    ('duration_unit_years', 'years', '年'),
    ('edit', 'Edit', '編集'),
    ('edit_fields_view', 'Edit fields view', '項目の表示を編集'),
    ('edit_personal_field_selection', 'Return to personal selection', '個人の選択に戻す'),
    ('edit_row_permissions', 'Edit row permissions', '行の権限を編集'),
    ('edit_site_field_default', 'Edit site default', 'サイトの既定を編集'),
    ('editable_in_ui', 'Editable in UI', 'UIで編集可能'),
    ('email', 'Email', 'メールアドレス'),
    ('embedding_enable_dataset', 'Enable external embeddings for this table', 'このテーブルで外部埋め込みを有効にする'),
    ('embedding_external_fields', 'Fields sent to the external embedding provider', '外部埋め込みプロバイダーに送信する項目'),
    ('embedding_external_warning', 'When a table is enabled, its technically eligible text fields are initially selected. Clear any fields you do not want sent to the configured external embedding provider. Restricted-schema fields cannot be selected here.', 'テーブルを有効にすると、技術的に対象となるテキスト項目が最初から選択されます。設定済みの外部埋め込みプロバイダーに送信したくない項目は、選択を解除してください。制限付きスキーマの項目はここでは選択できません。'),
    ('embedding_field_policy_saved', 'Embedding settings saved and refresh queued', '埋め込み設定を保存し、更新をキューに追加しました'),
    ('embedding_refresh_done', 'Embeddings refreshed', '埋め込みを更新しました'),
    ('embedding_refresh_field_policy_unavailable', 'The field selection could not be read', '項目の選択を読み取れませんでした'),
    ('embedding_refresh_loading', 'Loading…', '読み込み中…'),
    ('embedding_refresh_no_eligible_fields', 'No eligible text fields', '対象となるテキスト項目がありません'),
    ('embedding_refresh_rows_to_process', 'Rows to process: $count', '処理する行：$count'),
    ('embedding_refresh_start', 'Start embedding', '埋め込みを開始'),
    ('embedding_save_field_policy', 'Save embedding settings', '埋め込み設定を保存'),
    ('embedding_status_automatic_on', 'Yes', 'はい'),
    ('embedding_status_blocker_no_approved_fields', 'No – no fields are approved for sending', 'いいえ – 送信が許可された項目がありません'),
    ('embedding_status_blocker_no_embedding_storage', 'No – the dataset has no embeddings', 'いいえ – データセットに埋め込みがありません'),
    ('embedding_status_blocker_provider_sending_disabled', 'No – external embeddings are not enabled for this table', 'いいえ – このテーブルでは外部埋め込みが有効になっていません'),
    ('embedding_status_blocker_queue_unavailable', 'No – the refresh queue is missing', 'いいえ – 更新キューがありません'),
    ('embedding_status_changed_hint', 'Rows edited after their language embedding was made. The embedding may no longer match them.', '言語別の埋め込みを作成した後に編集された行です。埋め込みが現在の内容と一致していない可能性があります。'),
    ('embedding_status_column_automatic', 'Updates when a row changes', '行の変更時に更新'),
    ('embedding_status_column_changed', 'Changed since embedding', '埋め込み後に変更'),
    ('embedding_status_column_dataset', 'Dataset', 'データセット'),
    ('embedding_status_column_languages', 'Languages', '言語'),
    ('embedding_status_column_refreshed', 'Last refreshed', '最終更新日時'),
    ('embedding_status_column_rows', 'Embedded rows', '埋め込み済みの行'),
    ('embedding_status_column_state', 'State', '状態'),
    ('embedding_status_current_model', 'Current model', '現在のモデル'),
    ('embedding_status_dimensions', '$count dimensions', '$count 次元'),
    ('embedding_status_empty', 'No datasets found.', 'データセットが見つかりません。'),
    ('embedding_status_failing', '$count failing', '$count 件失敗'),
    ('embedding_status_general_embedding', 'General, all languages together', '汎用（全言語共通）'),
    ('embedding_status_intro', 'See which datasets are embedded, how completely and with which model. This view only reads.', 'どのデータセットが、どの程度、どのモデルで埋め込まれているかを確認できます。この表示は読み取り専用です。'),
    ('embedding_status_key_configured', 'API key configured', 'APIキー設定済み'),
    ('embedding_status_key_missing', 'API key missing', 'APIキー未設定'),
    ('embedding_status_loading', 'Reading the embedding status…', '埋め込みの状態を読み込み中…'),
    ('embedding_status_model', 'Model', 'モデル'),
    ('embedding_status_not_tracked', 'Not tracked', '記録なし'),
    ('embedding_status_not_tracked_hint', 'The general embedding stores no time, so its age and later row changes are unknown.', '汎用の埋め込みには時刻が保存されないため、作成時期やその後の行の変更はわかりません。'),
    ('embedding_status_orphans', '$count embeddings of deleted rows', '削除された行の埋め込み $count 件'),
    ('embedding_status_other_model', '$count made with another model', '別のモデルで作成 $count 件'),
    ('embedding_status_other_model_hint', 'These embeddings do not match the current model, so search cannot compare them. Create them again.', 'これらの埋め込みは現在のモデルと一致しないため、検索で比較できません。もう一度作成してください。'),
    ('embedding_status_pending', '$count waiting', '$count 件待機中'),
    ('embedding_status_provider', 'Provider', 'プロバイダー'),
    ('embedding_status_rows_without', '$count without an embedding', '埋め込みなし $count 件'),
    ('embedding_status_state_embedded', 'Embedded', '埋め込み済み'),
    ('embedding_status_state_none', 'Not embedded', '未埋め込み'),
    ('embedding_status_state_partial', 'Partly embedded', '一部埋め込み済み'),
    ('embedding_status_state_unavailable', 'Status unavailable', '状態を取得できません'),
    ('embedding_status_title', 'Embedding status', '埋め込みの状態'),
    ('embedding_status_unavailable', 'The embedding status could not be read.', '埋め込みの状態を読み取れませんでした。'),
    ('empty_rows', 'Empty rows', '空の行'),
    ('en', 'English', '英語'),
    ('enabled', 'Enabled', '有効'),
    ('english_name', 'English name', '英語名'),
    ('environment_development', 'Development', '開発'),
    ('environment_development_description', 'For building and changing the application.', 'アプリケーションの開発や変更に使用します。'),
    ('environment_production', 'Production', '本番'),
    ('environment_production_description', 'For real users and live data.', '実際のユーザーと本番データに使用します。'),
    ('environment_qa', 'QA', 'QA'),
    ('environment_qa_description', 'For quality assurance and release verification.', '品質保証とリリースの検証に使用します。'),
    ('environment_testing', 'Testing', 'テスト'),
    ('environment_testing_description', 'For testing in a development-like environment.', '開発に近い環境でのテストに使用します。'),
    ('error_admin_display_name_equals_login_name', 'An administrator’s display name must differ from the login name.', '管理者の表示名はログイン名と異なる必要があります。'),
    ('error_application_update_active_job_conflict', 'Another update job is already active.', '別の更新ジョブがすでに実行中です。'),
    ('error_application_update_admission_unavailable', 'The update request could not be saved. Try again later.', '更新リクエストを保存できませんでした。しばらくしてからもう一度お試しください。'),
    ('error_application_update_authorization_revoked', 'Update permission or sign-in is no longer valid.', '更新権限またはログインが無効になりました。'),
    ('error_application_update_decision_conflict', 'A decision is already queued for this update evidence.', 'この更新の確認結果に対する判断がすでにキューに入っています。'),
    ('error_application_update_decision_not_found', 'The update decision was not found.', '更新の判断が見つかりませんでした。'),
    ('error_application_update_decision_replayed', 'This decision was already consumed.', 'この判断はすでに処理されています。'),
    ('error_application_update_executor_unavailable', 'The update executor is unavailable.', '更新の実行サービスを利用できません。'),
    ('error_application_update_idempotency_conflict', 'This request key was already used with different details.', 'このリクエストキーは、すでに別の内容で使用されています。'),
    ('error_application_update_invalid_request', 'The update request is invalid.', '更新リクエストが無効です。'),
    ('error_application_update_job_not_found', 'The update job was not found.', '更新ジョブが見つかりませんでした。'),
    ('error_application_update_offer_conflict', 'The offered release changed. Review it again.', '提示されたリリースが変更されました。もう一度確認してください。'),
    ('error_application_update_preflight_refused', 'Update preflight refused this release.', '更新の事前チェックでこのリリースが拒否されました。'),
    ('error_application_update_proof_expired', 'The proof expired. Authenticate again.', '確認情報の有効期限が切れました。もう一度認証してください。'),
    ('error_application_update_proof_replayed', 'The proof is invalid for this action or has already been used.', 'この確認情報はこの操作には無効か、すでに使用されています。'),
    ('error_application_update_queue_expired', 'The queued request expired. Authenticate again.', '待機中のリクエストの有効期限が切れました。もう一度認証してください。'),
    ('error_application_update_rate_limited', 'Too many authentication attempts. Try again later.', '認証の試行回数が多すぎます。しばらくしてからもう一度お試しください。'),
    ('error_application_update_reauthentication_refused', 'Password and configured factor verification failed.', 'パスワードと設定済みの追加認証要素の確認に失敗しました。'),
    ('error_application_update_self_grant', 'You cannot grant yourself application-update permission.', '自分自身にアプリケーションの更新権限を付与することはできません。'),
    ('error_application_update_stale_decision', 'Update decision evidence changed or expired.', '更新の判断根拠が変更されたか、有効期限が切れました。'),
    ('error_creator_column_not_editable', 'The row''s creator cannot be changed.', '行の作成者は変更できません。'),
    ('error_identity_edit_requires_administrator', 'Only an administrator may edit account and permission data in this editor.', 'このエディターでアカウントと権限のデータを編集できるのは管理者のみです。'),
    ('error_internal_table_not_droppable', 'This is an internal application table and cannot be deleted.', 'これはアプリケーションの内部テーブルのため、削除できません。'),
    ('error_message', 'Error message', 'エラーメッセージ'),
    ('error_owner_column_not_editable', 'The row''s owner cannot be changed by editing. Ownership is transferred as a maintenance action.', '行の所有者は編集では変更できません。所有権の移転はメンテナンス操作として行います。'),
    ('error_owner_column_protected', 'The creator and owner columns cannot be deleted, renamed or changed, and their user reference cannot be removed or duplicated.', '作成者列と所有者列は、削除、名前の変更、変更のいずれもできません。また、そのユーザー参照を削除したり重複させたりすることもできません。'),
    ('error_relation_reference_missing', 'A referenced row is missing the value needed for this link. No rows were saved.', '参照先の行に、このリンクに必要な値がありません。行は保存されませんでした。'),
    ('error_reserved_owner_column', 'The column names created_by and owner_id are reserved for the creator and owner. Leave them out, or give them an integer type without a default value; they can only reference users.', '列名 created_by と owner_id は作成者と所有者用に予約されています。これらを省略するか、既定値のない整数型にしてください。これらの列はユーザーのみを参照できます。'),
    ('error_row_owner_setting_fixed', 'This dataset''s owner column is fixed and cannot be changed in the settings.', 'このデータセットの所有者列は固定されているため、設定から変更することはできません。'),
    ('error_runtime_grant_policy_blocked', 'Permissions could not be saved because a dataset or its dependencies need a permission-policy review.', 'データセットまたはその依存関係で権限ポリシーの確認が必要なため、権限を保存できませんでした。'),
    ('error_runtime_grant_policy_busy', 'Another permission change is still being saved. Try again in a moment.', '別の権限変更を保存しています。しばらくしてからもう一度お試しください。'),
    ('error_runtime_grant_privilege_managed', 'Change this runtime role''s permissions through group and dataset rights.', 'このランタイムロールの権限は、グループとデータセットの権限設定から変更してください。'),
    ('error_setting_boolean_invalid', 'Choose a boolean setting: enabled or disabled.', '有効または無効のいずれかを選択してください。'),
    ('error_setting_duration_invalid', 'Enter an allowed time unit and a whole number within its limits.', '許可された時間単位と、その範囲内の整数を入力してください。'),
    ('error_trigger_actor_column', 'An automation cannot set a row''s creator or owner; they always come from the person making the request.', 'オートメーションでは行の作成者や所有者を設定できません。これらは常にリクエストを行ったユーザーになります。'),
    ('error_trigger_source_dataset_missing', 'The automation source dataset does not exist.', 'オートメーションのソースデータセットが存在しません。'),
    ('error_trigger_target_dataset_missing', 'The automation target dataset does not exist.', 'オートメーションのターゲットデータセットが存在しません。'),
    ('error_user_display_name_equals_login_name', 'On this site the display name must differ from the login name.', 'このサイトでは、表示名はログイン名と異なる必要があります。'),
    ('excluded', 'excluded', '除外'),
    ('external_embedding_allowed', 'Allowed for external embeddings', '外部埋め込みを許可'),
    ('external_embedding_enabled', 'External embeddings enabled', '外部埋め込み有効'),
    ('external_embedding_policy_configured', 'Embedding field policy configured', '埋め込み項目ポリシー設定済み'),
    ('external_order_id', 'External order ID', '外部注文ID'),
    ('fallback_language', 'Fallback language', 'フォールバック言語'),
    ('fallback_language_code', 'Fallback language', 'フォールバック言語'),
    ('favorite_add', 'Add to favorites', 'お気に入りに追加'),
    ('favorite_remove', 'Remove from favorites', 'お気に入りから削除'),
    ('favorite_save_failed', 'The favorite could not be saved. Try again.', 'お気に入りを保存できませんでした。もう一度お試しください。'),
    ('favorites_heading', 'Favorites', 'お気に入り'),
    ('fco_number', 'FCO number', 'FCO番号'),
    ('fi', 'Finnish', 'フィンランド語'),
    ('field_set_assignment_unavailable', 'The saved field collection is unavailable. The server''s safe field selection remains in use.', '保存済みの項目セットを利用できません。サーバーの安全な項目選択が引き続き使用されます。'),
    ('field_set_editing_site_default', 'Editing site default (shared collections only)', 'サイトの既定を編集中（共有セットのみ）'),
    ('field_set_fields_placeholder', 'Fields in collection', 'セット内の項目'),
    ('field_set_inheritance_restored', 'Personal override removed', '個人の上書き設定を削除しました'),
    ('field_set_owner_personal', 'Personal', '個人'),
    ('field_set_source_group', 'Group default in use', 'グループの既定を使用中'),
    ('field_set_source_metadata', 'Metadata default in use', 'メタデータの既定を使用中'),
    ('field_set_source_personal', 'Personal override in use', '個人の上書き設定を使用中'),
    ('field_set_source_site', 'Site default in use', 'サイトの既定を使用中'),
    ('field_sets', 'Field sets', '項目セット'),
    ('fields_selected', 'fields selected', '項目を選択済み'),
    ('filename', 'Filename', 'ファイル名'),
    ('fill_all_fields', 'Fill all fields', 'すべての項目を入力してください'),
    ('filter_mode_condition_expression', 'Condition or expression', '条件または式'),
    ('filter_mode_exact_value', 'Exact value', '完全一致'),
    ('filter_mode_range', 'Range', '範囲'),
    ('filterbar_add_manage_content', 'Add & manage content', 'コンテンツの追加と管理'),
    ('filterbar_filter_results', 'Filter results', '結果をフィルター'),
    ('filterbar_hide_search', 'Hide search', '検索を非表示'),
    ('filterbar_move_down', 'Move down', '下へ移動'),
    ('filterbar_move_up', 'Move up', '上へ移動'),
    ('filterbar_order_help', 'Everyone sees the shared order. Your own order applies to all your datasets on this site. The shared order is copied only when you choose your own order. An ordinary user''s own order requires the site''s permission.', '共有の並び順はすべてのユーザーに表示されます。自分の並び順は、このサイト上のすべてのデータセットに適用されます。共有の並び順は、自分の並び順を選択したときにのみコピーされます。一般ユーザーが自分の並び順を使用するには、サイトの許可が必要です。'),
    ('filterbar_order_own', 'Own order', '自分の並び順'),
    ('filterbar_order_shared', 'Shared order', '共有の並び順'),
    ('filterbar_order_title', 'Section order', 'セクションの並び順'),
    ('filterbar_own_allow', 'Allow ordinary users to use their own order', '一般ユーザーに自分の並び順の使用を許可'),
    ('filterbar_own_allow_help', 'Administrators can always use their own order. Only administrators or explicitly authorized users can change the shared order.', '管理者は常に自分の並び順を使用できます。共有の並び順を変更できるのは、管理者または明示的に許可されたユーザーのみです。'),
    ('filterbar_preferences', 'Filter bar settings', 'フィルターバーの設定'),
    ('filterbar_select_visible_fields', 'Select visible fields', '表示する項目を選択'),
    ('filterbar_show_search', 'Show search', '検索を表示'),
    ('filterbar_style_and_colors', 'Display settings', '表示設定'),
    ('filterbar_view_content_as', 'View content as…', 'コンテンツの表示形式…'),
    ('filterbar_visibility_dataset', 'Remember per dataset', 'データセットごとに記憶'),
    ('filterbar_visibility_help', 'Shared memory starts from the bar in use and keeps its visibility when you change datasets. Per-dataset memory restores that dataset’s choice in one transition. Without memory, the current state is kept, or the dataset default on a first visit.', '共有の記憶は使用中のバーの状態から始まり、データセットを切り替えても表示状態を維持します。データセットごとの記憶では、そのデータセットで選んだ状態が1回の切り替えで復元されます。記憶を使用しない場合は現在の状態が維持され、初回訪問時はデータセットの既定が使用されます。'),
    ('filterbar_visibility_shared', 'Shared for all datasets', 'すべてのデータセットで共有'),
    ('filterbar_visibility_title', 'Visibility memory', '表示状態の記憶'),
    ('filterbar_visible_by_default', 'Filter bar visible by default', 'フィルターバーを既定で表示'),
    ('filterest', 'Filterest', 'Filterest'),
    ('filters', 'Filters', 'フィルター'),
    ('first_run_admin_creation_failed', 'The administrator could not be created. No setup changes were saved.', '管理者を作成できませんでした。設定の変更は保存されていません。'),
    ('first_run_admin_description', 'Choose the site name and administrator credentials for this installation. Email is also used for account recovery and messages.', 'このインストールのサイト名と管理者の認証情報を選択してください。メールアドレスはアカウントの復旧やメッセージにも使用されます。'),
    ('first_run_admin_submit', 'Create administrator', '管理者を作成'),
    ('first_run_admin_title', 'Create the first administrator', '最初の管理者を作成'),
    ('first_run_email_invalid', 'Enter a valid email address.', '有効なメールアドレスを入力してください。'),
    ('first_run_environment_invalid', 'Choose an environment.', '環境を選択してください。'),
    ('first_run_environment_legend', 'Environment', '環境'),
    ('first_run_fixed_pin_invalid', 'Use 4–8 digits for the fixed PIN.', '固定PINには4～8桁の数字を使用してください。'),
    ('first_run_fixed_pin_mismatch', 'The fixed PIN values do not match.', '固定PINが一致しません。'),
    ('first_run_name_choice_invalid', 'Choose whether ordinary users may use equal names.', '一般ユーザーが同じ名前を使用できるかどうかを選択してください。'),
    ('first_run_password_invalid', 'Use a password containing 12–128 characters.', '12～128文字のパスワードを使用してください。'),
    ('first_run_password_mismatch', 'The passwords do not match.', 'パスワードが一致しません。'),
    ('first_run_postmark_required', 'Email verification requires POSTMARK_API_KEY and EMAIL_FROM_ADDRESS in the protected environment file.', 'メール認証を使用するには、保護された環境ファイルに POSTMARK_API_KEY と EMAIL_FROM_ADDRESS を設定する必要があります。'),
    ('first_run_section_credentials', 'Credentials', '認証情報'),
    ('first_run_section_settings', 'Environment', '環境'),
    ('first_run_settings_description', 'Choose how this installation is used and how the first administrator verifies sign-ins.', 'このインストールの用途と、最初の管理者がログインを確認する方法を選択してください。'),
    ('first_run_settings_title', 'Set up your workspace', 'ワークスペースを設定'),
    ('first_run_setup_code', 'Setup code', 'セットアップコード'),
    ('first_run_setup_code_help', 'Enter the setup code from the server log or the installation or recovery output.', 'サーバーログ、またはインストールや復旧の出力に表示されたセットアップコードを入力してください。'),
    ('first_run_site_name', 'Site name', 'サイト名'),
    ('first_run_site_name_invalid', 'Enter a site name containing 1–100 characters.', '1～100文字のサイト名を入力してください。'),
    ('first_run_totp_invalid', 'Confirm the authenticator setup with a valid current code.', '現在の有効なコードを入力して、認証アプリの設定を確認してください。'),
    ('first_run_username_invalid', 'Use 3–64 characters: letters, numbers, dots, underscores, or hyphens.', '3～64文字で入力してください（英字、数字、ドット、アンダースコア、ハイフンを使用できます）。'),
    ('first_run_verification_invalid', 'Choose a sign-in verification method.', 'ログインの確認方法を選択してください。'),
    ('first_run_verification_legend', 'Sign-in verification', 'ログインの確認'),
    ('first_run_welcome', 'Welcome to Filterest!', 'Filterestへようこそ！'),
    ('fix_media_subfolders', 'Fix media subfolders', 'メディアのサブフォルダーを修正'),
    ('fixed_pin', 'Fixed PIN', '固定PIN'),
    ('fk_cache_triggers', 'Foreign-key cache triggers', '外部キーキャッシュのトリガー'),
    ('fk_display_column', 'FK display column', '外部キーの表示列'),
    ('folder_description', 'Folder description', 'フォルダーの説明'),
    ('folder_id', 'Folder ID', 'フォルダーID'),
    ('folder_name', 'Folder name', 'フォルダー名'),
    ('foreign_key_added_successfully', 'Foreign key added successfully', '外部キーを追加しました'),
    ('foreign_key_deleted_successfully', 'Foreign key deleted successfully', '外部キーを削除しました'),
    ('foreign_keys', 'Foreign keys', '外部キー'),
    ('forgot_password', 'Forgot password?', 'パスワードをお忘れですか？'),
    ('form_sections', 'Form sections', 'フォームのセクション'),
    ('front_page', 'Home', 'ホーム'),
    ('front_page_add_block', 'Add block', 'ブロックを追加'),
    ('front_page_background', 'Background image or video', '背景画像または動画'),
    ('front_page_background_error', 'The saved background setting is invalid. Replace or remove it.', '保存された背景設定が無効です。置き換えるか削除してください。'),
    ('front_page_background_help', 'One background for the site. PNG, JPEG or WebP under 10 MiB; MP4 or WebM under 50 MiB. Set its focal point as percentages.', 'サイト全体で1つの背景を使用します。PNG、JPEG、WebP（10 MiB未満）、MP4、WebM（50 MiB未満）に対応しています。焦点の位置をパーセントで指定してください。'),
    ('front_page_background_invalid', 'Choose a PNG, JPEG or WebP image (under 10 MiB) or an MP4 or WebM video (under 50 MiB).', 'PNG、JPEG、WebP形式の画像（10 MiB未満）、またはMP4、WebM形式の動画（50 MiB未満）を選択してください。'),
    ('front_page_background_picker_help', 'Paste a provider photo-page URL to choose a shared Home background for the site.', '写真サービスの写真ページのURLを貼り付けて、サイト共通のホームの背景を選択してください。'),
    ('front_page_background_save_failed', 'The background could not be saved. Check the file and try again.', '背景を保存できませんでした。ファイルを確認して、もう一度お試しください。'),
    ('front_page_blocks_help', 'Up to 20 blocks, each showing 1–20 newest rows. An empty list restores the default.', '最大20ブロックまで追加でき、各ブロックに最新の行を1～20件表示できます。リストを空にすると既定に戻ります。'),
    ('front_page_blocks_invalid', 'Choose up to 20 different datasets that support newest-row sorting.', '新しい順の並べ替えに対応した異なるデータセットを、最大20件選択してください。'),
    ('front_page_button_shows_site_name', 'Site name on the Home button', 'ホームボタンにサイト名を表示'),
    ('front_page_choose_user', 'Choose a user from the home scope menu.', 'ホームの対象メニューからユーザーを選択してください。'),
    ('front_page_common', 'Common home', '共通ホーム'),
    ('front_page_copy_common', 'Copy common', '共通ホームをコピー'),
    ('front_page_default_not_saved', 'Default list, not saved', '既定のリスト（未保存）'),
    ('front_page_discard', 'Discard changes', '変更を破棄'),
    ('front_page_discard_changes', 'Discard unsaved changes?', '保存されていない変更を破棄しますか？'),
    ('front_page_enabled', 'Separate home page', '独立したホームページ'),
    ('front_page_find_user', 'Find a user by display name', '表示名でユーザーを検索'),
    ('front_page_focal_invalid', 'Focal point values must be from 0 to 100 percent.', '焦点の値は0～100パーセントの範囲で指定してください。'),
    ('front_page_focal_x', 'Focal point from the left (%)', '焦点の位置：左から（%）'),
    ('front_page_focal_y', 'Focal point from the top (%)', '焦点の位置：上から（%）'),
    ('front_page_hero', 'Home title, slogan and description', 'ホームのタイトル、スローガン、説明'),
    ('front_page_hero_help', 'An empty title uses the site name. Slogan and description may be empty, multi-line or used together. Empty text is hidden.', 'タイトルが空の場合はサイト名が使用されます。スローガンと説明は、空欄、複数行、両方の併用のいずれも可能です。空のテキストは表示されません。'),
    ('front_page_hidden_for_user', 'This user cannot read this dataset', 'このユーザーはこのデータセットを閲覧できません'),
    ('front_page_inherits', 'Inherits common home', '共通ホームを継承'),
    ('front_page_limit_invalid', 'The row limit must be a whole number from 1 to 20.', '行数の上限は1～20の整数で指定してください。'),
    ('front_page_load_failed', 'Home could not be loaded. Try again.', 'ホームを読み込めませんでした。もう一度お試しください。'),
    ('front_page_loaded', 'Home settings loaded.', 'ホームの設定を読み込みました。'),
    ('front_page_move_down', 'Move down', '下へ移動'),
    ('front_page_move_up', 'Move up', '上へ移動'),
    ('front_page_no_results', 'No results', '結果なし'),
    ('front_page_no_users', 'No users found by that display name.', 'その表示名のユーザーは見つかりませんでした。'),
    ('front_page_open', 'Open Home', 'ホームを開く'),
    ('front_page_refresh_failed', 'Changes were saved, but settings could not be loaded. Reload before saving again.', '変更は保存されましたが、設定を読み込めませんでした。もう一度保存する前に再読み込みしてください。'),
    ('front_page_reload', 'Reload', '再読み込み'),
    ('front_page_remove_background', 'Remove background', '背景を削除'),
    ('front_page_remove_block', 'Remove block', 'ブロックを削除'),
    ('front_page_reset', 'Reset to common', '共通ホームにリセット'),
    ('front_page_result_limit', 'Row limit', '行数の上限'),
    ('front_page_save_conflict', 'Home changed. Reload before saving.', 'ホームが変更されました。保存する前に再読み込みしてください。'),
    ('front_page_save_failed', 'Home settings could not be saved. Your changes are still in the form.', 'ホームの設定を保存できませんでした。変更内容はフォームに残っています。'),
    ('front_page_search_close', 'Close search', '検索を閉じる'),
    ('front_page_search_failed', 'Search could not be completed. Try again.', '検索を完了できませんでした。もう一度お試しください。'),
    ('front_page_search_no_results', 'No results', '結果なし'),
    ('front_page_search_searching', 'Searching…', '検索中…'),
    ('front_page_search_site', 'Search the site', 'サイトを検索'),
    ('front_page_search_title', 'Search', '検索'),
    ('front_page_settings', 'Home settings', 'ホームの設定'),
    ('front_page_show_all', 'Show all', 'すべて表示'),
    ('front_page_show_blocks', 'Show Home boxes', 'ホームのボックスを表示'),
    ('front_page_upload_background', 'Choose a background image or video', '背景画像または動画を選択'),
    ('front_page_user_scope', 'User home', 'ユーザーのホーム'),
    ('front_page_user_search_failed', 'User search failed. Try again.', 'ユーザーを検索できませんでした。もう一度お試しください。'),
    ('full_name', 'Full name', '氏名'),
    ('function_id', 'Function ID', '機能ID'),
    ('functions_and_rights', 'Functions and rights', '機能と権限'),
    ('generation', 'Generation', '世代'),
    ('geography_columns', 'Geography columns', '地理列'),
    ('geometry_columns', 'Geometry columns', 'ジオメトリ列'),
    ('group_id', 'Group ID', 'グループID'),
    ('handler_name', 'Handler name', 'ハンドラー名'),
    ('header', 'Header', 'ヘッダー'),
    ('hidden', 'Hidden', '非表示'),
    ('hidden_everywhere', 'Hidden everywhere', 'すべての場所で非表示'),
    ('hidden_on_card', 'Hidden on cards', 'カードで非表示'),
    ('hide_everywhere', 'Hide everywhere', 'すべての場所で非表示にする'),
    ('hide_false_null_on_big_crd', 'Hide false/null on big card', '大きいカードで偽/空の値を非表示'),
    ('hide_false_null_on_sml_crd', 'Hide false/null on small card', '小さいカードで偽/空の値を非表示'),
    ('hide_in_filter_panel', 'Hide in filter panel', 'フィルターパネルで非表示'),
    ('hide_on_bg_crd_if_not_own', 'Hide on big card if not own', '自分のものでない場合は大きいカードで非表示'),
    ('hide_on_small_card', 'Hide on small card', '小さいカードで非表示'),
    ('http_method', 'HTTP method', 'HTTPメソッド'),
    ('icon_key', 'Icon key', 'アイコンキー'),
    ('id', 'ID', 'ID'),
    ('image_clipboard_empty', 'The clipboard is empty. Copy a photo-page URL or enter it in the field.', 'クリップボードが空です。写真ページのURLをコピーするか、欄に入力してください。'),
    ('image_clipboard_help', 'You can paste the URL directly into the field. Your browser may ask for a separate Paste confirmation when using the button.', 'URLは欄に直接貼り付けることができます。ボタンを使用すると、ブラウザーが貼り付けの確認を別途求める場合があります。'),
    ('image_clipboard_unavailable', 'The clipboard could not be read. Paste the photo-page URL into the field and choose Preview.', 'クリップボードを読み取れませんでした。写真ページのURLを欄に貼り付けて、「プレビュー」を選択してください。'),
    ('image_preview_failed', 'The image preview failed. Check the photo-page URL and try again.', '画像のプレビューに失敗しました。写真ページのURLを確認して、もう一度お試しください。'),
    ('image_provider_unavailable', 'The image provider is not available right now. Please try again later.', '画像提供サービスは現在利用できません。しばらくしてからもう一度お試しください。'),
    ('image_provider_unsupported', 'This image provider is not supported. Use one of the providers listed above.', 'この画像提供サービスには対応していません。上記のいずれかのサービスを使用してください。'),
    ('image_source_picker_help', 'Paste an Unsplash, Pexels, or Pixabay photo-page URL. The image and its credit will be saved only with this new row.', 'Unsplash、Pexels、またはPixabayの写真ページのURLを貼り付けてください。画像とそのクレジットは、この新しい行にのみ保存されます。'),
    ('image_source_url', 'Image page URL', '画像ページのURL'),
    ('image_source_url_invalid', 'Enter a complete HTTPS photo-page URL.', 'HTTPSで始まる完全な写真ページのURLを入力してください。'),
    ('insert_expln_langkey', 'Insert explanation', '説明を挿入'),
    ('insert_new_source_with_target', 'Insert new source with target', 'ターゲット付きで新しいソースを挿入'),
    ('insert_new_target_with_source', 'Insert new target with source', 'ソース付きで新しいターゲットを挿入'),
    ('insertable', 'Insertable', '挿入可能'),
    ('instance_id', 'Instance ID', 'インスタンスID'),
    ('int_value', 'Integer value', '整数値'),
    ('invalid_publication_details', 'Check the publication version and description length.', '公開バージョンと説明の長さを確認してください。'),
    ('invalid_publication_target_date', 'The target date must be a valid calendar date.', '目標日は有効な日付である必要があります。'),
    ('invalid_publication_text', 'Remove the NUL control character (U+0000) from the publication text.', '公開テキストからNUL制御文字（U+0000）を削除してください。'),
    ('invalid_publication_time', 'Publication time requires a timezone and published state.', '公開日時にはタイムゾーンと公開済みの状態が必要です。'),
    ('ip_address', 'IP address', 'IPアドレス'),
    ('is_about_table', 'Is about table', '概要テーブル'),
    ('is_current_project', 'Is current project', '現在のプロジェクト'),
    ('is_default', 'Is default', '既定'),
    ('is_enabled', 'Enabled on site', 'サイトで有効'),
    ('is_filterable', 'Filterable', 'フィルター可能'),
    ('is_hidden', 'Is hidden', '非表示'),
    ('is_main_table', 'Is main table', 'メインテーブル'),
    ('is_multilingual', 'Is multilingual', '多言語'),
    ('is_removable', 'Is removable', '削除可能'),
    ('is_supported', 'Supported in view', '表示で対応'),
    ('json_value', 'JSON value', 'JSON値'),
    ('key', 'Key', 'キー'),
    ('keywords', 'Keywords', 'キーワード'),
    ('keywords_static', 'Keywords', 'キーワード'),
    ('kind_config', 'Kind relationships and settings', '種類の関係と設定'),
    ('kind_version', 'Kind contract version', '種類契約のバージョン'),
    ('kohdetiimi', 'Target team', '対象チーム'),
    ('kuva', 'Image', '画像'),
    ('kuvaus', 'Description', '説明'),
    ('label_value_layout', 'Field label and value layout', '項目のラベルと値のレイアウト'),
    ('label_value_layout_auto', 'Automatic', '自動'),
    ('label_value_layout_help', 'Label and value layout is the shared column default for card and article detail fields. It does not change field placement or visibility. Current default preserves the previous behavior of each view.', 'ラベルと値のレイアウトは、カードと記事の詳細項目に共通する列の既定値です。項目の配置や表示・非表示は変わりません。「現在の既定」を選ぶと、各表示の以前の動作が維持されます。'),
    ('label_value_layout_inherit', 'Current default', '現在の既定'),
    ('label_value_layout_inline', 'Side by side', '横並び'),
    ('label_value_layout_readback_failed', 'The saved setting could not be verified. Reload the settings.', '保存した設定を確認できませんでした。設定を再読み込みしてください。'),
    ('label_value_layout_stacked', 'Stacked', '縦並び'),
    ('lang', 'Language', '言語'),
    ('lang_key', 'Key', 'キー'),
    ('lang_key_id', 'Language key ID', '言語キーID'),
    ('lang_key_type', 'Language key type', '言語キーの種類'),
    ('language', 'Language', '言語'),
    ('language_code', 'Language code', '言語コード'),
    ('last_error_code', 'Last error code', '最新のエラーコード'),
    ('last_seen', 'Last seen', '最終アクセス日時'),
    ('lease_expires_at', 'Lease expires at', 'リースの有効期限'),
    ('lease_token', 'Lease token', 'リーストークン'),
    ('link', 'Link', 'リンク'),
    ('load_failed', 'Loading failed.', '読み込みに失敗しました。'),
    ('locality', 'Locality', '市区町村'),
    ('login', 'Login', 'ログイン'),
    ('login_name', 'Login name', 'ログイン名'),
    ('login_name_change_failed', 'The login name could not be changed. Try again.', 'ログイン名を変更できませんでした。もう一度お試しください。'),
    ('login_name_change_help', 'Enter your current password. Your other sign-ins end after the name changes.', '現在のパスワードを入力してください。名前の変更後、他の端末でのログインは終了します。'),
    ('login_name_change_notice_body', 'Your account’s login name has changed. If you did not make this change, contact the site administrator.', 'アカウントのログイン名が変更されました。この変更に心当たりがない場合は、サイト管理者に連絡してください。'),
    ('login_name_change_notice_subject', 'Your login name has changed', 'ログイン名が変更されました'),
    ('login_name_change_rate_limited', 'You may try to change the login name three times in five minutes. Wait before trying again.', 'ログイン名の変更は5分間に3回まで試行できます。しばらく待ってから、もう一度お試しください。'),
    ('login_name_change_use_profile', 'Change your own login name in your profile using your current password.', 'ご自身のログイン名は、プロフィールで現在のパスワードを使って変更してください。'),
    ('login_name_changed', 'Login name changed.', 'ログイン名を変更しました。'),
    ('login_name_exists', 'The login name is already in use.', 'このログイン名はすでに使用されています。'),
    ('login_name_fixed', 'This program account has a fixed login name.', 'このプログラムアカウントのログイン名は固定されています。'),
    ('login_name_help', 'The login name is used only to sign in. Other people cannot see it.', 'ログイン名はログインにのみ使用されます。他のユーザーには表示されません。'),
    ('login_name_invalid', 'Start the login name with a letter or number. Use only letters, numbers, underscores, dots or hyphens.', 'ログイン名は文字または数字で始めてください。使用できるのは文字、数字、アンダースコア、ピリオド、ハイフンのみです。'),
    ('login_name_or_email', 'Login name or email', 'ログイン名またはメールアドレス'),
    ('login_name_reserved', 'This login name is reserved for the system.', 'このログイン名はシステム用に予約されています。'),
    ('logout', 'Logout', 'ログアウト'),
    ('logs', 'Logs', 'ログ'),
    ('maarapaiva', 'Due date', '期日'),
    ('main_group_id', 'Main group ID', 'メイングループID'),
    ('maintenance', 'Maintenance', 'メンテナンス'),
    ('manage_table_settings_need_attention', 'The columns were saved. One dataset setting still needs attention — see the message in the form.', '列は保存されました。データセットの設定が1つ、まだ対応を必要としています。フォームのメッセージを確認してください。'),
    ('manage_table_short', 'Manage', '管理'),
    ('mandatory', 'Mandatory', '必須'),
    ('media_library_choose', 'Use an existing image', '既存の画像を使用'),
    ('media_library_clear', 'Clear selection', '選択をクリア'),
    ('media_library_close', 'Close image list', '画像一覧を閉じる'),
    ('media_library_empty', 'No reusable images were found.', '再利用できる画像が見つかりませんでした。'),
    ('media_library_loading', 'Loading images…', '画像を読み込み中…'),
    ('media_library_next', 'More images', 'さらに画像を表示'),
    ('media_library_scope', 'Choose an image from this dataset. Its current captions are copied when you save the row.', 'このデータセットの画像を選択してください。行を保存すると、現在のキャプションもコピーされます。'),
    ('media_library_selected', 'Selected image', '選択した画像'),
    ('media_library_unavailable', 'This image cannot be reused with these permissions.', '現在の権限では、この画像を再利用できません。'),
    ('messages', 'Messages', 'メッセージ'),
    ('metadata', 'Metadata', 'メタデータ'),
    ('method', 'Method', 'メソッド'),
    ('mgmt_helpers', 'Management helpers', '管理用ヘルパー'),
    ('missing_media_check', 'Missing media files', '欠落しているメディアファイル'),
    ('missing_media_check_all_present', 'Every checked file was found on disk.', 'チェックしたすべてのファイルがディスク上に見つかりました。'),
    ('missing_media_check_app_version', 'Application version', 'アプリケーションのバージョン'),
    ('missing_media_check_card_list_truncated', 'Only the first $count of these are listed.', 'このうち最初の$count件のみを表示しています。'),
    ('missing_media_check_card_pass_incomplete', 'The card picture check stopped before it had read every picture field, so some card pictures were not checked. The row limit, the time limit or an error shown in the details below stopped it.', 'カード画像のチェックは、すべての画像項目を読み取る前に停止したため、一部のカード画像はチェックされていません。停止の原因は、行数の上限、時間の上限、または下の詳細に表示されているエラーです。'),
    ('missing_media_check_card_pictures_checked', 'Card pictures checked', 'チェックしたカード画像'),
    ('missing_media_check_column_checked', 'Checked', 'チェック済み'),
    ('missing_media_check_column_complete', 'Fully checked', 'すべてチェック済み'),
    ('missing_media_check_column_dataset', 'Dataset', 'データセット'),
    ('missing_media_check_column_missing', 'Missing', '欠落'),
    ('missing_media_check_column_planned', 'Planned', '予定'),
    ('missing_media_check_column_rows', 'Rows', '行数'),
    ('missing_media_check_column_unused', 'No recognised reference', '認識された参照なし'),
    ('missing_media_check_datasets_checked', 'Datasets checked', 'チェックしたデータセット'),
    ('missing_media_check_datasets_exceed_budget', 'There are more datasets than the work limit allows rows, so some datasets were not checked at all. Raise the limit.', 'データセットの数が作業上限で許可される行数を超えているため、一部のデータセットはまったくチェックされていません。上限を引き上げてください。'),
    ('missing_media_check_db_version', 'Database version', 'データベースバージョン'),
    ('missing_media_check_description', 'Checks whether the pictures and attachments that rows use are still on disk. It repairs nothing and deletes nothing; it only reports what is missing.', '行で使用されている画像や添付ファイルが、まだディスク上にあるかどうかをチェックします。修復や削除は一切行わず、欠落しているものを報告するだけです。'),
    ('missing_media_check_details', 'Details of the last check', '前回のチェックの詳細'),
    ('missing_media_check_disabled', 'The check is switched off in the settings.', 'チェックは設定で無効になっています。'),
    ('missing_media_check_enabled_setting', 'Check switched on', 'チェックを有効にする'),
    ('missing_media_check_errors', 'Errors', 'エラー'),
    ('missing_media_check_estimated', 'estimated', '推定'),
    ('missing_media_check_exact_count_setting', 'Rows counted exactly in one dataset, at most', '1つのデータセットで正確にカウントする最大行数'),
    ('missing_media_check_kept_card_pictures', 'Card pictures kept from another row''s folder', '別の行のフォルダーから保持されているカード画像'),
    ('missing_media_check_kept_card_pictures_explanation', 'Such a card picture stays on its card, even when the row has pictures of its own, until an administrator clears the card picture field.', 'このようなカード画像は、行に独自の画像がある場合でも、管理者がカード画像の項目をクリアするまでカードに表示され続けます。'),
    ('missing_media_check_last_run', 'Last check', '前回のチェック'),
    ('missing_media_check_legacy_filename', 'retired filename form', '旧形式のファイル名'),
    ('missing_media_check_max_reported_missing_setting', 'Missing files listed, at most', '一覧表示する欠落ファイルの最大数'),
    ('missing_media_check_max_reported_unused_setting', 'Files no recognised reference uses, listed at most', '一覧表示する、認識された参照のないファイルの最大数'),
    ('missing_media_check_max_rows_setting', 'Row limit for one run', '1回の実行あたりの行数上限'),
    ('missing_media_check_max_seconds_setting', 'Time limit in seconds', '時間の上限（秒）'),
    ('missing_media_check_min_rows_setting', 'Rows checked at least in each dataset', '各データセットでチェックする最小行数'),
    ('missing_media_check_minimum_not_met', 'The row limit was too small to check the minimum number of rows in every dataset.', '行数の上限が小さすぎたため、すべてのデータセットで最小行数をチェックできませんでした。'),
    ('missing_media_check_missing_card_pictures', 'Missing card pictures', '欠落しているカード画像'),
    ('missing_media_check_missing_files', 'Missing files', '欠落しているファイル'),
    ('missing_media_check_missing_list_truncated', 'Only the first $count missing files are listed.', '欠落しているファイルのうち、最初の$count件のみを表示しています。'),
    ('missing_media_check_never_run', 'The check has not run yet.', 'チェックはまだ実行されていません。'),
    ('missing_media_check_no', 'no', 'いいえ'),
    ('missing_media_check_row_budget_reached', 'The work limit was reached: a sample was checked instead of every row.', '作業上限に達したため、すべての行ではなくサンプルをチェックしました。'),
    ('missing_media_check_row_count_estimated', 'Some datasets are so large that their rows were estimated instead of counted, so they are never reported as fully checked.', '一部のデータセットは非常に大きいため、行数を数えずに推定しました。そのため、これらのデータセットがすべてチェック済みとして報告されることはありません。'),
    ('missing_media_check_rows_checked', 'Rows checked', 'チェックした行'),
    ('missing_media_check_run_after_update_setting', 'Check once after every update', '更新のたびに1回チェックする'),
    ('missing_media_check_run_failed', 'The last check failed before it finished. The reasons are in the details below.', '前回のチェックは完了前に失敗しました。原因は下の詳細に記載されています。'),
    ('missing_media_check_run_now', 'Check now', '今すぐチェック'),
    ('missing_media_check_run_on_startup_setting', 'Check at every server start', 'サーバー起動のたびにチェックする'),
    ('missing_media_check_running', 'The check is running…', 'チェックを実行中…'),
    ('missing_media_check_sampling_even', 'Evenly from oldest to newest', '古いものから新しいものまで均等に'),
    ('missing_media_check_sampling_random', 'At random', 'ランダム'),
    ('missing_media_check_sampling_seed', 'Random seed', '乱数シード'),
    ('missing_media_check_sampling_setting', 'How rows of a large dataset are picked', '大きなデータセットでの行の選び方'),
    ('missing_media_check_save_settings', 'Save settings', '設定を保存'),
    ('missing_media_check_settings_problem', 'The stored settings could not be read, so the shipped defaults are shown and the check does not run. Saving the settings replaces the stored value.', '保存された設定を読み取れなかったため、既定値を表示しています。チェックは実行されません。設定を保存すると、保存されている値が置き換えられます。'),
    ('missing_media_check_settings_saved', 'Settings saved.', '設定を保存しました。'),
    ('missing_media_check_startup_delay_setting', 'Wait after the server starts, in seconds', 'サーバー起動後の待機時間（秒）'),
    ('missing_media_check_time_budget_reached', 'The time limit was reached, so the check stopped early.', '時間の上限に達したため、チェックは途中で停止しました。'),
    ('missing_media_check_trigger', 'Started by', '開始元'),
    ('missing_media_check_trigger_manual', 'an administrator', '管理者'),
    ('missing_media_check_trigger_startup', 'the server start', 'サーバーの起動'),
    ('missing_media_check_trigger_update', 'an update', '更新'),
    ('missing_media_check_unchecked_card_pictures', 'Pictures that could not be checked', 'チェックできなかった画像'),
    ('missing_media_check_unchecked_card_pictures_explanation', 'A disk or permission error kept the check from telling whether these files exist, so they are not reported as missing.', 'ディスクまたは権限のエラーにより、これらのファイルが存在するかどうかを判別できなかったため、欠落としては報告されていません。'),
    ('missing_media_check_unchecked_files', 'Files that could not be checked', 'チェックできなかったファイル'),
    ('missing_media_check_unreached_count_failed', 'its rows could not be counted', '行数をカウントできませんでした'),
    ('missing_media_check_unreached_datasets', 'Datasets that were not checked', 'チェックされなかったデータセット'),
    ('missing_media_check_unreached_lookup_failed', 'its storage folder could not be found', '保存フォルダーが見つかりませんでした'),
    ('missing_media_check_unreached_no_budget', 'the row limit left no rows for it', '行数の上限により、チェックする行が残っていませんでした'),
    ('missing_media_check_unreached_read_failed', 'its rows could not be read', '行を読み取れませんでした'),
    ('missing_media_check_unreached_time_limit', 'the time limit ran out first', '先に時間の上限に達しました'),
    ('missing_media_check_unresolved_reference', 'the reference cannot be placed on disk', '参照先をディスク上で特定できません'),
    ('missing_media_check_unused_files', 'Files no recognised reference uses', '認識された参照のないファイル'),
    ('missing_media_check_unused_files_note', 'A picture linked only from free text, for example inside a description, is not recognised, so verify each file on this list before you remove it. The check itself never deletes anything.', '説明文の中など、自由テキストからのみリンクされている画像は認識されません。この一覧のファイルを削除する前に、各ファイルを必ず確認してください。チェック機能自体が何かを削除することはありません。'),
    ('missing_media_check_unused_files_setting', 'Also report files no recognised reference uses', '認識された参照のないファイルも報告する'),
    ('missing_media_check_unused_list_truncated', 'Only the first $count files no recognised reference uses are listed.', '認識された参照のないファイルのうち、最初の$count件のみを表示しています。'),
    ('missing_media_check_unused_skipped', 'not looked for', '未検索'),
    ('missing_media_check_unused_walk_incomplete', 'The time limit ran out while files no recognised reference uses were being looked for, so their list is incomplete.', '認識された参照のないファイルを検索している間に時間の上限に達したため、その一覧は不完全です。'),
    ('missing_media_check_unused_withheld_card_pass_incomplete', 'Files no recognised reference uses were not looked for, because not every picture field was read. A row of any dataset can point into any folder, so that list needs every dataset and every picture field read in full.', 'すべての画像項目が読み取られなかったため、認識された参照のないファイルは検索されませんでした。どのデータセットの行もあらゆるフォルダーを参照できるため、この一覧を作成するには、すべてのデータセットとすべての画像項目を完全に読み取る必要があります。'),
    ('missing_media_check_unused_withheld_datasets_incomplete', 'Files no recognised reference uses were not looked for, because not every dataset was checked completely. A row of any dataset can point into any folder, so that list needs every dataset and every picture field read in full.', 'すべてのデータセットが完全にはチェックされなかったため、認識された参照のないファイルは検索されませんでした。どのデータセットの行もあらゆるフォルダーを参照できるため、この一覧を作成するには、すべてのデータセットとすべての画像項目を完全に読み取る必要があります。'),
    ('missing_media_check_yes', 'yes', 'はい'),
    ('more_actions', 'More actions', 'その他の操作'),
    ('multi_lang_embeddings', 'Multilingual embeddings', '多言語埋め込み'),
    ('must_be_true_unless_own', 'Must be true unless own', '自分のもの以外は真が必須'),
    ('name', 'Name', '名前'),
    ('name_col_in_tgt', 'Name column in target', 'ターゲットの名前列'),
    ('national_corporation_identifier', 'National corporation identifier', '法人番号'),
    ('native_name', 'Native name', '自言語での名称'),
    ('network_error_notice', 'The service could not be reached. Check your connection and try again.', 'サービスに接続できませんでした。接続を確認して、もう一度お試しください。'),
    ('new_login_name', 'New login name', '新しいログイン名'),
    ('next', 'Next', '次へ'),
    ('next_image', 'Next image', '次の画像'),
    ('next_row', 'Next record', '次のレコード'),
    ('no_results', 'No results', '結果なし'),
    ('notice_email_failed', 'The change was saved, but the email could not be sent.', '変更は保存されましたが、メールを送信できませんでした。'),
    ('notice_email_not_configured', 'The change was saved. Email notices are not configured.', '変更は保存されました。メール通知は設定されていません。'),
    ('notice_email_sent', 'A notice was sent to your email.', 'お知らせをメールで送信しました。'),
    ('ohje', 'Guidance', 'ガイダンス'),
    ('omistava_tiimi', 'Owning team', '所有チーム'),
    ('open', 'Open', '開く'),
    ('open_article', 'Open article', '記事を開く'),
    ('open_in_new_tab', 'Open in new tab', '新しいタブで開く'),
    ('openai_embedding', 'OpenAI embedding', 'OpenAI埋め込み'),
    ('operation_type', 'Operation type', '操作の種類'),
    ('original_created', 'Original created', '元の作成日時'),
    ('original_id', 'Original ID', '元のID'),
    ('original_updated', 'Original updated', '元の更新日時'),
    ('orphan_since', 'Orphan since', '孤立した日時'),
    ('other_devices_signed_out', 'Your other sign-ins have ended. This sign-in continues.', '他の端末でのログインは終了しました。このログインは引き続き有効です。'),
    ('other_tables', 'Other tables', 'その他のテーブル'),
    ('otsikko', 'Title', 'タイトル'),
    ('owner_id', 'Owner', '所有者'),
    ('owner_id_asc', 'Owner, ascending', '所有者（昇順）'),
    ('owner_id_desc', 'Owner, descending', '所有者（降順）'),
    ('owner_name (ln)', 'Owner name (ln)', '所有者名'),
    ('owner_name (ln)_asc', 'Owner name (ln), ascending', '所有者名（昇順）'),
    ('owner_name (ln)_desc', 'Owner name (ln), descending', '所有者名（降順）'),
    ('package', 'Package', 'パッケージ'),
    ('paid_at', 'Paid at', '支払日時'),
    ('paid_views_left', 'Paid views left', '残りの有料閲覧回数'),
    ('paivitetty', 'Reviewed', 'レビュー日'),
    ('palvelu', 'Service', 'サービス'),
    ('palvelu_id', 'Service id', 'サービスID'),
    ('palvelu_name', 'Service name', 'サービス名'),
    ('palvelu_name (ln)', 'Service name', 'サービス名'),
    ('palvelukatalogi', 'Services', 'サービス'),
    ('palvelukatalogi_assets', 'Service images', 'サービス画像'),
    ('palvelukatalogi_assets_front_page', 'Service images', 'サービス画像'),
    ('palvelukatalogi_dokumentaatio_relation', 'Service and document relations', 'サービスとドキュメントの関連'),
    ('palvelukatalogi_dokumentaatio_relation_front_page', 'Service and document relations', 'サービスとドキュメントの関連'),
    ('palvelukatalogi_front_page', 'Services', 'サービス'),
    ('palvelukatalogi_riskienhallinta_relation', 'Service and risk relations', 'サービスとリスクの関連'),
    ('palvelukatalogi_riskienhallinta_relation_front_page', 'Service and risk relations', 'サービスとリスクの関連'),
    ('palvelukatalogi_tiketit_relation', 'Service and ticket relations', 'サービスとチケットの関連'),
    ('palvelukatalogi_tiketit_relation_front_page', 'Service and ticket relations', 'サービスとチケットの関連'),
    ('palvelutaso', 'Service level', 'サービスレベル'),
    ('parent_id', 'Parent ID', '親ID'),
    ('parent_table', 'Parent table', '親テーブル'),
    ('password', 'Password', 'パスワード'),
    ('password_reset_login_name', 'Your account’s login name: $login_name', 'アカウントのログイン名：$login_name'),
    ('password_reset_send_attempted', 'If the account exists, we will try to send a recovery code. You can request a new code.', 'アカウントが存在する場合は、復旧コードの送信を試みます。新しいコードをリクエストすることもできます。'),
    ('paste_and_preview', 'Paste & preview', '貼り付けてプレビュー'),
    ('payment_token', 'Payment token', '支払いトークン'),
    ('payments', 'Payments', '支払い'),
    ('payments_front_page', 'Payments', '支払い'),
    ('permission_action_create', 'Create', '作成'),
    ('permission_action_delegate', 'Delegate permissions', '権限の委任'),
    ('permission_action_delete', 'Delete', '削除'),
    ('permission_action_export', 'Export', 'エクスポート'),
    ('permission_action_manage_permissions', 'Manage permissions', '権限の管理'),
    ('permission_action_read', 'Read', '読み取り'),
    ('permission_action_update', 'Update', '更新'),
    ('permission_category_administration', 'Administration', '管理'),
    ('permission_category_content', 'Content', 'コンテンツ'),
    ('permission_category_distribution', 'Distribution', '配布'),
    ('permission_category_workflow', 'Workflow', 'ワークフロー'),
    ('permissions', 'Permissions', '権限'),
    ('picture_missing', 'Picture missing', '画像なし'),
    ('picture_of_target', 'Picture', '画像'),
    ('predecessor_id', 'Predecessor ID', '先行項目ID'),
    ('preview', 'Preview', 'プレビュー'),
    ('previous', 'Previous', '前へ'),
    ('previous_image', 'Previous image', '前の画像'),
    ('previous_row', 'Previous record', '前のレコード'),
    ('prioriteetti', 'Priority', '優先度'),
    ('privacy_notice_login_acceptance', 'To sign in, you must accept the privacy notice.', 'ログインするには、プライバシーポリシーに同意する必要があります。'),
    ('privacy_notice_login_acceptance_link', 'privacy notice', 'プライバシーポリシー'),
    ('privacy_notice_login_acceptance_prefix', 'To sign in, you must accept the', 'ログインするには、'),
    ('privacy_notice_login_acceptance_suffix', '.', 'に同意する必要があります。'),
    ('privileged', 'Privileged', '特権'),
    ('proceed', 'Proceed', '続行'),
    ('profile_password_rate_limited', 'The current password was entered incorrectly three times in five minutes. Wait before trying again.', '現在のパスワードが5分間に3回誤って入力されました。しばらく待ってから、もう一度お試しください。'),
    ('proj4text', 'PROJ.4 text', 'PROJ.4テキスト'),
    ('public_articles_all', 'All articles', 'すべての記事'),
    ('public_articles_more', 'More articles', '記事をもっと見る'),
    ('public_articles_newest', 'Newest articles', '最新の記事'),
    ('public_articles_next_page', 'Next page', '次のページ'),
    ('public_articles_none', 'There are no articles here yet.', 'ここにはまだ記事がありません。'),
    ('public_articles_page_number', 'Page {page}', '{page} ページ'),
    ('public_articles_previous_page', 'Previous page', '前のページ'),
    ('public_selector', 'Public language selector', '公開言語セレクター'),
    ('public_selector_ready', 'Ready for language selector', '言語セレクターに表示可能'),
    ('publication_revision_conflict', 'This publication changed. Review the refreshed state and try again.', 'このリリースは変更されました。更新された状態を確認して、もう一度お試しください。'),
    ('publication_revision_required', 'Publication revision is required. Reload Publications.', '公開内容のリビジョンが必要です。公開一覧を再読み込みしてください。'),
    ('pyyntotyyppi', 'Request type', 'リクエスト種別'),
    ('rate_limit_amount', 'Rate limit amount', 'レート制限の回数'),
    ('rate_limit_minutes', 'Rate limit minutes', 'レート制限の時間（分）'),
    ('rate_limit_notice', 'Too many requests. Wait a moment and try again.', 'リクエストが多すぎます。しばらく待ってから、もう一度お試しください。'),
    ('record_title_with_id', 'Record {id}', 'レコード {id}'),
    ('record_title_without_id', 'Record', 'レコード'),
    ('reference_direction', 'Reference direction', '参照の方向'),
    ('referenced_column', 'Referenced column', '参照先の列'),
    ('referenced_table', 'Referenced table', '参照先のテーブル'),
    ('referencing_column', 'Referencing column', '参照元の列'),
    ('referencing_table', 'Referencing table', '参照元のテーブル'),
    ('refresh_embeddings', 'Refresh embeddings', '埋め込みを更新'),
    ('region_code', 'Region code', '地域コード'),
    ('register', 'Register', '登録'),
    ('registration_email_failed', 'The account was created, but the welcome email could not be sent.', 'アカウントは作成されましたが、ウェルカムメールを送信できませんでした。'),
    ('registration_email_not_configured', 'The account was created without a welcome email.', 'アカウントはウェルカムメールなしで作成されました。'),
    ('registration_email_sent', 'The account was created and a welcome email was sent.', 'アカウントが作成され、ウェルカムメールを送信しました。'),
    ('registration_welcome_body', 'Your account has been created. Your login name:', 'アカウントが作成されました。ログイン名：'),
    ('registration_welcome_subject', 'Welcome', 'ようこそ'),
    ('request_failed_notice', 'The request could not be completed.', 'リクエストを完了できませんでした。'),
    ('resend_code', 'Resend code', 'コードを再送信'),
    ('reset_search', 'Reset search', '検索をリセット'),
    ('results_count_ai_search_plural', 'results in AI search', '件の結果（AI検索）'),
    ('results_count_ai_search_singular', 'result in AI search', '件の結果（AI検索）'),
    ('results_count_plural', 'results', '件の結果'),
    ('results_count_singular', 'result', '件の結果'),
    ('results_count_text_search_plural', 'results in text search', '件の結果（テキスト検索）'),
    ('results_count_text_search_singular', 'result in text search', '件の結果（テキスト検索）'),
    ('return_to_site_default', 'Return to site default', 'サイトの既定に戻す'),
    ('review_status', 'Review status', 'レビュー状況'),
    ('revolut_checkout_url', 'Revolut checkout URL', 'Revolut 決済URL'),
    ('revolut_order_id', 'Revolut order ID', 'Revolut 注文ID'),
    ('riski', 'Risk', 'リスク'),
    ('riski_id', 'Risk id', 'リスクID'),
    ('riski_name', 'Risk name', 'リスク名'),
    ('riski_name (ln)', 'Risk name', 'リスク名'),
    ('riskienhallinta', 'Risks', 'リスク'),
    ('riskienhallinta_assets', 'Risk images', 'リスク画像'),
    ('riskienhallinta_assets_front_page', 'Risk images', 'リスク画像'),
    ('riskienhallinta_dokumentaatio_relation', 'Risk and document relations', 'リスクとドキュメントの関連'),
    ('riskienhallinta_dokumentaatio_relation_front_page', 'Risk and document relations', 'リスクとドキュメントの関連'),
    ('riskienhallinta_front_page', 'Risks', 'リスク'),
    ('riskienhallinta_tiketit_relation', 'Risk and ticket relations', 'リスクとチケットの関連'),
    ('riskienhallinta_tiketit_relation_front_page', 'Risk and ticket relations', 'リスクとチケットの関連'),
    ('riskitaso', 'Risk level', 'リスクレベル'),
    ('row_access_allow', 'Allow', '許可'),
    ('row_access_choose_principals', 'Select users or groups…', 'ユーザーまたはグループを選択…'),
    ('row_access_clear_principals', 'Clear selected users and groups', '選択したユーザーとグループをクリア'),
    ('row_access_delete', 'Delete', '削除'),
    ('row_access_deny', 'Deny', '拒否'),
    ('row_access_group', 'Group', 'グループ'),
    ('row_access_groups', 'Groups', 'グループ'),
    ('row_access_inherited', 'Inherited (no direct rule)', '継承（直接ルールなし）'),
    ('row_access_invalid_response', 'The row access response was incomplete. Nothing was changed.', '行アクセスの応答が不完全でした。何も変更されていません。'),
    ('row_access_load_failed', 'Row access rules could not be loaded.', '行アクセスのルールを読み込めませんでした。'),
    ('row_access_maximum_assignments', 'Reduce the selection to at most $count row-and-principal targets.', '選択を、行とユーザー・グループの組み合わせで最大 $count 件までに減らしてください。'),
    ('row_access_maximum_principals', 'Select at most $count users or groups at a time.', '一度に選択できるユーザーまたはグループは最大 $count 件です。'),
    ('row_access_maximum_rows', 'Select at most $count rows at a time.', '一度に選択できる行は最大 $count 行です。'),
    ('row_access_mixed', 'Mixed current states', '現在の状態が混在'),
    ('row_access_no_change', 'No change', '変更なし'),
    ('row_access_no_matching_principals', 'No matching users or groups', '一致するユーザーまたはグループがありません'),
    ('row_access_no_principals', 'No eligible users or groups are available.', '対象にできるユーザーまたはグループがありません。'),
    ('row_access_principal', 'Users or groups', 'ユーザーまたはグループ'),
    ('row_access_principals_selected', 'users or groups selected', '件のユーザーまたはグループを選択中'),
    ('row_access_read', 'Read', '読み取り'),
    ('row_access_reason', 'Reason for change', '変更理由'),
    ('row_access_remove_direct', 'Remove direct rule', '直接ルールを削除'),
    ('row_access_save_failed', 'Row permissions could not be updated.', '行の権限を更新できませんでした。'),
    ('row_access_search_principals', 'Search by name, username, or ID…', '名前、ユーザー名、またはIDで検索…'),
    ('row_access_select_first', 'Select at least one row first.', '先に少なくとも1行を選択してください。'),
    ('row_access_select_principals', 'Select at least one user or group.', 'ユーザーまたはグループを1つ以上選択してください。'),
    ('row_access_selected_rows', 'Selected rows: $count', '選択した行：$count'),
    ('row_access_update', 'Update', '更新'),
    ('row_access_user', 'User', 'ユーザー'),
    ('row_access_users', 'Users', 'ユーザー'),
    ('row_article_default_presentation', 'Open rows as', '行の開き方'),
    ('row_article_section_attachments', 'Attachments', '添付ファイル'),
    ('row_article_section_details', 'Details', '詳細'),
    ('row_article_section_images', 'Images', '画像'),
    ('row_article_section_related_rows', 'Related rows', '関連する行'),
    ('row_article_section_task_progress', 'Progress', '進捗'),
    ('row_group_categories', 'Categories', 'カテゴリ'),
    ('row_group_categories_hint', 'Choices under one heading widen the search; choices under different headings narrow it.', '同じ見出し内の選択は検索を広げ、異なる見出しの選択は検索を絞り込みます。'),
    ('row_group_categories_modes_hint', 'Match at least one or all selected values under a heading. Selections under different headings narrow the search together. Dimmed values remain selectable when they have no current matches.', '見出し内で選択した値のうち、少なくとも1つまたはすべてに一致させます。異なる見出しの選択は、組み合わせて検索を絞り込みます。薄く表示された値は、現在一致するものがなくても選択できます。'),
    ('row_group_category_multiple', 'Category – several values', 'カテゴリ – 複数の値'),
    ('row_group_class_single', 'Class – one value', '区分 – 1つの値'),
    ('row_group_classes_and_categories', 'Classes and categories', '区分とカテゴリ'),
    ('row_group_invalid_filters', 'Invalid category filters', '無効なカテゴリフィルター'),
    ('row_group_match_all', 'Require all', 'すべて必須'),
    ('row_group_match_all_effect', 'Fewer results', '結果が少なくなる'),
    ('row_group_match_all_hint', 'Shows rows that have all selected values. Counts show matches when the value is added to the selection.', '選択したすべての値を持つ行を表示します。数値は、その値を選択に追加した場合の一致件数です。'),
    ('row_group_match_any', 'Accept any', 'いずれかに一致'),
    ('row_group_match_any_effect', 'More results', '結果が多くなる'),
    ('row_group_match_any_hint', 'Shows rows that have any of the selected values.', '選択した値のいずれかを持つ行を表示します。'),
    ('row_group_match_headings_hint', 'Selections under different headings always narrow the search together.', '異なる見出しの選択は、常に組み合わせて検索を絞り込みます。'),
    ('row_group_match_help_label', 'Explain how selections combine', '選択の組み合わせ方を説明'),
    ('row_group_match_legend', 'When you select several', '複数を選択した場合'),
    ('row_group_match_mode', 'Match mode', '一致方法'),
    ('row_group_no_name_matches', 'No matches.', '一致するものがありません。'),
    ('row_group_no_results_hint', 'No results match your selections. Remove a filter or clear all.', '選択条件に一致する結果がありません。フィルターを外すか、すべてクリアしてください。'),
    ('row_group_selected_count', 'selected', '件選択中'),
    ('row_group_selection_limit', 'You can select up to 20 category values. Remove a selection before adding another.', 'カテゴリの値は最大20個まで選択できます。別の値を追加する前に、選択を1つ外してください。'),
    ('row_group_single_value_hint', 'A row has one value here. You can select several values to search.', 'ここでは1つの行に値は1つです。検索では複数の値を選択できます。'),
    ('row_group_window_clear_assignment', 'Clear this class on the selected rows', '選択した行のこの区分をクリア'),
    ('row_group_window_edit_names', 'Edit name and settings', '名前と設定を編集'),
    ('row_group_window_enabled', 'Enabled', '有効'),
    ('row_group_window_invalid_response', 'The server response was incomplete. Classifications could not be verified.', 'サーバーの応答が不完全でした。分類を確認できませんでした。'),
    ('row_group_window_load_failed', 'Classes and categories could not be loaded. Close the window and try again.', '区分とカテゴリを読み込めませんでした。ウィンドウを閉じて、もう一度お試しください。'),
    ('row_group_window_maximum_rows', 'Select at most 200 rows at a time.', '一度に選択できる行は最大200行です。'),
    ('row_group_window_mixed', 'On some rows', '一部の行'),
    ('row_group_window_name_en', 'English name', '英語名'),
    ('row_group_window_name_fi', 'Finnish name', 'フィンランド語名'),
    ('row_group_window_names_only', 'Select rows to assign values. You can currently edit names and settings.', '値を割り当てるには行を選択してください。現在は名前と設定を編集できます。'),
    ('row_group_window_new_heading', 'New heading', '新しい見出し'),
    ('row_group_window_new_value', 'New value', '新しい値'),
    ('row_group_window_order', 'Order', '順序'),
    ('row_group_window_save_failed', 'Saving failed. Your draft was kept; check names and identifiers and try again. Changes already saved remain in effect.', '保存に失敗しました。下書きは保持されています。名前と識別子を確認して、もう一度お試しください。保存済みの変更は引き続き有効です。'),
    ('row_group_window_selected_rows', 'Assign values to the selected rows', '選択した行に値を割り当て'),
    ('row_group_window_slug', 'Permanent identifier', '永続識別子'),
    ('row_group_window_type', 'Type', '種類'),
    ('row_group_window_without_heading', 'Without a heading', '見出しなし'),
    ('row_id', 'Row ID', '行ID'),
    ('row_permissions_updated', 'Row permissions updated', '行の権限を更新しました'),
    ('row_policy_owner_column', 'Row-policy owner column', '行ポリシーの所有者列'),
    ('row_presentation_use_default', 'Use default', '既定を使用'),
    ('save', 'Save', '保存'),
    ('save_as_new_field_set', 'Save as new field set', '新しい項目セットとして保存'),
    ('save_failed', 'Save failed.', '保存に失敗しました。'),
    ('save_field_set', 'Save field set', '項目セットを保存'),
    ('save_row_permissions', 'Save row permissions', '行の権限を保存'),
    ('saved', 'Saved', '保存済み'),
    ('saving', 'Saving…', '保存中…'),
    ('schema_name', 'Schema name', 'スキーマ名'),
    ('sco_number', 'SCO number', 'SCO番号'),
    ('script_code', 'Script code', '文字体系コード'),
    ('search', 'Search', '検索'),
    ('search_fields', 'Search fields', '項目を検索'),
    ('search_for_ai_chat_conversations', 'Search: AI chat conversations', '検索：AIチャットの会話'),
    ('search_for_alentamistoimet', 'Search mitigation', '軽減策を検索'),
    ('search_for_assoc_t_name_cached', 'Search for association type name', '団体種別名を検索'),
    ('search_for_attempt_count', 'Search: Attempt count', '検索：試行回数'),
    ('search_for_available_at', 'Search: Available at', '検索：処理可能日時'),
    ('search_for_cached_image', 'Search for image', '画像を検索'),
    ('search_for_cached_username', 'Search by username', 'ユーザー名で検索'),
    ('search_for_column_uid', 'Search: Column UID', '検索：列UID'),
    ('search_for_column_width_px', 'Search: Column width (px)', '検索：列幅（px）'),
    ('search_for_contact_details', 'Search for contact details', '連絡先を検索'),
    ('search_for_coverage_status', 'Search: Translation coverage', '検索：翻訳カバー率'),
    ('search_for_created', 'Search creation time', '作成日時を検索'),
    ('search_for_created_by', 'Search by creator', '作成者で検索'),
    ('search_for_created_by_name', 'Search for created by name', '作成者名で検索'),
    ('search_for_description', 'Search for description', '説明を検索'),
    ('search_for_dokumentaatio', 'Search guidance by title, audience, or validity', 'タイトル、対象チーム、有効期間でガイドを検索'),
    ('search_for_dokumentaatio_assets', 'Search documentation images by filename or description', 'ファイル名または説明でドキュメント画像を検索'),
    ('search_for_dokumentaatio_id', 'Search document id', 'ドキュメントIDを検索'),
    ('search_for_dokumentaatio_name (ln)', 'Search document name', 'ドキュメント名を検索'),
    ('search_for_dokumentaatio_tiketit_relation', 'Search: Document and ticket relations', '検索：ドキュメントとチケットの関連'),
    ('search_for_enabled', 'Search: Enabled', '検索：有効'),
    ('search_for_english_name', 'Search: English name', '検索：英語名'),
    ('search_for_external_embedding_allowed', 'Search: Allowed for external embeddings', '検索：外部埋め込みを許可'),
    ('search_for_external_embedding_enabled', 'Search: External embeddings enabled', '検索：外部埋め込みが有効'),
    ('search_for_external_embedding_policy_configured', 'Search: Embedding field policy configured', '検索：埋め込み項目ポリシー設定済み'),
    ('search_for_fallback_language_code', 'Search: Fallback language', '検索：フォールバック言語'),
    ('search_for_full_name', 'Search: Full name', '検索：氏名'),
    ('search_for_generation', 'Search: Generation', '検索：世代'),
    ('search_for_group_id', 'Search: Group ID', '検索：グループID'),
    ('search_for_header', 'Search for header', '見出しを検索'),
    ('search_for_hidden', 'Search: Hidden', '検索：非表示'),
    ('search_for_id', 'Search id', 'IDを検索'),
    ('search_for_is_default', 'Search: Is default', '検索：既定'),
    ('search_for_is_enabled', 'Search: Enabled on site', '検索：サイトで有効'),
    ('search_for_keywords_static', 'Search for keywords', 'キーワードを検索'),
    ('search_for_kohdetiimi', 'Search target team', '対象チームを検索'),
    ('search_for_kuva', 'Search image', '画像を検索'),
    ('search_for_kuvaus', 'Search description', '説明を検索'),
    ('search_for_lang_key_id', 'Search: Language key ID', '検索：言語キーID'),
    ('search_for_language_code', 'Search: Language code', '検索：言語コード'),
    ('search_for_last_error_code', 'Search: Last error code', '検索：最終エラーコード'),
    ('search_for_lease_expires_at', 'Search: Lease expires at', '検索：リース有効期限'),
    ('search_for_lease_token', 'Search: Lease token', '検索：リーストークン'),
    ('search_for_locality', 'Search for locality', '所在地を検索'),
    ('search_for_maarapaiva', 'Search due date', '期日を検索'),
    ('search_for_name', 'Search: Name', '検索：名前'),
    ('search_for_national_corporation_identifier', 'Search for national corporation identifier', '法人番号を検索'),
    ('search_for_native_name', 'Search: Native name', '検索：現地語名'),
    ('search_for_ohje', 'Search guidance', 'ガイドを検索'),
    ('search_for_omistava_tiimi', 'Search owning team', '所有チームを検索'),
    ('search_for_openai_embedding', 'Search for OpenAI embedding', 'OpenAI 埋め込みを検索'),
    ('search_for_otsikko', 'Search title', 'タイトルを検索'),
    ('search_for_owner_id', 'Search by owner', '所有者で検索'),
    ('search_for_owner_name (ln)', 'Search for owner name (ln)', '所有者名で検索'),
    ('search_for_paivitetty', 'Search: Reviewed', '検索：レビュー済み'),
    ('search_for_palvelu', 'Search service', 'サービスを検索'),
    ('search_for_palvelu_id', 'Search service id', 'サービスIDを検索'),
    ('search_for_palvelu_name (ln)', 'Search service name', 'サービス名を検索'),
    ('search_for_palvelukatalogi', 'Search services by name, owner, or service level', '名前、所有者、サービスレベルでサービスを検索'),
    ('search_for_palvelukatalogi_assets', 'Search service images by filename or description', 'ファイル名または説明でサービス画像を検索'),
    ('search_for_palvelukatalogi_dokumentaatio_relation', 'Search: Service and document relations', '検索：サービスとドキュメントの関連'),
    ('search_for_palvelukatalogi_riskienhallinta_relation', 'Search: Service and risk relations', '検索：サービスとリスクの関連'),
    ('search_for_palvelukatalogi_tiketit_relation', 'Search: Service and ticket relations', '検索：サービスとチケットの関連'),
    ('search_for_palvelutaso', 'Search service level', 'サービスレベルを検索'),
    ('search_for_payments', 'Search: Payments', '検索：支払い'),
    ('search_for_prioriteetti', 'Search priority', '優先度を検索'),
    ('search_for_public_selector_ready', 'Search: Ready for language selector', '検索：言語セレクターに表示可能'),
    ('search_for_pyyntotyyppi', 'Search request type', 'リクエスト種別を検索'),
    ('search_for_region_code', 'Search: Region code', '検索：地域コード'),
    ('search_for_review_status', 'Search: Review status', '検索：レビュー状況'),
    ('search_for_riski', 'Search risk', 'リスクを検索'),
    ('search_for_riski_id', 'Search risk id', 'リスクIDを検索'),
    ('search_for_riski_name (ln)', 'Search risk name', 'リスク名を検索'),
    ('search_for_riskienhallinta', 'Search risks by impact, risk level, or responsible team', '影響、リスクレベル、担当チームでリスクを検索'),
    ('search_for_riskienhallinta_assets', 'Search risk images by filename or description', 'ファイル名または説明でリスク画像を検索'),
    ('search_for_riskienhallinta_dokumentaatio_relation', 'Search: Risk and document relations', '検索：リスクとドキュメントの関連'),
    ('search_for_riskienhallinta_tiketit_relation', 'Search: Risk and ticket relations', '検索：リスクとチケットの関連'),
    ('search_for_riskitaso', 'Search risk level', 'リスクレベルを検索'),
    ('search_for_row_id', 'Search: Row ID', '検索：行ID'),
    ('search_for_script_code', 'Search: Script code', '検索：文字体系コード'),
    ('search_for_sort_order', 'Search: Sort order', '検索：並べ替え順'),
    ('search_for_source_kind', 'Search: Translation source', '検索：翻訳元'),
    ('search_for_spatial_ref_sys', 'Search: Spatial reference systems', '検索：空間参照系'),
    ('search_for_system_about', 'Search: About', '検索：概要'),
    ('search_for_system_audit_log', 'Search: Audit log', '検索：監査ログ'),
    ('search_for_system_child_tab_config', 'Search: Child tab configuration', '検索：子タブ設定'),
    ('search_for_system_column_control', 'Search: Column control', '検索：列の管理'),
    ('search_for_system_column_details', 'Search: Column details', '検索：列の詳細'),
    ('search_for_system_column_field_set_members', 'Search: Field collection members', '検索：項目コレクションのメンバー'),
    ('search_for_system_column_field_sets', 'Search: Field collections', '検索：項目コレクション'),
    ('search_for_system_config', 'Search: System configuration', '検索：システム設定'),
    ('search_for_system_dataset_media', 'Search: Dataset Media', '検索：データセットメディア'),
    ('search_for_system_dataset_sort_defaults', 'Search: Dataset Sort Defaults', '検索：データセットの既定の並べ替え'),
    ('search_for_system_db_tables', 'Search: Database tables', '検索：データベーステーブル'),
    ('search_for_system_db_version', 'Search: Database version', '検索：データベースバージョン'),
    ('search_for_system_embedding_refresh_jobs', 'Search: Embedding refresh jobs', '検索：埋め込み更新ジョブ'),
    ('search_for_system_foreign_key_relations_1_m', 'Search: Foreign-key relations 1:M', '検索：外部キー関連 1:M'),
    ('search_for_system_foreign_key_relations_m_m', 'Search: Foreign-key relations M:M', '検索：外部キー関連 M:M'),
    ('search_for_system_functions', 'Search: System functions', '検索：システム機能'),
    ('search_for_system_group_table_func_rights', 'Search: Group table-function rights', '検索：グループのテーブル機能権限'),
    ('search_for_system_lang_key_sources', 'Search: Language-key sources', '検索：言語キーのソース'),
    ('search_for_system_lang_key_translations', 'Search: Language key translations', '検索：言語キーの翻訳'),
    ('search_for_system_lang_keys', 'Search: Language keys', '検索：言語キー'),
    ('search_for_system_lang_keys_archive', 'Search: Language-key archive', '検索：言語キーアーカイブ'),
    ('search_for_system_languages', 'Search: Languages', '検索：言語'),
    ('search_for_system_schema_migrations', 'Search: Schema migrations', '検索：スキーママイグレーション'),
    ('search_for_system_table_folders', 'Search: Table folders', '検索：テーブルフォルダー'),
    ('search_for_system_table_row_view_counts', 'Search: Table row view counts', '検索：テーブル行の閲覧数'),
    ('search_for_system_table_views', 'Search: Table views', '検索：テーブル表示'),
    ('search_for_system_transaction_log', 'Search: Transaction log', '検索：トランザクションログ'),
    ('search_for_system_user_group_memberships', 'Search: User group memberships', '検索：ユーザーグループのメンバーシップ'),
    ('search_for_system_user_groups', 'Search: User groups', '検索：ユーザーグループ'),
    ('search_for_system_user_visual_preferences', 'Search: User Visual Preferences', '検索：ユーザーの表示設定'),
    ('search_for_system_users', 'Search users by name, username, or permission group', '名前、ユーザー名、権限グループでユーザーを検索'),
    ('search_for_system_view_field_set_assignments', 'Search: View field assignments', '検索：表示の項目割り当て'),
    ('search_for_table_uid', 'Search: Table UID', '検索：テーブルUID'),
    ('search_for_tiketit', 'Search tickets by title, status, priority, or responsible team', 'タイトル、ステータス、優先度、担当チームでチケットを検索'),
    ('search_for_tiketit_assets', 'Search ticket images by filename or description', 'ファイル名または説明でチケット画像を検索'),
    ('search_for_tila', 'Search status', 'ステータスを検索'),
    ('search_for_title', 'Search: Title', '検索：タイトル'),
    ('search_for_todennakoisyys', 'Search likelihood', '発生可能性を検索'),
    ('search_for_translation', 'Search: Translation', '検索：翻訳'),
    ('search_for_type_of_operation', 'Search for type of operation', '事業の種類を検索'),
    ('search_for_updated', 'Search update time', '更新日時を検索'),
    ('search_for_user_id', 'Search: User id', '検索：ユーザーID'),
    ('search_for_username', 'Search: Username', '検索：ユーザー名'),
    ('search_for_vaikutus', 'Search impact', '影響を検索'),
    ('search_for_vastuuhenkilo', 'Search owner', '担当者を検索'),
    ('search_for_vastuutiimi', 'Search responsible team', '担当チームを検索'),
    ('search_for_voimassaolo', 'Search validity', '有効期間を検索'),
    ('search_for_website', 'Search for website', 'ウェブサイトを検索'),
    ('search_placeholder', 'Search placeholder', '検索プレースホルダー'),
    ('search_relevance', 'Search relevance', '検索の関連度'),
    ('search_results_without_filters', 'No text matches with the selected filters. Showing results without filters. Your selections are kept for the next search.', '選択したフィルターではテキストに一致する結果がありません。フィルターなしの結果を表示しています。選択内容は次回の検索のために保持されます。'),
    ('search_slogan', 'Search slogan', '検索スローガン'),
    ('search_slogan_dokumentaatio', 'Find guidance by title, audience, or validity.', 'タイトル、対象チーム、有効期間でガイドを探せます。'),
    ('search_slogan_dokumentaatio_assets', 'Manage images used in guidance and documentation, together with their descriptions.', 'ガイドやドキュメントで使用する画像と、その説明を管理します。'),
    ('search_slogan_palvelukatalogi', 'Find services by name, owner, or service level.', '名前、所有者、サービスレベルでサービスを探せます。'),
    ('search_slogan_palvelukatalogi_assets', 'Manage images linked to services and their descriptions.', 'サービスに関連付けられた画像と、その説明を管理します。'),
    ('search_slogan_riskienhallinta', 'Find risks by impact, risk level, or responsible team.', '影響、リスクレベル、担当チームでリスクを探せます。'),
    ('search_slogan_riskienhallinta_assets', 'Manage images that illustrate risks, impacts, and mitigating actions.', 'リスク、影響、軽減策を示す画像を管理します。'),
    ('search_slogan_system_users', 'Find users by name, username, or permission group.', '名前、ユーザー名、権限グループでユーザーを探せます。'),
    ('search_slogan_tiketit', 'Find tickets by title, status, priority, or responsible team.', 'タイトル、ステータス、優先度、担当チームでチケットを探せます。'),
    ('search_slogan_tiketit_assets', 'Manage screenshots, images, and descriptions linked to tickets.', 'チケットに関連付けられたスクリーンショット、画像、説明を管理します。'),
    ('search_vector_simple', 'Simple search vector', 'シンプル検索ベクトル'),
    ('see_original_page', 'See original page', '元のページを見る'),
    ('select_column', 'Select column', '列を選択'),
    ('select_field_set', 'Select field set', '項目セットを選択'),
    ('select_field_set_first', 'Select a field set first', '先に項目セットを選択してください'),
    ('select_foreign_key_to_delete', 'Select foreign key to delete', '削除する外部キーを選択してください'),
    ('select_menu_language', 'Select language', '言語を選択'),
    ('select_table', 'Select table', 'テーブルを選択'),
    ('selected', 'selected', '選択済み'),
    ('selected_filters', 'Selected:', '選択中：'),
    ('send', 'Send', '送信'),
    ('server_error_notice', 'The service ran into an error. Please try again in a moment.', 'サービスでエラーが発生しました。しばらくしてからもう一度お試しください。'),
    ('server_only', 'Server only', 'サーバーのみ'),
    ('service_catalog_moderation', 'Service catalog moderation', 'サービスカタログのモデレーション'),
    ('service_unavailable_notice', 'The service is temporarily under maintenance. Please retry shortly.', 'サービスは一時的にメンテナンス中です。しばらくしてから再度お試しください。'),
    ('settings_saved', 'Settings saved.', '設定を保存しました。'),
    ('shared', 'Shared', '共有'),
    ('shell_boot_browser_unsupported', 'This browser is not supported. Open the page in an up-to-date browser.', 'このブラウザーはサポートされていません。最新のブラウザーでページを開いてください。'),
    ('shell_boot_failed_message', 'Try reloading the page.', 'ページを再読み込みしてみてください。'),
    ('shell_boot_failed_title', 'The page could not load.', 'ページを読み込めませんでした。'),
    ('shell_boot_javascript_required', 'JavaScript is required to use this application. Enable JavaScript and reload the page.', 'このアプリケーションを使用するにはJavaScriptが必要です。JavaScriptを有効にして、ページを再読み込みしてください。'),
    ('shell_boot_loading', 'Loading the page…', 'ページを読み込み中…'),
    ('shell_boot_reload', 'Reload page', 'ページを再読み込み'),
    ('show_hide_column', 'Show or hide column', '列の表示・非表示'),
    ('show_home_button_in_top_bar_on_wide_screens', 'Show the Home button in the top bar on wide screens', '幅の広い画面ではトップバーにホームボタンを表示'),
    ('show_key_on_card', 'Show key on card', 'カードにキーを表示'),
    ('show_more', 'Show more', 'もっと見る'),
    ('show_value_on_card', 'Show value on card', 'カードに値を表示'),
    ('showing_first_50', 'Showing the first 50 rows', '最初の50行を表示中'),
    ('sign_out_other_devices', 'Sign out other devices', '他のデバイスからログアウト'),
    ('sign_out_other_devices_failed', 'Your other sign-ins could not be ended. Try again.', '他のログインを終了できませんでした。もう一度お試しください。'),
    ('sign_out_other_devices_help', 'Enter your current password. This sign-in continues; other devices sign out on their next request.', '現在のパスワードを入力してください。このログインは継続され、他のデバイスは次回のリクエスト時にログアウトされます。'),
    ('site_assistant_context', 'Site assistant is reading the chat and site context.', 'サイトアシスタントがチャットとサイトのコンテキストを読み込んでいます。'),
    ('site_assistant_duration', 'Long site-assistant jobs may take up to 40 minutes.', 'サイトアシスタントの長い作業には、最大40分かかる場合があります。'),
    ('site_assistant_scope', 'Site assistant may inspect the site and prepare API changes for your approval.', 'サイトアシスタントはサイトを調査し、あなたの承認を得るためのAPI変更を準備する場合があります。'),
    ('site_assistant_started', 'Site assistant started working.', 'サイトアシスタントが作業を開始しました。'),
    ('site_assistant_working', 'Site assistant is still working.', 'サイトアシスタントはまだ作業中です。'),
    ('site_default_restored', 'Site default restored', 'サイトのデフォルトに戻しました'),
    ('site_languages', 'Site languages', 'サイトの言語'),
    ('site_languages_description', 'Choose the site languages, one default, explicit fallbacks, and which reviewed languages may appear publicly.', 'サイトの言語、1つのデフォルト言語、明示的なフォールバック言語、および公開表示できる確認済みの言語を選択してください。'),
    ('site_settings', 'Site settings', 'サイト設定'),
    ('slogan', 'Slogan', 'スローガン'),
    ('sort_by', 'Sort by', '並べ替え'),
    ('sort_images_first', 'Rows with images first', '画像のある行を先に'),
    ('sort_newest', 'Newest first', '新しい順'),
    ('sort_oldest', 'Oldest first', '古い順'),
    ('sort_order', 'Sort order', '並べ替え順'),
    ('sort_updated_newest', 'Recently updated first', '更新日時が新しい順'),
    ('sort_updated_oldest', 'Least recently updated first', '更新日時が古い順'),
    ('source_column_name', 'Source column name', 'ソース列名'),
    ('source_high', 'Source high', 'ソース（高）'),
    ('source_insert_specs', 'Source insert specifications', 'ソースの挿入仕様'),
    ('source_kind', 'Translation source', '翻訳の由来'),
    ('source_low', 'Source low', 'ソース（低）'),
    ('source_table_uid', 'Source table UID', 'ソーステーブルUID'),
    ('source_type', 'Source type', 'ソースの種類'),
    ('spatial_ref_sys', 'Spatial reference systems', '空間参照系'),
    ('spatial_ref_sys_front_page', 'Spatial reference systems', '空間参照系'),
    ('specific_table_related', 'Specific table related', '特定のテーブルに関連'),
    ('sql_dump_policy', 'SQL dump policy', 'SQLダンプポリシー'),
    ('srid', 'SRID', 'SRID'),
    ('srtext', 'Spatial reference text', '空間参照テキスト'),
    ('status', 'Status', 'ステータス'),
    ('success', 'Success', '成功'),
    ('support_state', 'Support state', 'サポート状態'),
    ('supported', 'Supported', 'サポート対象'),
    ('system', 'System', 'システム'),
    ('system_about', 'About', '概要'),
    ('system_about_front_page', 'About', '概要'),
    ('system_audit_log', 'Audit log', '監査ログ'),
    ('system_audit_log_front_page', 'Audit log', '監査ログ'),
    ('system_child_tab_config', 'Child tab configuration', '子タブの設定'),
    ('system_child_tab_config_front_page', 'Child tab configuration', '子タブの設定'),
    ('system_column_control', 'Column control', '列の管理'),
    ('system_column_control_front_page', 'Column control', '列の管理'),
    ('system_column_details', 'Column details', '列の詳細'),
    ('system_column_details_front_page', 'Column details', '列の詳細'),
    ('system_column_field_set_members', 'Field collection members', '項目コレクションのメンバー'),
    ('system_column_field_set_members_front_page', 'Field collection members', '項目コレクションのメンバー'),
    ('system_column_field_sets', 'Field collections', '項目コレクション'),
    ('system_column_field_sets_front_page', 'Field collections', '項目コレクション'),
    ('system_column_supported_views', 'Column Supported Views', '列の対応表示形式'),
    ('system_config', 'System configuration', 'システム設定'),
    ('system_config_front_page', 'System configuration', 'システム設定'),
    ('system_dataset_media', 'Dataset Media', 'データセットのメディア'),
    ('system_dataset_media_front_page', 'Dataset Media', 'データセットのメディア'),
    ('system_dataset_sort_defaults', 'Dataset Sort Defaults', 'データセットのデフォルト並べ替え'),
    ('system_dataset_sort_defaults_front_page', 'Dataset Sort Defaults', 'データセットのデフォルト並べ替え'),
    ('system_db_tables', 'Database tables', 'データベーステーブル'),
    ('system_db_tables_front_page', 'Database tables', 'データベーステーブル'),
    ('system_db_version', 'Database version', 'データベースバージョン'),
    ('system_db_version_front_page', 'Database version', 'データベースバージョン'),
    ('system_embedding_refresh_jobs', 'Embedding refresh jobs', '埋め込み更新ジョブ'),
    ('system_embedding_refresh_jobs_front_page', 'Embedding refresh jobs', '埋め込み更新ジョブ'),
    ('system_favorites', 'Favorites', 'お気に入り'),
    ('system_foreign_key_relations_1_m', 'Foreign-key relations 1:M', '外部キーリレーション 1:M'),
    ('system_foreign_key_relations_1_m_front_page', 'Foreign-key relations 1:M', '外部キーリレーション 1:M'),
    ('system_foreign_key_relations_m_m', 'Foreign-key relations M:M', '外部キーリレーション M:M'),
    ('system_foreign_key_relations_m_m_front_page', 'Foreign-key relations M:M', '外部キーリレーション M:M'),
    ('system_front_page_blocks', 'Home blocks', 'ホームのブロック'),
    ('system_functions', 'System functions', 'システム機能'),
    ('system_functions_front_page', 'System functions', 'システム機能'),
    ('system_group_table_func_rights', 'Group table-function rights', 'グループのテーブル機能権限'),
    ('system_group_table_func_rights_front_page', 'Group table-function rights', 'グループのテーブル機能権限'),
    ('system_lang_key_sources', 'Language-key sources', '言語キーのソース'),
    ('system_lang_key_sources_front_page', 'Language-key sources', '言語キーのソース'),
    ('system_lang_key_translations', 'Language key translations', '言語キーの翻訳'),
    ('system_lang_key_translations_front_page', 'Language key translations', '言語キーの翻訳'),
    ('system_lang_keys', 'Language keys', '言語キー'),
    ('system_lang_keys_archive', 'Language-key archive', '言語キーのアーカイブ'),
    ('system_lang_keys_archive_front_page', 'Language-key archive', '言語キーのアーカイブ'),
    ('system_lang_keys_front_page', 'Language keys', '言語キー'),
    ('system_languages', 'Languages', '言語'),
    ('system_languages_front_page', 'Languages', '言語'),
    ('system_permission_actions', 'Permission actions', '権限アクション'),
    ('system_permission_categories', 'Permission categories', '権限の分類'),
    ('system_row_access_rule_events', 'Row access rule events', '行アクセスルールのイベント'),
    ('system_row_access_rules', 'Row access rules', '行アクセスルール'),
    ('system_row_group_classifications', 'Classifications', '分類'),
    ('system_row_group_memberships', 'Row group memberships', '行グループのメンバーシップ'),
    ('system_row_groups', 'Row groups', '行グループ'),
    ('system_schema_migrations', 'Schema migrations', 'スキーママイグレーション'),
    ('system_schema_migrations_front_page', 'Schema migrations', 'スキーママイグレーション'),
    ('system_table_folders', 'Table folders', 'テーブルフォルダー'),
    ('system_table_folders_front_page', 'Table folders', 'テーブルフォルダー'),
    ('system_table_row_view_counts', 'Table row view counts', 'テーブル行の閲覧数'),
    ('system_table_row_view_counts_front_page', 'Table row view counts', 'テーブル行の閲覧数'),
    ('system_table_views', 'Table views', 'テーブルの表示形式'),
    ('system_table_views_front_page', 'Table views', 'テーブルの表示形式'),
    ('system_transaction_log', 'Transaction log', 'トランザクションログ'),
    ('system_transaction_log_front_page', 'Transaction log', 'トランザクションログ'),
    ('system_user_group_memberships', 'User group memberships', 'ユーザーグループのメンバーシップ'),
    ('system_user_group_memberships_front_page', 'User group memberships', 'ユーザーグループのメンバーシップ'),
    ('system_user_groups', 'User groups', 'ユーザーグループ'),
    ('system_user_groups_front_page', 'User groups', 'ユーザーグループ'),
    ('system_user_visual_preferences', 'User Visual Preferences', 'ユーザーの表示設定'),
    ('system_user_visual_preferences_front_page', 'User Visual Preferences', 'ユーザーの表示設定'),
    ('system_users', 'System users', 'システムユーザー'),
    ('system_users_front_page', 'Users', 'ユーザー'),
    ('system_view_field_set_assignments', 'View field assignments', '表示形式の項目割り当て'),
    ('system_view_field_set_assignments_front_page', 'View field assignments', '表示形式の項目割り当て'),
    ('tab_key', 'Tab key', 'タブキー'),
    ('tab_order', 'Tab order', 'タブの順序'),
    ('tab_order_json', 'Tab order JSON', 'タブ順序JSON'),
    ('table_a_column', 'Table A column', 'テーブルAの列'),
    ('table_a_uid', 'Table A UID', 'テーブルAのUID'),
    ('table_b_column', 'Table B column', 'テーブルBの列'),
    ('table_b_uid', 'Table B UID', 'テーブルBのUID'),
    ('table_cell_max_lines_help', 'Longer cells scroll inside the cell.', '長いセルはセル内でスクロールします。'),
    ('table_cell_max_lines_invalid', 'Enter a whole number from 1 to 30.', '1～30の整数を入力してください。'),
    ('table_cell_max_lines_label', 'Table cell line limit', 'テーブルセルの行数上限'),
    ('table_folder_hint', 'By default a new dataset goes into the current project''s folder, where it appears in the site navigation. Without a current project the default is database / other_tables. Datasets in other folders do not appear in the navigation.', '新しいデータセットは、デフォルトで現在のプロジェクトのフォルダーに保存され、サイトのナビゲーションに表示されます。現在のプロジェクトがない場合、デフォルトは database / other_tables です。他のフォルダーにあるデータセットはナビゲーションに表示されません。'),
    ('table_kind', 'Dataset kind', 'データセットの種類'),
    ('table_name', 'Table name', 'テーブル名'),
    ('table_tools', 'Table tools', 'テーブルツール'),
    ('table_uid', 'Table UID', 'テーブルUID'),
    ('table_view_settings', 'Table view settings', 'テーブル表示の設定'),
    ('tables', 'Tables', 'テーブル'),
    ('target_column_name', 'Target column name', '対象列名'),
    ('target_insert_specs', 'Target insert specifications', '対象の挿入仕様'),
    ('target_schema_name', 'Target schema name', '対象スキーマ名'),
    ('target_table_uid', 'Target table UID', '対象テーブルUID'),
    ('text_index_maintenance', 'Text index maintenance', 'テキストインデックスのメンテナンス'),
    ('text_search', 'Text search', 'テキスト検索'),
    ('text_value', 'Text value', 'テキスト値'),
    ('theme_toggle_dark', 'Theme: dark', 'テーマ：ダーク'),
    ('theme_toggle_light', 'Theme: light', 'テーマ：ライト'),
    ('theme_toggle_locked_dark', 'Theme: locked dark', 'テーマ：ダーク（固定）'),
    ('theme_toggle_locked_light', 'Theme: locked light', 'テーマ：ライト（固定）'),
    ('theme_toggle_system', 'Theme: system', 'テーマ：システム'),
    ('tiketit', 'Tickets', 'チケット'),
    ('tiketit_assets', 'Ticket images', 'チケットの画像'),
    ('tiketit_assets_front_page', 'Ticket images', 'チケットの画像'),
    ('tiketit_front_page', 'Tickets', 'チケット'),
    ('tiketti_id', 'Ticket ID', 'チケットID'),
    ('tila', 'Status', 'ステータス'),
    ('title', 'Title', 'タイトル'),
    ('todennakoisyys', 'Likelihood', '発生可能性'),
    ('tools', 'Tools', 'ツール'),
    ('translation', 'Translation', '翻訳'),
    ('translation_coverage', 'Translation coverage', '翻訳カバー率'),
    ('translation_helper', 'Translation helper', '翻訳アシスタント'),
    ('translations', 'Translations', '翻訳'),
    ('travel_deals', 'Travel deals', '旅行のお得情報'),
    ('travel_info', 'Travel info', '旅行情報'),
    ('travel_info_front_page', 'Travel information', '旅行情報'),
    ('tree_move_confirm', 'Move', '移動'),
    ('tree_move_folder_to_project', 'Move this folder to another project? All tables inside it move with it.', 'このフォルダーを別のプロジェクトに移動しますか？フォルダー内のすべてのテーブルも一緒に移動します。'),
    ('tree_move_project_title', 'Move to another project?', '別のプロジェクトに移動しますか？'),
    ('tree_move_tab_visibility_title', 'Change tab visibility?', 'タブの表示を変更しますか？'),
    ('tree_move_table_to_project', 'Move this table to another project? This changes which project includes the table.', 'このテーブルを別のプロジェクトに移動しますか？テーブルが属するプロジェクトが変わります。'),
    ('tree_move_table_to_root', 'Move this table to the project root? It will appear in the project''s main tabs.', 'このテーブルをプロジェクトのルートに移動しますか？プロジェクトのメインタブに表示されるようになります。'),
    ('tree_move_table_to_subfolder', 'Move this table into a subfolder? It stays in the project but leaves the project''s main tabs.', 'このテーブルをサブフォルダーに移動しますか？プロジェクト内には残りますが、プロジェクトのメインタブからは外れます。'),
    ('type_of_operation', 'Type of operation', '操作の種類'),
    ('ui.view.image_first_page_view', 'Page-sized image-first article', 'ページサイズの画像優先記事'),
    ('ui.view.image_first_view', 'Image-first article', '画像優先記事'),
    ('ui_only', 'UI only', 'UIのみ'),
    ('unknown', 'Unknown', '不明'),
    ('unsaved_changes', 'Unsaved changes', '未保存の変更'),
    ('update_field_set', 'Update field set', '項目セットを更新'),
    ('updated', 'Updated', '更新日時'),
    ('updated_at', 'Updated at', '更新日時'),
    ('url_path', 'URL path', 'URLパス'),
    ('url_route_endpoint', 'URL route endpoint', 'URLルートのエンドポイント'),
    ('usage_explanation', 'Usage explanation', '使用方法の説明'),
    ('use_metadata_default', 'Use metadata default', 'メタデータのデフォルトを使用'),
    ('use_site_default', 'Use site default', 'サイトのデフォルトを使用'),
    ('user', 'User', 'ユーザー'),
    ('user_group_id', 'User group ID', 'ユーザーグループID'),
    ('user_id', 'User id', 'ユーザーID'),
    ('user_tools', 'User tools', 'ユーザーツール'),
    ('username', 'Username', 'ユーザー名'),
    ('username_exists', 'The display name is already in use.', 'この表示名はすでに使用されています。'),
    ('users', 'Users', 'ユーザー'),
    ('users_and_groups', 'Users and groups', 'ユーザーとグループ'),
    ('vaikutus', 'Impact', '影響'),
    ('value_type', 'Value type', '値の種類'),
    ('vastuuhenkilo', 'Owner', '担当者'),
    ('vastuutiimi', 'Responsible team', '担当チーム'),
    ('verification_authenticator', 'Authenticator app', '認証アプリ'),
    ('verification_authenticator_description', 'Works with standard TOTP apps, including Google Authenticator.', 'Google Authenticatorを含む、標準的なTOTPアプリで使用できます。'),
    ('verification_authenticator_prompt', 'Enter the current code from your authenticator app.', '認証アプリに表示されている現在のコードを入力してください。'),
    ('verification_email', 'Email', 'メール'),
    ('verification_email_description', 'Sends a one-time code through Postmark. Requires a free external Postmark account.', 'Postmark経由でワンタイムコードを送信します。外部の無料Postmarkアカウントが必要です。'),
    ('verification_email_prompt', 'Verification code sent: $site_name', '確認コードを送信しました：$site_name'),
    ('verification_fixed_pin', 'Fixed PIN', '固定PIN'),
    ('verification_fixed_pin_description', 'Use the same private 4–8 digit PIN at every sign-in.', 'ログインのたびに、同じ4～8桁の個人用PINを使用します。'),
    ('verification_fixed_pin_prompt', 'Enter your fixed PIN.', '固定PINを入力してください。'),
    ('verification_none', 'No additional verification', '追加の確認なし'),
    ('verification_none_description', 'Sign in with username and password only.', 'ユーザー名とパスワードのみでログインします。'),
    ('version', 'Version', 'バージョン'),
    ('view_article', 'Article', '記事'),
    ('view_count', 'View count', '閲覧数'),
    ('view_field_assignments', 'View field assignments', '表示形式の項目割り当て'),
    ('view_field_assignments_description', 'Choose a dataset and view, then set the shared field order for the site or selected user groups.', 'データセットと表示形式を選択してから、サイト全体または選択したユーザーグループ向けの共通の項目順序を設定してください。'),
    ('view_field_assignments_drag', 'Drag to reorder', 'ドラッグして並べ替え'),
    ('view_field_assignments_fields', 'Fields', '項目'),
    ('view_field_assignments_group_placeholder', 'Select user groups', 'ユーザーグループを選択'),
    ('view_field_assignments_group_search', 'Search user groups', 'ユーザーグループを検索'),
    ('view_field_assignments_groups', 'User groups', 'ユーザーグループ'),
    ('view_field_assignments_instructions', 'Select a dataset from the tree to load its view fields.', 'ツリーからデータセットを選択すると、その表示形式の項目が読み込まれます。'),
    ('view_field_assignments_load_error', 'Field assignments could not be loaded. Nothing was changed.', '項目の割り当てを読み込めませんでした。変更は行われていません。'),
    ('view_field_assignments_loading', 'Loading field assignments…', '項目の割り当てを読み込み中…'),
    ('view_field_assignments_mixed_confirm', 'Save the shared changes while preserving each group''s current value for fields that still show a dash?', '共有の変更を保存し、ダッシュが表示されている項目については各グループの現在の値を維持しますか？'),
    ('view_field_assignments_mixed_value', 'Different values', '異なる値'),
    ('view_field_assignments_mixed_warning', 'The selected groups use different assignments. A dash keeps that field''s current value for each group; checked or empty applies one value to every selected group.', '選択したグループでは割り当てが異なります。ダッシュの場合は各グループのその項目の現在の値が維持され、チェックありまたは空欄の場合は選択したすべてのグループに同じ値が適用されます。'),
    ('view_field_assignments_move_down', 'Move down', '下へ移動'),
    ('view_field_assignments_move_up', 'Move up', '上へ移動'),
    ('view_field_assignments_name', 'Field collection name', '項目コレクション名'),
    ('view_field_assignments_priority', 'Group priority', 'グループの優先度'),
    ('view_field_assignments_priority_help', 'A larger number wins when a user belongs to several groups with different field assignments. A personal choice still wins over every group, and every group wins over the site default. If group priorities are equal, the group with the smaller numeric ID wins deterministically. Keep 0 for ordinary assignments and change it only when group memberships overlap intentionally.', 'ユーザーが異なる項目割り当てを持つ複数のグループに属している場合は、数値の大きいグループが優先されます。ただし、個人の選択はすべてのグループより優先され、グループの割り当てはサイトのデフォルトより優先されます。グループの優先度が同じ場合は、数値IDの小さいグループが常に同じ規則で優先されます。通常の割り当てでは0のままにし、グループのメンバーシップを意図的に重複させる場合にのみ変更してください。'),
    ('view_field_assignments_priority_help_label', 'Explain group priority', 'グループの優先度の説明'),
    ('view_field_assignments_restore', 'Restore inheritance', '継承を復元'),
    ('view_field_assignments_restore_confirm', 'Remove the selected assignment and restore inherited fields?', '選択した割り当てを削除して、継承された項目を復元しますか？'),
    ('view_field_assignments_save', 'Save assignment', '割り当てを保存'),
    ('view_field_assignments_search_fields', 'Search fields', '項目を検索'),
    ('view_field_assignments_select_field', 'Keep at least one visible field for every selected group before saving.', '保存する前に、選択した各グループに少なくとも1つの表示項目を残してください。'),
    ('view_field_assignments_select_group', 'Select at least one user group before saving or restoring inheritance.', '保存または継承の復元を行う前に、少なくとも1つのユーザーグループを選択してください。'),
    ('view_field_assignments_target_groups', 'Applies only to the selected groups', '選択したグループにのみ適用'),
    ('view_field_assignments_target_site', 'Applies to the whole site', 'サイト全体に適用'),
    ('view_field_assignments_view', 'View', '表示形式'),
    ('view_field_assignments_visible', 'Visible', '表示'),
    ('view_field_settings', 'View field settings', '表示形式の項目設定'),
    ('view_group_open_permissions', 'Open Permissions', '権限を開く'),
    ('view_group_permission_missing', 'This group does not have permission to open this view. Field selection does not grant access.', 'このグループにはこの表示形式を開く権限がありません。項目を選択してもアクセス権は付与されません。'),
    ('view_group_permissions_unavailable', 'View permissions could not be checked.', '表示形式の権限を確認できませんでした。'),
    ('view_key', 'View key', '表示形式キー'),
    ('view_status', 'View status', '表示形式の状態'),
    ('viewed_by_user_id', 'Viewed by user ID', '閲覧したユーザーID'),
    ('views', 'Views', '表示形式'),
    ('visible', 'Visible', '表示'),
    ('voimassaolo', 'Validity', '有効期間'),
    ('webhook_received_at', 'Webhook received at', 'Webhook受信日時'),
    ('website', 'Website', 'ウェブサイト'),
    ('workline_observatory', 'Workline observatory', 'ワークライン概況'),
    ('workline_publication_create_goal', 'Create publication', 'リリースを作成'),
    ('workline_publication_current_publication', 'Newest unpublished', '最新の未公開'),
    ('workline_publication_goal', 'Publications', 'リリース'),
    ('workline_publication_goal_key', 'Publication identity', 'リリースの識別子'),
    ('workline_publication_goal_outcome', 'Outcome and plan', '成果と計画'),
    ('workline_publication_goal_revision', 'Contract revision', '契約のリビジョン'),
    ('workline_publication_goal_title', 'Publication name', 'リリース名'),
    ('workline_publication_lock_goal', 'Lock publication contract', 'リリース契約をロック'),
    ('workline_publication_new_goal', 'Plan the next publication', '次のリリースを計画'),
    ('workline_publication_no_goal', 'No publications yet', 'リリースはまだありません'),
    ('workline_publication_publication_conflict', 'This publication changed. Review the refreshed state and try again.', 'このリリースは変更されました。更新された状態を確認して、もう一度お試しください。'),
    ('workline_publication_publication_history', 'Choose publication', 'リリースを選択'),
    ('workline_publication_publication_version', 'Publication version', 'リリースのバージョン'),
    ('workline_publication_published', 'Published', '公開済み'),
    ('workline_publication_published_at', 'Publication time', '公開日時'),
    ('workline_publication_reader_description', 'What readers gain (desktop and mobile)', '読者にとってのメリット（デスクトップとモバイル）'),
    ('workline_publication_release_target', 'Publications', 'リリース'),
    ('workline_publication_save_publication', 'Save publication', 'リリースを保存'),
    ('workline_publication_target_date', 'Target date', '目標日'),
    ('workline_publication_unpublished', 'Unpublished', '未公開'),
    ('write_comment', 'Write a comment', 'コメントを書く'),
    ('yue', 'Cantonese', '広東語')
)
INSERT INTO public.system_lang_key_translations AS existing
    (lang_key_id, language_code, translation, source_kind, review_status)
SELECT keys.id, 'ja', copy.ja, 'machine', 'needs_review'
FROM copy
JOIN public.system_lang_keys AS keys
  ON keys.lang_key = copy.lang_key
 AND btrim(keys.en) = copy.source_en
JOIN public.system_languages AS language ON language.language_code = 'ja'
ON CONFLICT (lang_key_id, language_code) DO NOTHING;

INSERT INTO public.system_data_repair_records(migration, action, detail)
SELECT 'japanese_interface_language', 'completed', jsonb_build_object('file', '20261202001850_add_japanese_interface_language.sql')
WHERE NOT EXISTS (SELECT 1 FROM public.system_data_repair_records
    WHERE migration = 'japanese_interface_language' AND action = 'completed');
INSERT INTO public.system_data_repair_records (migration, action, detail)
SELECT 'dataset_share_image_role', 'completed', jsonb_build_object('file','20261207006800_allow_dataset_share_image.sql')
WHERE NOT EXISTS (
    SELECT 1 FROM public.system_data_repair_records WHERE migration='dataset_share_image_role' AND action='completed'
);
INSERT INTO public.system_data_repair_records (migration, action, detail)
SELECT 'k94_strict_administrator_rule', 'completed', jsonb_build_object('file','20261207009400_strict_administrator_rule.sql')
WHERE NOT EXISTS (
    SELECT 1 FROM public.system_data_repair_records WHERE migration='k94_strict_administrator_rule' AND action='completed'
);
SELECT public.app_prune_orphan_row_group_memberships();

INSERT INTO public.system_data_repair_records (migration, action, detail)
SELECT 'row_group_memberships_of_deleted_rows', 'completed',
       jsonb_build_object('file', '20261207011140_remove_row_group_memberships_of_deleted_rows.sql')
WHERE NOT EXISTS (
    SELECT 1 FROM public.system_data_repair_records
    WHERE migration = 'row_group_memberships_of_deleted_rows' AND action = 'completed'
);
SELECT public.app_prune_orphan_row_access_rules();

INSERT INTO public.system_data_repair_records (migration, action, detail)
SELECT 'row_access_rules_of_deleted_rows', 'completed',
       jsonb_build_object('file', '20261207011142_remove_access_rules_of_deleted_rows.sql')
WHERE NOT EXISTS (
    SELECT 1 FROM public.system_data_repair_records
    WHERE migration = 'row_access_rules_of_deleted_rows' AND action = 'completed'
);
UPDATE public.system_comments AS comment
SET table_uid = registry.table_uid
FROM public.system_db_tables AS registry
WHERE comment.table_uid IS NULL AND registry.table_name = comment.table_name
  AND COALESCE(NULLIF(registry.schema_name, ''), 'public') = 'public';

UPDATE public.ai_chat_conversations AS chat
SET table_uid = registry.table_uid
FROM public.system_db_tables AS registry
WHERE chat.table_uid IS NULL AND registry.table_name = chat.dataset
  AND COALESCE(NULLIF(registry.schema_name, ''), 'public') = 'public';

INSERT INTO public.system_column_details
    (table_uid, column_name, data_type, co_number, lang_key, insertable, editable_in_ui)
SELECT registry.table_uid, col.column_name, col.data_type, col.ordinal_position, col.column_name, false, false
FROM information_schema.columns col JOIN public.system_db_tables registry
    ON registry.table_name = col.table_name AND COALESCE(NULLIF(registry.schema_name, ''), 'public') = 'public'
WHERE col.table_schema = 'public' AND col.table_name IN ('system_comments', 'ai_chat_conversations')
    AND col.column_name = 'table_uid'
    AND NOT EXISTS (SELECT 1 FROM public.system_column_details existing
        WHERE existing.table_uid = registry.table_uid AND existing.column_name = col.column_name);

INSERT INTO public.system_data_repair_records (migration, action, detail)
SELECT 'comments_and_chats_bound_to_dataset_identity', 'completed',
       jsonb_build_object('file', '20261207011145_bind_comments_and_chats_to_dataset_identity.sql')
WHERE NOT EXISTS (
    SELECT 1 FROM public.system_data_repair_records
    WHERE migration = 'comments_and_chats_bound_to_dataset_identity' AND action = 'completed'
);
DO $existing_datasets$
DECLARE
    target regclass;
BEGIN
    FOR target IN
        SELECT DISTINCT c.oid::regclass FROM public.system_db_tables AS dataset
        JOIN pg_catalog.pg_class AS c ON c.oid = to_regclass('public.' || quote_ident(dataset.table_name))
        WHERE COALESCE(NULLIF(dataset.schema_name, ''), 'public') = 'public'
        ORDER BY 1
    LOOP
        PERFORM public.app_attach_row_comment_cleanup(target);
    END LOOP;
END
$existing_datasets$;

CREATE OR REPLACE TRIGGER attach_new_dataset_comment_cleanup AFTER INSERT ON public.system_db_tables
    FOR EACH ROW EXECUTE FUNCTION public.app_attach_new_dataset_comment_cleanup();
CREATE OR REPLACE TRIGGER lock_row_for_comment BEFORE INSERT OR UPDATE OF table_uid, row_id ON public.system_comments
    FOR EACH ROW EXECUTE FUNCTION public.app_lock_row_for_comment();

INSERT INTO public.system_data_repair_records (migration, action, detail)
SELECT 'row_comment_cleanup', 'completed', jsonb_build_object('file', '20261211012400_delete_comments_with_parent_rows.sql')
WHERE NOT EXISTS (SELECT 1 FROM public.system_data_repair_records WHERE migration = 'row_comment_cleanup' AND action = 'completed');
DO $existing_datasets$
DECLARE
    target regclass;
BEGIN
    FOR target IN
        SELECT DISTINCT c.oid::regclass FROM public.system_db_tables AS dataset
        JOIN pg_catalog.pg_class AS c ON c.oid = to_regclass('public.' || quote_ident(dataset.table_name))
        WHERE COALESCE(NULLIF(dataset.schema_name, ''), 'public') = 'public'
        ORDER BY 1
    LOOP
        PERFORM public.app_attach_row_comment_cleanup(target);
    END LOOP;
END
$existing_datasets$;

INSERT INTO public.system_data_repair_records (migration, action, detail)
SELECT 'row_ai_conversations', 'completed', jsonb_build_object('file', '20261211012500_add_row_ai_conversations.sql')
WHERE NOT EXISTS (SELECT 1 FROM public.system_data_repair_records WHERE migration = 'row_ai_conversations' AND action = 'completed');

-- Drain article events before the next data migration without changing other constraints.
DO $article_bundle_seed_boundary$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_catalog.pg_constraint
               WHERE conrelid = 'public.system_db_tables'::regclass
                 AND conname = 'article_bundle_invariant') THEN
        SET CONSTRAINTS public.article_bundle_invariant IMMEDIATE;
        SET CONSTRAINTS public.article_bundle_invariant DEFERRED;
    END IF;
END $article_bundle_seed_boundary$;
-- 20261015000012_materialize_article_bundles.sql
-- Materializes legacy Article settings once, retaining authored IFAV values and audiences.
-- Connects upgrades and post-seed bootstrap through the same locked atomic data step.
-- VERSION_DB: 9.12.0
-- VERSION_DB_OWNER: 20261015000099_record_database_release_9_12_0.sql
-- COMPLETION_MARKER: article_bundle_materialization
-- FINAL_CHECK: public.app_check_article_bundles()

-- The migration runner executes this whole file in one transaction. Do not split
-- registration, assertions and marker into independently committed operations.
DO $materialize$
DECLARE target record; dataset record; item record; source record; bundle bigint; chosen integer;
        position integer; findings text; blocks jsonb; canonical jsonb; projection_key text; section text;
        raw jsonb; cell jsonb; prior_cell jsonb;
BEGIN
 PERFORM pg_advisory_xact_lock(hashtextextended('article_bundle_materialization',0));
 LOCK TABLE public.system_db_tables,public.system_view_field_set_assignments,
  public.system_column_field_sets,public.system_column_field_set_members,public.system_column_details,
  public.system_table_views,public.system_functions,public.system_group_table_func_rights IN SHARE ROW EXCLUSIVE MODE;
 -- Completed replay never registers, recopies, reinitializes or grants anything.
 IF EXISTS(SELECT 1 FROM public.system_data_repair_records WHERE migration='article_bundle_materialization' AND action='completed') THEN
  RETURN;
 END IF;

 -- Drain any bootstrap events and fire each materialization statement's events
 -- before the completion marker exists. The unchanged runtime handler returns
 -- without checking until that marker; the explicit final check covers it all.
 SET CONSTRAINTS public.article_bundle_invariant IMMEDIATE;

 INSERT INTO public.system_table_views(name,view_key,status)
  SELECT p.view_key,p.view_key,'active' FROM unnest(public.app_article_keys()) p(view_key) WHERE true ON CONFLICT(view_key) DO NOTHING;
 INSERT INTO public.system_functions(name,package,disabled,specific_table_related,url_route_endpoint,ui_only,rate_limit_amount,rate_limit_minutes,creation_spec)
  SELECT 'ui.view.'||p.view_key,'frontend',false,false,'/ui/view/'||p.view_key,true,200,20,'Independent article presentation right.'
  FROM unnest(ARRAY['image_first_view','image_first_page_view']) p(view_key) WHERE true ON CONFLICT(name) DO NOTHING;
 IF EXISTS(SELECT 1 FROM unnest(public.app_article_keys()) p(view_key) WHERE NOT EXISTS(
  SELECT 1 FROM public.system_functions f WHERE f.name='ui.view.'||p.view_key AND f.url_route_endpoint='/ui/view/'||p.view_key)) THEN
  RAISE EXCEPTION 'authored article permission identity conflicts with its route';
 END IF;
 INSERT INTO public.system_lang_keys(lang_key,fi,en,ch,yue,creation_spec)
  VALUES('ui.view.image_first_view','Kuvapainotteinen artikkeli','Image-first article','图片优先文章','圖片優先文章','Article presentation permission name.'),
   ('ui.view.image_first_page_view','Sivukokoinen kuvapainotteinen artikkeli','Page-sized image-first article','页面大小的图片优先文章','頁面大小的圖片優先文章','Article presentation permission name.')
  ON CONFLICT(lang_key) DO UPDATE SET
   fi=CASE WHEN NULLIF(btrim(system_lang_keys.fi),'') IS NULL THEN EXCLUDED.fi ELSE system_lang_keys.fi END,
   en=CASE WHEN NULLIF(btrim(system_lang_keys.en),'') IS NULL THEN EXCLUDED.en ELSE system_lang_keys.en END,
   ch=CASE WHEN NULLIF(btrim(system_lang_keys.ch),'') IS NULL THEN EXCLUDED.ch ELSE system_lang_keys.ch END,
   yue=CASE WHEN NULLIF(btrim(system_lang_keys.yue),'') IS NULL THEN EXCLUDED.yue ELSE system_lang_keys.yue END;
 INSERT INTO public.system_lang_key_translations(lang_key_id,language_code,translation,source_kind,review_status)
  SELECT k.id,t.code,t.copy,'manual','approved' FROM public.system_lang_keys k
  CROSS JOIN LATERAL(VALUES('fi',k.fi),('en',k.en),('zh-CN',k.ch),('zh-TW',k.yue),('zh-HK',k.yue)) t(code,copy)
  JOIN public.system_languages l ON l.language_code=t.code
  WHERE k.lang_key IN('ui.view.image_first_view','ui.view.image_first_page_view')
  ON CONFLICT(lang_key_id,language_code) DO UPDATE SET translation=EXCLUDED.translation
   WHERE NULLIF(btrim(system_lang_key_translations.translation),'') IS NULL;

 -- Fresh bootstrap's metadata completion already sees the folded columns.
 -- An upgrade adds the same three metadata rows with that protocol's defaults,
 -- without touching authored metadata or assigning a reader's column rights.
 INSERT INTO public.system_column_details(table_uid,column_name,data_type,co_number,card_element,show_key_on_card,editable_in_ui)
  SELECT registry.table_uid,attribute.attname,pg_catalog.format_type(attribute.atttypid,attribute.atttypmod),attribute.attnum,'details',NULL,true
  FROM public.system_db_tables registry JOIN pg_catalog.pg_attribute attribute
   ON attribute.attrelid=to_regclass(format('%I.%I',COALESCE(NULLIF(registry.schema_name,''),'public'),registry.table_name))
  WHERE COALESCE(NULLIF(registry.schema_name,''),'public')='public' AND attribute.attnum>0 AND NOT attribute.attisdropped
   AND (registry.table_name,attribute.attname) IN (('system_db_tables','article_opener_policy'),
    ('system_column_field_sets','article_family'),('system_column_field_set_members','presentation_values'))
   AND NOT EXISTS(SELECT 1 FROM public.system_column_details c WHERE c.table_uid=registry.table_uid AND c.column_name=attribute.attname)
  ORDER BY registry.table_uid,attribute.attnum;

 CREATE TEMP TABLE article_upgrade_sources ON COMMIT DROP AS
  SELECT a.table_uid,a.user_id,a.group_id,a.group_priority,a.created_by,v.view_key,m.column_uid,m.sort_order,m.column_width_px
  FROM public.system_view_field_set_assignments a JOIN public.system_table_views v ON v.id=a.view_id
  LEFT JOIN public.system_column_field_set_members m ON m.field_set_id=a.field_set_id
  WHERE v.view_key=ANY(public.app_article_keys());
 CREATE TEMP TABLE article_upgrade_targets ON COMMIT DROP AS
  SELECT DISTINCT table_uid,user_id,group_id FROM article_upgrade_sources
  UNION SELECT table_uid,NULL::bigint,NULL::bigint FROM public.system_db_tables;
 CREATE TEMP TABLE article_upgrade_rights ON COMMIT DROP AS SELECT * FROM public.system_group_table_func_rights;
 CREATE TEMP TABLE article_upgrade_blocks ON COMMIT DROP AS SELECT table_uid,article_section_initial_open FROM public.system_db_tables;
 IF EXISTS(SELECT 1 FROM article_upgrade_sources GROUP BY table_uid,user_id,group_id HAVING count(DISTINCT group_priority)>1) THEN
  RAISE EXCEPTION 'authored article presentation precedence conflicts; upgrade refused';
 END IF;
 IF EXISTS(SELECT 1 FROM article_upgrade_sources s JOIN public.system_column_details c ON c.column_uid=s.column_uid
  WHERE COALESCE(c.hide_everywhere,false) OR COALESCE(c.client_delivery_mode,'include')<>'include') THEN
  RAISE EXCEPTION 'legacy article assignment contains a forbidden field; upgrade refused';
 END IF;
 IF EXISTS(SELECT 1 FROM article_upgrade_sources s JOIN public.system_column_field_sets b ON b.table_uid=s.table_uid AND b.article_family) THEN
  RAISE EXCEPTION 'unmarked article bundles exist; upgrade refused';
 END IF;

 CREATE TEMP TABLE article_upgrade_nodes(uid integer PRIMARY KEY,rank integer,emitted boolean DEFAULT false) ON COMMIT DROP;
 CREATE TEMP TABLE article_upgrade_edges(predecessor integer,successor integer,PRIMARY KEY(predecessor,successor)) ON COMMIT DROP;
 CREATE TEMP TABLE article_upgrade_expected(view_key text,column_uid integer,sort_order integer,column_width_px integer) ON COMMIT DROP;
 FOR target IN SELECT * FROM article_upgrade_targets ORDER BY table_uid,user_id NULLS FIRST,group_id NULLS FIRST LOOP
  TRUNCATE article_upgrade_nodes,article_upgrade_edges,article_upgrade_expected;
  -- Article comes only from this exact target, never the migrating reader.
  IF EXISTS(SELECT 1 FROM article_upgrade_sources s WHERE s.table_uid=target.table_uid AND s.user_id IS NOT DISTINCT FROM target.user_id
    AND s.group_id IS NOT DISTINCT FROM target.group_id AND s.view_key='article_view') THEN
   INSERT INTO article_upgrade_expected SELECT view_key,column_uid,sort_order,column_width_px FROM article_upgrade_sources s
    WHERE s.table_uid=target.table_uid AND s.user_id IS NOT DISTINCT FROM target.user_id AND s.group_id IS NOT DISTINCT FROM target.group_id
     AND s.view_key='article_view' AND s.column_uid IS NOT NULL;
  ELSE
   INSERT INTO article_upgrade_expected SELECT 'article_view',column_uid,row_number() OVER(ORDER BY co_number NULLS LAST,column_uid),NULL
    FROM public.system_column_details WHERE table_uid=target.table_uid AND NOT COALESCE(hide_everywhere,false)
     AND COALESCE(client_delivery_mode,'include')='include';
  END IF;
  FOREACH projection_key IN ARRAY ARRAY['image_first_view','image_first_page_view'] LOOP
   IF EXISTS(SELECT 1 FROM article_upgrade_sources s WHERE s.table_uid=target.table_uid AND s.user_id IS NOT DISTINCT FROM target.user_id
     AND s.group_id IS NOT DISTINCT FROM target.group_id AND s.view_key=projection_key) THEN
    INSERT INTO article_upgrade_expected SELECT view_key,column_uid,sort_order,column_width_px FROM article_upgrade_sources s
     WHERE s.table_uid=target.table_uid AND s.user_id IS NOT DISTINCT FROM target.user_id AND s.group_id IS NOT DISTINCT FROM target.group_id
      AND s.view_key=projection_key AND s.column_uid IS NOT NULL;
   ELSE
    INSERT INTO article_upgrade_expected SELECT projection_key,column_uid,sort_order,column_width_px FROM article_upgrade_expected
     WHERE view_key=CASE projection_key WHEN 'image_first_view' THEN 'article_view' ELSE 'image_first_view' END;
   END IF;
  END LOOP;
  INSERT INTO article_upgrade_nodes(uid,rank)
   SELECT column_uid,min(sort_order+CASE view_key WHEN 'article_view' THEN 0 WHEN 'image_first_view' THEN 1000000 ELSE 2000000 END)
   FROM article_upgrade_expected GROUP BY column_uid;
  INSERT INTO article_upgrade_edges SELECT DISTINCT column_uid,successor FROM(
   SELECT column_uid,lead(column_uid) OVER(PARTITION BY view_key ORDER BY sort_order) successor FROM article_upgrade_expected) ordered
   WHERE successor IS NOT NULL;
  INSERT INTO public.system_column_field_sets(table_uid,owner_user_id,name,article_family,created_by)
   SELECT target.table_uid,target.user_id,public.app_article_bundle_name(target.table_uid,target.user_id,'Article upgrade bundle '||COALESCE('u'||target.user_id,'g'||target.group_id,'site')),true,min(created_by)
   FROM article_upgrade_sources s WHERE s.table_uid=target.table_uid AND s.user_id IS NOT DISTINCT FROM target.user_id AND s.group_id IS NOT DISTINCT FROM target.group_id
   RETURNING id INTO bundle;
  position:=0;
  -- A stable topological merge retains each authored projection's relative order.
  -- Cycles are incompatible orders: abort the entire migration, including grants.
  LOOP
   SELECT n.uid INTO chosen FROM article_upgrade_nodes n WHERE NOT n.emitted AND NOT EXISTS(
    SELECT 1 FROM article_upgrade_edges e JOIN article_upgrade_nodes p ON p.uid=e.predecessor
     WHERE e.successor=n.uid AND NOT p.emitted) ORDER BY n.rank,n.uid LIMIT 1;
   EXIT WHEN chosen IS NULL;
   position:=position+1;
   raw:=public.app_article_values(false);
   FOR source IN SELECT * FROM article_upgrade_expected WHERE column_uid=chosen LOOP
    raw:=jsonb_set(raw,ARRAY[source.view_key],jsonb_build_object('visible',true,'width_px',source.column_width_px));
   END LOOP;
   INSERT INTO public.system_column_field_set_members(field_set_id,table_uid,column_uid,sort_order,presentation_values)
    VALUES(bundle,target.table_uid,chosen,position,raw);
   UPDATE article_upgrade_nodes SET emitted=true WHERE uid=chosen;
  END LOOP;
  IF EXISTS(SELECT 1 FROM article_upgrade_nodes WHERE NOT emitted) THEN RAISE EXCEPTION 'authored IFAV order conflicts; upgrade refused'; END IF;
  INSERT INTO public.system_view_field_set_assignments(user_id,group_id,table_uid,view_id,field_set_id,group_priority,created_by)
   SELECT target.user_id,target.group_id,target.table_uid,v.id,bundle,COALESCE((SELECT max(s.group_priority) FROM article_upgrade_sources s
    WHERE s.table_uid=target.table_uid AND s.user_id IS NOT DISTINCT FROM target.user_id AND s.group_id IS NOT DISTINCT FROM target.group_id),0),
    (SELECT min(s.created_by) FROM article_upgrade_sources s WHERE s.table_uid=target.table_uid AND s.user_id IS NOT DISTINCT FROM target.user_id AND s.group_id IS NOT DISTINCT FROM target.group_id)
   FROM public.system_table_views v WHERE v.view_key=ANY(public.app_article_keys())
   ON CONFLICT(user_id,group_id,table_uid,view_id) DO UPDATE SET field_set_id=EXCLUDED.field_set_id;
  FOREACH projection_key IN ARRAY public.app_article_keys() LOOP
   IF (SELECT jsonb_agg(jsonb_build_array(column_uid,column_width_px) ORDER BY sort_order) FROM article_upgrade_expected WHERE view_key=projection_key)
      IS DISTINCT FROM (SELECT jsonb_agg(jsonb_build_array(column_uid,(presentation_values->projection_key->>'width_px')::integer) ORDER BY sort_order)
       FROM public.system_column_field_set_members WHERE field_set_id=bundle AND presentation_values->projection_key->'visible'='true') THEN
    RAISE EXCEPTION 'article ordered UID/width preservation failed';
   END IF;
  END LOOP;
 END LOOP;

 FOR dataset IN SELECT * FROM article_upgrade_blocks LOOP
  blocks:=dataset.article_section_initial_open;
  IF jsonb_typeof(blocks)<>'object' OR EXISTS(SELECT 1 FROM jsonb_object_keys(blocks) k
     WHERE k NOT IN('classic','image_first','article_view','image_first_view','image_first_page_view')) THEN
   RAISE EXCEPTION 'unknown legacy article block settings';
  END IF;
  canonical:=public.app_article_section_defaults();
  FOREACH projection_key IN ARRAY public.app_article_keys() LOOP
   prior_cell:=blocks->CASE projection_key WHEN 'article_view' THEN 'classic' WHEN 'image_first_view' THEN 'image_first' ELSE projection_key END;
   cell:=blocks->projection_key;
   IF prior_cell IS NOT NULL AND jsonb_typeof(prior_cell)<>'object' OR cell IS NOT NULL AND jsonb_typeof(cell)<>'object' THEN
    RAISE EXCEPTION 'invalid legacy article block settings';
   END IF;
   IF EXISTS(SELECT 1 FROM jsonb_each(COALESCE(prior_cell,'{}')||COALESCE(cell,'{}')) p
     WHERE NOT canonical->projection_key ? p.key OR jsonb_typeof(p.value)<>'boolean') THEN RAISE EXCEPTION 'invalid article section'; END IF;
   IF EXISTS(SELECT 1 FROM jsonb_each(COALESCE(prior_cell,'{}')) p WHERE cell ? p.key AND cell->p.key<>p.value) THEN
    RAISE EXCEPTION 'conflicting canonical and legacy article blocks';
   END IF;
   IF projection_key='image_first_page_view' THEN canonical:=jsonb_set(canonical,ARRAY[projection_key],canonical->'image_first_view'); END IF;
   FOR section IN SELECT jsonb_object_keys(canonical->projection_key) LOOP
    canonical:=jsonb_set(canonical,ARRAY[projection_key,section],COALESCE(cell->section,prior_cell->section,canonical->projection_key->section));
   END LOOP;
  END LOOP;
  IF NOT public.app_valid_article_sections(canonical) THEN RAISE EXCEPTION 'canonical block assertion failed'; END IF;
  UPDATE public.system_db_tables SET article_section_initial_open=canonical WHERE table_uid=dataset.table_uid;
 END LOOP;

 -- Actual authored group grants only, including NULL/global and dataset scopes.
 -- Page receives the initial IFAV audience (authored IFAV plus copied Article).
 FOREACH projection_key IN ARRAY ARRAY['image_first_view','image_first_page_view'] LOOP
  INSERT INTO public.system_group_table_func_rights(user_group_id,function_id,target_schema_name,target_table_uid,creation_spec)
   SELECT r.user_group_id,destination.id,r.target_schema_name,r.target_table_uid,'One-time article audience materialization.'
   FROM public.system_group_table_func_rights r JOIN public.system_functions origin ON origin.id=r.function_id
   CROSS JOIN public.system_functions destination
   WHERE origin.url_route_endpoint='/ui/view/'||CASE projection_key WHEN 'image_first_view' THEN 'article_view' ELSE 'image_first_view' END
    AND origin.disabled IS FALSE
    AND destination.name='ui.view.'||projection_key AND NOT EXISTS(
     SELECT 1 FROM public.system_group_table_func_rights existing WHERE existing.user_group_id=r.user_group_id
      AND existing.function_id=destination.id AND existing.target_schema_name IS NOT DISTINCT FROM r.target_schema_name
      AND existing.target_table_uid IS NOT DISTINCT FROM r.target_table_uid) ON CONFLICT DO NOTHING;
  IF EXISTS(SELECT 1 FROM public.system_group_table_func_rights r JOIN public.system_functions origin ON origin.id=r.function_id
   CROSS JOIN public.system_functions destination
   WHERE origin.url_route_endpoint='/ui/view/'||CASE projection_key WHEN 'image_first_view' THEN 'article_view' ELSE 'image_first_view' END
    AND origin.disabled IS FALSE
    AND destination.name='ui.view.'||projection_key AND NOT EXISTS(
     SELECT 1 FROM public.system_group_table_func_rights copied WHERE copied.user_group_id=r.user_group_id AND copied.function_id=destination.id
      AND copied.target_schema_name IS NOT DISTINCT FROM r.target_schema_name AND copied.target_table_uid IS NOT DISTINCT FROM r.target_table_uid)) THEN
   RAISE EXCEPTION 'complete article audience scope preservation failed';
  END IF;
 END LOOP;
 -- Compare every authored column without a quadratic, unanalysed temp-table
 -- anti-join. EXCEPT removes a source row only when an identical JSON row exists.
 IF EXISTS(SELECT to_jsonb(b) FROM article_upgrade_rights b EXCEPT SELECT to_jsonb(a) FROM public.system_group_table_func_rights a) THEN
  RAISE EXCEPTION 'authored grant preservation failed';
 END IF;
 SELECT string_agg(f,'; ') INTO findings FROM public.app_check_article_bundles() f;
 IF findings IS NOT NULL THEN RAISE EXCEPTION 'article materialization refused: %',findings; END IF;
 INSERT INTO public.system_data_repair_records(migration,action,detail)
  VALUES('article_bundle_materialization','completed',jsonb_build_object('file','20261015000012_materialize_article_bundles.sql',
   'targets',(SELECT count(*) FROM article_upgrade_targets),
   'source_assignments',(SELECT count(DISTINCT(table_uid,user_id,group_id,view_key)) FROM article_upgrade_sources)));
 -- The marker is the last write, and its table has no article invariant trigger.
 -- All covered writes fired before it; no deferred event remains for commit.
 -- Restore deferral for later bootstrap steps in this same transaction too.
 SET CONSTRAINTS public.article_bundle_invariant DEFERRED;
END $materialize$;

-- Drain article events before the next data migration without changing other constraints.
DO $article_bundle_seed_boundary$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_catalog.pg_constraint
               WHERE conrelid = 'public.system_db_tables'::regclass
                 AND conname = 'article_bundle_invariant') THEN
        SET CONSTRAINTS public.article_bundle_invariant IMMEDIATE;
        SET CONSTRAINTS public.article_bundle_invariant DEFERRED;
    END IF;
END $article_bundle_seed_boundary$;
-- 20261106000100_move_disclosure_defaults_to_appearance.sql
-- Moves article and palette opening defaults to the existing three-place appearance owner.
-- Owner decision K604 (6 November): all disclosures start closed, including articles.
-- Audit legacy defaults before removal; title, primary image and article text are not disclosures.
-- No browser choice is imported into server storage. Bottom related-row tabs are unchanged.
-- VERSION_DB: 9.13.7
-- VERSION_DB_OWNER: 20261106000199_record_database_release_disclosure_defaults.sql
-- COMPLETION_MARKER: disclosure_appearance_defaults
-- FINAL_CHECK: public.app_check_disclosure_appearance_defaults()

CREATE OR REPLACE FUNCTION public.app_dataset_appearance_v2_rules()
RETURNS jsonb LANGUAGE sql IMMUTABLE SET search_path=pg_catalog AS $rules$
 SELECT '
{
 "light.oval_enabled": {"place":"tab_only","type":"boolean","default":true,"dark_default":false},
 "light.oval_width": {"place":"tab_only","type":"number","default":32,"min":20,"max":140,"step":1},
 "light.oval_height": {"place":"tab_only","type":"number","default":67,"min":20,"max":140,"step":1},
 "light.oval_position_y": {"place":"tab_only","type":"number","default":56,"min":0,"max":100,"step":1},
 "light.center_opacity": {"place":"tab_only","type":"number","default":0.4,"min":0,"max":1,"step":0.05},
 "light.mid_opacity": {"place":"tab_only","type":"number","default":0.7,"min":0,"max":1,"step":0.05},
 "light.edge_opacity": {"place":"tab_only","type":"number","default":1,"min":0,"max":1,"step":0.05},
 "light.center_stop": {"place":"tab_only","type":"number","default":39,"min":0,"max":100,"step":1},
 "light.mid_stop": {"place":"tab_only","type":"number","default":55,"min":0,"max":100,"step":1},
 "light.edge_stop": {"place":"tab_only","type":"number","default":80,"min":0,"max":100,"step":1},
 "light.image_opacity": {"place":"tab_only","type":"number","default":1,"min":0,"max":1,"step":0.05,"dark_default":0.3},
 "light.overlay_opacity": {"place":"tab_only","type":"number","default":0,"min":0,"max":1,"step":0.01},
 "light.image_blur": {"place":"tab_only","type":"number","default":1,"min":0,"max":24,"step":1},
 "dark.oval_enabled": {"place":"tab_only","type":"boolean","default":false,"dark_default":false},
 "dark.oval_width": {"place":"tab_only","type":"number","default":32,"min":20,"max":140,"step":1},
 "dark.oval_height": {"place":"tab_only","type":"number","default":67,"min":20,"max":140,"step":1},
 "dark.oval_position_y": {"place":"tab_only","type":"number","default":56,"min":0,"max":100,"step":1},
 "dark.center_opacity": {"place":"tab_only","type":"number","default":0.4,"min":0,"max":1,"step":0.05},
 "dark.mid_opacity": {"place":"tab_only","type":"number","default":0.7,"min":0,"max":1,"step":0.05},
 "dark.edge_opacity": {"place":"tab_only","type":"number","default":1,"min":0,"max":1,"step":0.05},
 "dark.center_stop": {"place":"tab_only","type":"number","default":39,"min":0,"max":100,"step":1},
 "dark.mid_stop": {"place":"tab_only","type":"number","default":55,"min":0,"max":100,"step":1},
 "dark.edge_stop": {"place":"tab_only","type":"number","default":80,"min":0,"max":100,"step":1},
 "dark.image_opacity": {"place":"tab_only","type":"number","default":0.3,"min":0,"max":1,"step":0.05,"dark_default":0.3},
 "dark.overlay_opacity": {"place":"tab_only","type":"number","default":0,"min":0,"max":1,"step":0.01},
 "dark.image_blur": {"place":"tab_only","type":"number","default":1,"min":0,"max":24,"step":1},
 "shared.hero_extra_height": {"place":"tab_only","type":"number","default":40,"min":0,"max":240,"step":5},
 "shared.hero_bottom_fade": {"place":"tab_only","type":"number","default":48,"min":0,"max":200,"step":2},
 "shared.card_image_width": {"place":"site_default","type":"number","default":300,"min":30,"max":600,"step":5},
 "shared.card_image_presentation": {"place":"site_default","type":"string","default":"contain","values":["cover","contain","contain_blur"]},
 "shared.article_image_caption_position": {"place":"site_default","type":"string","default":"below","values":["below","overlay"]},
 "shared.card_show_all_fields": {"place":"site_default","type":"boolean","default":true},
 "shared.label_value_layout": {"place":"site_default","type":"string","default":"stacked","values":["stacked","inline"],"development_values":["auto"]},
 "shared.card_style_variant": {"place":"site_default","type":"string","default":"modern","values":["standard","modern"]},
 "shared.card_description_lines": {"place":"site_default","type":"integer","default":2,"min":1,"max":12,"step":1},
 "shared.card_detail_columns": {"place":"site_default","type":"integer","default":2,"min":1,"max":4,"step":1},
 "shared.active_tab_fade": {"place":"site_only","type":"number","default":25,"min":0,"max":100,"step":1},
 "shared.active_tab_max_opacity": {"place":"site_only","type":"number","default":1,"min":0,"max":1,"step":0.05},
 "shared.active_tab_glow_intensity": {"place":"site_only","type":"number","default":0.5,"min":0,"max":1,"step":0.05},
 "shared.active_tab_glow_width": {"place":"site_only","type":"number","default":2,"min":0,"max":8,"step":0.25},
 "shared.active_tab_glow_blur": {"place":"site_only","type":"number","default":4,"min":0,"max":12,"step":0.5},
 "shared.filterbar_content_top_space": {"place":"site_default","type":"number","default":40,"min":0,"max":200,"step":2},
 "shared.active_filter_remove_side": {"place":"site_only","type":"string","default":"start","values":["start","end"]},
 "shared.row_group_heading_order": {"place":"site_only","type":"string","default":"manual","values":["manual","result_count"]},
 "shared.brand_color": {"place":"site_only","type":"hex_color","default":"#1a8fe6"},
 "shared.row_article_default_presentation": {"place":"site_default","type":"string","default":"article_view","values":["article_view","image_first_view","image_first_page_view"]},
 "shared.filterbar_filters_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.filterbar_search_overview_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.filterbar_search_controls_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.filterbar_tools_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.filterbar_views_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.filterbar_field_sets_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.filterbar_style_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.filterbar_chat_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.article_view_details_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.article_view_images_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.article_view_attachments_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.article_view_related_rows_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.article_view_task_progress_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.image_first_view_details_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.image_first_page_view_details_initial_open": {"place":"site_default","type":"boolean","default":false}
}'::jsonb;
$rules$;

CREATE OR REPLACE FUNCTION public.app_valid_dataset_appearance_v2(appearance_values jsonb, place text, complete boolean)
RETURNS boolean LANGUAGE plpgsql IMMUTABLE SET search_path=pg_catalog,public AS $check$
DECLARE item record; rule jsonb; number numeric; wanted integer;
BEGIN
    IF appearance_values IS NULL OR jsonb_typeof(appearance_values) <> 'object' THEN RETURN false; END IF;
    -- Additive stored-read compatibility only: old sites need no data backfill.
    -- A present value still goes through the same strict enum/type validation.
    IF place='site_only' AND complete AND NOT appearance_values ? 'shared.row_group_heading_order' THEN
        appearance_values := jsonb_build_object('shared.row_group_heading_order',
            public.app_dataset_appearance_v2_rules()->'shared.row_group_heading_order'->'default') || appearance_values;
    END IF;
    IF place='site_default' AND complete AND NOT appearance_values ? 'shared.row_article_default_presentation' THEN
        appearance_values := jsonb_build_object('shared.row_article_default_presentation',
            public.app_dataset_appearance_v2_rules()->'shared.row_article_default_presentation'->'default') || appearance_values;
    END IF;
    -- Additive read compatibility for old complete maps, never for unknown leaves.
    IF place='site_default' AND complete THEN
        appearance_values := (SELECT COALESCE(jsonb_object_agg(key,value->'default'),'{}')
            FROM jsonb_each(public.app_dataset_appearance_v2_rules())
            WHERE key LIKE 'shared.%_initial_open' AND value->>'place'='site_default') || appearance_values;
    END IF;
    SELECT count(*) INTO wanted FROM jsonb_each(public.app_dataset_appearance_v2_rules()) WHERE value->>'place'=place;
    IF complete AND (SELECT count(*) FROM jsonb_each(appearance_values)) <> wanted THEN RETURN false; END IF;
    FOR item IN SELECT * FROM jsonb_each(appearance_values) LOOP
        rule := public.app_dataset_appearance_v2_rules()->item.key;
        IF rule IS NULL OR rule->>'place' <> place OR item.value='null'::jsonb THEN RETURN false; END IF;
        CASE rule->>'type'
        WHEN 'boolean' THEN IF jsonb_typeof(item.value) <> 'boolean' THEN RETURN false; END IF;
        WHEN 'number', 'integer' THEN
            IF jsonb_typeof(item.value) <> 'number' THEN RETURN false; END IF;
            number := item.value::text::numeric;
            IF number < (rule->>'min')::numeric OR number > (rule->>'max')::numeric
               OR (rule->>'type'='integer' AND number <> trunc(number)) THEN RETURN false; END IF;
        WHEN 'hex_color' THEN
            IF jsonb_typeof(item.value) <> 'string' OR (item.value #>> '{}') !~ '^#[0-9A-Fa-f]{6}$' THEN RETURN false; END IF;
        WHEN 'string' THEN
            IF jsonb_typeof(item.value) <> 'string' OR NOT (COALESCE(rule->'values','[]') || COALESCE(rule->'development_values','[]')) @> jsonb_build_array(item.value) THEN RETURN false; END IF;
        ELSE RETURN false;
        END CASE;
    END LOOP;
    IF place='tab_only' AND complete THEN
        FOREACH place IN ARRAY ARRAY['light','dark'] LOOP
            IF (appearance_values->>(place||'.center_opacity'))::numeric > (appearance_values->>(place||'.mid_opacity'))::numeric
               OR (appearance_values->>(place||'.mid_opacity'))::numeric > (appearance_values->>(place||'.edge_opacity'))::numeric
               OR (appearance_values->>(place||'.center_stop'))::numeric > (appearance_values->>(place||'.mid_stop'))::numeric
               OR (appearance_values->>(place||'.mid_stop'))::numeric > (appearance_values->>(place||'.edge_stop'))::numeric THEN RETURN false; END IF;
        END LOOP;
    END IF;
    RETURN true;
END $check$;

-- Complete derived article projection; there is no second writable block store.
CREATE OR REPLACE FUNCTION public.app_article_disclosure_defaults(dataset_uid integer)
RETURNS jsonb LANGUAGE sql STABLE SET search_path=pg_catalog,public AS $blocks$
 WITH blocks(presentation,block) AS (VALUES
        ('article_view','details'),
        ('article_view','images'),
        ('article_view','attachments'),
        ('article_view','related_rows'),
        ('article_view','task_progress'),
        ('image_first_view','details'),
        ('image_first_page_view','details')
 ), resolved AS (
    SELECT b.presentation,b.block,
        COALESCE(a.overrides->('shared.'||b.presentation||'_'||b.block||'_initial_open'),
            c.json_value->'defaults'->('shared.'||b.presentation||'_'||b.block||'_initial_open'),
            public.app_dataset_appearance_v2_rules()->('shared.'||b.presentation||'_'||b.block||'_initial_open')->'default') AS value
    FROM public.system_db_tables d CROSS JOIN blocks b
    LEFT JOIN public.system_dataset_appearance a USING(table_uid)
    LEFT JOIN public.system_config c ON c.key='dataset_cover_theme_config'
    WHERE d.table_uid=dataset_uid
 ), presentations AS (
    SELECT presentation,jsonb_object_agg(block,value) AS blocks FROM resolved GROUP BY presentation
 ) SELECT jsonb_object_agg(presentation,blocks) FROM presentations;
$blocks$;

CREATE OR REPLACE FUNCTION public.app_check_article_bundles() RETURNS SETOF text
LANGUAGE sql STABLE SET search_path=pg_catalog,public AS $$
 SELECT 'article target links disagree or are incomplete' WHERE EXISTS(
  SELECT a.table_uid,a.user_id,a.group_id FROM public.system_view_field_set_assignments a
  JOIN public.system_table_views v ON v.id=a.view_id
  JOIN public.system_column_field_sets s ON s.id=a.field_set_id
  WHERE v.view_key=ANY(public.app_article_keys()) OR s.article_family
  GROUP BY a.table_uid,a.user_id,a.group_id
  HAVING count(*)<>3 OR count(DISTINCT a.field_set_id)<>1 OR count(DISTINCT a.group_priority)<>1
   OR bool_or(NOT s.article_family OR NOT v.view_key=ANY(public.app_article_keys()))
   OR bool_or(s.owner_user_id IS NOT NULL AND s.owner_user_id IS DISTINCT FROM a.user_id))
 UNION ALL SELECT 'article bundle reused by another target or presentation' WHERE EXISTS(
  SELECT s.id FROM public.system_column_field_sets s JOIN public.system_view_field_set_assignments a ON a.field_set_id=s.id
  WHERE s.article_family GROUP BY s.id HAVING count(*)<>3)
 UNION ALL SELECT 'article member has invalid values, legacy width or forbidden field' WHERE EXISTS(
  SELECT 1 FROM public.system_column_field_set_members m JOIN public.system_column_field_sets s ON s.id=m.field_set_id
  JOIN public.system_column_details c ON c.column_uid=m.column_uid
  WHERE (s.article_family AND (NOT public.app_valid_article_values(m.presentation_values) OR m.column_width_px IS NOT NULL
    OR ((COALESCE(c.hide_everywhere,false) OR COALESCE(c.client_delivery_mode,'include')<>'include')
      AND EXISTS(SELECT 1 FROM jsonb_each(m.presentation_values) p WHERE p.value->'visible'='true'))))
   OR (NOT s.article_family AND m.presentation_values IS NOT NULL))
 UNION ALL SELECT 'dataset lacks explicit article site bundle or canonical sections' WHERE EXISTS(
  SELECT 1 FROM public.system_db_tables d WHERE NOT public.app_valid_article_sections(public.app_article_disclosure_defaults(d.table_uid))
   OR NOT EXISTS(SELECT 1 FROM public.system_view_field_set_assignments a JOIN public.system_table_views v ON v.id=a.view_id
     WHERE a.table_uid=d.table_uid AND a.user_id IS NULL AND a.group_id IS NULL AND v.view_key='article_view'));
$$;

-- This check remains valid after a later administrator intentionally opens a block.
CREATE OR REPLACE FUNCTION public.app_check_disclosure_appearance_defaults()
RETURNS SETOF text LANGUAGE sql STABLE SET search_path=pg_catalog,public AS $final$
 SELECT 'legacy article disclosure column remains' WHERE EXISTS(
  SELECT 1 FROM pg_attribute WHERE attrelid='public.system_db_tables'::regclass
   AND NOT attisdropped AND attname='article_section_initial_open')
 UNION ALL SELECT 'legacy article disclosure metadata remains' WHERE EXISTS(
  SELECT 1 FROM public.system_column_details c JOIN public.system_db_tables d USING(table_uid)
   WHERE d.table_name='system_db_tables' AND c.column_name='article_section_initial_open')
 UNION ALL SELECT 'legacy palette disclosure storage remains' WHERE EXISTS(
  SELECT 1 FROM public.system_config WHERE key='filterbar_section_layout' AND json_value ? 'section_collapsed')
 UNION ALL SELECT 'closed disclosure rule catalogue is incomplete' WHERE (
  SELECT count(*) FROM jsonb_each(public.app_dataset_appearance_v2_rules())
   WHERE key LIKE 'shared.%_initial_open' AND value->>'place'='site_default'
    AND value->>'type'='boolean' AND value->'default'='false'::jsonb)<>15
 UNION ALL SELECT * FROM public.app_check_article_bundles();
$final$;

-- The bootstrap runs this entire migration after historical article materialization.
-- Legacy schema and data must exist until that step has finished.
-- Replay is safe after the old column has been removed; no user's current defaults reset.
DO $cutover$
DECLARE dataset record; new_paths jsonb;
BEGIN
    IF EXISTS(SELECT 1 FROM public.system_data_repair_records
        WHERE migration='disclosure_appearance_defaults' AND action='completed') THEN RETURN; END IF;
    PERFORM pg_advisory_xact_lock(hashtextextended('dataset_appearance_shared',0));
    SELECT COALESCE(jsonb_object_agg(key,value->'default'),'{}') INTO new_paths
        FROM jsonb_each(public.app_dataset_appearance_v2_rules())
        WHERE key LIKE 'shared.%_initial_open' AND value->>'place'='site_default';
    INSERT INTO public.system_data_repair_records(migration,action,detail)
        SELECT 'disclosure_appearance_defaults','prior_site_disclosures',
            (SELECT jsonb_object_agg(key,value) FROM jsonb_each(json_value->'defaults') WHERE new_paths ? key)
        FROM public.system_config WHERE key='dataset_cover_theme_config'
            AND json_value->>'schema_version'='2'
            AND (json_value->'defaults') ?| ARRAY(SELECT jsonb_object_keys(new_paths));
    UPDATE public.system_config SET json_value=jsonb_set(json_value,'{defaults}',(json_value->'defaults')||new_paths)
        WHERE key='dataset_cover_theme_config' AND json_value->>'schema_version'='2';
    IF EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema='public'
        AND table_name='system_db_tables' AND column_name='article_section_initial_open') THEN
        FOR dataset IN SELECT table_uid,article_section_initial_open FROM public.system_db_tables LOOP
            IF NOT public.app_valid_article_sections(dataset.article_section_initial_open) THEN
                RAISE EXCEPTION 'invalid legacy article disclosure defaults for dataset %',dataset.table_uid;
            END IF;
            INSERT INTO public.system_data_repair_records(migration,action,detail)
                VALUES('disclosure_appearance_defaults','legacy_article_values',
                    jsonb_build_object('dataset_uid',dataset.table_uid,'values',dataset.article_section_initial_open));
        END LOOP;
        DELETE FROM public.system_column_details WHERE column_name='article_section_initial_open'
            AND table_uid IN (SELECT table_uid FROM public.system_db_tables WHERE table_name='system_db_tables');
        -- Drain only the article invariant before DDL; other deferred checks keep their mode.
        SET CONSTRAINTS public.article_bundle_invariant IMMEDIATE;
        ALTER TABLE public.system_db_tables DROP COLUMN article_section_initial_open;
        SET CONSTRAINTS public.article_bundle_invariant DEFERRED;
    END IF;
    -- Do not promote old opening states into dataset overrides: that would undo
    -- the owner's closed initial state. Future explicit admin saves may override it.
    INSERT INTO public.system_data_repair_records(migration,action,detail)
        SELECT 'disclosure_appearance_defaults','prior_appearance_disclosures',
            jsonb_build_object('dataset_uid',a.table_uid,'values',
                (SELECT jsonb_object_agg(key,value) FROM jsonb_each(a.overrides) WHERE new_paths ? key))
        FROM public.system_dataset_appearance a WHERE a.overrides ?| ARRAY(SELECT jsonb_object_keys(new_paths));
    UPDATE public.system_dataset_appearance SET overrides=overrides-ARRAY(SELECT jsonb_object_keys(new_paths)),revision=revision+1
        WHERE overrides ?| ARRAY(SELECT jsonb_object_keys(new_paths));
    INSERT INTO public.system_data_repair_records(migration,action,detail)
        SELECT 'disclosure_appearance_defaults','legacy_palette_values',json_value->'section_collapsed'
        FROM public.system_config WHERE key='filterbar_section_layout' AND json_value ? 'section_collapsed';
    UPDATE public.system_config SET json_value=json_value-'section_collapsed'
        WHERE key='filterbar_section_layout' AND json_value ? 'section_collapsed';
    INSERT INTO public.system_data_repair_records(migration,action,detail)
        VALUES('disclosure_appearance_defaults','completed',jsonb_build_object('fields',15,'owner','dataset_appearance'));
END $cutover$;

DO $acceptance$
DECLARE findings text;
BEGIN
    SELECT string_agg(finding,'; ') INTO findings FROM public.app_check_disclosure_appearance_defaults() finding;
    IF findings IS NOT NULL THEN RAISE EXCEPTION 'disclosure default cutover refused: %',findings; END IF;
END $acceptance$;

-- Drain article events before the next data migration without changing other constraints.
DO $article_bundle_seed_boundary$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_catalog.pg_constraint
               WHERE conrelid = 'public.system_db_tables'::regclass
                 AND conname = 'article_bundle_invariant') THEN
        SET CONSTRAINTS public.article_bundle_invariant IMMEDIATE;
        SET CONSTRAINTS public.article_bundle_invariant DEFERRED;
    END IF;
END $article_bundle_seed_boundary$;
-- 20261201001040_pin_function_lookup_paths.sql
-- Gives the reviewed article and row-access functions one complete, fixed lookup path.
-- Only the path setting changes: bodies, owners, execution rights and stored data stay as they are.
-- The four shared article helpers without their own path use the path of the function that calls them.
-- VERSION_DB: 9.13.12
-- VERSION_DB_OWNER: 20261201001041_record_database_release_function_lookup_paths.sql
-- COMPLETION_MARKER: function_lookup_paths

ALTER FUNCTION public.app_article_disclosure_defaults(integer) SET search_path = pg_catalog, public, pg_temp;
ALTER FUNCTION public.app_dataset_appearance_v2_rules() SET search_path = pg_catalog, pg_temp;
ALTER FUNCTION public.app_valid_article_values(jsonb) SET search_path = pg_catalog, public, pg_temp;
ALTER FUNCTION public.app_valid_article_opener_policy(jsonb) SET search_path = pg_catalog, public, pg_temp;
ALTER FUNCTION public.app_valid_article_sections(jsonb) SET search_path = pg_catalog, public, pg_temp;
ALTER FUNCTION public.app_check_article_bundles() SET search_path = pg_catalog, public, pg_temp;
ALTER FUNCTION public.app_enforce_article_bundles() SET search_path = pg_catalog, public, pg_temp;
ALTER FUNCTION public.app_lock_article_dataset_uid(integer) SET search_path = pg_catalog, public, pg_temp;
ALTER FUNCTION public.app_lock_article_dataset() SET search_path = pg_catalog, public, pg_temp;
ALTER FUNCTION public.app_article_bundle_name(integer, bigint, text) SET search_path = pg_catalog, public, pg_temp;
ALTER FUNCTION public.app_save_article_projection(integer, text, bigint, bigint, integer, integer[], text, bigint, bigint) SET search_path = pg_catalog, public, pg_temp;
ALTER FUNCTION public.app_initialize_article_dataset(integer) SET search_path = pg_catalog, public, pg_temp;
ALTER FUNCTION public.app_article_dataset_created() SET search_path = pg_catalog, public, pg_temp;
ALTER FUNCTION public.app_article_field_created() SET search_path = pg_catalog, public, pg_temp;
ALTER FUNCTION public.app_article_field_restricted() SET search_path = pg_catalog, public, pg_temp;
ALTER FUNCTION public.app_reset_article_target(integer, bigint, bigint) SET search_path = pg_catalog, public, pg_temp;
ALTER FUNCTION public.app_delete_article_collection(bigint, bigint) SET search_path = pg_catalog, public, pg_temp;
ALTER FUNCTION public.app_save_article_opener_policy(integer, jsonb) SET search_path = pg_catalog, public, pg_temp;
ALTER FUNCTION public.resolve_effective_row_access(text, bigint, bigint, text, boolean, boolean) SET search_path = pg_catalog, public, pg_temp;

INSERT INTO public.system_data_repair_records (migration, action, detail)
SELECT 'function_lookup_paths', 'completed', jsonb_build_object('file','20261201001040_pin_function_lookup_paths.sql')
WHERE NOT EXISTS (
    SELECT 1 FROM public.system_data_repair_records WHERE migration='function_lookup_paths' AND action='completed'
);

-- Drain article events before the next data migration without changing other constraints.
DO $article_bundle_seed_boundary$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_catalog.pg_constraint
               WHERE conrelid = 'public.system_db_tables'::regclass
                 AND conname = 'article_bundle_invariant') THEN
        SET CONSTRAINTS public.article_bundle_invariant IMMEDIATE;
        SET CONSTRAINTS public.article_bundle_invariant DEFERRED;
    END IF;
END $article_bundle_seed_boundary$;
-- 20261210000001_complete_user_group_id_generation.sql
-- Gives a missing group ID allocator to normal name-only administrator writes.
-- Connects existing group primary keys with a table-owned bigint sequence.
-- Runs after public seeds too, so preserved explicit group IDs cannot collide.
-- VERSION_DB: 9.13.19
-- VERSION_DB_OWNER: 20261210000009_record_database_release_user_group_ids.sql
-- COMPLETION_MARKER: user_group_id_generation

DO $user_group_id_generation$
DECLARE
    id_column record;
    table_owner name;
    owned_sequence text;
    next_id bigint;
    constant_expression text;
BEGIN
    -- One writer/schema barrier covers inspection, the initial floor and DDL.
    -- Do not consume or reset an existing allocator to test its behaviour.
    LOCK TABLE public.system_user_groups IN ACCESS EXCLUSIVE MODE;
    SELECT a.attnum, a.atttypid, a.attnotnull, a.attidentity, a.attgenerated,
           d.oid AS default_oid, pg_get_expr(d.adbin, d.adrelid) AS default_expression,
           pg_get_userbyid(c.relowner) AS owner_name
      INTO id_column
      FROM pg_catalog.pg_attribute a
      JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
      LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
     WHERE a.attrelid = 'public.system_user_groups'::regclass
       AND a.attname = 'id' AND NOT a.attisdropped AND c.relkind = 'r';
    IF NOT FOUND OR id_column.atttypid <> 'bigint'::regtype
       OR NOT id_column.attnotnull OR id_column.attgenerated <> '' THEN
        RAISE EXCEPTION 'user group ID generation: unsupported id column';
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_constraint
        WHERE conrelid = 'public.system_user_groups'::regclass AND contype = 'p'
          AND conkey = ARRAY[id_column.attnum]::smallint[]) THEN
        RAISE EXCEPTION 'user group ID generation: id must be the primary key';
    END IF;
    table_owner := id_column.owner_name;
    owned_sequence := pg_get_serial_sequence('public.system_user_groups', 'id');

    IF id_column.attidentity <> '' THEN
        IF id_column.default_oid IS NOT NULL OR owned_sequence IS NULL
           OR NOT EXISTS (SELECT 1 FROM pg_catalog.pg_depend
             WHERE classid = 'pg_catalog.pg_class'::regclass
               AND objid = owned_sequence::regclass AND deptype = 'i'
               AND refclassid = 'pg_catalog.pg_class'::regclass
               AND refobjid = 'public.system_user_groups'::regclass
               AND refobjsubid = id_column.attnum) THEN
            RAISE EXCEPTION 'user group ID generation: ambiguous identity allocator';
        END IF;
        -- PostgreSQL already owns this identity. Preserve its definition and state.
    ELSIF id_column.default_oid IS NOT NULL THEN
        -- Refuse only recognized constants, never run or classify an authored
        -- function by its volatility label. Unknown site expressions stay opaque;
        -- preserving them is not a new claim that they always allocate safe IDs.
        constant_expression := regexp_replace(id_column.default_expression, '[[:space:]()]', '', 'g');
        IF constant_expression ~* '^(NULL|[+-]?[0-9]+([.][0-9]+)?|''[+-]?[0-9]+([.][0-9]+)?'')(::(pg_catalog[.])?(smallint|integer|bigint|numeric|int2|int4|int8))*$'
           OR constant_expression ~ '^[0-9]+([+*/%^-][0-9]+)+$' THEN
            RAISE EXCEPTION 'user group ID generation: default is not an allocator';
        END IF;
        -- Site defaults may be shared sequences or authored allocator functions.
        -- Preserve their expressions, dependencies, ownership, ACLs and issued IDs.
    ELSE
        IF owned_sequence IS NOT NULL
           OR to_regclass('public.system_user_groups_id_seq') IS NOT NULL THEN
            RAISE EXCEPTION 'user group ID generation: conflicting sequence; no adoption';
        END IF;
        IF EXISTS (SELECT 1 FROM pg_catalog.pg_trigger
            WHERE tgrelid = 'public.system_user_groups'::regclass
              AND NOT tgisinternal AND tgenabled <> 'D'
              AND (tgtype & 7) = 7) THEN
            RAISE EXCEPTION 'user group ID generation: unreviewed before-insert allocator';
        END IF;
        SELECT GREATEST(COALESCE(max(id), 0), 0) INTO next_id
          FROM public.system_user_groups;
        IF next_id = 9223372036854775807 THEN
            RAISE EXCEPTION 'user group ID generation: bigint ID space exhausted';
        END IF;
        next_id := next_id + 1;
        -- START WITH is transactional for this newly created sequence. Never
        -- setval an existing sequence: its issued/ahead state belongs to the site.
        EXECUTE format('CREATE SEQUENCE public.system_user_groups_id_seq AS bigint START WITH %s', next_id);
        EXECUTE format('ALTER SEQUENCE public.system_user_groups_id_seq OWNER TO %I', table_owner);
        ALTER SEQUENCE public.system_user_groups_id_seq OWNED BY public.system_user_groups.id;
        ALTER TABLE public.system_user_groups ALTER COLUMN id
            SET DEFAULT nextval('public.system_user_groups_id_seq'::regclass);
    END IF;

    INSERT INTO public.system_data_repair_records (migration, action, detail)
    SELECT 'user_group_id_generation', 'completed',
           jsonb_build_object('file', '20261210000001_complete_user_group_id_generation.sql')
     WHERE NOT EXISTS (SELECT 1 FROM public.system_data_repair_records
        WHERE migration = 'user_group_id_generation' AND action = 'completed');
END
$user_group_id_generation$;

-- Drain article events before the next data migration without changing other constraints.
DO $article_bundle_seed_boundary$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_catalog.pg_constraint
               WHERE conrelid = 'public.system_db_tables'::regclass
                 AND conname = 'article_bundle_invariant') THEN
        SET CONSTRAINTS public.article_bundle_invariant IMMEDIATE;
        SET CONSTRAINTS public.article_bundle_invariant DEFERRED;
    END IF;
END $article_bundle_seed_boundary$;
-- Add the opt-in card heading choice after the disclosure defaults.
-- VERSION_DB: 9.13.22
-- VERSION_DB_OWNER: 20261219000109_record_database_release_card_heading_layout.sql
-- COMPLETION_MARKER: card_heading_layout

CREATE OR REPLACE FUNCTION public.app_dataset_appearance_v2_rules()
RETURNS jsonb LANGUAGE sql IMMUTABLE SET search_path=pg_catalog, pg_temp AS $rules$
 SELECT '
{
 "light.oval_enabled": {"place":"tab_only","type":"boolean","default":true,"dark_default":false},
 "light.oval_width": {"place":"tab_only","type":"number","default":32,"min":20,"max":140,"step":1},
 "light.oval_height": {"place":"tab_only","type":"number","default":67,"min":20,"max":140,"step":1},
 "light.oval_position_y": {"place":"tab_only","type":"number","default":56,"min":0,"max":100,"step":1},
 "light.center_opacity": {"place":"tab_only","type":"number","default":0.4,"min":0,"max":1,"step":0.05},
 "light.mid_opacity": {"place":"tab_only","type":"number","default":0.7,"min":0,"max":1,"step":0.05},
 "light.edge_opacity": {"place":"tab_only","type":"number","default":1,"min":0,"max":1,"step":0.05},
 "light.center_stop": {"place":"tab_only","type":"number","default":39,"min":0,"max":100,"step":1},
 "light.mid_stop": {"place":"tab_only","type":"number","default":55,"min":0,"max":100,"step":1},
 "light.edge_stop": {"place":"tab_only","type":"number","default":80,"min":0,"max":100,"step":1},
 "light.image_opacity": {"place":"tab_only","type":"number","default":1,"min":0,"max":1,"step":0.05,"dark_default":0.3},
 "light.overlay_opacity": {"place":"tab_only","type":"number","default":0,"min":0,"max":1,"step":0.01},
 "light.image_blur": {"place":"tab_only","type":"number","default":1,"min":0,"max":24,"step":1},
 "dark.oval_enabled": {"place":"tab_only","type":"boolean","default":false,"dark_default":false},
 "dark.oval_width": {"place":"tab_only","type":"number","default":32,"min":20,"max":140,"step":1},
 "dark.oval_height": {"place":"tab_only","type":"number","default":67,"min":20,"max":140,"step":1},
 "dark.oval_position_y": {"place":"tab_only","type":"number","default":56,"min":0,"max":100,"step":1},
 "dark.center_opacity": {"place":"tab_only","type":"number","default":0.4,"min":0,"max":1,"step":0.05},
 "dark.mid_opacity": {"place":"tab_only","type":"number","default":0.7,"min":0,"max":1,"step":0.05},
 "dark.edge_opacity": {"place":"tab_only","type":"number","default":1,"min":0,"max":1,"step":0.05},
 "dark.center_stop": {"place":"tab_only","type":"number","default":39,"min":0,"max":100,"step":1},
 "dark.mid_stop": {"place":"tab_only","type":"number","default":55,"min":0,"max":100,"step":1},
 "dark.edge_stop": {"place":"tab_only","type":"number","default":80,"min":0,"max":100,"step":1},
 "dark.image_opacity": {"place":"tab_only","type":"number","default":0.3,"min":0,"max":1,"step":0.05,"dark_default":0.3},
 "dark.overlay_opacity": {"place":"tab_only","type":"number","default":0,"min":0,"max":1,"step":0.01},
 "dark.image_blur": {"place":"tab_only","type":"number","default":1,"min":0,"max":24,"step":1},
 "shared.hero_extra_height": {"place":"tab_only","type":"number","default":40,"min":0,"max":240,"step":5},
 "shared.hero_bottom_fade": {"place":"tab_only","type":"number","default":48,"min":0,"max":200,"step":2},
 "shared.card_image_width": {"place":"site_default","type":"number","default":300,"min":30,"max":600,"step":5},
 "shared.card_image_presentation": {"place":"site_default","type":"string","default":"contain","values":["cover","contain","contain_blur"]},
 "shared.article_image_caption_position": {"place":"site_default","type":"string","default":"below","values":["below","overlay"]},
 "shared.card_show_all_fields": {"place":"site_default","type":"boolean","default":true},
 "shared.label_value_layout": {"place":"site_default","type":"string","default":"stacked","values":["stacked","inline"],"development_values":["auto"]},
 "shared.card_heading_layout": {"place":"site_default","type":"string","default":"full_width_single_line","values":["full_width_single_line","beside_image_multi_line"]},
 "shared.card_style_variant": {"place":"site_default","type":"string","default":"modern","values":["standard","modern"]},
 "shared.card_description_lines": {"place":"site_default","type":"integer","default":2,"min":1,"max":12,"step":1},
 "shared.card_detail_columns": {"place":"site_default","type":"integer","default":2,"min":1,"max":4,"step":1},
 "shared.active_tab_fade": {"place":"site_only","type":"number","default":25,"min":0,"max":100,"step":1},
 "shared.active_tab_max_opacity": {"place":"site_only","type":"number","default":1,"min":0,"max":1,"step":0.05},
 "shared.active_tab_glow_intensity": {"place":"site_only","type":"number","default":0.5,"min":0,"max":1,"step":0.05},
 "shared.active_tab_glow_width": {"place":"site_only","type":"number","default":2,"min":0,"max":8,"step":0.25},
 "shared.active_tab_glow_blur": {"place":"site_only","type":"number","default":4,"min":0,"max":12,"step":0.5},
 "shared.filterbar_content_top_space": {"place":"site_default","type":"number","default":40,"min":0,"max":200,"step":2},
 "shared.active_filter_remove_side": {"place":"site_only","type":"string","default":"start","values":["start","end"]},
 "shared.row_group_heading_order": {"place":"site_only","type":"string","default":"manual","values":["manual","result_count"]},
 "shared.brand_color": {"place":"site_only","type":"hex_color","default":"#1a8fe6"},
 "shared.row_article_default_presentation": {"place":"site_default","type":"string","default":"article_view","values":["article_view","image_first_view","image_first_page_view"]},
 "shared.filterbar_filters_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.filterbar_search_overview_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.filterbar_search_controls_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.filterbar_tools_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.filterbar_views_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.filterbar_field_sets_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.filterbar_style_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.filterbar_chat_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.article_view_details_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.article_view_images_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.article_view_attachments_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.article_view_related_rows_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.article_view_task_progress_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.image_first_view_details_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.image_first_page_view_details_initial_open": {"place":"site_default","type":"boolean","default":false}
}'::jsonb;
$rules$;

CREATE OR REPLACE FUNCTION public.app_valid_dataset_appearance_v2(appearance_values jsonb, place text, complete boolean)
RETURNS boolean LANGUAGE plpgsql IMMUTABLE SET search_path=pg_catalog,public AS $check$
DECLARE item record; rule jsonb; number numeric; wanted integer;
BEGIN
    IF appearance_values IS NULL OR jsonb_typeof(appearance_values) <> 'object' THEN RETURN false; END IF;
    -- Additive stored-read compatibility only: old sites need no data backfill.
    -- A present value still goes through the same strict enum/type validation.
    IF place='site_only' AND complete AND NOT appearance_values ? 'shared.row_group_heading_order' THEN
        appearance_values := jsonb_build_object('shared.row_group_heading_order',
            public.app_dataset_appearance_v2_rules()->'shared.row_group_heading_order'->'default') || appearance_values;
    END IF;
    IF place='site_default' AND complete AND NOT appearance_values ? 'shared.row_article_default_presentation' THEN
        appearance_values := jsonb_build_object('shared.row_article_default_presentation',
            public.app_dataset_appearance_v2_rules()->'shared.row_article_default_presentation'->'default') || appearance_values;
    END IF;
    -- Additive read compatibility for old complete maps, never for unknown leaves.
    IF place='site_default' AND complete THEN
        appearance_values := (SELECT COALESCE(jsonb_object_agg(key,value->'default'),'{}')
            FROM jsonb_each(public.app_dataset_appearance_v2_rules())
            WHERE (key LIKE 'shared.%_initial_open' OR key='shared.card_heading_layout') AND value->>'place'='site_default') || appearance_values;
    END IF;
    SELECT count(*) INTO wanted FROM jsonb_each(public.app_dataset_appearance_v2_rules()) WHERE value->>'place'=place;
    IF complete AND (SELECT count(*) FROM jsonb_each(appearance_values)) <> wanted THEN RETURN false; END IF;
    FOR item IN SELECT * FROM jsonb_each(appearance_values) LOOP
        rule := public.app_dataset_appearance_v2_rules()->item.key;
        IF rule IS NULL OR rule->>'place' <> place OR item.value='null'::jsonb THEN RETURN false; END IF;
        CASE rule->>'type'
        WHEN 'boolean' THEN IF jsonb_typeof(item.value) <> 'boolean' THEN RETURN false; END IF;
        WHEN 'number', 'integer' THEN
            IF jsonb_typeof(item.value) <> 'number' THEN RETURN false; END IF;
            number := item.value::text::numeric;
            IF number < (rule->>'min')::numeric OR number > (rule->>'max')::numeric
               OR (rule->>'type'='integer' AND number <> trunc(number)) THEN RETURN false; END IF;
        WHEN 'hex_color' THEN
            IF jsonb_typeof(item.value) <> 'string' OR (item.value #>> '{}') !~ '^#[0-9A-Fa-f]{6}$' THEN RETURN false; END IF;
        WHEN 'string' THEN
            IF jsonb_typeof(item.value) <> 'string' OR NOT (COALESCE(rule->'values','[]') || COALESCE(rule->'development_values','[]')) @> jsonb_build_array(item.value) THEN RETURN false; END IF;
        ELSE RETURN false;
        END CASE;
    END LOOP;
    IF place='tab_only' AND complete THEN
        FOREACH place IN ARRAY ARRAY['light','dark'] LOOP
            IF (appearance_values->>(place||'.center_opacity'))::numeric > (appearance_values->>(place||'.mid_opacity'))::numeric
               OR (appearance_values->>(place||'.mid_opacity'))::numeric > (appearance_values->>(place||'.edge_opacity'))::numeric
               OR (appearance_values->>(place||'.center_stop'))::numeric > (appearance_values->>(place||'.mid_stop'))::numeric
               OR (appearance_values->>(place||'.mid_stop'))::numeric > (appearance_values->>(place||'.edge_stop'))::numeric THEN RETURN false; END IF;
        END LOOP;
    END IF;
    RETURN true;
END $check$;

INSERT INTO public.system_data_repair_records(migration,action,detail)
SELECT 'card_heading_layout','completed',jsonb_build_object('file','20261219000100_card_heading_layout.sql')
WHERE NOT EXISTS(SELECT 1 FROM public.system_data_repair_records WHERE migration='card_heading_layout' AND action='completed');

-- Drain article events before the next data migration without changing other constraints.
DO $article_bundle_seed_boundary$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_catalog.pg_constraint
               WHERE conrelid = 'public.system_db_tables'::regclass
                 AND conname = 'article_bundle_invariant') THEN
        SET CONSTRAINTS public.article_bundle_invariant IMMEDIATE;
        SET CONSTRAINTS public.article_bundle_invariant DEFERRED;
    END IF;
END $article_bundle_seed_boundary$;
-- Add the opt-in card heading symbol without changing saved choices.
-- VERSION_DB: 9.13.23
-- VERSION_DB_OWNER: 20261223000109_record_database_release_card_heading_icon.sql
-- COMPLETION_MARKER: card_heading_icon

CREATE OR REPLACE FUNCTION public.app_dataset_appearance_v2_rules()
RETURNS jsonb LANGUAGE sql IMMUTABLE SET search_path=pg_catalog, pg_temp AS $rules$
 SELECT '
{
 "light.oval_enabled": {"place":"tab_only","type":"boolean","default":true,"dark_default":false},
 "light.oval_width": {"place":"tab_only","type":"number","default":32,"min":20,"max":140,"step":1},
 "light.oval_height": {"place":"tab_only","type":"number","default":67,"min":20,"max":140,"step":1},
 "light.oval_position_y": {"place":"tab_only","type":"number","default":56,"min":0,"max":100,"step":1},
 "light.center_opacity": {"place":"tab_only","type":"number","default":0.4,"min":0,"max":1,"step":0.05},
 "light.mid_opacity": {"place":"tab_only","type":"number","default":0.7,"min":0,"max":1,"step":0.05},
 "light.edge_opacity": {"place":"tab_only","type":"number","default":1,"min":0,"max":1,"step":0.05},
 "light.center_stop": {"place":"tab_only","type":"number","default":39,"min":0,"max":100,"step":1},
 "light.mid_stop": {"place":"tab_only","type":"number","default":55,"min":0,"max":100,"step":1},
 "light.edge_stop": {"place":"tab_only","type":"number","default":80,"min":0,"max":100,"step":1},
 "light.image_opacity": {"place":"tab_only","type":"number","default":1,"min":0,"max":1,"step":0.05,"dark_default":0.3},
 "light.overlay_opacity": {"place":"tab_only","type":"number","default":0,"min":0,"max":1,"step":0.01},
 "light.image_blur": {"place":"tab_only","type":"number","default":1,"min":0,"max":24,"step":1},
 "dark.oval_enabled": {"place":"tab_only","type":"boolean","default":false,"dark_default":false},
 "dark.oval_width": {"place":"tab_only","type":"number","default":32,"min":20,"max":140,"step":1},
 "dark.oval_height": {"place":"tab_only","type":"number","default":67,"min":20,"max":140,"step":1},
 "dark.oval_position_y": {"place":"tab_only","type":"number","default":56,"min":0,"max":100,"step":1},
 "dark.center_opacity": {"place":"tab_only","type":"number","default":0.4,"min":0,"max":1,"step":0.05},
 "dark.mid_opacity": {"place":"tab_only","type":"number","default":0.7,"min":0,"max":1,"step":0.05},
 "dark.edge_opacity": {"place":"tab_only","type":"number","default":1,"min":0,"max":1,"step":0.05},
 "dark.center_stop": {"place":"tab_only","type":"number","default":39,"min":0,"max":100,"step":1},
 "dark.mid_stop": {"place":"tab_only","type":"number","default":55,"min":0,"max":100,"step":1},
 "dark.edge_stop": {"place":"tab_only","type":"number","default":80,"min":0,"max":100,"step":1},
 "dark.image_opacity": {"place":"tab_only","type":"number","default":0.3,"min":0,"max":1,"step":0.05,"dark_default":0.3},
 "dark.overlay_opacity": {"place":"tab_only","type":"number","default":0,"min":0,"max":1,"step":0.01},
 "dark.image_blur": {"place":"tab_only","type":"number","default":1,"min":0,"max":24,"step":1},
 "shared.hero_extra_height": {"place":"tab_only","type":"number","default":40,"min":0,"max":240,"step":5},
 "shared.hero_bottom_fade": {"place":"tab_only","type":"number","default":48,"min":0,"max":200,"step":2},
 "shared.card_image_width": {"place":"site_default","type":"number","default":300,"min":30,"max":600,"step":5},
 "shared.card_image_presentation": {"place":"site_default","type":"string","default":"contain","values":["cover","contain","contain_blur"]},
 "shared.article_image_caption_position": {"place":"site_default","type":"string","default":"below","values":["below","overlay"]},
 "shared.card_show_all_fields": {"place":"site_default","type":"boolean","default":true},
 "shared.label_value_layout": {"place":"site_default","type":"string","default":"stacked","values":["stacked","inline"],"development_values":["auto"]},
 "shared.card_heading_layout": {"place":"site_default","type":"string","default":"full_width_single_line","values":["full_width_single_line","beside_image_multi_line"]},
 "shared.card_style_variant": {"place":"site_default","type":"string","default":"modern","values":["standard","modern"]},
 "shared.card_show_heading_icon": {"place":"site_default","type":"boolean","default":false},
 "shared.card_description_lines": {"place":"site_default","type":"integer","default":2,"min":1,"max":12,"step":1},
 "shared.card_detail_columns": {"place":"site_default","type":"integer","default":2,"min":1,"max":4,"step":1},
 "shared.active_tab_fade": {"place":"site_only","type":"number","default":25,"min":0,"max":100,"step":1},
 "shared.active_tab_max_opacity": {"place":"site_only","type":"number","default":1,"min":0,"max":1,"step":0.05},
 "shared.active_tab_glow_intensity": {"place":"site_only","type":"number","default":0.5,"min":0,"max":1,"step":0.05},
 "shared.active_tab_glow_width": {"place":"site_only","type":"number","default":2,"min":0,"max":8,"step":0.25},
 "shared.active_tab_glow_blur": {"place":"site_only","type":"number","default":4,"min":0,"max":12,"step":0.5},
 "shared.filterbar_content_top_space": {"place":"site_default","type":"number","default":40,"min":0,"max":200,"step":2},
 "shared.active_filter_remove_side": {"place":"site_only","type":"string","default":"start","values":["start","end"]},
 "shared.row_group_heading_order": {"place":"site_only","type":"string","default":"manual","values":["manual","result_count"]},
 "shared.brand_color": {"place":"site_only","type":"hex_color","default":"#1a8fe6"},
 "shared.row_article_default_presentation": {"place":"site_default","type":"string","default":"article_view","values":["article_view","image_first_view","image_first_page_view"]},
 "shared.filterbar_filters_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.filterbar_search_overview_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.filterbar_search_controls_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.filterbar_tools_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.filterbar_views_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.filterbar_field_sets_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.filterbar_style_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.filterbar_chat_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.article_view_details_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.article_view_images_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.article_view_attachments_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.article_view_related_rows_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.article_view_task_progress_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.image_first_view_details_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.image_first_page_view_details_initial_open": {"place":"site_default","type":"boolean","default":false}
}'::jsonb;
$rules$;

CREATE OR REPLACE FUNCTION public.app_valid_dataset_appearance_v2(appearance_values jsonb, place text, complete boolean)
RETURNS boolean LANGUAGE plpgsql IMMUTABLE SET search_path=pg_catalog,public AS $check$
DECLARE item record; rule jsonb; number numeric; wanted integer;
BEGIN
    IF appearance_values IS NULL OR jsonb_typeof(appearance_values) <> 'object' THEN RETURN false; END IF;
    -- Additive stored-read compatibility only: old sites need no data backfill.
    -- A present value still goes through the same strict enum/type validation.
    IF place='site_only' AND complete AND NOT appearance_values ? 'shared.row_group_heading_order' THEN
        appearance_values := jsonb_build_object('shared.row_group_heading_order',
            public.app_dataset_appearance_v2_rules()->'shared.row_group_heading_order'->'default') || appearance_values;
    END IF;
    IF place='site_default' AND complete AND NOT appearance_values ? 'shared.row_article_default_presentation' THEN
        appearance_values := jsonb_build_object('shared.row_article_default_presentation',
            public.app_dataset_appearance_v2_rules()->'shared.row_article_default_presentation'->'default') || appearance_values;
    END IF;
    -- Additive read compatibility for old complete maps, never for unknown leaves.
    IF place='site_default' AND complete THEN
        appearance_values := (SELECT COALESCE(jsonb_object_agg(key,value->'default'),'{}')
            FROM jsonb_each(public.app_dataset_appearance_v2_rules())
            WHERE (key LIKE 'shared.%_initial_open' OR key IN ('shared.card_heading_layout','shared.card_show_heading_icon')) AND value->>'place'='site_default') || appearance_values;
    END IF;
    SELECT count(*) INTO wanted FROM jsonb_each(public.app_dataset_appearance_v2_rules()) WHERE value->>'place'=place;
    IF complete AND (SELECT count(*) FROM jsonb_each(appearance_values)) <> wanted THEN RETURN false; END IF;
    FOR item IN SELECT * FROM jsonb_each(appearance_values) LOOP
        rule := public.app_dataset_appearance_v2_rules()->item.key;
        IF rule IS NULL OR rule->>'place' <> place OR item.value='null'::jsonb THEN RETURN false; END IF;
        CASE rule->>'type'
        WHEN 'boolean' THEN IF jsonb_typeof(item.value) <> 'boolean' THEN RETURN false; END IF;
        WHEN 'number', 'integer' THEN
            IF jsonb_typeof(item.value) <> 'number' THEN RETURN false; END IF;
            number := item.value::text::numeric;
            IF number < (rule->>'min')::numeric OR number > (rule->>'max')::numeric
               OR (rule->>'type'='integer' AND number <> trunc(number)) THEN RETURN false; END IF;
        WHEN 'hex_color' THEN
            IF jsonb_typeof(item.value) <> 'string' OR (item.value #>> '{}') !~ '^#[0-9A-Fa-f]{6}$' THEN RETURN false; END IF;
        WHEN 'string' THEN
            IF jsonb_typeof(item.value) <> 'string' OR NOT (COALESCE(rule->'values','[]') || COALESCE(rule->'development_values','[]')) @> jsonb_build_array(item.value) THEN RETURN false; END IF;
        ELSE RETURN false;
        END CASE;
    END LOOP;
    IF place='tab_only' AND complete THEN
        FOREACH place IN ARRAY ARRAY['light','dark'] LOOP
            IF (appearance_values->>(place||'.center_opacity'))::numeric > (appearance_values->>(place||'.mid_opacity'))::numeric
               OR (appearance_values->>(place||'.mid_opacity'))::numeric > (appearance_values->>(place||'.edge_opacity'))::numeric
               OR (appearance_values->>(place||'.center_stop'))::numeric > (appearance_values->>(place||'.mid_stop'))::numeric
               OR (appearance_values->>(place||'.mid_stop'))::numeric > (appearance_values->>(place||'.edge_stop'))::numeric THEN RETURN false; END IF;
        END LOOP;
    END IF;
    RETURN true;
END $check$;

INSERT INTO public.system_data_repair_records(migration,action,detail)
SELECT 'card_heading_icon','completed',jsonb_build_object('file','20261223000100_card_heading_icon.sql')
WHERE NOT EXISTS(SELECT 1 FROM public.system_data_repair_records WHERE migration='card_heading_icon' AND action='completed');

-- Drain article events before the next data migration without changing other constraints.
DO $article_bundle_seed_boundary$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_catalog.pg_constraint
               WHERE conrelid = 'public.system_db_tables'::regclass
                 AND conname = 'article_bundle_invariant') THEN
        SET CONSTRAINTS public.article_bundle_invariant IMMEDIATE;
        SET CONSTRAINTS public.article_bundle_invariant DEFERRED;
    END IF;
END $article_bundle_seed_boundary$;
-- Add the opt-in card link setting without changing saved choices.
-- VERSION_DB: 9.13.24
-- VERSION_DB_OWNER: 20261225000109_record_database_release_card_links_clickable.sql
-- COMPLETION_MARKER: card_links_clickable

ALTER TABLE public.system_column_details ADD COLUMN IF NOT EXISTS card_links_clickable boolean NULL;

CREATE OR REPLACE FUNCTION public.app_dataset_appearance_v2_rules()
RETURNS jsonb LANGUAGE sql IMMUTABLE SET search_path=pg_catalog, pg_temp AS $rules$
 SELECT '
{
 "light.oval_enabled": {"place":"tab_only","type":"boolean","default":true,"dark_default":false},
 "light.oval_width": {"place":"tab_only","type":"number","default":32,"min":20,"max":140,"step":1},
 "light.oval_height": {"place":"tab_only","type":"number","default":67,"min":20,"max":140,"step":1},
 "light.oval_position_y": {"place":"tab_only","type":"number","default":56,"min":0,"max":100,"step":1},
 "light.center_opacity": {"place":"tab_only","type":"number","default":0.4,"min":0,"max":1,"step":0.05},
 "light.mid_opacity": {"place":"tab_only","type":"number","default":0.7,"min":0,"max":1,"step":0.05},
 "light.edge_opacity": {"place":"tab_only","type":"number","default":1,"min":0,"max":1,"step":0.05},
 "light.center_stop": {"place":"tab_only","type":"number","default":39,"min":0,"max":100,"step":1},
 "light.mid_stop": {"place":"tab_only","type":"number","default":55,"min":0,"max":100,"step":1},
 "light.edge_stop": {"place":"tab_only","type":"number","default":80,"min":0,"max":100,"step":1},
 "light.image_opacity": {"place":"tab_only","type":"number","default":1,"min":0,"max":1,"step":0.05,"dark_default":0.3},
 "light.overlay_opacity": {"place":"tab_only","type":"number","default":0,"min":0,"max":1,"step":0.01},
 "light.image_blur": {"place":"tab_only","type":"number","default":1,"min":0,"max":24,"step":1},
 "dark.oval_enabled": {"place":"tab_only","type":"boolean","default":false,"dark_default":false},
 "dark.oval_width": {"place":"tab_only","type":"number","default":32,"min":20,"max":140,"step":1},
 "dark.oval_height": {"place":"tab_only","type":"number","default":67,"min":20,"max":140,"step":1},
 "dark.oval_position_y": {"place":"tab_only","type":"number","default":56,"min":0,"max":100,"step":1},
 "dark.center_opacity": {"place":"tab_only","type":"number","default":0.4,"min":0,"max":1,"step":0.05},
 "dark.mid_opacity": {"place":"tab_only","type":"number","default":0.7,"min":0,"max":1,"step":0.05},
 "dark.edge_opacity": {"place":"tab_only","type":"number","default":1,"min":0,"max":1,"step":0.05},
 "dark.center_stop": {"place":"tab_only","type":"number","default":39,"min":0,"max":100,"step":1},
 "dark.mid_stop": {"place":"tab_only","type":"number","default":55,"min":0,"max":100,"step":1},
 "dark.edge_stop": {"place":"tab_only","type":"number","default":80,"min":0,"max":100,"step":1},
 "dark.image_opacity": {"place":"tab_only","type":"number","default":0.3,"min":0,"max":1,"step":0.05,"dark_default":0.3},
 "dark.overlay_opacity": {"place":"tab_only","type":"number","default":0,"min":0,"max":1,"step":0.01},
 "dark.image_blur": {"place":"tab_only","type":"number","default":1,"min":0,"max":24,"step":1},
 "shared.hero_extra_height": {"place":"tab_only","type":"number","default":40,"min":0,"max":240,"step":5},
 "shared.hero_bottom_fade": {"place":"tab_only","type":"number","default":48,"min":0,"max":200,"step":2},
 "shared.card_image_width": {"place":"site_default","type":"number","default":300,"min":30,"max":600,"step":5},
 "shared.card_image_presentation": {"place":"site_default","type":"string","default":"contain","values":["cover","contain","contain_blur"]},
 "shared.article_image_caption_position": {"place":"site_default","type":"string","default":"below","values":["below","overlay"]},
 "shared.card_show_all_fields": {"place":"site_default","type":"boolean","default":true},
 "shared.label_value_layout": {"place":"site_default","type":"string","default":"stacked","values":["stacked","inline"],"development_values":["auto"]},
 "shared.card_heading_layout": {"place":"site_default","type":"string","default":"full_width_single_line","values":["full_width_single_line","beside_image_multi_line"]},
 "shared.card_style_variant": {"place":"site_default","type":"string","default":"modern","values":["standard","modern"]},
 "shared.card_show_heading_icon": {"place":"site_default","type":"boolean","default":false},
 "shared.card_links_clickable": {"place":"site_default","type":"boolean","default":false},
 "shared.card_description_lines": {"place":"site_default","type":"integer","default":2,"min":1,"max":12,"step":1},
 "shared.card_detail_columns": {"place":"site_default","type":"integer","default":2,"min":1,"max":4,"step":1},
 "shared.active_tab_fade": {"place":"site_only","type":"number","default":25,"min":0,"max":100,"step":1},
 "shared.active_tab_max_opacity": {"place":"site_only","type":"number","default":1,"min":0,"max":1,"step":0.05},
 "shared.active_tab_glow_intensity": {"place":"site_only","type":"number","default":0.5,"min":0,"max":1,"step":0.05},
 "shared.active_tab_glow_width": {"place":"site_only","type":"number","default":2,"min":0,"max":8,"step":0.25},
 "shared.active_tab_glow_blur": {"place":"site_only","type":"number","default":4,"min":0,"max":12,"step":0.5},
 "shared.filterbar_content_top_space": {"place":"site_default","type":"number","default":40,"min":0,"max":200,"step":2},
 "shared.active_filter_remove_side": {"place":"site_only","type":"string","default":"start","values":["start","end"]},
 "shared.row_group_heading_order": {"place":"site_only","type":"string","default":"manual","values":["manual","result_count"]},
 "shared.brand_color": {"place":"site_only","type":"hex_color","default":"#1a8fe6"},
 "shared.row_article_default_presentation": {"place":"site_default","type":"string","default":"article_view","values":["article_view","image_first_view","image_first_page_view"]},
 "shared.filterbar_filters_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.filterbar_search_overview_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.filterbar_search_controls_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.filterbar_tools_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.filterbar_views_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.filterbar_field_sets_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.filterbar_style_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.filterbar_chat_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.article_view_details_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.article_view_images_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.article_view_attachments_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.article_view_related_rows_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.article_view_task_progress_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.image_first_view_details_initial_open": {"place":"site_default","type":"boolean","default":false},
 "shared.image_first_page_view_details_initial_open": {"place":"site_default","type":"boolean","default":false}
}'::jsonb;
$rules$;

CREATE OR REPLACE FUNCTION public.app_valid_dataset_appearance_v2(appearance_values jsonb, place text, complete boolean)
RETURNS boolean LANGUAGE plpgsql IMMUTABLE SET search_path=pg_catalog,public AS $check$
DECLARE item record; rule jsonb; number numeric; wanted integer;
BEGIN
    IF appearance_values IS NULL OR jsonb_typeof(appearance_values) <> 'object' THEN RETURN false; END IF;
    -- Additive stored-read compatibility only: old sites need no data backfill.
    -- A present value still goes through the same strict enum/type validation.
    IF place='site_only' AND complete AND NOT appearance_values ? 'shared.row_group_heading_order' THEN
        appearance_values := jsonb_build_object('shared.row_group_heading_order',
            public.app_dataset_appearance_v2_rules()->'shared.row_group_heading_order'->'default') || appearance_values;
    END IF;
    IF place='site_default' AND complete AND NOT appearance_values ? 'shared.row_article_default_presentation' THEN
        appearance_values := jsonb_build_object('shared.row_article_default_presentation',
            public.app_dataset_appearance_v2_rules()->'shared.row_article_default_presentation'->'default') || appearance_values;
    END IF;
    -- Additive read compatibility for old complete maps, never for unknown leaves.
    IF place='site_default' AND complete THEN
        appearance_values := (SELECT COALESCE(jsonb_object_agg(key,value->'default'),'{}')
            FROM jsonb_each(public.app_dataset_appearance_v2_rules())
            WHERE (key LIKE 'shared.%_initial_open' OR key IN ('shared.card_heading_layout','shared.card_show_heading_icon','shared.card_links_clickable')) AND value->>'place'='site_default') || appearance_values;
    END IF;
    SELECT count(*) INTO wanted FROM jsonb_each(public.app_dataset_appearance_v2_rules()) WHERE value->>'place'=place;
    IF complete AND (SELECT count(*) FROM jsonb_each(appearance_values)) <> wanted THEN RETURN false; END IF;
    FOR item IN SELECT * FROM jsonb_each(appearance_values) LOOP
        rule := public.app_dataset_appearance_v2_rules()->item.key;
        IF rule IS NULL OR rule->>'place' <> place OR item.value='null'::jsonb THEN RETURN false; END IF;
        CASE rule->>'type'
        WHEN 'boolean' THEN IF jsonb_typeof(item.value) <> 'boolean' THEN RETURN false; END IF;
        WHEN 'number', 'integer' THEN
            IF jsonb_typeof(item.value) <> 'number' THEN RETURN false; END IF;
            number := item.value::text::numeric;
            IF number < (rule->>'min')::numeric OR number > (rule->>'max')::numeric
               OR (rule->>'type'='integer' AND number <> trunc(number)) THEN RETURN false; END IF;
        WHEN 'hex_color' THEN
            IF jsonb_typeof(item.value) <> 'string' OR (item.value #>> '{}') !~ '^#[0-9A-Fa-f]{6}$' THEN RETURN false; END IF;
        WHEN 'string' THEN
            IF jsonb_typeof(item.value) <> 'string' OR NOT (COALESCE(rule->'values','[]') || COALESCE(rule->'development_values','[]')) @> jsonb_build_array(item.value) THEN RETURN false; END IF;
        ELSE RETURN false;
        END CASE;
    END LOOP;
    IF place='tab_only' AND complete THEN
        FOREACH place IN ARRAY ARRAY['light','dark'] LOOP
            IF (appearance_values->>(place||'.center_opacity'))::numeric > (appearance_values->>(place||'.mid_opacity'))::numeric
               OR (appearance_values->>(place||'.mid_opacity'))::numeric > (appearance_values->>(place||'.edge_opacity'))::numeric
               OR (appearance_values->>(place||'.center_stop'))::numeric > (appearance_values->>(place||'.mid_stop'))::numeric
               OR (appearance_values->>(place||'.mid_stop'))::numeric > (appearance_values->>(place||'.edge_stop'))::numeric THEN RETURN false; END IF;
        END LOOP;
    END IF;
    RETURN true;
END $check$;

INSERT INTO public.system_data_repair_records(migration,action,detail)
SELECT 'card_links_clickable','completed',jsonb_build_object('file','20261225000100_card_links_clickable.sql')
WHERE NOT EXISTS(SELECT 1 FROM public.system_data_repair_records WHERE migration='card_links_clickable' AND action='completed');

-- Drain article events before the next data migration without changing other constraints.
DO $article_bundle_seed_boundary$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_catalog.pg_constraint
               WHERE conrelid = 'public.system_db_tables'::regclass
                 AND conname = 'article_bundle_invariant') THEN
        SET CONSTRAINTS public.article_bundle_invariant IMMEDIATE;
        SET CONSTRAINTS public.article_bundle_invariant DEFERRED;
    END IF;
END $article_bundle_seed_boundary$;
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

-- Generated migration-ledger baseline and version row, written by this acceptance block only after
-- every completion marker is present and every final check comes back empty. These migrations are
-- already embodied by this bootstrap. Hashes identify folded-in sources, not executed SQL.
DO $filterest_acceptance$
DECLARE
    missing_markers text;
    findings text;
BEGIN
    SELECT string_agg(marker, ', ' ORDER BY marker) INTO missing_markers
      FROM unnest(ARRAY['wl58_row_actor_support', 'wl58_row_actor_marks_by_table_uid', 'wl58_row_actor_trigger_definitions', 'k116_login_names', 'password_reset_dummy_work', 'system_favorites_table', 'system_front_page_revisions_table', 'system_front_page_blocks_table', 'wl103_row_group_classifications', 'wl132_surviving_sign_in', 'wl52_drop_column_label_value_layout', 'system_dataset_appearance_table', 'wl157_migration_execution_evidence', 'dataset_card_appearance_cutover', 'wl157_application_update_admission', 'dataset_appearance_three_place_schema', 'wl164_publication_fields', 'wl163_dataset_kind_contracts', 'wl159_dataset_namespace', 'wl167_database_identity_schema', 'wl167_managed_timestamp_zones', 'article_bundle_storage', 'article_bundle_mutations', 'wl77_filterbar_preferences', 'wo41_first_run_readonly', 'article_presentations_editor', 'row_group_heading_order_appearance_field', 'saved_home_boxes', 'row_article_default_presentation', 'payment_receipt_access', 'lossless_lang_key_archive', 'japanese_interface_language', 'dataset_share_image_role', 'k94_strict_administrator_rule', 'row_updated_times', 'row_group_memberships_of_deleted_rows', 'row_access_rules_of_deleted_rows', 'comments_and_chats_bound_to_dataset_identity', 'row_submission_receipts_table', 'row_comment_cleanup', 'row_ai_conversations', 'sort_default_unset', 'wl157_application_update_refusal_keys', 'wo46_filterbar_display_and_clear', 'wo50_hero_sort_language_keys', 'wo50_legacy_finnish_sort_labels', 'filterbar_panel_language_keys', 'wl58_row_actor_columns', 'system_favorites_registry', 'system_front_page_blocks_registry', 'wl103_row_group_classifications_registry', 'wl144_registry_reference_key', 'dataset_media_hidden', 'wl157_application_update_capability', 'dataset_appearance_three_place_backfill', 'wl164_publication_column_metadata', 't919_registered_column_metadata', 't750_automatic_log_retention', 'record_title_headers_962', 'translation_object_sources_sec2', 'wl69_card_image_usage_storage', 'article_bundle_materialization', 'disclosure_appearance_defaults', 'function_lookup_paths', 'user_group_id_generation', 'card_heading_layout', 'card_heading_icon', 'card_links_clickable', 'filter_query_mode_label']::text[]) AS marker
     WHERE NOT EXISTS (SELECT 1 FROM public.system_data_repair_records AS record
                        WHERE record.migration = marker AND record.action = 'completed');
    IF missing_markers IS NOT NULL THEN
        RAISE EXCEPTION 'bootstrap import is incomplete; missing completion markers: %', missing_markers;
    END IF;
    SELECT string_agg(finding, '; ') INTO findings FROM (
        SELECT 'public.app_check_row_actor_marks(): ' || result FROM public.app_check_row_actor_marks() AS result
        UNION ALL
        SELECT 'public.app_check_login_name_protections(): ' || result FROM public.app_check_login_name_protections() AS result
        UNION ALL
        SELECT 'public.app_check_dataset_appearance_storage(): ' || result FROM public.app_check_dataset_appearance_storage() AS result
        UNION ALL
        SELECT 'public.app_check_dataset_card_appearance_cutover(): ' || result FROM public.app_check_dataset_card_appearance_cutover() AS result
        UNION ALL
        SELECT 'public.app_check_application_update_admission(): ' || result FROM public.app_check_application_update_admission() AS result
        UNION ALL
        SELECT 'public.app_check_publications(): ' || result FROM public.app_check_publications() AS result
        UNION ALL
        SELECT 'public.app_check_database_identity_schema(): ' || result FROM public.app_check_database_identity_schema() AS result
        UNION ALL
        SELECT 'public.app_check_managed_timestamp_zones(): ' || result FROM public.app_check_managed_timestamp_zones() AS result
        UNION ALL
        SELECT 'public.app_check_application_update_refusal_keys(): ' || result FROM public.app_check_application_update_refusal_keys() AS result
        UNION ALL
        SELECT 'public.app_check_registry_reference_key(): ' || result FROM public.app_check_registry_reference_key() AS result
        UNION ALL
        SELECT 'public.app_check_application_update_capability(): ' || result FROM public.app_check_application_update_capability() AS result
        UNION ALL
        SELECT 'public.app_check_dataset_appearance_three_places(): ' || result FROM public.app_check_dataset_appearance_three_places() AS result
        UNION ALL
        SELECT 'public.app_check_article_bundles(): ' || result FROM public.app_check_article_bundles() AS result
        UNION ALL
        SELECT 'public.app_check_disclosure_appearance_defaults(): ' || result FROM public.app_check_disclosure_appearance_defaults() AS result
    ) AS checks (finding);
    IF findings IS NOT NULL THEN
        RAISE EXCEPTION 'bootstrap import failed its final checks: %', findings;
    END IF;
    INSERT INTO public.system_schema_migrations (filename, content_sha256, outcome, provenance) VALUES
      ('20260307_create_system_comments.sql', '976d87065aea9543ff5eb4dd5d03ccf524252a9c9cc76c3af04adfdc236de5b4', 'bootstrap_baseline', 'bootstrap'),
      ('20260717000001_harden_otp_and_add_cantonese.sql', '96bde0d30bdca94659d6745f705f583cc7291d2bec0fc63edb1f256f06895533', 'bootstrap_baseline', 'bootstrap'),
      ('20260719000001_remove_generic_row_links.sql', '34c325146f03bddbae822cbf65dcec9cbb83b38ca5b732ab3b0f085f1143cca3', 'bootstrap_baseline', 'bootstrap'),
      ('20260720000001_add_image_first_sorting.sql', 'cfe130ed8567167eefcaf27cf8bc538fa1cd928c94bfe9d7ce6124cdf1d81fc8', 'bootstrap_baseline', 'bootstrap'),
      ('20260720000002_organize_filterest_public_table_folders.sql', '17a086668468eca23d296bf1ca8b7382603cc13ad61a4ea4014ef64d2bea289d', 'bootstrap_baseline', 'bootstrap'),
      ('20260720000003_seed_filterest_public_metadata_lang_keys.sql', 'e993e6346c1b766b8080fd4a6d7a7850ac0dbd999bebe52849fe8ae895af33eb', 'bootstrap_baseline', 'bootstrap'),
      ('20260803000001_add_first_run_admin_setup.sql', '247034c7b9f27a20212ea2e50ec042d6615e7a85db07de929a1c88cac6e15553', 'bootstrap_baseline', 'bootstrap'),
      ('20260804000001_add_first_run_environment_and_login_verification.sql', 'b8d28819fd4206554565496a5b6f09ad3e44d74f301274f7f9deeadcba721ba9', 'bootstrap_baseline', 'bootstrap'),
      ('20260804000002_add_first_run_site_identity.sql', 'b96386e966ed8fec82c98825551a425fb497a6e159d41958ae9df02849cf460c', 'bootstrap_baseline', 'bootstrap'),
      ('20260804000003_repair_column_presets_and_user_card_header.sql', '2f0c2fff0f7ec2bba09d30b7630076ff631ebd7ec08ef654caacbb22e666e360', 'bootstrap_baseline', 'bootstrap'),
      ('20260805000001_restore_filterest_public_version_head.sql', 'be3a9bef50af4ec9cc5f1b780b0421db1ace5ee7afdf0e42cb48bb02d83cdbce', 'bootstrap_baseline', 'bootstrap'),
      ('20260816000001_seed_calendar_view_lang_keys.sql', '4e6c07018e061eece397a77f825ef63ae7b30c3220b3e4fe0c8ddf2e4bea7875', 'bootstrap_baseline', 'bootstrap'),
      ('20260816000002_add_external_embedding_policy_queue.sql', '2eb3aa12910085e14dd8e1a4d5ea89904f73caa6598fcffb2510619aeb761217', 'bootstrap_baseline', 'bootstrap'),
      ('20260816000003_seed_filterbar_heading_lang_keys.sql', '4e955ac735e080bfb92cdd45211f4db5d487a2a494bbc07831526b852812b009', 'bootstrap_baseline', 'bootstrap'),
      ('20260817000001_add_dataset_embedding_policy_defaults.sql', 'a6af0d0b1f39544e351aef316fd889ac4ec00cd6e053afb43253819cbf8f0b05', 'bootstrap_baseline', 'bootstrap'),
      ('20260817000002_normalize_ui_languages.sql', '6cccb03b85b77969ab6afe2e476569e40d74522e11b2b951afb69c51ca6036a1', 'bootstrap_baseline', 'bootstrap'),
      ('20260817000003_simplify_login_privacy_acceptance.sql', '695858420d3cda8b9bf71cbca48c02a662d2f018554effc8344d74ff87d47403', 'bootstrap_baseline', 'bootstrap'),
      ('20260817000004_default_card_field_labels_off.sql', 'c27d6e8d4f888adfe88aedf01092aa10a58b13d356b2c296fe9246bfa417d431', 'bootstrap_baseline', 'bootstrap'),
      ('20260817000005_seed_create_table_image_capability_lang_keys.sql', '24aab2769dacd30a6aa546de78de4485a35862d138d6f5210b2dadcc3e54af0e', 'bootstrap_baseline', 'bootstrap'),
      ('20260817000006_link_column_metadata_to_dataset.sql', '7d80d60f86b4a18ccf714652a6dc9ec9d089baed7c625501fe90d6e30409b3f3', 'bootstrap_baseline', 'bootstrap'),
      ('20260817000007_repair_filterest_admin_schema_permissions.sql', 'b65e896012385b2d812172f8199084e614ee48de059acc02f13c6325b7a7e853', 'bootstrap_baseline', 'bootstrap'),
      ('20260817000008_seed_site_language_settings_permissions.sql', '15cd0e8a04f7a96aec5582ec1d2b374a927c0cffea00a0fd150dcf2d93251754', 'bootstrap_baseline', 'bootstrap'),
      ('20260817000009_repair_shared_asset_delete_cascade.sql', 'c09805556308250ecacd055ea0b788fbe25964c12017086a2fe343f84009419d', 'bootstrap_baseline', 'bootstrap'),
      ('20260818000001_repair_admin_filter_option_permissions.sql', '157546c78ce129755806a5421a5967e6c6527682d36cb1fefeb5bf17fde55a15', 'bootstrap_baseline', 'bootstrap'),
      ('20260818000002_split_login_privacy_acceptance_link.sql', 'b9806b683908cb65bca93d564a6923b6db6d5e2bf692750b77e68fd2dd871b92', 'bootstrap_baseline', 'bootstrap'),
      ('20260818000003_seed_normalized_language_table_labels.sql', '5a7a3decae2265565439f3793dacea37674225e08832e3b73ec3d2a3093946ed', 'bootstrap_baseline', 'bootstrap'),
      ('20260818000004_deduplicate_project_tab_order.sql', '68c404775bbba0d12ebd1a9c6ad758799b05be8ef5c2f358ea76b6c5cafc2b7e', 'bootstrap_baseline', 'bootstrap'),
      ('20260818000005_add_dataset_sort_defaults.sql', '1194a203c9a6f77a4b59088246ab7c2927e0bed2296832f0027ea51e9b7f0af4', 'bootstrap_baseline', 'bootstrap'),
      ('20260819000001_seed_filter_mode_tooltip_lang_keys.sql', '8352a87faddda2ea00e304cae12aeec8be47308195f3f1ea11f33c10ba62a29b', 'bootstrap_baseline', 'bootstrap'),
      ('20260819000002_add_dataset_media.sql', '4b566a77bcb551691494f9050718d40b13ae804f78b36cd502a31b2819085048', 'bootstrap_baseline', 'bootstrap'),
      ('20260819000003_record_dataset_media_db_release.sql', '66a3076be8b7ea8ddd4860fb34942a4754644aa7b4f92e02e07c8cc0dc41598a', 'bootstrap_baseline', 'bootstrap'),
      ('20260819000004_add_dataset_view_settings.sql', '962bf8e6cf9325c3bde92b2ae7babea406623f4876bd2b06bd02c373e05c8988', 'bootstrap_baseline', 'bootstrap'),
      ('20260819000005_remove_dataset_view_settings.sql', 'd3abd9441e6171e31ec8ad4d35f01cd33e209689a56a82fdb114b81823e9c8f3', 'bootstrap_baseline', 'bootstrap'),
      ('20260819000006_enable_admin_owned_registration.sql', 'd7c68562c37cd6a4272820d6a1592e2033e30ccc82442c19f7bfbbc06dd4544d', 'bootstrap_baseline', 'bootstrap'),
      ('20260819000007_seed_admin_user_authentication_permission.sql', '9e8bcde032d0fb4954016274acac6bf969d8a669688ed2bd66b04b6ae20b7d2b', 'bootstrap_baseline', 'bootstrap'),
      ('20260819000008_restrict_system_config_permissions.sql', '17bd789cb9fb2bf4519724865f6c60bfdf6be2a5a4cba64ccc939604748b4a31', 'bootstrap_baseline', 'bootstrap'),
      ('20260820000001_add_safe_symbol_registry.sql', '4113915778e8cc74c2cfd68c25ca37044b770c9b3f5d4a5f8ab3b2365b5beab6', 'bootstrap_baseline', 'bootstrap'),
      ('20260820000002_add_admin_ui_feature_flags.sql', '0efef5268c755e57351dcb0b6e4645eb356133c5896d354137f23afbb57519b2', 'bootstrap_baseline', 'bootstrap'),
      ('20260820000003_seed_travel_dataset_presentation_defaults.sql', '8f67a1aa5e7b35c02a6f80d2c0716bf6c05058de56dc9f5c6c277af2185ab267', 'bootstrap_baseline', 'bootstrap'),
      ('20260820000004_add_site_presentation_settings.sql', '2ca44b2c83f208b65ae48141c84880ca2c8aaa13f1a2cc330159dcfe2876aa9f', 'bootstrap_baseline', 'bootstrap'),
      ('20260820000005_expand_site_presentation_settings.sql', '71c2db28cbed108f187e6548ae74514310a6e29d1e58fc3e05994e514ff2773e', 'bootstrap_baseline', 'bootstrap'),
      ('20260820000006_seed_fintravel_travel_labels.sql', '10c687d629de0a65c5dcf047a8415f13a4b98006806f1ec2c8fdcdc3abc34a41', 'bootstrap_baseline', 'bootstrap'),
      ('20260822000001_create_system_row_groups.sql', 'ac1cffb8cf987291ab303f9d643c0cb884e2677e8cc73b801e3b42b2543c0168', 'bootstrap_baseline', 'bootstrap'),
      ('20260822000002_add_site_favicon_setting.sql', '4dfae995d44ea612d0c6a86728f82aebf4ad93428ff1ce451c204c36f5a80149', 'bootstrap_baseline', 'bootstrap'),
      ('20260822000003_group_common_cross_dataset_tables.sql', '7e5473099d4a7c4ba25db5b75d0a5151fb51c2d8108f13ac14552611f9da3865', 'bootstrap_baseline', 'bootstrap'),
      ('20260822000005_record_compatible_db_release.sql', '9e84ee95dc093114b696aeeff9effa5e51492082c250ddd9adb092aad91432ea', 'bootstrap_baseline', 'bootstrap'),
      ('20260822000006_normalize_view_field_sets.sql', '809750b15124f87d441cc9a378c028cabc93faaed78b04c7ef5f592263a98118', 'bootstrap_baseline', 'bootstrap'),
      ('20260822000007_finalize_view_field_sets.sql', 'd883156a3fa343c178aeaf8df7dd9b9b1c79ec4d215d37500470d60eba6d5d86', 'bootstrap_baseline', 'bootstrap'),
      ('20260823000002_record_compatible_db_release.sql', '9840e86c12bf20423bfc917d18dd75a2143cdb29b0c30f0cdeb604843af070e5', 'bootstrap_baseline', 'bootstrap'),
      ('20260823000003_restrict_guest_view_field_set_writes.sql', 'b40ad0173e29b2623299cbaf84387a69898e3a4cdd9416b543e4cf7c6b8e056e', 'bootstrap_baseline', 'bootstrap'),
      ('20260824000001_add_user_auth_generation.sql', '11ffca0d15c96402c912342e2b8f82af96f60fe645af8afadb8020911126aa69', 'bootstrap_baseline', 'bootstrap'),
      ('20260824000002_repair_row_group_runtime_permissions.sql', '0604694d0a7543f32762bb8acb963a5badf8d1ea9a5c2a59c94875bbfa45b570', 'bootstrap_baseline', 'bootstrap'),
      ('20260824000003_add_production_update_notice.sql', '09d772f3a32f1f8b21c14755547d9d13d700454d788bfb0649d7c35963c276ce', 'bootstrap_baseline', 'bootstrap'),
      ('20260825000001_enable_personal_dataset_sort_defaults.sql', '88f33645282e2c79fefb54d5474367d6bf086ee1a7377a8f3973814692585a0d', 'bootstrap_baseline', 'bootstrap'),
      ('20260826000002_record_compatible_db_release.sql', '08671a30e11302b9c84889c67ff38c01808d6e4b8fb41cbec694a38904587719', 'bootstrap_baseline', 'bootstrap'),
      ('20260826000004_record_compatible_db_release.sql', 'ff0bdff172be71581c73d590419ab2166ab998f49d4f6d5eab5830c8a3c6fcf2', 'bootstrap_baseline', 'bootstrap'),
      ('20260901000001_harden_system_column_details_identity.sql', '7215870ec26349c57d5ee525478cbe4701ffd617a4aaba0e20ecfa9e000bfe22', 'bootstrap_baseline', 'bootstrap'),
      ('20260902000001_add_group_view_field_set_assignments.sql', '0d0f4d53bdc28069fdd066230f24fc6d53efdfd738360433e70245b4706b6b75', 'bootstrap_baseline', 'bootstrap'),
      ('20260902000002_add_row_access_rules.sql', '77fa2d5e094ae59ab9c2d1f1b272cb06bccbef1a4aabf8c5aa73a04e9726907f', 'bootstrap_baseline', 'bootstrap'),
      ('20260902000004_finalize_row_access_fail_closed_defaults.sql', '7a23e46e5436bcf43ffbd27b1994fd8b634e735fd13525212d1986ba28b62092', 'bootstrap_baseline', 'bootstrap'),
      ('20260902000005_add_row_access_principal_picker_copy.sql', '7a3e53aeebff11fef773cc8e7182ffb2b486696752f7f74b763e9beb1d9b0c3a', 'bootstrap_baseline', 'bootstrap'),
      ('20260902000006_complete_row_access_editor_copy.sql', 'ba3aaf210fa4cc7b13985b3f1d1c41982d4762072f61a67f9d495012d9dd3995', 'bootstrap_baseline', 'bootstrap'),
      ('20260902000007_add_view_field_assignment_admin_tool.sql', '7fade3418c6040de74927fb48d16fc04c60a844113049fb60693bf4b06dbee01', 'bootstrap_baseline', 'bootstrap'),
      ('20260902000008_seed_admin_tree_language_keys.sql', '1eafe7a60df1ac3fc0d2c9ca7fcc768e53ec35029a80c6c5dc381f2dd90d5ed3', 'bootstrap_baseline', 'bootstrap'),
      ('20260903000001_add_view_field_assignment_priority_help.sql', '1b1ee0ac2f308cb3e539adaba00b913ab77888b0fc833d6a23ff2b55ce7e8ac5', 'bootstrap_baseline', 'bootstrap'),
      ('20260903000002_refine_mixed_view_field_assignment_copy.sql', 'c5349af6a79188c154ea6cf00bc9ce38348eed1153d394432e30708508fee5a7', 'bootstrap_baseline', 'bootstrap'),
      ('20260905000001_add_row_existing_link_copy.sql', '10130485405ba4998f2109b85f2bc1903137437cd2214b9ce51ac75e8a91e19b', 'bootstrap_baseline', 'bootstrap'),
      ('20260905000002_complete_add_row_form_copy.sql', 'a8346a70f31246a497c89a8998db40b889af465d4839959671c0c92d6ee736c7', 'bootstrap_baseline', 'bootstrap'),
      ('20260905000003_complete_add_row_status_and_asset_copy.sql', '9d0fe6b8361611f6f81b0d2fbbc5e62da9404eef83941a525837a5fea64030cd', 'bootstrap_baseline', 'bootstrap'),
      ('20260905000004_repair_owned_child_runtime_permissions.sql', '159146828895aaef440b6a3d6d3bdf079e4b58960f94dc3dc8b9090a9c09a390', 'bootstrap_baseline', 'bootstrap'),
      ('20260905000005_repair_owned_child_legacy_sequence_permissions.sql', '727f919ea743f04993b99055a50d149436fd45f9b852f8cdd9e0fd1d21d429c9', 'bootstrap_baseline', 'bootstrap'),
      ('20260906000002_add_column_view_support_matrix.sql', '01b96bab3fe3b5284eabeb7e175a9683a2a9957a3576b175aff29ff71542e5bf', 'bootstrap_baseline', 'bootstrap'),
      ('20260906000003_add_user_visual_preferences.sql', '1458c18e171c014c7d1adad8a698b241d8490a5799005e9cac23f66b73f32ca9', 'bootstrap_baseline', 'bootstrap'),
      ('20260906000004_add_card_description_line_count_setting.sql', '9208c7721e8c0bd6fbcf6b045c69959154599589cc0c75613778b0b429d46644', 'bootstrap_baseline', 'bootstrap'),
      ('20260908000001_seed_field_settings_language_keys.sql', '2c6cc4997f982cdf76715fa00e77b7049894fdfab195ffa01c99d471670060d2', 'bootstrap_baseline', 'bootstrap'),
      ('20260908000002_add_public_site_login_policy.sql', '95972225a8a5a6fdabfc53672b2c4eec5f4088c0fbefc2a117c9f2868d6ff0bf', 'bootstrap_baseline', 'bootstrap'),
      ('20260908000003_add_column_label_value_layout.sql', 'fd6201ee4a482b68b4fce806c6747ea76f61c8e1e1154b4203c77372611df87f', 'bootstrap_baseline', 'bootstrap'),
      ('20260908000004_add_article_view_and_field_settings.sql', 'fcace7e11e28c4af383b162dec892ff2033b155b742720ec16e787eef8100334', 'bootstrap_baseline', 'bootstrap'),
      ('20260908000005_seed_search_filter_fallback_language_key.sql', '399eb91b1a35e7c608b11db73a7a9f44f1ae98b7a02bd40867b1cb9c5c402eb7', 'bootstrap_baseline', 'bootstrap'),
      ('20260908000006_add_media_asset_registry.sql', '6b8d3c0ba8cf563b992dcafcacd81eb0242d1aad1585635acfdf702c76f9ed9f', 'bootstrap_baseline', 'bootstrap'),
      ('20260908000007_seed_image_picker_copy.sql', 'f96b62b4b0138dd5e312306f609e07f5a4e19139231985a309262d1123fa5c33', 'bootstrap_baseline', 'bootstrap'),
      ('20260908000008_restore_column_support_view_registration.sql', 'a2124683670d1e08d7fb0006bde4a456e636d34951c1bae596b4f916a4a7ddb0', 'bootstrap_baseline', 'bootstrap'),
      ('20260908000009_seed_article_editor_copy.sql', '61268f27fe3fcaeb55dd694f58252172128c1fc244729929cf1efc60f959312d', 'bootstrap_baseline', 'bootstrap'),
      ('20260908000010_restrict_media_registry_and_restore_support_view.sql', '223ca914594096d8a9f11293476fb6ebdfcbb4b52bdf657e43c46e81667c423a', 'bootstrap_baseline', 'bootstrap'),
      ('20260911000001_add_dataset_ui_visibility.sql', '8cf02e85a3bd1272c991817650d84a163570dc665bbecca1bbf93eda15626e03', 'bootstrap_baseline', 'bootstrap'),
      ('20260912000002_add_new_column_multilingual_default.sql', '4816e46f3481d4ee6ecf083be31a9e75d29174e86a5368b8d11c49db960bd926', 'bootstrap_baseline', 'bootstrap'),
      ('20260913000001_inherit_site_card_style.sql', '9340351197a74ceaac6708b0e4f25fbdae15f08326ede0bc35c704899267fbb6', 'bootstrap_baseline', 'bootstrap'),
      ('20260914000001_record_admin_agent_and_dataset_presentation_release.sql', '70e3a3cf55d61a65018c2c47599d9cb9fb9db85e21dd12f4e047ad105611994a', 'bootstrap_baseline', 'bootstrap'),
      ('20260914000002_add_dataset_card_detail_columns.sql', '0a5fc22f38d21b70e444775dd226a22f7c17d4ee510a261409c7c450f8385e4a', 'bootstrap_baseline', 'bootstrap'),
      ('20260914000003_add_coding_agent_dev_only.sql', 'e8a3fa06a0e16e56dce60fa747bc1146d3fccd20e47c3b1a607858bedfed081d', 'bootstrap_baseline', 'bootstrap'),
      ('20260914000004_add_automation_api_only.sql', '9d180f18c86c7a13d970e9ee6b00fcfed5f5b01906a674ed528db03425dffc83', 'bootstrap_baseline', 'bootstrap'),
      ('20260914000005_inherit_card_field_labels.sql', '45d88864350e2f481ab2f653c45c389b431192f1b879d529e386e38a4ba16a60', 'bootstrap_baseline', 'bootstrap'),
      ('20260914000006_add_article_section_initial_open.sql', '1dd0b21c9256796f4b769c7ec6740b16c336cfcdf7d2339a82914f6b963d6de4', 'bootstrap_baseline', 'bootstrap'),
      ('20260918000001_record_site_assistant_release.sql', 'eea2f5902ad69f388f1daaaad1bf3b507740d1d352decff92dee8fea81ad5bfd', 'bootstrap_baseline', 'bootstrap'),
      ('20260918000002_seed_site_assistant_language_keys.sql', 'a9536eccf960a055bcf9d53bceaf58a591f961b0441637d45c9be1933a592d9a', 'bootstrap_baseline', 'bootstrap'),
      ('20260919000001_seed_chat_attachment_language_keys.sql', '18a749dfb93db02bf6197e7a083415ef20838be8b41f2011bf156c4485216a0b', 'bootstrap_baseline', 'bootstrap'),
      ('20260919000002_repair_chat_attachment_translations.sql', 'b36cf4690f63da3fb7046d7d2b528f7164c186f7017edffa213d2d9915cba3e9', 'bootstrap_baseline', 'bootstrap'),
      ('20260919000003_seed_dataset_symbol_language_keys.sql', 'bf14e7550b247c046efc708ccdb8744823d5257554e00ff7053e4881e7c6304d', 'bootstrap_baseline', 'bootstrap'),
      ('20260919000004_serve_authored_seed_translations.sql', 'aeeade65556741df4baa9d8d0ad7d119beb4bd82650868c0d722b62aad5618f1', 'bootstrap_baseline', 'bootstrap'),
      ('20260919000005_seed_dataset_form_dimension_language_keys.sql', 'eeb4dde616551588683ca46bd0cbd0df9c479fce9147475a7eeb2969d9d70b40', 'bootstrap_baseline', 'bootstrap'),
      ('20260919000006_record_lang_key_sources_by_file.sql', '6044ced3d2d2b51064e5fe637a622fd6474e83001b93e66560ef0b9191bef80a', 'bootstrap_baseline', 'bootstrap'),
      ('20260919000007_create_developer_ticket_schema.sql', '893f186b4780e76404b637fc875da24de1666876659bb11a6e8de0c341285873', 'bootstrap_baseline', 'bootstrap'),
      ('20260919000008_create_developer_workline_schema.sql', '333e5feb2f4e501b3ea541791280a0b4cc9b624c0f2029cdf0da812db45045fe', 'bootstrap_baseline', 'bootstrap'),
      ('20260919000009_seed_developer_workflow_metadata.sql', '531b5dfb5b35ad22554628dccce9fd8c4bcc5fa832059c95e416c1d774f9b5d0', 'bootstrap_baseline', 'bootstrap'),
      ('20260919000010_record_developer_workflow_schema_release.sql', 'a2d929fd582a155e55a3d87e8af547865c0e3d97cb874e4ad6e3a677f6691f17', 'bootstrap_baseline', 'bootstrap'),
      ('20260920000001_retire_queen_permissions.sql', '2b827a4e87228d717278d5f3e4b6e216f110f54bdbf2ab205926e8afd27161fc', 'bootstrap_baseline', 'bootstrap'),
      ('20260920000002_create_dataset_interface_labels.sql', '48ce0755c21b42a915e60805ca2614bfb28983d4e081d191cb2b76fc60601fe7', 'bootstrap_baseline', 'bootstrap'),
      ('20260920000003_name_site_assistant_runtimes.sql', '88e2444b457024b322c18966ec2b383e7dfe5636a61f66ec392c198c3134e3d0', 'bootstrap_baseline', 'bootstrap'),
      ('20260921000001_withdraw_public_table_creation.sql', 'b8633bb6a124bfdc6654d7f3459c13cc92d32a671cfa5a105626f87392ae4eb5', 'bootstrap_baseline', 'bootstrap'),
      ('20260921000002_record_public_table_creation_release.sql', '994688aa896f35252be1f3df3de8e0ed4f19309b187802b755784f6d5f947a0c', 'bootstrap_baseline', 'bootstrap'),
      ('20260922000001_seed_failure_notice_and_dataset_form_language_keys.sql', '06d16f17ae5baeab577815cc835acd3e115fae82904a359e12ed02a0a9c3cdbe', 'bootstrap_baseline', 'bootstrap'),
      ('20260922000002_create_missing_deletion_log.sql', '79a833a820c9a6136d708829469c4d18436571c09980cf6df510177342210195', 'bootstrap_baseline', 'bootstrap'),
      ('20260922000003_grant_filter_options_to_dataset_readers.sql', '3d0ef3256a35568280e220281796d427b13d8a0ab9864d703867ce5bec9bf434', 'bootstrap_baseline', 'bootstrap'),
      ('20260922000004_seed_request_notice_and_interface_language_keys.sql', 'cd69f76670a2c59bf6ece33e2019816142c1ef8f58c90cd1efcce014db70b00f', 'bootstrap_baseline', 'bootstrap'),
      ('20260922000005_seed_interface_language_keys_of_9_8_1.sql', '9a05903ecb478ba772507b4cd62471fd0c13fc948d4a927554aa304458ab150b', 'bootstrap_baseline', 'bootstrap'),
      ('20260922000006_seed_dataset_creation_warning_language_key.sql', 'ac9c53557157e66375d495a174ae0e3ef99c95ddbe81af17a0cc238984b774fd', 'bootstrap_baseline', 'bootstrap'),
      ('20260922000007_seed_embedding_refresh_and_dataset_header_language_keys.sql', 'f24c41b75f0378af32d0c27449749c74e65b40ccd8ea99bbde42297bfe5a10cd', 'bootstrap_baseline', 'bootstrap'),
      ('20260926000001_restore_system_foreign_keys.sql', '39ea3164073e012059565b7eef397fe9d830d09599fa355d9aa5c33ec21d4def', 'bootstrap_baseline', 'bootstrap'),
      ('20260926000002_record_system_foreign_key_release.sql', '738636f1e5da1498940f4a9b6cf73c25433b902b92f6343912055cc86e0b13dd', 'bootstrap_baseline', 'bootstrap'),
      ('20260926000003_create_revoked_sign_in_store.sql', 'ffe4bc92d1d056dcce6f3923d14b01610940b11eb674b9ce714f967ed7276ee4', 'bootstrap_baseline', 'bootstrap'),
      ('20260927000001_add_absolute_sign_in_limit.sql', '75edd956e9d0a6e867542c2afde2685d310328e9dafc0ecb6added1b18543403', 'bootstrap_baseline', 'bootstrap'),
      ('20260929000001_seed_connect_two_fields_language_keys.sql', 'ba4bc7ebd96a42f278bfd7e0be64fdc704a0b6f107418cf5b811f6900a7f8053', 'bootstrap_baseline', 'bootstrap'),
      ('20260929000002_clear_missing_display_columns_and_name_column_link.sql', '2bdd3b0ce05e7cf5c2ff89e33dddb76f874fa60cf932ad2bb048787ff76ed164', 'bootstrap_baseline', 'bootstrap'),
      ('20260929000003_record_database_release_9_9_1.sql', 'd91fd2373c67f4d7392d04bf8aa91b5c70a4bdcd51ca0d8c29544b1c907104a9', 'bootstrap_baseline', 'bootstrap'),
      ('20260929000004_add_missing_media_check_setting.sql', 'db483744b08959fcb585b87b840e0ab14ce4ca568e44a6102f8a8dff6d43c88d', 'bootstrap_baseline', 'bootstrap'),
      ('20260929000005_seed_missing_media_check_language_keys.sql', '3821cd5c230967410e8b06a6956373edb564d38c234b3987fb57732833df377f', 'bootstrap_baseline', 'bootstrap'),
      ('20260929000006_record_database_release_9_9_2.sql', '5e65d537b74b00784aa2e852468489957ce1da86c8b515652818bec94c755ceb', 'bootstrap_baseline', 'bootstrap'),
      ('20261005000001_add_row_actor_support.sql', 'ac00d47d149e76bbe0c30451dad6649779ce67b22ecfc6ffc801867095545de8', 'bootstrap_baseline', 'bootstrap'),
      ('20261005000002_key_row_actor_marks_by_table_uid.sql', 'd391ca7427dd094a76da8cb2559498aa36875edfd75b03d06f1edd1d1f5ea33c', 'bootstrap_baseline', 'bootstrap'),
      ('20261005000004_add_row_actor_columns.sql', 'e750d91dde1aeaf035eb661415780f1a1ddeab4e4be9bf51eef899850fd3309d', 'bootstrap_baseline', 'bootstrap'),
      ('20261005000005_seed_row_actor_language_keys.sql', 'da51675af95b35245ef268e01c5815f80717d345900600928c0ff1e7faea71d6', 'bootstrap_baseline', 'bootstrap'),
      ('20261005000006_check_row_actor_trigger_definitions.sql', 'acc8401e9dfdb14ea303c947f5edaafcd826f00e1432becbec69dc875fdaae7e', 'bootstrap_baseline', 'bootstrap'),
      ('20261005000011_separate_login_names.sql', '720f8cdd9d295f5dafd64a384a452402b2a242acbb6931577b9bd2097836b3fa', 'bootstrap_baseline', 'bootstrap'),
      ('20261005000013_seed_login_name_keys.sql', '9eb5c1a24ca2394996e7ebb2b95ef0843c26c02edd2fd371cb8fb7d0320271de', 'bootstrap_baseline', 'bootstrap'),
      ('20261005000014_add_password_reset_dummy_work.sql', '680ac7471c4ec95aaeda5da61a834b74b41d0a7b9cfca9fde07c6c86c65f4ebc', 'bootstrap_baseline', 'bootstrap'),
      ('20261005000021_create_system_favorites.sql', 'a0af627e21af7dd0542a571206df0f19a71d2649441e23bf0cab925095be21f2', 'bootstrap_baseline', 'bootstrap'),
      ('20261005000022_seed_favorites_language_keys.sql', '1964d8c348b7baf905ab633d3b5d9c942ce4ea59ebc2664e5d46b632fdf3f6bf', 'bootstrap_baseline', 'bootstrap'),
      ('20261005000023_register_system_favorites.sql', 'f0bfebe148ab6dec2e60f4ac920c343e44cb3f19170bb8e50682616e26837bc1', 'bootstrap_baseline', 'bootstrap'),
      ('20261005000030_create_front_page_revision_metadata.sql', '7c1eb89e0f6ab98a55af57082af8308f2474d076ec6e2d223fda99e3ba37b671', 'bootstrap_baseline', 'bootstrap'),
      ('20261005000031_create_system_front_page_blocks.sql', '8b690cc7f73118d9009019eadc0f9edffb900bc93c37883d867a3bd92f0e74ae', 'bootstrap_baseline', 'bootstrap'),
      ('20261005000032_add_front_page_settings.sql', '04c4bfacbfb4d136d0cc1ec92d4339643c19a74637c19e5ea01321a8835c4ddc', 'bootstrap_baseline', 'bootstrap'),
      ('20261005000033_seed_front_page_language_keys.sql', '628b94ec60c63e2bd3349353628b1e4955e5377617be149e49f98c21317f8177', 'bootstrap_baseline', 'bootstrap'),
      ('20261005000034_register_system_front_page_blocks.sql', 'a2a7b1587009d236c823b81bf872379dc8618ee59e19ca2252d2c7427b631435', 'bootstrap_baseline', 'bootstrap'),
      ('20261005000035_add_row_group_classifications.sql', '466e173fce3d5609f778751efdd8a6632d6e2359fcffa49e9b0900d5f6a3b4cd', 'bootstrap_baseline', 'bootstrap'),
      ('20261005000036_seed_row_group_classification_language_keys.sql', '547755727808b4e4485e644a1615f24dc07b3a5a7028a9b5e3c222ad83537fc2', 'bootstrap_baseline', 'bootstrap'),
      ('20261005000037_register_row_group_classifications.sql', '8c9f959d7627dca043b4803a58d3c4e14878f43ca58dfdb8550d936d680102bf', 'bootstrap_baseline', 'bootstrap'),
      ('20261005000038_seed_row_group_window_language_keys.sql', 'b94eaf542259dd006792836e9541808eccf6955dac52e5eb8e396ba06c64d6da', 'bootstrap_baseline', 'bootstrap'),
      ('20261005000039_seed_row_group_panel_language_keys.sql', '5474bade767a3e5d5a60b914a225a15ec9c7d527b87955210981db6f8e784419', 'bootstrap_baseline', 'bootstrap'),
      ('20261005000040_add_surviving_sign_in.sql', 'cf265844a22f679007785b6849e4d14f6ec53b4c713bb9a942e66cdea2a48035', 'bootstrap_baseline', 'bootstrap'),
      ('20261005000050_require_registry_reference_key.sql', 'a387680b59182dcbb992948d660c356ebd8f8808664575c2ff9cfa57b4138d65', 'bootstrap_baseline', 'bootstrap'),
      ('20261005000051_seed_relation_reference_language_key.sql', '7734fab80009608797f7999f625f4bf0d02b67d52bc0f8a09bd933c8bc952097', 'bootstrap_baseline', 'bootstrap'),
      ('20261005000055_seed_setting_check_language_keys.sql', '3a20e3061d13510362e0acffde625481501b3134ab0f918d6d603104facb7eeb', 'bootstrap_baseline', 'bootstrap'),
      ('20261005000060_seed_shell_boot_recovery_language_keys.sql', '9e45d2fb2bb9f411cbf759253479f8959d6b194900f74e85ab3bcba6668a7fc1', 'bootstrap_baseline', 'bootstrap'),
      ('20261005000070_drop_column_label_value_layout.sql', '63af33d9f6bcb1feb5d6825ef503f68fc00ca44ca3f06733f5c9d2f2f9697b37', 'bootstrap_baseline', 'bootstrap'),
      ('20261005000075_seed_runtime_grant_refusal_language_keys.sql', 'bf75f60595e65577b791f62687848fd30825cbea9f579ff9a406611c9fbe135a', 'bootstrap_baseline', 'bootstrap'),
      ('20261005000080_add_dataset_media_hidden.sql', '69ec41d19c4d8d8b16df53a3e49e04333d8c820d6247934648126df24cae1d7c', 'bootstrap_baseline', 'bootstrap'),
      ('20261005000085_add_front_page_show_blocks.sql', '9cab21df24aa87a52335798e69713235b656a2ab64847acbacf6005952277c86', 'bootstrap_baseline', 'bootstrap'),
      ('20261005000086_seed_front_page_hero_language_keys.sql', 'ea90805dc12148fc66b3392058a72b99b86474c0aae8531b18f401bd54cf0f96', 'bootstrap_baseline', 'bootstrap'),
      ('20261005000099_record_database_release_9_10_0.sql', 'd387c92542fed41942a44cba5344d38bfb4cbc43069e1768794287e18d0ce71e', 'bootstrap_baseline', 'bootstrap'),
      ('20261007000001_seed_row_group_match_mode_language_keys.sql', '1b93be928c03128b88735ae1ac63aa15459de700f2e1d59f88fb3db04a0859fc', 'bootstrap_baseline', 'bootstrap'),
      ('20261007000002_seed_multiselect_language_keys.sql', 'db3ec0fad6fd447d9232770770755aa0c5d147a52eb81db6c299f757b01c0d81', 'bootstrap_baseline', 'bootstrap'),
      ('20261007000099_record_database_release_9_10_1.sql', '2f1a9a642dfc469e3896f79acc2e2441815c9f5cb73f4c0ee34cb7b0291f3e0d', 'bootstrap_baseline', 'bootstrap'),
      ('20261009000001_seed_front_page_description_language_key.sql', '4a50a90b79aae641ef03db50dcf73ab8255356f6000d8be0ba5427c89b082117', 'bootstrap_baseline', 'bootstrap'),
      ('20261009000002_seed_admin_version_info_language_keys.sql', '86eebea9b2a33114057cb857542fd8810ddde80746ee769492679af3b40bd226', 'bootstrap_baseline', 'bootstrap'),
      ('20261009000003_create_system_dataset_appearance.sql', '1bbd6e3acd4ad0c9eeec4004546c49d97aae3ffb4a172de36ba3c2e423fd3523', 'bootstrap_baseline', 'bootstrap'),
      ('20261009000020_add_migration_execution_evidence.sql', '0911a4a47971a1f3674aa121a2e2357ced17c1083b1066315b293140659b4aac', 'bootstrap_baseline', 'bootstrap'),
      ('20261009000040_cut_over_dataset_card_appearance.sql', 'f234540cc9550a46a18defa31d1c24f0798ba3b5852cec933b41be3ce778ad7c', 'bootstrap_baseline', 'bootstrap'),
      ('20261009000041_seed_dataset_appearance_refusal_keys.sql', 'c9a0c6291c5bc5536a0233930fc102c697e7d8aa95f4b70432457413576b97c1', 'bootstrap_baseline', 'bootstrap'),
      ('20261009000050_create_application_update_admission.sql', 'ccfe9072bf71daa882eace37dc5c4de640cd6eadfeac0665bfd353ca3067bda7', 'bootstrap_baseline', 'bootstrap'),
      ('20261009000051_register_application_update_capability.sql', '9b5291bfc72c07207131c591d732286220f9db2ccceb0e1fdb9561c46e95ce64', 'bootstrap_baseline', 'bootstrap'),
      ('20261009000052_seed_application_update_refusal_keys.sql', 'd59013a9ddc1f6e2495b3845d7166d9da95d2aa113a3e69472612cd732a9cfc3', 'bootstrap_baseline', 'bootstrap'),
      ('20261009000060_extend_dataset_appearance_three_places.sql', 'da0371808ff3dc08ed40984c09e0ea83238e4b5ad8c91639dd7dd78625e194b8', 'bootstrap_baseline', 'bootstrap'),
      ('20261009000061_backfill_dataset_appearance_three_places.sql', 'aaf43cca1d9d35764f4459236ac7c19e8e5154b3a6059d7c3e06b52aef1ce675', 'bootstrap_baseline', 'bootstrap'),
      ('20261009000062_seed_three_place_appearance_reload.sql', 'e5d075adb652387057ac42d04412bf1dda0320a623a862dda63c7b59d6690a0a', 'bootstrap_baseline', 'bootstrap'),
      ('20261009000070_add_publication_fields_to_release_goals.sql', '60bf45a8381b3ee578cb3b3708e70a9b5913900a345f23026203e8e01b1a45cf', 'bootstrap_baseline', 'bootstrap'),
      ('20261009000071_seed_publication_language_keys.sql', '84d5067ff34a6eb9d86e1963e4ad032d94d1703dc0f22f7eee1b6ba4b772a175', 'bootstrap_baseline', 'bootstrap'),
      ('20261009000072_register_publication_columns.sql', '3780ccc6cef018298387f072ceaca473f5f54fc3e6158f508b143a20ae8a65ad', 'bootstrap_baseline', 'bootstrap'),
      ('20261009000073_repair_publication_translations.sql', '6f6a942c2d251e56b954cf4fde1aa732117a4b47a2bb36cdff693c2cb7828726', 'bootstrap_baseline', 'bootstrap'),
      ('20261009000074_seed_filterbar_style_language_key.sql', '1e95987f4037b2b81448659a0449476df777d5a23471c080f74a8b43a726e9ba', 'bootstrap_baseline', 'bootstrap'),
      ('20261009000075_add_dataset_kind_contracts.sql', '5bc775116961db251754b9b959d99a49ab684510ff4ad1f3ce13370b0bd0a8c8', 'bootstrap_baseline', 'bootstrap'),
      ('20261009000076_seed_dataset_kind_language_keys.sql', '3d162ea70322379d78bb4dc9578f6225ed16c5aa11dea02f09be7d84c4d95c1d', 'bootstrap_baseline', 'bootstrap'),
      ('20261009000077_retire_global_dataset_alias_catalogue.sql', '1fa9a9b853b677fe646d67bb1fcf74baf3ebbaf1c07ce405feca56e17c5e510b', 'bootstrap_baseline', 'bootstrap'),
      ('20261009000078_enforce_dataset_name_namespace.sql', '3e303b7113f75f6de21419b912beb6b04b99c6842c79b033e85b2d43727edf93', 'bootstrap_baseline', 'bootstrap'),
      ('20261009000079_reconcile_system_database_identity_schema.sql', '16da618f149b78a45e291749512675eb299955393d86efd680eb08f361a584cf', 'bootstrap_baseline', 'bootstrap'),
      ('20261009000080_zone_platform_managed_timestamps.sql', '6f66e08b01e369052e5a37f2f21cda1c8621c3b26edbb9645e25ef2952808b97', 'bootstrap_baseline', 'bootstrap'),
      ('20261009000081_seed_runtime_grant_policy_wait_language_key.sql', 'ee2826a98ba31c589a57430119daf1568c4d172a4256dc7597a4700105334dce', 'bootstrap_baseline', 'bootstrap'),
      ('20261009000082_complete_registered_column_metadata.sql', 'b5f1511c90fb44ec40fbde5c31b729aa2653241e14bdd0c860720945b12792d9', 'bootstrap_baseline', 'bootstrap'),
      ('20261009000083_add_automatic_log_retention.sql', '2a88b75ad4e63ce02716c1f691ff3cf7e5c0d00e7e19f15fe34acb660d0c873f', 'bootstrap_baseline', 'bootstrap'),
      ('20261009000099_record_database_release_9_11_0.sql', '6785b1cf924a5d8d99f6d632dc976638acc974044543741b47a4842c5c693e7a', 'bootstrap_baseline', 'bootstrap'),
      ('20261013000002_seed_card_and_filterbar_language_keys.sql', '0aba2fb1f58247856743acbeb026f844873924b0a74d5556efbf0275174e4b19', 'bootstrap_baseline', 'bootstrap'),
      ('20261013000099_record_database_release_9_11_1.sql', '3288cea7e08d2dc24aabdb30f34a3eda00646cc152c77020fae4fc29ff424433', 'bootstrap_baseline', 'bootstrap'),
      ('20261014000001_seed_article_view_access_language_keys.sql', 'af9f7baa81e31c3821ae08787c433da6950234593099a24278e346f6a3affe78', 'bootstrap_baseline', 'bootstrap'),
      ('20261014000099_record_database_release_9_11_2.sql', '9a5524a1eaa483f9c128d47ac9d75668ac04c5345171a01def9479127d3bb9d1', 'bootstrap_baseline', 'bootstrap'),
      ('20261015000001_seed_record_title_language_keys.sql', 'b0e553ea9ca577cdfb90243e4cbb37e2036a9a9e57975a72fce616d602cbee6a', 'bootstrap_baseline', 'bootstrap'),
      ('20261015000002_set_exceptional_record_headers.sql', '72875464afd70981d595b181dc76dcb0034f2056dfa42808bcdbd03587ec1593', 'bootstrap_baseline', 'bootstrap'),
      ('20261015000003_seed_dataset_default_view_language_keys.sql', '1129ce19fc29b7ad8eb413960ce76b4bf351392361f7e4304bc034772563b6a8', 'bootstrap_baseline', 'bootstrap'),
      ('20261015000004_seed_lang_key_archiving_paused_language_keys.sql', '0268575961f962231226fd7f1c045f75b629f5f0da9b7489bb3cd0709ef168da', 'bootstrap_baseline', 'bootstrap'),
      ('20261015000005_seed_row_group_match_selector_language_keys.sql', '018579be404cd6353e89cf5ab79508ebd700b35ffe6648590e99a83e03dbcbe8', 'bootstrap_baseline', 'bootstrap'),
      ('20261015000006_backfill_translation_object_sources.sql', 'b8b770ff3544a228c3d5631964fe1f7401e0d2c6f8d4cc01a69a48c3cdfd26a8', 'bootstrap_baseline', 'bootstrap'),
      ('20261015000007_seed_client_error_notice_language_key.sql', '16b2c1391f7b1190e8d25ac2d6df88f080ad5440868bfaf6be15ec636b845e5b', 'bootstrap_baseline', 'bootstrap'),
      ('20261015000008_seed_table_cell_max_lines.sql', '446c6db2923a14859efbb71a6de055260fdc2a15b510e0abdaf1a5e99a531b38', 'bootstrap_baseline', 'bootstrap'),
      ('20261015000009_add_card_image_usage_presentation.sql', '24bce4ab54d1ac303c687df8a9288b8197f9e137a3a470d37448dde3011dd294', 'bootstrap_baseline', 'bootstrap'),
      ('20261015000010_add_article_bundle_storage.sql', '5cb71fa4fdcf8a5738fdb58d85e6340f7437d36a3c5a8974786b20c5f3dd78be', 'bootstrap_baseline', 'bootstrap'),
      ('20261015000011_add_article_bundle_mutations.sql', '3a1147b5faa445ec189a4b111bac32b89a888389a6a9a7e86ad62544ab62e88e', 'bootstrap_baseline', 'bootstrap'),
      ('20261015000012_materialize_article_bundles.sql', '8f238a1cbb6c7db529cb9aa9981b06e3d3194ea16ba87ba722199a208688263f', 'bootstrap_baseline', 'bootstrap'),
      ('20261015000013_add_filterbar_preferences.sql', '80877423924e2dfdb6c52ca37c81c7f25d9d7bb3ab356058770ca1d96ee24436', 'bootstrap_baseline', 'bootstrap'),
      ('20261015000014_seed_redirect_notice_language_keys.sql', '0be225481d0662c536ef2e695280ea64327f1c0e798a98a60e230393f13990da', 'bootstrap_baseline', 'bootstrap'),
      ('20261015000015_seed_cancel_changes_language_key.sql', '60f0af138d05650ffb879cb7028a76737b4a9fdd853527e1672be3644a1fe9b3', 'bootstrap_baseline', 'bootstrap'),
      ('20261015000016_seed_first_run_setup_code.sql', 'd5573b95644acea6168e73d1c020ddf91268d2ca9ac7b50a08fdd33f602a05d4', 'bootstrap_baseline', 'bootstrap'),
      ('20261015000017_add_article_presentations_editor.sql', '268afa1e3c0c50d9f3c67e16146c4f3700928a7c5841068695b4aedc097e75e6', 'bootstrap_baseline', 'bootstrap'),
      ('20261015000018_seed_article_presentations_language_keys.sql', '58c89467e9ef489a89478736155fa38ff02861289a8693854efe10b280d75e6b', 'bootstrap_baseline', 'bootstrap'),
      ('20261015000020_add_row_group_heading_order_appearance_field.sql', '99450690b81c7c60f0d3bd34c11da3c6382bebf460a6c68614d8de0722dec16b', 'bootstrap_baseline', 'bootstrap'),
      ('20261015000021_seed_filterbar_display_and_clear_language_keys.sql', '42179220565b3b0cc14b0871e9e41d1a9ad5486dbb09584acbd3d1043ee42fc0', 'bootstrap_baseline', 'bootstrap'),
      ('20261015000099_record_database_release_9_12_0.sql', '7681662cc532ce4f113acec7e4e992af1e1ecf32136f8c92e55b255d56556516', 'bootstrap_baseline', 'bootstrap'),
      ('20261022000301_seed_home_phone_search_language_keys.sql', 'ab1329f748ac1a9258818c7c4112c98fe643639ac447daffde35a0c001837eaf', 'bootstrap_baseline', 'bootstrap'),
      ('20261022000399_record_database_release_9_13_0.sql', '838d21b465139eb61ed3671d5377ac7f32367ec154c89d9d5b20abbf5e9d1255', 'bootstrap_baseline', 'bootstrap'),
      ('20261024000001_add_saved_home_boxes.sql', '4e2473fdc1021aa1762685f498fb68b5e630f8bed418f8557006b1b121b9550e', 'bootstrap_baseline', 'bootstrap'),
      ('20261024000099_record_database_release_9_13_1.sql', 'c27e8f819cd77dbedab6ffb87dbb884fe71d6a9118740682f7375db33b8b581c', 'bootstrap_baseline', 'bootstrap'),
      ('20261029000001_seed_hero_sort_language_keys.sql', 'e48a5601de6067ded243bfbac5057691ef03772ff0b3c6c61770dd166e74e4d2', 'bootstrap_baseline', 'bootstrap'),
      ('20261029000002_replace_legacy_finnish_sort_labels.sql', '64a15fa425e02748fa1d3c34d8c739fd3a10165afe95a236c1ce858132fa1965', 'bootstrap_baseline', 'bootstrap'),
      ('20261029000099_record_database_release_9_13_2.sql', '9265ed9991ec8fb134cf9e39c6ba44209d274358b0911fb0401641ddf1296a29', 'bootstrap_baseline', 'bootstrap'),
      ('20261029000100_add_home_top_bar_setting.sql', '342ffd7325b21cc0a620951cb6692f3ad5abbbbc56371eefbf495151b99bcb44', 'bootstrap_baseline', 'bootstrap'),
      ('20261029000199_record_database_release_9_13_3.sql', 'd97b6dc8139cc2fbcc9f17e532ff305c94012b1aeee9454148da2a2651443da4', 'bootstrap_baseline', 'bootstrap'),
      ('20261030000346_add_category_filter_button_width_mode.sql', '341d2fe1d2ec2227bd3ac352602b8fd5157dcc4d576d7d59ae47b83d1a52cea6', 'bootstrap_baseline', 'bootstrap'),
      ('20261030000399_record_database_release_category_button_width.sql', '1f3d669745be67a5a302e2b82662cb5a295b6ede8aa5751a3f8183573f0b7096', 'bootstrap_baseline', 'bootstrap'),
      ('20261105000001_add_app_log_search_terms.sql', '7e4cf38c182225e1fa204c8187f0e0e7741d4003ca810dca5a6b9870ce377d0d', 'bootstrap_baseline', 'bootstrap'),
      ('20261105000099_record_database_release_app_log_search_terms.sql', '1fe7637e5b1b437fe658908df918d8b7e21d8247d8790c6056a4b5914ac6c9cc', 'bootstrap_baseline', 'bootstrap'),
      ('20261105000985_add_row_article_default_presentation.sql', 'f568926638c56cde2c026f12f982635fa04e49140362dd475c3caf7dd247d371', 'bootstrap_baseline', 'bootstrap'),
      ('20261105000986_seed_row_presentation_default_language_keys.sql', '2e13d6fec68e9068f31c69a85c977981719c1f6756441c070b23eda243b4f055', 'bootstrap_baseline', 'bootstrap'),
      ('20261105000999_record_database_release_row_article_default.sql', 'b9c10d86d2716f329e10c15f74f3f3bbea329bf5326dc65c0cfa02cb5dc7ac0d', 'bootstrap_baseline', 'bootstrap'),
      ('20261106000100_move_disclosure_defaults_to_appearance.sql', 'cfe3ad24978272e39e098ac881c89c91964b6a246ff0aba3645aa359c95b2f20', 'bootstrap_baseline', 'bootstrap'),
      ('20261106000199_record_database_release_disclosure_defaults.sql', '7c7f40f09769c395ebb99614cd2f9c495516c59e6117e327db47de956df68e7b', 'bootstrap_baseline', 'bootstrap'),
      ('20261119000175_seed_public_article_language_keys.sql', '6c4e619fee2087ad9d3637916dd76e972a97d594ca36064223f6ef85fb44d905', 'bootstrap_baseline', 'bootstrap'),
      ('20261119000199_record_database_release_public_articles.sql', 'cf697fdaea2e122a5906088f01477b6dbc1fdbe091129a1a3981c85f943a463c', 'bootstrap_baseline', 'bootstrap'),
      ('20261121000175_seed_bar_surface_language_keys.sql', '66784a154f0b4854ad67cf8b45c916cfb93722e1c006130527464143583ff25b', 'bootstrap_baseline', 'bootstrap'),
      ('20261121000199_record_database_release_bar_surface.sql', '76acee0bd07fe0d09d60b60fa1091ff5302187bca56c3ff9b817d58a57ef228e', 'bootstrap_baseline', 'bootstrap'),
      ('20261129001005_add_payment_receipt_access.sql', '7fe5f205faa381e178fa93e8893cb7ecee0d932a6209fe89abccd2ae777442d8', 'bootstrap_baseline', 'bootstrap'),
      ('20261129001006_record_database_release_payment_receipt_access.sql', '12ccc89273eca7c7a951632ad1efaa61953bd54777a7608a56d1a1440c79c415', 'bootstrap_baseline', 'bootstrap'),
      ('20261129009370_keep_every_language_in_lang_key_archive.sql', '6089ddfea1a906deead56a9051a4aabdc1f366cc31808b920c737e1c462d8b64', 'bootstrap_baseline', 'bootstrap'),
      ('20261129009371_record_database_release_lossless_lang_key_archive.sql', '0245b12d3876e1db4b75280ae1902d25e928791637252e02ee39757cf7aba577', 'bootstrap_baseline', 'bootstrap'),
      ('20261201001040_pin_function_lookup_paths.sql', '086054e87e08ea33b61e54c8da26b31d335d0e76abc6439bd4f2b1142256112f', 'bootstrap_baseline', 'bootstrap'),
      ('20261201001041_record_database_release_function_lookup_paths.sql', '8b443bedbd1a46cdcbb74ff2d2aef32756b27fd70a54635cf4e1d1a82b43ca49', 'bootstrap_baseline', 'bootstrap'),
      ('20261202001850_add_japanese_interface_language.sql', '6d8431440c9b93564f78590af70f0d562d91137f9fa385b09f3bb0acb237b0dd', 'bootstrap_baseline', 'bootstrap'),
      ('20261202001851_record_database_release_japanese_language.sql', '8d75823f3166c20ba5b579a3ccff68a3d772c847dd9d13a4e09e4f25ffe7363b', 'bootstrap_baseline', 'bootstrap'),
      ('20261207006800_allow_dataset_share_image.sql', 'b528dde217066119f5cb6e76e30f6ce67423ad9201eacc12c61fbd4f835c47e7', 'bootstrap_baseline', 'bootstrap'),
      ('20261207006801_record_database_release_dataset_share_image.sql', 'e1152393323f7220b9beeb172df3bc1f8b60512b649f371df4142d1ea04ae7c3', 'bootstrap_baseline', 'bootstrap'),
      ('20261207009400_strict_administrator_rule.sql', 'c830b06e297a1760311ff75b54fbb065b2556d23c2716cab1303b39e931e3d01', 'bootstrap_baseline', 'bootstrap'),
      ('20261207009401_record_database_release_strict_administrator_rule.sql', '7a14d7e3d139d75231172a692fbb7efef036cbf71efadc1459058334b43cf4dc', 'bootstrap_baseline', 'bootstrap'),
      ('20261207010410_keep_row_updated_times.sql', '5f49ff676d7c07f31b6828c00ebb4593691e86bf3a308148356b428a7160a632', 'bootstrap_baseline', 'bootstrap'),
      ('20261207010419_record_database_release_row_updated_times.sql', '3e022f3cc1f98db5ac2c9757a00b2e5a26c1959bb94c11278fcf37a1c618a238', 'bootstrap_baseline', 'bootstrap'),
      ('20261207011100_replace_login_privacy_acceptance_with_link.sql', 'f5ecd7109f2f013b06e1f2b37943d0b6d693743e1a93bc718050ac149d1d08fa', 'bootstrap_baseline', 'bootstrap'),
      ('20261207011140_remove_row_group_memberships_of_deleted_rows.sql', 'a5f0b26f571d33d13cd18872e28419de22737697745216155152b5f6944b9283', 'bootstrap_baseline', 'bootstrap'),
      ('20261207011142_remove_access_rules_of_deleted_rows.sql', 'b681e0397f1a3bf79db13255e5d309f8237ba293ccb91ba2ecc412f2ded0a444', 'bootstrap_baseline', 'bootstrap'),
      ('20261207011145_bind_comments_and_chats_to_dataset_identity.sql', 'cfd060d6b4d80d20188f5d3d71e47dd0758605da18378b8f69fba4ecca05ced5', 'bootstrap_baseline', 'bootstrap'),
      ('20261207011199_record_database_release_privacy_retention.sql', 'f255a42b1f21ef5410e6fb96db2e8e91a37a2037063af6cdc73244814e35aac5', 'bootstrap_baseline', 'bootstrap'),
      ('20261207019400_create_row_submission_receipts.sql', 'c77767ae1d0c0481d9704de9dc963ceb1135609e46bfc4909e9046886beea37f', 'bootstrap_baseline', 'bootstrap'),
      ('20261207019401_seed_row_submission_language_keys.sql', '00dc9caa22856762bfa55ba4c0ea08c87a6cca2a9ad51ce4980b7a9a95269819', 'bootstrap_baseline', 'bootstrap'),
      ('20261207019409_record_database_release_row_submission_receipts.sql', '3617de2ea5b99e9c79c832c6c739ac052ddb3ea3b171dd42899bb65f1b53d006', 'bootstrap_baseline', 'bootstrap'),
      ('20261210000001_complete_user_group_id_generation.sql', '85845a02eeda1de07d0a35af54f1cd56ab211d450e4a30baac11834a15aa844b', 'bootstrap_baseline', 'bootstrap'),
      ('20261210000009_record_database_release_user_group_ids.sql', 'f44ec6144bd217a2031d460e0854bf1ce774360d5d793a0aab15adc3854a94e9', 'bootstrap_baseline', 'bootstrap'),
      ('20261211012400_delete_comments_with_parent_rows.sql', '4f8d32960fd413e62cff5128cf391999ade60204dfd1b31eb483594faebc8bb8', 'bootstrap_baseline', 'bootstrap'),
      ('20261211012409_record_database_release_row_comment_cleanup.sql', 'bda2aedd3215bd0aee19f83156e22dfc782ce53747d46097dc2cb1139f6c7af7', 'bootstrap_baseline', 'bootstrap'),
      ('20261211012500_add_row_ai_conversations.sql', '554dd46f174a7ec18b4dcc39fd89a95a3a8480ee5920e3ae074b8ceaf8d75791', 'bootstrap_baseline', 'bootstrap'),
      ('20261211012501_seed_row_ai_conversation_text.sql', '8f7bfa9b6ca1fda02be7cf48c7c187c6386495e4d486835873f2ad107928a4f8', 'bootstrap_baseline', 'bootstrap'),
      ('20261211012509_record_database_release_row_ai_conversations.sql', 'b419ec291d6e6e7bd8cfe1e8a444961d4b979358bab35d4d6f279890c0133ae0', 'bootstrap_baseline', 'bootstrap'),
      ('20261219000100_card_heading_layout.sql', 'c1d0f3f2f1dd7eaf11af15991dfc31d2a2870c52550f36a759036b6c54339ff2', 'bootstrap_baseline', 'bootstrap'),
      ('20261219000109_record_database_release_card_heading_layout.sql', 'fe3635d4c977add3822d29669db92faf59a9e200712b4e38b8486f47a0e93dd7', 'bootstrap_baseline', 'bootstrap'),
      ('20261223000100_card_heading_icon.sql', 'e3f5de8f8905b5e3cc3245ca985ddb7da4a7aba4f8ae9ebb68d819e9b9d75e8c', 'bootstrap_baseline', 'bootstrap'),
      ('20261223000109_record_database_release_card_heading_icon.sql', '731be5251bc516569eec78afe8b655d9b6bd79751f5f2ce2ff5003ff55f7c55b', 'bootstrap_baseline', 'bootstrap'),
      ('20261225000100_card_links_clickable.sql', '97224f89f5d5704506fd63dbfd71c11911746abe79578a0c669c1b53a21949f0', 'bootstrap_baseline', 'bootstrap'),
      ('20261225000109_record_database_release_card_links_clickable.sql', '1ca9f5bdecc9e8538b931ffd0fefa5a8334f0da4ffbd75daf5daaed18c0dd5ba', 'bootstrap_baseline', 'bootstrap'),
      ('20261226000100_seed_filterbar_panel_language_keys.sql', 'ce62d96c3843cb6507d6e2068325a5fcb0060ef448feadcc9e42392d33b7b783', 'bootstrap_baseline', 'bootstrap'),
      ('20261226000101_shorten_filter_query_mode_label.sql', '1c9d35bd3de6a2262b37a14a3cc411773fc542b45fad6948c251421a839d8d1c', 'bootstrap_baseline', 'bootstrap'),
      ('20261226000109_record_database_release_filterbar_panel.sql', 'bf76f6f90a83007245c126465446fd5fa946a736b365bc18d63f88887efee6db', 'bootstrap_baseline', 'bootstrap'),
      ('20261227000100_allow_unsetting_dataset_sort_defaults.sql', '937ea303e76f1d165b4431aa00d65a174119e8f4d7a863d0e24addea55578e99', 'bootstrap_baseline', 'bootstrap'),
      ('20261227000101_seed_sort_default_unset_language_keys.sql', 'cc9b38cb48b9ce5fb60d450b549f1db8992ea05516023638845afdff93bf4c80', 'bootstrap_baseline', 'bootstrap'),
      ('20261227000102_seed_sort_column_time_language_keys.sql', 'b00ce68930c57b63a70950ff84f12ec593ae6ce955a5ad29d3810cbf941b7fca', 'bootstrap_baseline', 'bootstrap'),
      ('20261227000109_record_database_release_sort_default_unset.sql', 'f6b15dea68a820ceec14e80e80dc8d92759b8b81ea7a37e3949f369bb7db2b64', 'bootstrap_baseline', 'bootstrap')
    ON CONFLICT (filename) DO NOTHING;
    INSERT INTO public.system_db_version (version, description)
    VALUES ('9.13.26', 'Filterest generated public bootstrap');
END
$filterest_acceptance$;
