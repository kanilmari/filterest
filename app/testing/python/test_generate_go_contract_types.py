"""test_generate_go_contract_types.py
Check the allowlisted Go JSON mirror against nil and omission semantics.
Connect real encoding/json output to the frontend's property/type contract.
Keep generated artifacts owned by the normal generator, not by these tests.
"""

from __future__ import annotations

import importlib.util
import json
import os
from pathlib import Path
import subprocess
import sys

import pytest


APP_ROOT = Path(__file__).resolve().parents[2]
SCRIPT = APP_ROOT / "server_tools/scripts/generate_go_contract_types.py"


def test_related_results_use_the_same_authorized_appearance_type(generator):
    output = generator.build_output([generator.parse_struct(spec) for spec in generator.ALLOWLIST])
    assert "export interface RelatedTableResult {" in output
    assert "    dataset_uid?: number;" in output
    assert "    dataset_appearance?: DatasetAppearanceResponse;" in output


def test_kind_capabilities_match_real_navigation_json(generator, tmp_path):
    parsed = [generator.parse_struct(spec) for spec in generator.ALLOWLIST]
    output = generator.build_output(parsed)
    capability_fields = {
        "table_uid": "number", "table_kind": "string", "kind_version": "number",
        "conforming": "boolean", "issues": "string[]", "supported_views": "string[]",
        "map": "boolean", "tree": "boolean", "inline_embeddings": "boolean",
        "child_embeddings": "boolean", "semantic_search": "boolean", "chat": "boolean",
        "admin_only": "boolean", "participant_only": "boolean",
    }
    capability_body = output.split("export interface DatasetKindCapabilities {\n", 1)[1].split("\n}", 1)[0]
    assert set(capability_body.splitlines()) == {
        f"    {name}: {ts_type};" for name, ts_type in capability_fields.items()
    }
    for response_name in ("DatasetTable", "RelatedTableResult"):
        response_body = output.split(f"export interface {response_name} {{\n", 1)[1].split("\n}", 1)[0]
        assert "    kind_capabilities?: DatasetKindCapabilities;" in response_body

    go_file = tmp_path / "main.go"
    go_file.write_text(r'''
package main
import (
    "encoding/json"
    "os"
    "easelect/backend/core_components/dataset_kinds"
    "easelect/backend/core_components/dynamic_table_tools/dtt_models"
)
func main() {
    capabilities := dataset_kinds.Resolve(dataset_kinds.Snapshot{}, 163)
    values := []dtt_models.Table{{}, {KindCapabilities: &capabilities}}
    if err := json.NewEncoder(os.Stdout).Encode(values); err != nil { panic(err) }
}
''', encoding="utf-8")
    result = subprocess.run(
        ["go", "run", str(go_file)], cwd=APP_ROOT, check=True,
        text=True, capture_output=True, timeout=60,
        env={**os.environ, "GOWORK": "off"},
    )
    omitted, populated = json.loads(result.stdout)
    assert "kind_capabilities" not in omitted
    capabilities = populated["kind_capabilities"]
    assert capabilities.keys() == capability_fields.keys()
    assert capabilities["table_uid"] == 163
    assert capabilities["table_kind"] == "ordinary"
    assert capabilities["kind_version"] == 0
    assert capabilities["issues"] == ["unregistered"]
    assert capabilities["supported_views"]
    assert all(isinstance(value, str) for value in capabilities["supported_views"])
    boolean_fields = [name for name, ts_type in capability_fields.items() if ts_type == "boolean"]
    assert all(capabilities[name] is False for name in boolean_fields)


@pytest.mark.parametrize("go_type", [
    "UnknownContract", "dataset_kinds.UnknownContract", "*UnknownContract",
    "[]UnknownContract", "map[string]UnknownContract",
])
def test_unknown_contract_types_still_fail(generator, go_type):
    names = {spec.go_name: spec.ts_name for spec in generator.ALLOWLIST}
    with pytest.raises(ValueError, match="Unsupported Go type in allowlisted contract set"):
        generator.map_go_type(go_type, names)


@pytest.fixture
def generator():
    name = "filterest_contract_generator_test"
    spec = importlib.util.spec_from_file_location(name, SCRIPT)
    module = importlib.util.module_from_spec(spec)
    sys.modules[name] = module
    spec.loader.exec_module(module)
    try:
        yield module
    finally:
        sys.modules.pop(name, None)


GO_FIXTURE = r"""
package main
import ("encoding/json"; "os")
type Fixture struct {
    Required *string `json:"required"`
    Optional *string `json:"optional,omitempty"`
    RequiredBool *bool `json:"required_bool"`
    OptionalBool *bool `json:"optional_bool,omitempty"`
    RequiredInt *int `json:"required_int"`
    OptionalNumber int `json:"optional_number,omitempty"`
    Named string `json:"text_omitempty_marker"`
    Nested **string `json:"nested,omitempty"`
    OptionalSlice *[]string `json:"optional_slice,omitempty"`
    Values []*string `json:"values"`
}
func main() {
    text, flag, number := "", false, 0
    var inner *string
    var slice []string
    values := []Fixture{
        {},
        {Required:&text, Optional:&text, RequiredBool:&flag, OptionalBool:&flag, RequiredInt:&number,
         Nested:&inner, OptionalSlice:&slice, Values:[]*string{nil,&text}},
    }
    if err:=json.NewEncoder(os.Stdout).Encode(values); err!=nil {panic(err)}
}
"""


