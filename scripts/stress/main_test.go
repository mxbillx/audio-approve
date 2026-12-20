package main

import (
	"bytes"
	"encoding/binary"
	"testing"
	"time"
)

// toneWAV — fallback без ffmpeg: проверяем, что wav валиден и не пустой —
// пустой файл transcoder отвергнет (empty_file), и загрузка зря «сломается».
func TestToneWAV(t *testing.T) {
	data := toneWAV(5 * time.Second)
	const rate = 22050
	if len(data) != 44+2*rate*5 {
		t.Fatalf("len = %d, want %d", len(data), 44+2*rate*5)
	}
	if !bytes.Equal(data[0:4], []byte("RIFF")) || !bytes.Equal(data[8:12], []byte("WAVE")) ||
		!bytes.Equal(data[36:40], []byte("data")) {
		t.Fatalf("headers = %q %q %q, want RIFF WAVE data", data[0:4], data[8:12], data[36:40])
	}
	// Не тишина: хоть один сэмпл заметно отклоняется от нуля.
	var sample int16
	for i := 0; i < 100; i++ {
		if v := int16(binary.LittleEndian.Uint16(data[44+2*i:])); v > sample {
			sample = v
		}
	}
	if sample < 1000 {
		t.Fatalf("peak sample = %d, want an audible tone", sample)
	}
}
