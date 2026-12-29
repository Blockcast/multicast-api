package pgcomposite

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestQuoteFieldsRoundTrip(t *testing.T) {
	in := []string{"plain", "a, b", "a (b)", `a "q"`, `a\b`, `a\",)b`, " pad ", "", "x\ny"}
	lit := ""
	for i, s := range in {
		if i > 0 {
			lit += ","
		}
		lit += Quote(s)
	}
	assert.Equal(t, in, Fields(lit))
}

func TestInnerRejectsNonComposite(t *testing.T) {
	for _, s := range []string{"", "(", ")", "xa,b,cy", "(a,b"} {
		_, err := Inner(s)
		assert.Error(t, err, s)
	}
	got, err := Inner("(a,b)")
	assert.NoError(t, err)
	assert.Equal(t, "a,b", got)
}
