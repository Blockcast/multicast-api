// Package pgcomposite writes and reads fields of a Postgres composite literal.
package pgcomposite

import (
	"fmt"
	"strings"
)

// Quote quotes a field only if Postgres would misread it bare.
// An empty field stays bare, which Postgres stores as NULL.
func Quote(s string) string {
	if !strings.ContainsAny(s, `"\(), `+"\t\n\r") {
		return s
	}
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}

// Fields splits the inside of a Postgres composite literal, undoing
// its quoting: "" inside quotes and \x anywhere stand for the second character.
func Fields(s string) []string {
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

// Inner returns the text between the parentheses of a composite literal.
func Inner(s string) (string, error) {
	if len(s) < 2 || s[0] != '(' || s[len(s)-1] != ')' {
		return "", fmt.Errorf("not a parenthesised composite literal: %q", s)
	}
	return s[1 : len(s)-1], nil
}
