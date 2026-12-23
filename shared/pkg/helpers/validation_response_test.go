package helpers

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestValidationResponsesSetNoIndexRobotsTag(t *testing.T) {
	rec1 := httptest.NewRecorder()
	WriteValidationErrorResponseFromMap(rec1, map[string]string{"slug": "invalid"}, "en")
	if got := rec1.Header().Get("X-Robots-Tag"); got != "noindex, nofollow" {
		t.Fatalf("map response X-Robots-Tag = %q, want noindex, nofollow", got)
	}
	if rec1.Code != http.StatusUnprocessableEntity {
		t.Fatalf("map response status = %d, want 422", rec1.Code)
	}

	rec2 := httptest.NewRecorder()
	WriteValidationErrorResponseFromString(rec2, "bad input", "en")
	if got := rec2.Header().Get("X-Robots-Tag"); got != "noindex, nofollow" {
		t.Fatalf("string response X-Robots-Tag = %q, want noindex, nofollow", got)
	}
}
