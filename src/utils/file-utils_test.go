package utils

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadStringFromUTF16Binary(t *testing.T) {
	content := append([]byte{0xFF, 0xFE}, encodeUTF16LE([]byte("junk<start>hello<end>tail"))...)
	path := filepath.Join(t.TempDir(), "bin")
	if err := os.WriteFile(path, content, 0600); err != nil {
		t.Fatal(err)
	}

	got, start, end, err := ReadStringFromUTF16Binary(path, []byte("<start>"), []byte("<end>"))
	if err != nil {
		t.Fatal(err)
	}
	if got != "<start>hello<end>" {
		t.Errorf("string = %q", got)
	}
	if s, _ := decodeUTF16LE(content[start:end]); string(s) != got {
		t.Errorf("content[%d:%d] = %q, want %q", start, end, s, got)
	}
}
