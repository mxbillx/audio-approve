package login

import (
	"strings"
	"testing"
)

func TestNewCode(t *testing.T) {
	seen := map[string]bool{}
	for range 1000 {
		code, err := newCode()
		if err != nil {
			t.Fatalf("newCode() error: %v", err)
		}
		if !validCode(code) {
			t.Fatalf("newCode() = %q, want 6 digits", code)
		}
		seen[code] = true
	}
	// Тысяча кодов из миллиона: совпадения неизбежны, но разными должны быть почти все.
	if len(seen) < 990 {
		t.Errorf("1000 codes produced only %d distinct values: generator is biased", len(seen))
	}
}

func TestValidCode(t *testing.T) {
	tests := []struct {
		name string
		code string
		want bool
	}{
		{"шесть цифр", "012345", true},
		{"ведущие нули", "000000", true},
		{"пять цифр", "12345", false},
		{"семь цифр", "1234567", false},
		{"буквы", "12345a", false},
		{"пробел по краям", " 123456", false},
		{"пустой", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validCode(tt.code); got != tt.want {
				t.Errorf("validCode(%q) = %v, want %v", tt.code, got, tt.want)
			}
		})
	}
}

func TestCodeMessage(t *testing.T) {
	m := codeMessage("user@example.com", "123456")
	if m.To != "user@example.com" {
		t.Errorf("To = %q", m.To)
	}
	for _, want := range []string{"123456", "5 минут"} {
		if !strings.Contains(m.Text, want) {
			t.Errorf("text %q does not contain %q", m.Text, want)
		}
	}
}
