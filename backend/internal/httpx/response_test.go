package httpx

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestLimitAndOffset(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want int
	}{
		{"empty uses fallback", "", 50},
		{"valid", "25", 25},
		{"above max clamps", "999", 200},
		{"zero uses fallback", "0", 50},
		{"negative uses fallback", "-1", 50},
		{"garbage uses fallback", "abc", 50},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Limit(tc.raw, 50, 200); got != tc.want {
				t.Fatalf("Limit(%q) = %d, want %d", tc.raw, got, tc.want)
			}
		})
	}
	for raw, want := range map[string]int{"": 0, "0": 0, "12": 12, "-3": 0, "x": 0} {
		if got := Offset(raw); got != want {
			t.Errorf("Offset(%q) = %d, want %d", raw, got, want)
		}
	}
}

func TestErrorEnvelope(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	Error(ctx, http.StatusConflict, "conflict", "already exists")

	if recorder.Code != http.StatusConflict {
		t.Fatalf("status = %d", recorder.Code)
	}
	var body ErrorBody
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Error.Code != "conflict" || body.Error.Message != "already exists" {
		t.Fatalf("body = %+v", body)
	}
}

func TestValidationErrorEnvelope(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ValidationError(ctx, map[string]string{"name": "too long"})

	if recorder.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d", recorder.Code)
	}
	var body ErrorBody
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Error.Code != "validation_error" || body.Error.Fields["name"] != "too long" {
		t.Fatalf("body = %+v", body)
	}
}

func TestErrorWithDetails(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ErrorWithDetails(ctx, http.StatusConflict, "active", "blocked", map[string]any{"count": 2})

	var body ErrorBody
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	details, ok := body.Error.Details.(map[string]any)
	if !ok || details["count"] != float64(2) {
		t.Fatalf("details = %#v", body.Error.Details)
	}
}

func TestFieldErrorsIsWritable(t *testing.T) {
	fields := FieldErrors()
	fields["sex"] = "required"
	if fields["sex"] != "required" {
		t.Fatal("FieldErrors did not return a usable map")
	}
}
