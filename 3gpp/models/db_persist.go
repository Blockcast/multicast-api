//go:build !wasm || persist

package models

import (
	"database/sql/driver"
	"fmt"

	"github.com/blockcast/multicast-api/internal/pgcomposite"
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
	inner, err := pgcomposite.Inner(in)
	if err != nil {
		return err
	}
	x := pgcomposite.Fields(inner)
	if len(x) != 2 {
		return fmt.Errorf("name is not length 2")
	}
	t.Name, t.Lang = x[0], x[1]
	return nil
}

// Value implements the database/sql/driver Valuer interface.
func (t Name) Value() (driver.Value, error) {
	return fmt.Sprintf("(%s,%s)", pgcomposite.Quote(t.Name), pgcomposite.Quote(t.Lang)), nil
}
