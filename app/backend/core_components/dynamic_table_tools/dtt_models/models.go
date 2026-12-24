// models.go
// Defines shared model structs and data types used across the dynamic table tools packages.
// Provides canonical type definitions consumed by handlers, query builders, and metadata helpers.
// Exists to keep dynamic-table JSON and metadata shapes consistent across packages.
package dtt_models

import (
	"database/sql"
	"easelect/backend/core_components/dataset_kinds"
)

type Table struct {
	KindCapabilities           *dataset_kinds.Capabilities `json:"kind_capabilities,omitempty"`
	ID                         int                         `json:"id"`
	TableUID                   int                         `json:"table_uid"`
	TableName                  string                      `json:"dataset_name"`
	Names                      []string                    `json:"names"`
	PreferredName              string                      `json:"preferred_name"`
	CanonicalNameExactOnly     bool                        `json:"canonical_name_exact_only,omitempty"`
	CanReadRows                bool                        `json:"can_read_rows"`
	IsDefault                  bool                        `json:"is_default"`
	FilterbarVisibleByDefault  bool                        `json:"filterbar_visible_by_default"`
	IsMainTable                *bool                       `json:"is_main_table,omitempty"`
	IsAboutTable               *bool                       `json:"is_about_table,omitempty"`
	FolderID                   *int                        `json:"folder_id,omitempty"`
	IsInCurrentProject         bool                        `json:"is_in_current_project"`
	IsTopLevelInCurrentProject bool                        `json:"is_top_level_in_current_project"`
	IconKey                    *string                     `json:"icon_key,omitempty"`
	// Only for a dataset the viewer may open (the get-results recheck in GetGroupedTables).
	PresentationPicture *DatasetPresentationPicture `json:"presentation_picture,omitempty"`
	// Only for a dataset the viewer may open: its own default view, which the side menu needs before the
	// dataset is opened (owner 2026-11-22: a table view anywhere in the menu makes every tab box-like).
	DefaultView *DatasetDefaultView `json:"default_view,omitempty"`
}

// DatasetDefaultView is a dataset's own default view; a null name inherits the site's default view.
type DatasetDefaultView struct {
	Name *string `json:"name"`
}

// DatasetPresentationPicture tells the side menu, before the dataset is opened, which pictures the dataset
// is set to show (owner 2026-11-22: one shown picture makes every side-menu tab box-like). The server only
// reads the settings; the browser decides (navigation/main_tabs/side_menu_tab_shape.js).
type DatasetPresentationPicture struct {
	// Set with its media switch on. The background has no per-theme strength.
	Background bool `json:"background"`
	Cover      bool `json:"cover"`
	// The cover's effective strength per theme; absent when the cover is off or its appearance was unreadable.
	CoverThemes *DatasetCoverPictureThemes `json:"cover_themes,omitempty"`
}

// DatasetCoverPictureThemes holds the cover strength in the light and dark theme.
type DatasetCoverPictureThemes struct {
	Light DatasetCoverPictureStrength `json:"light"`
	Dark  DatasetCoverPictureStrength `json:"dark"`
}

// DatasetCoverPictureStrength is the part of a theme's effective cover appearance that decides whether the
// cover is drawn at all: its opacity, its wash and its oval mask.
type DatasetCoverPictureStrength struct {
	ImageOpacity   float64 `json:"image_opacity"`
	OverlayOpacity float64 `json:"overlay_opacity"`
	OvalEnabled    bool    `json:"oval_enabled"`
	CenterOpacity  float64 `json:"center_opacity"`
	MidOpacity     float64 `json:"mid_opacity"`
	EdgeOpacity    float64 `json:"edge_opacity"`
}

type GroupedTables struct {
	Content []Table `json:"Sisältö,omitempty"`
	Ref     []Table `json:"Aputaulut,omitempty"`
	Child   []Table `json:"Alitaulut,omitempty"`
	System  []Table `json:"Asetukset,omitempty"`
	Auth    []Table `json:"Käyttöoikeudet,omitempty"`
	Dev     []Table `json:"Kehitys,omitempty"`
}

type ColumnInfo struct {
	ColumnUid      int
	ColumnName     string
	DataType       string
	CoNumber       int
	IsNullable     string
	IsIdentity     string
	ColumnDefault  sql.NullString
	CardElement    string
	IsMultilingual bool
	// showKeyOnCard bool
}

type TableReadMeta struct {
	FilterbarVisibleByDefault *bool   `json:"filterbar_visible_by_default"`
	FKDisplayColumn           string  `json:"fk_display_column,omitempty"`
	DefaultViewName           *string `json:"default_view_name"`
	CardDetailsLayout         string  `json:"card_details_layout"`
	CardStyleVariant          *string `json:"card_style_variant"`
	CardDetailColumns         *int    `json:"card_detail_columns"`
}

type AddRowLanguageInfo struct {
	LanguageCode string `json:"language_code"`
	EnglishName  string `json:"english_name"`
	NativeName   string `json:"native_name"`
	IsDefault    bool   `json:"is_default"`
	SortOrder    int    `json:"sort_order"`
}

type AddRowColumnInfo struct {
	OmitEmptyImportKey bool `json:"omit_empty_import_key,omitempty"`
	// Composite keys are server-side authorization metadata, never client input.
	CompositeForeignKeys      []ForeignKeyTuple    `json:"-"`
	IsCompositeForeignKey     bool                 `json:"-"`
	ColumnName                string               `json:"column_name"`
	DataType                  string               `json:"data_type"`
	IsNullable                string               `json:"is_nullable"`
	ColumnDefault             string               `json:"column_default"`
	IsIdentity                string               `json:"is_identity"`
	GenerationExpression      string               `json:"generation_expression"`
	ForeignTableSchema        string               `json:"foreign_table_schema,omitempty"`
	ForeignTableName          string               `json:"foreign_dataset_name,omitempty"`
	ForeignColumnName         string               `json:"foreign_column_name,omitempty"`
	UdtName                   string               `json:"udt_name"`
	InsertNewSourceWithTarget sql.NullBool         `json:"insert_new_source_with_target"`
	InsertNewTargetWithSource sql.NullBool         `json:"insert_new_target_with_source"`
	SourceInsertSpecs         string               `json:"source_insert_specs"`
	TargetInsertSpecs         string               `json:"target_insert_specs"`
	Insertable                sql.NullBool         `json:"insertable"`
	IsMultilingual            bool                 `json:"is_multilingual"`
	MultilingualLanguages     []AddRowLanguageInfo `json:"multilingual_languages,omitempty"`
}

// ForeignKeyTuple preserves the ordered column pairs of one catalog constraint.
// Mutation readers use the complete key rather than treating its components as
// independent references, which need not identify the same physical row.
type ForeignKeyTuple struct {
	ConstraintID  int64
	TargetSchema  string
	TargetTable   string
	SourceColumns []string
	TargetColumns []string
}
