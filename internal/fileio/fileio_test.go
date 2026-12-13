package fileio

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/alexlivre/cmdit/internal/buffer"
)

func TestLoadDocumentRoundtripLF(t *testing.T) {
	path := writeTemp(t, "a.txt", []byte("hello\nworld\n"))
	doc, err := LoadDocument(path)
	if err != nil {
		t.Fatalf("LoadDocument: %v", err)
	}
	if doc.Buffer.String() != "hello\nworld\n" {
		t.Fatalf("buffer = %q", doc.Buffer.String())
	}
	if doc.Meta.EOL != LF || doc.Meta.BOM {
		t.Fatalf("unexpected meta: %+v", doc.Meta)
	}
	if _, err := SaveDocument(path, doc.Buffer, doc.Meta, SaveOptions{}); err != nil {
		t.Fatalf("SaveDocument: %v", err)
	}
	assertBytes(t, path, []byte("hello\nworld\n"))
}

func TestLoadDocumentRoundtripCRLF(t *testing.T) {
	original := []byte("hello\r\nworld\r\n")
	path := writeTemp(t, "crlf.txt", original)
	doc, err := LoadDocument(path)
	if err != nil {
		t.Fatalf("LoadDocument: %v", err)
	}
	if doc.Buffer.String() != "hello\nworld\n" {
		t.Fatalf("buffer = %q", doc.Buffer.String())
	}
	if doc.Meta.EOL != CRLF {
		t.Fatalf("EOL = %q, want CRLF", doc.Meta.EOL)
	}
	if _, err := SaveDocument(path, doc.Buffer, doc.Meta, SaveOptions{}); err != nil {
		t.Fatalf("SaveDocument: %v", err)
	}
	assertBytes(t, path, original)
}

func TestLoadDocumentRoundtripBOM(t *testing.T) {
	original := []byte{0xEF, 0xBB, 0xBF, 'o', 'l', 'a', '\n'}
	path := writeTemp(t, "bom.txt", original)
	doc, err := LoadDocument(path)
	if err != nil {
		t.Fatalf("LoadDocument: %v", err)
	}
	if !doc.Meta.BOM {
		t.Fatal("BOM not detected")
	}
	if doc.Buffer.String() != "ola\n" {
		t.Fatalf("buffer = %q", doc.Buffer.String())
	}
	if _, err := SaveDocument(path, doc.Buffer, doc.Meta, SaveOptions{}); err != nil {
		t.Fatalf("SaveDocument: %v", err)
	}
	assertBytes(t, path, original)
}

func TestSaveDocumentPreservesMissingFinalNewline(t *testing.T) {
	path := writeTemp(t, "nonl.txt", []byte("hello"))
	doc, err := LoadDocument(path)
	if err != nil {
		t.Fatalf("LoadDocument: %v", err)
	}
	if _, err := SaveDocument(path, doc.Buffer, doc.Meta, SaveOptions{}); err != nil {
		t.Fatalf("SaveDocument: %v", err)
	}
	assertBytes(t, path, []byte("hello"))
}

func TestLoadDocumentNormalizesMixedEOL(t *testing.T) {
	path := writeTemp(t, "mixed.txt", []byte("a\r\nb\nc\rd"))
	doc, err := LoadDocument(path)
	if err != nil {
		t.Fatalf("LoadDocument: %v", err)
	}
	if got := doc.Buffer.String(); got != "a\nb\nc\nd" {
		t.Fatalf("buffer = %q", got)
	}
}

func TestLoadDocumentRejectsBinary(t *testing.T) {
	path := writeTemp(t, "bin.dat", []byte("abc\x00def"))
	if _, err := LoadDocument(path); !errors.Is(err, ErrBinary) {
		t.Fatalf("err = %v, want ErrBinary", err)
	}
}

func TestLoadDocumentRejectsInvalidUTF8(t *testing.T) {
	path := writeTemp(t, "invalid.txt", []byte{0xff, 0xfe, 'a'})
	if _, err := LoadDocument(path); !errors.Is(err, ErrBinary) {
		t.Fatalf("err = %v, want ErrBinary", err)
	}
}

func TestLoadDocumentMissingFile(t *testing.T) {
	if _, err := LoadDocument(filepath.Join(testTempDir(t), "nope.txt")); err == nil {
		t.Fatal("expected error")
	}
}

func TestSaveDocumentNewFileMode(t *testing.T) {
	dir := testTempDir(t)
	path := filepath.Join(dir, "new.txt")
	meta, err := SaveDocument(path, buffer.NewBufferFromString("x"), Meta{EOL: LF}, SaveOptions{})
	if err != nil {
		t.Fatalf("SaveDocument: %v", err)
	}
	if meta.Size == 0 {
		t.Fatal("meta.Size should be set after save")
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0644 {
			t.Fatalf("mode = %o, want 0644", info.Mode().Perm())
		}
	}
}

