//go:build !wasm || persist

package models

import (
	"database/sql/driver"
	"fmt"
	"strconv"

	"github.com/blockcast/multicast-api/internal/pgcomposite"
)

// Scan implements the database/sql Scanner interface.
func (t *DASHComponentIdentifierType) Scan(src interface{}) error {
	var in string
	switch src := src.(type) {
	case []byte:
		in = string(src)
	case string:
		in = src
	default:
		return fmt.Errorf("invalid DASHComponentIdentifierType type")
	}
	inner, err := pgcomposite.Inner(in)
	if err != nil {
		return err
	}
	x := pgcomposite.Fields(inner)
	if len(x) != 4 {
		return fmt.Errorf("DASHComponentIdentifierType is not length 4")
	}
	t.PeriodIdentifier = x[0]

	var val int
	if val, err = strconv.Atoi(x[1]); len(x[1]) > 0 && err != nil {
		return err
	}
	t.AdaptationSetIdentifier = uint(val)

	t.RepresentationIdentifier = StringNoWhitespaceType(x[2])
	t.ManifestIdRef = x[3]
	return nil
}

// Value implements the database/sql/driver Valuer interface.
func (t DASHComponentIdentifierType) Value() (driver.Value, error) {
	return fmt.Sprintf("(%s,%d,%s,%s)", pgcomposite.Quote(t.PeriodIdentifier), t.AdaptationSetIdentifier,
		pgcomposite.Quote(string(t.RepresentationIdentifier)), pgcomposite.Quote(t.ManifestIdRef)), nil
}

// Scan implements the database/sql Scanner interface.
func (t *HLSComponentIdentifierType) Scan(src interface{}) error {
	var in string
	switch src := src.(type) {
	case []byte:
		in = string(src)
	case string:
		in = src
	default:
		return fmt.Errorf("invalid HLSComponentIdentifierType type")
	}
	inner, err := pgcomposite.Inner(in)
	if err != nil {
		return err
	}
	x := pgcomposite.Fields(inner)
	if len(x) != 2 {
		return fmt.Errorf("HLSComponentIdentifierType is not length 2")
	}
	t.MediaPlaylistLocator = x[0]
	t.ManifestIdRef = x[1]

	return nil
}

// Value implements the database/sql/driver Valuer interface.
func (t HLSComponentIdentifierType) Value() (driver.Value, error) {
	return fmt.Sprintf("(%s,%s)",
		pgcomposite.Quote(t.MediaPlaylistLocator), pgcomposite.Quote(t.ManifestIdRef)), nil
}
