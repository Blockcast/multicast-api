//go:build !wasm || persist

package models

import (
	"database/sql/driver"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func written(t *testing.T, v driver.Valuer) string {
	t.Helper()
	s, err := v.Value()
	require.NoError(t, err)
	return s.(string)
}

// Each stored literal is what Postgres 15.10 returned (as text) for the value
// Value wrote, so Scan is checked against Postgres's own quoting as well.
func TestComponentDatabaseRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		v, dash, hls, pml string
	}{
		{"plain", `(plain,0,plain,plain)`, `(plain,plain)`, `(plain,plain,plain)`},
		{"a, b", `("a, b",0,"a,b","a, b")`, `("a, b","a, b")`, `("a, b","a, b","a, b")`},
		{"a (b)", `("a (b)",0,"a(b)","a (b)")`, `("a (b)","a (b)")`, `("a (b)","a (b)","a (b)")`},
		{`a "q" b`, `("a ""q"" b",0,"a""q""b","a ""q"" b")`, `("a ""q"" b","a ""q"" b")`, `("a ""q"" b","a ""q"" b","a ""q"" b")`},
		{`a\b`, `("a\\b",0,"a\\b","a\\b")`, `("a\\b","a\\b")`, `("a\\b","a\\b","a\\b")`},
		{`a\",)b`, `("a\\"",)b",0,"a\\"",)b","a\\"",)b")`, `("a\\"",)b","a\\"",)b")`, `("a\\"",)b","a\\"",)b","a\\"",)b")`},
		{" pad ", `(" pad ",0,pad," pad ")`, `(" pad "," pad ")`, `(" pad "," pad "," pad ")`},
		{"", `(,0,,)`, `(,)`, `(,,)`},
	} {
		// RepresentationIdentifier is a no-whitespace type, so it holds v without spaces.
		dash := DASHComponentIdentifierType{tc.v, 0, StringNoWhitespaceType(strings.ReplaceAll(tc.v, " ", "")), tc.v}
		hls := HLSComponentIdentifierType{tc.v, tc.v}
		pml := PresentationManifestLocator{tc.v, tc.v, MimeType(tc.v)}
		for _, src := range []string{written(t, dash), tc.dash} {
			var got DASHComponentIdentifierType
			require.NoError(t, got.Scan(src), src)
			assert.Equal(t, dash, got, src)
		}
		for _, src := range []string{written(t, hls), tc.hls} {
			var got HLSComponentIdentifierType
			require.NoError(t, got.Scan(src), src)
			assert.Equal(t, hls, got, src)
		}
		for _, src := range []string{written(t, pml), tc.pml} {
			var got PresentationManifestLocator
			require.NoError(t, got.Scan(src), src)
			assert.Equal(t, pml, got, src)
		}
	}
	var dash DASHComponentIdentifierType
	assert.Error(t, dash.Scan("(a,1,b)"))
	var hls HLSComponentIdentifierType
	assert.Error(t, hls.Scan("(a)"))
}

func TestScanRejectsMalformedComposite(t *testing.T) {
	for _, in := range []string{"", "(", "xa,b,cy"} {
		assert.NotPanics(t, func() {
			assert.Error(t, (&PresentationManifestLocator{}).Scan(in), in)
			assert.Error(t, (&DASHComponentIdentifierType{}).Scan(in), in)
			assert.Error(t, (&HLSComponentIdentifierType{}).Scan(in), in)
		})
	}
}
