package android

import (
	"bytes"
	"testing"
)

func TestTextModeWriterDropsTheCarriageReturnBeforeEachLineFeed(t *testing.T) {
	var out bytes.Buffer
	w := &textModeWriter{w: &out}
	// adb wrote "a\r\nb\nc\r" as text, in chunks that split a pair.
	for _, chunk := range []string{"a\r\r", "\nb\r", "\nc\r"} {
		if _, err := w.Write([]byte(chunk)); err != nil {
			t.Fatal(err)
		}
	}
	w.flush()
	if got, want := out.String(), "a\r\nb\nc\r"; got != want {
		t.Errorf("wrote %q, want %q", got, want)
	}
}