def test_nil_and_omitempty_match_real_go_json(generator, monkeypatch, tmp_path):
    go_file = tmp_path / "main.go"
    go_file.write_text(GO_FIXTURE, encoding="utf-8")
    monkeypatch.setattr(generator, "PROJECT_ROOT", tmp_path)
    parsed = generator.parse_struct(generator.StructSpec("main.go", "Fixture", "Fixture"))
    rendered = generator.build_output([parsed])
    expected = [
        "required: string | null;",
        "optional?: string;",
        "required_bool: boolean | null;",
        "optional_bool?: boolean;",
        "required_int: number | null;",
        "optional_number?: number;",
        "text_omitempty_marker: string;",
        "nested?: string | null;",
        "optional_slice?: string[] | null;",
        "values: (string | null)[];",
    ]
    for line in expected:
        assert "    " + line in rendered
    result = subprocess.run(
        ["go", "run", str(go_file)], cwd=tmp_path, check=True,
        text=True, capture_output=True, timeout=30,
        env={**os.environ, "GOWORK": "off"},
    )
    empty, populated = json.loads(result.stdout)
    assert empty["required"] is None
    assert empty["required_bool"] is None
    assert empty["required_int"] is None
    assert empty["text_omitempty_marker"] == ""
    assert "optional" not in empty and "optional_bool" not in empty
    assert "optional_number" not in empty and "nested" not in empty
    assert "optional_slice" not in empty
    assert populated["optional"] == ""
    assert populated["optional_bool"] is False
    assert populated["required_int"] == 0
    assert populated["nested"] is None
    assert populated["optional_slice"] is None
    assert populated["values"] == [None, ""]
    # This bounded correction preserves existing collection-container typing;
    # it fixes pointer nullability, not the separate nil-slice response policy.


@pytest.mark.parametrize(("go_type", "expected"), [
    ("string", "string"), ("*string", "string | null"),
    ("**string", "string | null"), ("*bool", "boolean | null"),
    ("*int64", "number | null"), ("[]*string", "(string | null)[]"),
    ("map[string]*bool", "Record<string, boolean | null>"),
    ("*[]string", "string[] | null"), ("*interface{}", "unknown"),
    ("*Nested", "NestedView | null"),
])
def test_pointer_mapping_preserves_nested_nullability(generator, go_type, expected):
    assert generator.map_go_type(go_type, {"Nested": "NestedView"}) == expected


def test_current_allowlist_preserves_nullable_presentation_overrides(generator):
    parsed = [generator.parse_struct(spec) for spec in generator.ALLOWLIST]
    pointers = [
        (item.ts_name, field.json_name, field.optional)
        for item in parsed for field in item.fields if field.go_type.startswith("*")
    ]
    assert pointers == [
        ("DatasetCatalogueEntry", "kind_capabilities", True),
        ("DatasetCatalogueEntry", "is_main_table", True),
        ("DatasetCatalogueEntry", "is_about_table", True),
        ("DatasetCatalogueEntry", "folder_id", True),
        ("DatasetCatalogueEntry", "icon_key", True),
        ("DatasetCatalogueEntry", "presentation_picture", True),
        ("DatasetCatalogueEntry", "default_view", True),
        ("DatasetPresentationPicture", "cover_themes", True),
        ("DatasetDefaultView", "name", False),
        ("ApplicationUpdateStatusResponse", "offer", False),
        ("ApplicationUpdateStatusResponse", "latest_job", False),
        ("SitePresentationSettingsPatch", "table_cell_max_lines", True),
        ("SitePresentationSettingsPatch", "row_article_timestamp_display_mode", True),
        ("DatasetTable", "kind_capabilities", True),
        ("DatasetTable", "is_main_table", True),
        ("DatasetTable", "is_about_table", True),
        ("DatasetTable", "folder_id", True),
        ("DatasetTable", "icon_key", True),
        ("DatasetTable", "presentation_picture", True),
        ("DatasetTable", "default_view", True),
        ("RelatedTableResult", "kind_capabilities", True),
        ("RelatedTableResult", "dataset_appearance", True),
        ("CardVisibilityColumn", "card_links_clickable", False),
        ("CardVisibilityColumn", "show_key_on_card_override", False),
        ("CardVisibilityResponse", "card_style_variant", False),
        ("CardVisibilityResponse", "card_detail_columns", False),
    ]
    output = generator.build_output(parsed)
    contracts = {item.ts_name: item for item in parsed}
    table_lines = generator.build_output([contracts["SitePresentationSettingsPatch"]])
    assert "    table_cell_max_lines?: number;" in table_lines
    # WL52 retired the column override; the shared appearance setting remains.
    columns = generator.build_output([contracts["CardVisibilityColumn"]])
    assert "label_value_layout" not in columns
    assert {"DatasetCoverThemeValues", "DatasetCoverSharedValues", "DatasetCoverThemeConfig",
            "DatasetAppearanceResponse"} <= contracts.keys()
    shared = generator.build_output([contracts["DatasetCoverSharedValues"]])
    assert "    card_links_clickable: boolean;" in shared
    assert "    card_links_clickable: boolean | null;" in columns
    assert "    label_value_layout: string;" in shared
    response = output.split("export interface DatasetAppearanceResponse {", 1)[1].split("\n}", 1)[0]
    assert "    shared:" not in response
    for name in ("tab_values", "site_values", "defaults", "overrides"):
        assert f"    {name}: Record<string, unknown>;" in response
    assert {"DatasetAppearanceRequest", "SitePresentationSettingsPatch", "SitePresentationSettingsResponse"} <= contracts.keys()
    assert "    effective: DatasetCoverThemeConfig;" in output
    assert "    card_style_variant: string | null;" in output
    assert "    show_key_on_card_override: boolean | null;" in output
    assert "    card_detail_columns: number | null;" in output
    assert generator.OUTPUT_PATH.read_text(encoding="utf-8") == output
