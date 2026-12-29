//go:build !wasm || persist

package models

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNameDatabaseRoundTrip(t *testing.T) {
	// stored is what Postgres 15 returned for the value Value wrote.
	for _, tc := range []struct {
		name   Name
		stored string
	}{
		{Name{"News", "en"}, `(News,en)`},
		{Name{"News, late", "en"}, `("News, late",en)`},
		{Name{"News (HD)", "en"}, `("News (HD)",en)`},
		{Name{`The "News"`, "en"}, `("The ""News""",en)`},
		{Name{`News\x`, "en"}, `("News\\x",en)`},
		{Name{`a\",)b`, `e,n`}, `("a\\"",)b","e,n")`},
		{Name{" padded ", "en"}, `(" padded ",en)`},
		{Name{"Actualités", ""}, `(Actualités,)`},
		{Name{"", "en"}, `(,en)`},
	} {
		written, err := tc.name.Value()
		require.NoError(t, err)
		for _, src := range []interface{}{written, []byte(tc.stored)} {
			var got Name
			require.NoError(t, got.Scan(src), "%s", src)
			assert.Equal(t, tc.name, got, "%s", src)
		}
	}
	for _, src := range []interface{}{"", "()", "(News)", "(a,b,c)", 1} {
		var got Name
		assert.Error(t, got.Scan(src), "%v", src)
	}
}

func TestNameJSONMustBeAPair(t *testing.T) {
	var names []Name
	require.NoError(t, json.Unmarshal([]byte(`[["News","en"]]`), &names))
	assert.Equal(t, []Name{{"News", "en"}}, names)
	for _, in := range []string{`[["News"]]`, `[["News","en","x"]]`, `[[]]`, `[null]`} {
		assert.ErrorContains(t, json.Unmarshal([]byte(in), &names), "[name, language] pair", in)
	}
}

func TestNameJSONRoundTripNotAddressable(t *testing.T) {
	// A map value is not addressable, so a pointer-receiver MarshalJSON would encode it as an object.
	in := map[string]Name{"n": {"News", "en"}}
	b, err := json.Marshal(in)
	require.NoError(t, err)
	assert.JSONEq(t, `{"n":["News","en"]}`, string(b))
	var out map[string]Name
	require.NoError(t, json.Unmarshal(b, &out))
	assert.Equal(t, in, out)
}
