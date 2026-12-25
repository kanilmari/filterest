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
