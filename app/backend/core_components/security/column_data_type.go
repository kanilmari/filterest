// column_data_type.go
// Decides which PostgreSQL column types and inline constraints a dataset change may use.
// Bridges a column definition from a request and the ALTER/CREATE TABLE statements built from it.
// Exists so every function that assembles such a statement validates the type
// itself, instead of trusting that its caller already did.
package security

import (
	"strings"
)

// allowedExactTypes matches types with no parameters (e.g. TEXT, BOOLEAN).
// allowedParamTypes matches types that accept a parenthesized parameter (e.g. VARCHAR(255)).
var allowedExactTypes = map[string]bool{
	"SERIAL":                   true,
	"BIGSERIAL":                true,
	"INTEGER":                  true,
	"BIGINT":                   true,
	"SMALLINT":                 true,
	"TEXT":                     true,
	"BOOLEAN":                  true,
	"DATE":                     true,
	"TIMESTAMP":                true,
	"TIMESTAMPTZ":              true,
	"TIMESTAMP WITH TIME ZONE": true,
	"JSONB":                    true,
	"JSON":                     true,
}

var allowedParamTypes = map[string]bool{
	"VARCHAR":   true,
	"CHAR":      true,
	"NUMERIC":   true,
	"DECIMAL":   true,
	"TIMESTAMP": true,
}

func AllowedDataType(colType string) bool {
	baseType, suffix, ok := SplitAllowedBaseType(colType)
	if !ok {
		return false
	}

	// Exact match (no parentheses)
	if allowedExactTypes[baseType] || allowedParamTypes[baseType] {
		return AllowedTypeSuffix(suffix)
	}

	return false
}

// SplitAllowedBaseType extracts the allowlisted base type and leaves any trailing
// inline constraints for separate validation.
func SplitAllowedBaseType(colType string) (string, string, bool) {
	c := NormalizeTypeDefinition(colType)

	// Direct types are checked longest-first; VARCHAR also allows an omitted length.
	for _, exactType := range []string{"TIMESTAMP WITH TIME ZONE", "TIMESTAMPTZ", "BIGSERIAL", "SMALLINT", "INTEGER", "BIGINT", "BOOLEAN", "TIMESTAMP", "SERIAL", "TEXT", "DATE", "JSONB", "JSON", "VARCHAR"} {
		if c == exactType {
			return exactType, "", true
		}
		if strings.HasPrefix(c, exactType+" ") {
			suffix := strings.TrimSpace(strings.TrimPrefix(c, exactType))
			if exactType == "VARCHAR" && strings.HasPrefix(suffix, "(") {
				continue // Preserve the parameterized VARCHAR (length) spelling below.
			}
			return exactType, suffix, true
		}
	}

	// Parameterized match: extract base type before '('
	if parenIdx := strings.Index(c, "("); parenIdx != -1 {
		closeParenIdx := strings.Index(c[parenIdx:], ")")
		if closeParenIdx == -1 {
			return "", "", false // malformed: opening paren without closing
		}
		closeParenIdx += parenIdx

		base := strings.TrimSpace(c[:parenIdx])
		params := strings.TrimSpace(c[parenIdx+1 : closeParenIdx])
		if params == "" || strings.Contains(params, "(") || strings.Contains(params, ")") {
			return "", "", false
		}
		if !allowedParamTypes[base] {
			return "", "", false
		}

		return base, strings.TrimSpace(c[closeParenIdx+1:]), true
	}

	return "", "", false
}

func NormalizeTypeDefinition(colType string) string {
	return strings.Join(strings.Fields(strings.ToUpper(strings.TrimSpace(colType))), " ")
}

// AllowedTypeSuffix validates safe inline constraints after the base type.
func AllowedTypeSuffix(suffix string) bool {
	remaining := strings.TrimSpace(suffix)
	if remaining == "" {
		return true
	}

	if strings.HasPrefix(remaining, "NOT NULL") {
		remaining = strings.TrimSpace(strings.TrimPrefix(remaining, "NOT NULL"))
	} else if strings.HasPrefix(remaining, "NULL") {
		remaining = strings.TrimSpace(strings.TrimPrefix(remaining, "NULL"))
	}

	if remaining == "" {
		return true
	}

	if strings.HasPrefix(remaining, "DEFAULT ") {
		return isAllowedDefaultExpression(strings.TrimSpace(strings.TrimPrefix(remaining, "DEFAULT ")))
	}

	return false
}

func isAllowedDefaultExpression(expr string) bool {
	switch strings.TrimSpace(expr) {
	case "NOW()", "CURRENT_TIMESTAMP", "CURRENT_DATE", "TRUE", "FALSE", "NULL":
		return true
	}

	return isSimpleNumericLiteral(expr)
}

func isSimpleNumericLiteral(expr string) bool {
	value := strings.TrimSpace(expr)
	if value == "" {
		return false
	}

	digitSeen := false
	dotSeen := false
	for idx, r := range value {
		switch {
		case (r == '+' || r == '-') && idx == 0:
			continue
		case r >= '0' && r <= '9':
			digitSeen = true
		case r == '.' && !dotSeen:
			dotSeen = true
		default:
			return false
		}
	}

	return digitSeen
}
