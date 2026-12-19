package httputil

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDecode(t *testing.T) {
	type request struct {
		Title string `json:"title"`
	}

	tests := []struct {
		name      string
		body      string
		wantOK    bool
		wantTitle string
	}{
		{"корректное тело", `{"title":"My mix"}`, true, "My mix"},
		{"пустое тело", ``, false, ""},
		{"битый JSON", `{"title":`, false, ""},
		{"не объект", `"hello"`, false, ""},
		{"неизвестное поле", `{"titel":"My mix"}`, false, ""},
		{"тело больше предела", `{"padding":"` + strings.Repeat("x", maxBodySize+1) + `"}`, false, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			var req request

			if ok := Decode(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body)), &req); ok != tt.wantOK {
				t.Fatalf("Decode() ok = %v, want %v", ok, tt.wantOK)
			}
			if req.Title != tt.wantTitle {
				t.Errorf("title = %q, want %q", req.Title, tt.wantTitle)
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
	JSON(rec, http.StatusCreated, map[string]string{"id": "abc"})
	if rec.Code != http.StatusCreated || strings.TrimSpace(rec.Body.String()) != `{"id":"abc"}` {
		t.Errorf("JSON() = %d %q", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}

	rec = httptest.NewRecorder()
	Error(rec, http.StatusPaymentRequired, "version_frozen")
	if rec.Code != http.StatusPaymentRequired || strings.TrimSpace(rec.Body.String()) != `{"error":"version_frozen"}` {
		t.Errorf("Error() = %d %q", rec.Code, rec.Body.String())
	}
}

func TestTooManyRequests(t *testing.T) {
	for _, tt := range []struct {
		retryAfter time.Duration
		want       string
	}{
		{0, "1"},
		{-time.Second, "1"},
		{time.Second, "1"},
		{1500 * time.Millisecond, "2"},
		{59*time.Second + 100*time.Millisecond, "60"},
	} {
		rec := httptest.NewRecorder()
		TooManyRequests(rec, tt.retryAfter)
		if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") != tt.want {
			t.Errorf("TooManyRequests(%v) = %d Retry-After %q, want 429 Retry-After %q", tt.retryAfter, rec.Code, rec.Header().Get("Retry-After"), tt.want)
		}
	}
}

func TestUUIDParam(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /rooms/{room_id}", func(w http.ResponseWriter, r *http.Request) {
		id, ok := UUIDParam(w, r, "room_id")
		if !ok {
			return
		}
		w.Write([]byte(id))
	})

	valid := "0196f3a2-7c1b-7cc1-9a6e-0f2f5f6a1b2c"
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/rooms/"+valid, nil))
	if rec.Code != http.StatusOK || rec.Body.String() != valid {
		t.Errorf("GET /rooms/<uuid> = %d %q, want 200 with the id", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/rooms/not-a-uuid", nil))
	if rec.Code != http.StatusBadRequest || strings.TrimSpace(rec.Body.String()) != `{"error":"invalid_room_id"}` {
		t.Errorf("GET /rooms/not-a-uuid = %d %q, want 400 invalid_room_id", rec.Code, rec.Body.String())
	}
}
