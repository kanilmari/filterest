// row_updated.go
// Names the database's one shared keeper of a row's "updated" time (#1041).
// Connects the table creator, the permission review and the dataset kind check to its migration.
// Exists so the keeper's trigger name, function and reviewed body are stated in one place.
package row_updated

import (
	"crypto/md5"
	"fmt"
	"strings"
)

const (
	// TriggerName sorts after the guards and article triggers that adjust a row before
	// it is written; PostgreSQL fires them by name, so the keeper compares the final row.
	TriggerName = "touch_row_updated"
	// Function is the shared trigger function that migration
	// 20261207010410_keep_row_updated_times.sql creates.
	Function = "public.app_touch_row_updated()"
	// BodyMD5 is md5(prosrc) of Function as that migration defines it. The permission
	// review accepts exactly this body and the dataset kind check recognizes it.
	BodyMD5 = "0d3e04aeec62f19f97af1ad566c9925b"
)

// AttachSQL is the statement that gives one table the keeper. The caller passes a
// table name it has already validated for use in SQL.
func AttachSQL(table string) string {
	return "CREATE TRIGGER " + TriggerName + " BEFORE UPDATE ON " + table +
		" FOR EACH ROW EXECUTE FUNCTION " + Function
}

// IsKeeperDefinition reports whether a pg_get_functiondef text is the shared keeper
// with its reviewed body; a changed body is not the keeper.
func IsKeeperDefinition(definition string) bool {
	const open, closing = "AS $function$", "$function$"
	if !strings.HasPrefix(definition, "CREATE OR REPLACE FUNCTION "+Function+"\n") {
		return false
	}
	start := strings.Index(definition, open)
	if start < 0 {
		return false
	}
	body := definition[start+len(open):]
	end := strings.LastIndex(body, closing)
	if end < 0 {
		return false
	}
	return fmt.Sprintf("%x", md5.Sum([]byte(body[:end]))) == BodyMD5
}
