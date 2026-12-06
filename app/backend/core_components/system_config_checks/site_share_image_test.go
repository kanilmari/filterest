// site_share_image_test.go
// Proves generic settings writers cannot create, overwrite or rename into the site share image (K68).
// The upload API alone validates and crops the picture and cleans replaced files.
// Deletion through the generic row API is covered with PostgreSQL in system_table_tools.
package system_config_checks

import (
	"errors"
	"testing"

	"easelect/backend/core_components/httpresponse"
)

func TestSiteShareImageRequiresTheUploadAPI(t *testing.T) {
	hostile := map[string]interface{}{"key": SiteShareImageKey, "value_type": 5,
		"json_value": `{"storage_key":"site_media/share/original/a.png","original_name":"a.png","mime_type":"image/png"}`}
	for name, check := range map[string]func() error{
		"row":    func() error { return ValidateRow("system_config", hostile) },
		"insert": func() error { return ValidateInsert(nil, "system_config", hostile) },
	} {
		var refusal *httpresponse.Refusal
		if err := check(); !errors.As(err, &refusal) || refusal.Status != 400 {
			t.Errorf("%s: generic writer accepted the share image setting: %v", name, err)
		}
	}
	if err := ValidateRow("other_table", hostile); err != nil {
		t.Fatalf("other tables must stay unaffected: %v", err)
	}
	if err := RefuseSiteShareImageDeletion(nil, "system_config", nil); err != nil {
		t.Fatalf("an empty deletion must need no lookup: %v", err)
	}
}
