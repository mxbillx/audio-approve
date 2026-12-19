package user

import (
	"strings"
	"testing"
)

func TestNormalizeEmail(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    string
		wantErr bool
	}{
		{"обрезает пробелы и нижний регистр", "  User@Example.COM ", "user@example.com", false},
		{"кириллический домен", "УрА@ПрИмЕР.рф", "ура@пример.рф", false},
		{"плюс-адрес", "user+tag@example.com", "user+tag@example.com", false},
		{"без домена", "user", "", true},
		{"без пользователя", "@example.com", "", true},
		{"с именем отправителя", "Bob <bob@example.com>", "", true},
		{"список адресов", "a@example.com, b@example.com", "", true},
		{"пробел внутри", "user name@example.com", "", true},
		{"пустой", "   ", "", true},
		{"длиннее предела", strings.Repeat("a", MaxEmailLen+1-len("@example.com")) + "@example.com", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NormalizeEmail(tt.raw)
			if (err != nil) != tt.wantErr {
				t.Fatalf("NormalizeEmail(%q) error = %v, wantErr %v", tt.raw, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("NormalizeEmail(%q) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}
