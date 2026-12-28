//go:build !wasm || persist

package models

import (
	"database/sql/driver"
	"fmt"
	"strings"
)

// Scan implements the database/sql Scanner interface.
func (t *Name) Scan(src interface{}) error {
	var in string
	switch src := src.(type) {
	case []byte:
		in = string(src)
	case string:
		in = src
	default:
		return fmt.Errorf("invalid name type")
	}
	if len(in) < 2 {
		return fmt.Errorf("empty name")
	}
	x := compositeFields(in[1 : len(in)-1])
	if len(x) != 2 {
		return fmt.Errorf("name is not length 2")
	}
	t.Name, t.Lang = x[0], x[1]
	return nil
}

// Value implements the database/sql/driver Valuer interface.
func (t Name) Value() (driver.Value, error) {
	return fmt.Sprintf("(%s,%s)", quoteField(t.Name), quoteField(t.Lang)), nil
}

// quoteField quotes a composite field only if Postgres would misread it bare.
// An empty field stays bare, which Postgres stores as NULL.
func quoteField(s string) string {
	if !strings.ContainsAny(s, `"\(),`) {
		return s
	}
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}

// compositeFields splits the inside of a Postgres composite literal, undoing
// its quoting: "" inside quotes and \x anywhere stand for the second character.
func compositeFields(s string) []string {
	var fields []string
	var field []byte
	quoted := false
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == '\\' && i+1 < len(s), c == '"' && quoted && i+1 < len(s) && s[i+1] == '"':
			i++
			field = append(field, s[i])
		case c == '"':
			quoted = !quoted
		case c == ',' && !quoted:
			fields, field = append(fields, string(field)), field[:0]
		default:
			field = append(field, c)
		}
	}
	return append(fields, string(field))
}
