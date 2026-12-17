package hub

import (
	"encoding/json"
	"math"
	"testing"
)

func TestNumericID(t *testing.T) {
	for _, value := range []any{float64(42), json.Number("42"), 42, int64(42), uint64(42), "42"} {
		if got, ok := numericID(value); !ok || got != 42 {
			t.Errorf("numericID(%T(%v)) = %d, %t, want 42, true", value, value, got, ok)
		}
	}

	for _, value := range []any{float64(-1), float64(1.5), float64(1 << 53), math.NaN(), math.Inf(1), -1, int64(-1), json.Number("-1"), "-1"} {
		if got, ok := numericID(value); ok || got != 0 {
			t.Errorf("numericID(%T(%v)) = %d, %t, want 0, false", value, value, got, ok)
		}
	}

	if got, ok := numericID(json.Number("18446744073709551615")); !ok || got != math.MaxUint64 {
		t.Errorf("numericID(max uint64) = %d, %t", got, ok)
	}
}
