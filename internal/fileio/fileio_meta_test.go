package fileio

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/alexb/cmdit/internal/buffer"
)

func TestCRLFAndAtomicSave(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "win.txt")
	if err := os.WriteFile(path, []byte("one\r\ntwo\r\nthree"), 0644); err != nil {
		t.Fatal(err)
	}

	b, meta, err := LoadWithMeta(path)
	if err != nil {
		t.Fatal(err)
	}
	if meta.LineEnding != LineEndingCRLF {
		t.Fatalf("expected CRLF, got %s", meta.LineEnding)
	}
	if got := b.String(); got != "one\ntwo\nthree" {
		t.Fatalf("expected LF-normalized buffer, got %q", got)
	}

	b.InsertString("!")
	if err := SaveWithOptions(path, b, meta.LineEnding, false); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	if string(raw) != "one\r\ntwo\r\nthree!" {
		t.Fatalf("expected CRLF preserved on save, got %q", string(raw))
	}
}

func TestRenameOverExisting(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "a.txt")
	dst := filepath.Join(dir, "b.txt")
	_ = os.WriteFile(src, []byte("new"), 0644)
	_ = os.WriteFile(dst, []byte("old"), 0644)

	if err := Rename(src, dst); err != nil {
		t.Fatalf("Rename: %v", err)
	}
	got, _ := os.ReadFile(dst)
	if string(got) != "new" {
		t.Fatalf("expected 'new', got %q", string(got))
	}
}

func TestBOMAndBinaryDetection(t *testing.T) {
	dir := t.TempDir()
	bomPath := filepath.Join(dir, "bom.txt")
	_ = os.WriteFile(bomPath, []byte{0xEF, 0xBB, 0xBF, 'h', 'i'}, 0644)
	b, meta, err := LoadWithMeta(bomPath)
	if err != nil {
		t.Fatal(err)
	}
	if !meta.HasBOM || b.String() != "hi" {
		t.Fatalf("expected BOM stripped, got hasBOM=%v text=%q", meta.HasBOM, b.String())
	}

	binPath := filepath.Join(dir, "bin.dat")
	_ = os.WriteFile(binPath, []byte{0x01, 0x00, 0x02}, 0644)
	_, binMeta, err := LoadWithMeta(binPath)
	if err != nil {
		t.Fatal(err)
	}
	if !binMeta.IsBinary {
		t.Fatal("expected binary detection")
	}

	// Ensure Save preserves empty buffer cleanly
	if err := Save(filepath.Join(dir, "empty.txt"), buffer.NewBuffer()); err != nil {
		t.Fatal(err)
	}
}
