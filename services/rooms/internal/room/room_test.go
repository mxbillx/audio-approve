package room

import (
	"strings"
	"testing"

	"github.com/mxbillx/audio-approve/services/rooms/internal/subscription"
)

func TestNormalizeTitle(t *testing.T) {
	if _, err := NormalizeTitle(strings.Repeat("я", MaxTitleLen)); err != nil {
		t.Errorf("NormalizeTitle(%d chars) error: %v, want none", MaxTitleLen, err)
	}

	for _, raw := range []string{
		"", "   ", // пусто
		strings.Repeat("a", MaxTitleLen+1), // длиннее VARCHAR(255)
		strings.Repeat("я", MaxTitleLen+1), // лимит — в символах, не в байтах
		"Mix\r\nSetCookie: admin=true",     // управляющие символы
		"Tab\tname",
	} {
		if _, err := NormalizeTitle(raw); err == nil {
			t.Errorf("NormalizeTitle(%q) error = nil, want error", raw)
		}
	}

	got, err := NormalizeTitle("  My mix \n")
	if err != nil || got != "My mix" {
		t.Errorf("NormalizeTitle() = %q, %v; want %q, nil", got, err, "My mix")
	}
}

func TestValidPassword(t *testing.T) {
	for _, tt := range []struct {
		password string
		want     bool
	}{
		{"", false},
		{"123", false},
		{"1234", true},
		{strings.Repeat("a", 72), true},
		{strings.Repeat("a", 73), false},
		{strings.Repeat("я", 25), true},  // 50 байт
		{strings.Repeat("я", 37), false}, // 74 байта: bcrypt смотрит только на первые 72
	} {
		if got := ValidPassword(tt.password); got != tt.want {
			t.Errorf("ValidPassword(%q) = %v, want %v", tt.password, got, tt.want)
		}
	}
}

func TestHashAndCheckPassword(t *testing.T) {
	hash, err := HashPassword("hunter2")
	if err != nil {
		t.Fatalf("HashPassword() error: %v", err)
	}
	if !CheckPassword(hash, "hunter2") {
		t.Errorf("CheckPassword(): верный пароль не принят")
	}
	if CheckPassword(hash, "hunter3") {
		t.Errorf("CheckPassword(): неверный пароль принят")
	}

	// Метка доступа — отпечаток хеша: тот же пароль, другой хеш (другая соль) —
	// другая метка. Поэтому после смены пароля старые гостевые токены
	// перестают действовать.
	rehash, err := HashPassword("hunter2")
	if err != nil {
		t.Fatalf("HashPassword() error: %v", err)
	}
	tag, other := accessTag(hash), accessTag(rehash)
	if len(tag) != 8 || tag == other {
		t.Errorf("accessTag() = %q and %q, want two different 8-char tags", tag, other)
	}
}

func TestSlots(t *testing.T) {
	for pos := 1; pos <= maxSlots; pos++ {
		label := SlotLabel(pos)
		if len(label) != 1 || SlotPosition(label) != pos {
			t.Errorf("SlotLabel(%d) = %q, SlotPosition(%q) = %d", pos, label, label, SlotPosition(label))
		}
	}
	if SlotLabel(1) != "A" || SlotLabel(2) != "B" || SlotLabel(26) != "Z" {
		t.Errorf("SlotLabel(1,2,26) = %q %q %q, want A B Z", SlotLabel(1), SlotLabel(2), SlotLabel(26))
	}
	for _, label := range []string{"", "AA", "a", "1", "~abcdef0", "А", "АБ"} { // «А» — кириллица
		if got := SlotPosition(label); got != 0 {
			t.Errorf("SlotPosition(%q) = %d, want 0", label, got)
		}
	}
}

func TestVersionLimit(t *testing.T) {
	for _, tt := range []struct {
		max  int
		want int
	}{
		{2, 2}, {10, 10}, {0, maxSlots}, {-1, maxSlots}, {99, maxSlots},
	} {
		sub := subscription.Subscription{MaxVersions: tt.max}
		if got := versionLimit(sub); got != tt.want {
			t.Errorf("versionLimit(max %d) = %d, want %d", tt.max, got, tt.want)
		}
	}
}

func TestFileExt(t *testing.T) {
	for _, tt := range []struct {
		name string
		want string
		ok   bool
	}{
		{"mix.wav", ".wav", true},
		{"Mix.FLAC", ".flac", true},
		{"/path/to/song.mp3", ".mp3", true},
		{"  mix.m4a  ", ".m4a", true},
		{".wav", ".wav", true},
		{"mix.tar.gz", ".gz", true},
		{"mix.a2345678", ".a2345678", true},
		{"mix", "", false},
		{"mix.", "", false},
		{"mix.t", ".t", true}, // однобуквенное расширение — тоже расширение
		{"mix.w av", "", false},
		{"mix.расширение", "", false},
		{"mix.a23456789", "", false}, // 9 символов после точки
	} {
		got, ok := fileExt(tt.name)
		if got != tt.want || ok != tt.ok {
			t.Errorf("fileExt(%q) = %q, %v; want %q, %v", tt.name, got, ok, tt.want, tt.ok)
		}
	}
}

func TestDownloadName(t *testing.T) {
	v := Version{DisplayName: "Мой микс", S3OriginalKey: "audio-original/0196f3a2-1111-7000-8000-000000000001.WAV"}
	if got := downloadName(v); got != "Мой микс.WAV" {
		t.Errorf("downloadName() = %q, want %q", got, "Мой микс.WAV")
	}
}

func TestFileName(t *testing.T) {
	for _, tt := range []struct {
		name string
		ok   bool
	}{
		{"init.mp4", true},
		{"seg_000.m4s", true},
		{"index.m3u8", true},
		{"", false},
		{".", false},
		{"..", false},
		{"../secret", false},
		{"a/b", false},
		{".hidden", false},
		{"a b", false},
		{"a%2Fb", false},
	} {
		if got := fileName.MatchString(tt.name); got != tt.ok {
			t.Errorf("fileName.MatchString(%q) = %v, want %v", tt.name, got, tt.ok)
		}
	}
}
