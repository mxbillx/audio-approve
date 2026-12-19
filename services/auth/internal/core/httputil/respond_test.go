package httputil

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDecode(t *testing.T) {
	type request struct {
		Email string `json:"email"`
	}

	tests := []struct {
		name      string
		body      string
		wantOK    bool
		wantEmail string
	}{
		{"корректное тело", `{"email":"user@example.com"}`, true, "user@example.com"},
		{"пустое тело", ``, false, ""},
		{"битый JSON", `{"email":`, false, ""},
		{"не объект", `"hello"`, false, ""},
		{"неизвестное поле", `{"emial":"user@example.com"}`, false, ""},
		{"тело больше предела", `{"padding":"` + strings.Repeat("x", maxBodySize+1) + `"}`, false, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			var req request

			if ok := Decode(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body)), &req); ok != tt.wantOK {
				t.Fatalf("Decode() ok = %v, want %v", ok, tt.wantOK)
			}
			if req.Email != tt.wantEmail {
				t.Errorf("email = %q, want %q", req.Email, tt.wantEmail)
			}
			if !tt.wantOK {
				if rec.Code != http.StatusBadRequest || strings.TrimSpace(rec.Body.String()) != `{"error":"invalid_json"}` {
					t.Errorf("response = %d %q, want 400 {\"error\":\"invalid_json\"}", rec.Code, rec.Body.String())
				}
			}
		})
	}
}

func TestJSONAndError(t *testing.T) {
	rec := httptest.NewRecorder()
	JSON(rec, http.StatusCreated, map[string]string{"access_token": "abc"})
	if rec.Code != http.StatusCreated || strings.TrimSpace(rec.Body.String()) != `{"access_token":"abc"}` {
		t.Errorf("JSON() = %d %q", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}

	rec = httptest.NewRecorder()
	Error(rec, http.StatusForbidden, "user_blocked")
	if rec.Code != http.StatusForbidden || strings.TrimSpace(rec.Body.String()) != `{"error":"user_blocked"}` {
		t.Errorf("Error() = %d %q", rec.Code, rec.Body.String())
	}
}
