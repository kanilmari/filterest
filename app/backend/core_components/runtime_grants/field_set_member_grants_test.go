// field_set_member_grants_test.go
// Proves the narrow write contract of personal field selections.
// Connects the member table's two edited columns with the basic request pool.
// No role may change which collection, dataset or column a member belongs to.
package runtime_grants

import "testing"

func TestFieldSetMembersAllowOnlyOrderAndPresentationUpdates(t *testing.T) {
	snapshot := policyFixture()
	const oid = 9001
	members := Object{OID: oid, Schema: "public", Name: "system_column_field_set_members", Kind: "table"}
	columns := []string{"field_set_id", "table_uid", "column_uid", "sort_order", "column_width_px", "presentation_values"}
	for _, column := range columns {
		members.Columns = append(members.Columns, Column{Name: column})
	}
	snapshot.Objects[oid] = members
	grants := grantsFor(t, snapshot)
	if containsGrant(grants, "basic", oid, "", "UPDATE") {
		t.Fatal("members became writable as a whole table")
	}
	for _, label := range []string{"basic", "guest", "readonly", "confidential"} {
		for _, column := range columns {
			want := label == "basic" && (column == "sort_order" || column == "presentation_values")
			if containsGrant(grants, label, oid, column, "UPDATE") != want {
				t.Fatalf("%s UPDATE(%s) want %v", label, column, want)
			}
		}
	}
	// An older catalogue without the columns is neither blocked nor widened.
	members.Columns = members.Columns[:3]
	snapshot.Objects[oid] = members
	for _, grant := range grantsFor(t, snapshot) {
		if grant.ObjectOID == oid && grant.Privilege == "UPDATE" {
			t.Fatal("missing columns produced a grant", grant)
		}
	}
}
