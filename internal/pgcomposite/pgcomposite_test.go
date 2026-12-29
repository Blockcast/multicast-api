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
