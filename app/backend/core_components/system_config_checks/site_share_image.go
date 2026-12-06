// site_share_image.go
// Reserves the site's share image setting for its administrator upload API (K68).
// Connects the generic settings writers to the refusal the Home article buttons already use.
// The upload validates and crops the picture and cleans replaced files; a generic edit would do neither.
package system_config_checks

import (
	"github.com/lib/pq"

	"easelect/backend/core_components/httpresponse"
)

// SiteShareImageKey names the settings row the share image upload alone writes.
const SiteShareImageKey = "site_share_image"

func siteShareImageRefusal() *httpresponse.Refusal {
	return &httpresponse.Refusal{Status: 400, LangKey: "save_failed", Message: "the site share image requires its administrator upload API"}
}

// RefuseSiteShareImageDeletion keeps generic deletion from removing the setting while
// its files stay behind. Administrators remove the image through the upload API.
func RefuseSiteShareImageDeletion(q RowQuerier, table string, ids []int) error {
	if table != "system_config" || len(ids) == 0 {
		return nil
	}
	var protected bool
	if err := q.QueryRow(`SELECT EXISTS(SELECT 1 FROM public.system_config WHERE id=ANY($1) AND key=$2)`, pq.Array(ids), SiteShareImageKey).Scan(&protected); err != nil {
		return err
	}
	if protected {
		return siteShareImageRefusal()
	}
	return nil
}
