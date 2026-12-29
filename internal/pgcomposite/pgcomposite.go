// Package pgcomposite writes and reads fields of a Postgres composite literal.
package pgcomposite

import "strings"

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