func TestSaveDocumentPreservesMode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("posix permissions")
	}
	path := writeTemp(t, "mode.txt", []byte("x"))
	if err := os.Chmod(path, 0600); err != nil {
		t.Fatal(err)
	}
	doc, err := LoadDocument(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := SaveDocument(path, doc.Buffer, doc.Meta, SaveOptions{}); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("mode = %o, want 0600", info.Mode().Perm())
	}
}

func TestSaveDocumentDetectsExternalChange(t *testing.T) {
	path := writeTemp(t, "external.txt", []byte("original"))
	doc, err := LoadDocument(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("changed elsewhere"), 0644); err != nil {
		t.Fatal(err)
	}
	changed := doc.Meta.ModTime.Add(2 * time.Second)
	if err := os.Chtimes(path, changed, changed); err != nil {
		t.Fatal(err)
	}

	if _, err := SaveDocument(path, buffer.NewBufferFromString("mine"), doc.Meta, SaveOptions{}); !errors.Is(err, ErrFileChangedExternally) {
		t.Fatalf("err = %v, want ErrFileChangedExternally", err)
	}
	assertBytes(t, path, []byte("changed elsewhere"))

	if _, err := SaveDocument(path, buffer.NewBufferFromString("mine"), doc.Meta, SaveOptions{OverwriteExternal: true}); err != nil {
		t.Fatalf("overwrite: %v", err)
	}
	assertBytes(t, path, []byte("mine"))
}

func TestSaveDocumentDetectsDeletedFile(t *testing.T) {
	path := writeTemp(t, "deleted.txt", []byte("original"))
	doc, err := LoadDocument(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if _, err := SaveDocument(path, doc.Buffer, doc.Meta, SaveOptions{}); !errors.Is(err, ErrFileChangedExternally) {
		t.Fatalf("err = %v, want ErrFileChangedExternally", err)
	}
}

func TestSaveAsExistingFileRequiresOverwrite(t *testing.T) {
	dir := testTempDir(t)
	path := filepath.Join(dir, "exists.txt")
	if err := os.WriteFile(path, []byte("old"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := SaveDocument(path, buffer.NewBufferFromString("new"), Meta{EOL: LF}, SaveOptions{}); !errors.Is(err, ErrFileChangedExternally) {
		t.Fatalf("err = %v, want ErrFileChangedExternally", err)
	}
	assertBytes(t, path, []byte("old"))
	if _, err := SaveDocument(path, buffer.NewBufferFromString("new"), Meta{EOL: LF}, SaveOptions{OverwriteExternal: true}); err != nil {
		t.Fatalf("overwrite: %v", err)
	}
	assertBytes(t, path, []byte("new"))
}

func TestSaveDocumentReadOnlyDirectory(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("windows directory permissions are not enforced this way")
	}
	dir := testTempDir(t)
	path := filepath.Join(dir, "file.txt")
	if err := os.WriteFile(path, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	doc, err := LoadDocument(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0755) })
	if _, err := SaveDocument(path, buffer.NewBufferFromString("y"), doc.Meta, SaveOptions{OverwriteExternal: true}); err == nil {
		t.Fatal("expected write error")
	}
	assertBytes(t, path, []byte("x"))
}

func TestSaveAndLoadCompatWrappers(t *testing.T) {
	path := writeTemp(t, "compat.txt", []byte("hello\n"))
	buf, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if buf.String() != "hello\n" {
		t.Fatalf("buffer = %q", buf.String())
	}
	if err := Save(path, buffer.NewBufferFromString("bye\n")); err != nil {
		t.Fatal(err)
	}
	assertBytes(t, path, []byte("bye\n"))
}

func TestRenameSuccess(t *testing.T) {
	dir := testTempDir(t)
	oldPath := filepath.Join(dir, "old.txt")
	newPath := filepath.Join(dir, "new.txt")
	if err := os.WriteFile(oldPath, []byte("hello\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := Rename(oldPath, newPath); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(oldPath); err == nil {
		t.Fatal("old file still exists")
	}
	assertBytes(t, newPath, []byte("hello\n"))
}

func TestRenameSourceNotFound(t *testing.T) {
	if err := Rename(filepath.Join(testTempDir(t), "none"), filepath.Join(testTempDir(t), "new")); err == nil {
		t.Fatal("expected error")
	}
}

func TestRenameEmptyName(t *testing.T) {
	path := writeTemp(t, "old.txt", []byte("x"))
	if err := Rename(path, ""); err == nil {
		t.Fatal("expected error")
	}
}

func writeTemp(t *testing.T, name string, data []byte) string {
	t.Helper()
	path := filepath.Join(testTempDir(t), name)
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

func assertBytes(t *testing.T, path string, want []byte) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("%s bytes = %q, want %q", filepath.Base(path), got, want)
	}
}
