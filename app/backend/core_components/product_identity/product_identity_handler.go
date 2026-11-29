// product_identity_handler.go
// Serves the current product identity as a small public JSON endpoint.
// Bridges backend marker-file detection and frontend runtime branching.
// Exists so shared Filterest/Easelect UI code can discover product identity safely.
package productidentity

import (
	"encoding/json"
	"net/http"
)

// Handler exposes the name and version without publishing deployment metadata.
func Handler(w http.ResponseWriter, r *http.Request) {
	identity := DetectFromWorkingDirectory()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]string{"name": identity.Name, "version": identity.Version}); err != nil {
		http.Error(w, "failed to encode product identity", http.StatusInternalServerError)
		return
	}
}
