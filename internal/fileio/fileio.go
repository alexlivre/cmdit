// Package fileio handles loading, atomic saving, line endings, and renaming files.
package fileio

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/alexb/cmdit/internal/buffer"
)

// MaxFileSize is the default maximum file size loaded into memory (50 MiB).
const MaxFileSize = 50 * 1024 * 1024

// ErrFileTooLarge is returned when a file exceeds MaxFileSize.
var ErrFileTooLarge = errors.New("file exceeds maximum supported size (50 MB)")

// LineEnding identifies the line ending convention of a file.
type LineEnding string

const (
	LineEndingLF   LineEnding = "LF"
	LineEndingCRLF LineEnding = "CRLF"
)

// FileMeta captures metadata discovered when loading a file.
type FileMeta struct {
	Path       string
	Size       int64
	LineEnding LineEnding
	IsBinary   bool
	ReadOnly   bool
	HasBOM     bool
}

// DetectLineEnding inspects raw bytes and returns CRLF if CRLF occurrences
// dominate or exist without standalone LFs, otherwise LF.
func DetectLineEnding(data []byte) LineEnding {
	crlf := bytes.Count(data, []byte("\r\n"))
	if crlf == 0 {
		return LineEndingLF
	}
	lf := bytes.Count(data, []byte("\n"))
	if crlf*2 >= lf {
		return LineEndingCRLF
	}
	return LineEndingLF
}

// IsBinary performs a lightweight NUL-byte heuristic on the first 8 KiB.
func IsBinary(data []byte) bool {
	sample := data
	if len(sample) > 8192 {
		sample = sample[:8192]
	}
	return bytes.IndexByte(sample, 0) >= 0
}

// NormalizeLineEndings converts CRLF and lone CR to LF for in-memory editing.
func NormalizeLineEndings(s string) string {
	if !strings.ContainsRune(s, '\r') {
		return s
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	return s
}

// ApplyLineEnding formats LF-normalized text using the target line ending.
func ApplyLineEnding(s string, le LineEnding) string {
	normalized := NormalizeLineEndings(s)
	if le == LineEndingCRLF {
		return strings.ReplaceAll(normalized, "\n", "\r\n")
	}
	return normalized
}

// Load reads a file and returns a LF-normalized buffer with its contents.
func Load(path string) (*buffer.Buffer, error) {
	b, _, err := LoadWithMeta(path)
	return b, err
}

// LoadWithMeta reads a file, enforces MaxFileSize, strips UTF-8 BOM if present,
// detects line endings and binary content, and returns a normalized buffer.
func LoadWithMeta(path string) (*buffer.Buffer, FileMeta, error) {
	meta := FileMeta{
		Path:       path,
		LineEnding: LineEndingLF,
	}

	info, err := os.Stat(path)
	if err != nil {
		return nil, meta, err
	}
	if info.IsDir() {
		return nil, meta, fmt.Errorf("%s is a directory", path)
	}
	meta.Size = info.Size()
	if meta.Size > MaxFileSize {
		return nil, meta, ErrFileTooLarge
	}
	if info.Mode().Perm()&0222 == 0 {
		meta.ReadOnly = true
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, meta, err
	}

	if bytes.HasPrefix(data, []byte{0xEF, 0xBB, 0xBF}) {
		meta.HasBOM = true
		data = data[3:]
	}

	meta.IsBinary = IsBinary(data)
	meta.LineEnding = DetectLineEnding(data)
	text := NormalizeLineEndings(string(data))

	return buffer.NewBufferFromString(text), meta, nil
}

// Save atomically writes buffer contents with LF line endings.
func Save(path string, buf *buffer.Buffer) error {
	return SaveWithOptions(path, buf, LineEndingLF, false)
}

// SaveWithOptions atomically writes buffer contents preserving line ending and
// optional UTF-8 BOM. On Windows it safely replaces an existing destination.
func SaveWithOptions(path string, buf *buffer.Buffer, le LineEnding, writeBOM bool) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	mode := os.FileMode(0644)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}

	content := ApplyLineEnding(buf.String(), le)
	var payload []byte
	if writeBOM {
		payload = make([]byte, 0, len(content)+3)
		payload = append(payload, 0xEF, 0xBB, 0xBF)
		payload = append(payload, content...)
	} else {
		payload = []byte(content)
	}

	tmp, err := os.CreateTemp(dir, ".cmdit-tmp-*")
	if err != nil {
		return os.WriteFile(path, payload, mode)
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := tmp.Write(payload); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if runtime.GOOS != "windows" {
		_ = os.Chmod(tmpPath, mode)
	}

	if err := replaceFile(tmpPath, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}

func replaceFile(src, dst string) error {
	if err := os.Rename(src, dst); err == nil {
		return nil
	} else if runtime.GOOS != "windows" {
		return err
	}
	// On Windows os.Rename fails when dst exists. Remove dst and retry.
	if err := os.Remove(dst); err != nil && !os.IsNotExist(err) {
		return err
	}
	return os.Rename(src, dst)
}

// Rename renames a file from oldPath to newPath safely across Linux and Windows.
func Rename(oldPath, newPath string) error {
	return replaceFile(oldPath, newPath)
}

// DefaultLineEnding returns the platform-conventional line ending for new files.
func DefaultLineEnding() LineEnding {
	if runtime.GOOS == "windows" {
		return LineEndingCRLF
	}
	return LineEndingLF
}
