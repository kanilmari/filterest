// browsing_document_admission.go
// Admits current dataset and row bookmarks to the ordinary document handler.
// Reuses installed canonical/alias ownership; later handlers keep all permissions.
// Unknown paths and more specific login/admin/API routes remain closed.
package router

import (
	"database/sql"
	"net/http"
	"strings"

	backend "easelect/backend/core_components"
	"easelect/backend/core_components/dataset_routes"
)

// BrowsingDocumentAllowed admits only a registered public dataset name and
// an optional valid row/slug segment, with the shared normal root handler.
func BrowsingDocumentAllowed(r *http.Request) bool {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return false
	}
	_, pattern := http.DefaultServeMux.Handler(r)
	if pattern != "/" {
		return false
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 1 || len(parts) > 2 || parts[0] == "" {
		return false
	}
	if len(parts) == 2 {
		if _, _, ok := dataset_routes.ParseArticleRowSegment(parts[1]); !ok {
			return false
		}
	}
	tx, err := backend.Db.BeginTx(r.Context(), &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return false
	}
	defer tx.Rollback()
	pools, err := dataset_routes.LoadDatasetNamePools(tx)
	if err != nil {
		return false
	}
	_, err = dataset_routes.ResolveDatasetNamePool(pools, parts[0])
	return err == nil
}
