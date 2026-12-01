// standby_route_registration.go
// Loads persisted route identities without startup reconciliation writes.
// Reuses the ordinary middleware builder and existing function permissions.
// The maintenance reader never installs new permissions into the source schema.
package router

import "database/sql"

// RegisterStandbyRoutes uses the current persisted identities and normal auth pipeline.
func RegisterStandbyRoutes(db *sql.DB) error {
	rows, err := db.Query(`SELECT name,id FROM system_functions WHERE disabled IS NOT TRUE`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		var id int
		if err := rows.Scan(&name, &id); err != nil {
			return err
		}
		FunctionIDs[name] = id
	}
	if err := rows.Err(); err != nil {
		return err
	}
	registerHTTPRoutes(db)
	return nil
}
