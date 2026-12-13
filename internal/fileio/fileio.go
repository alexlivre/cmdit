// Package fileio handles loading and saving buffer contents to files.
package fileio

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/alexlivre/cmdit/internal/buffer"
)

// EOL identifies the line ending used by a file.
type EOL string

const (
	LF   EOL = "\n"
	CRLF EOL = "\r\n"
)

const binarySniffBytes = 8000

// Meta describes how a file must be written back and how it looked when read.
type Meta struct {
	EOL     EOL
	BOM     bool
	Mode    os.FileMode
	ModTime time.Time
	Size    int64
}

// Document is a loaded file: its buffer and the metadata needed to save it.
type Document struct {
	Buffer *buffer.Buffer
	Meta   Meta
}

// SaveOptions controls the external-change check.
type SaveOptions struct {
	OverwriteExternal bool
}

var (
	ErrBinary                = errors.New("fileio: binary or invalid UTF-8 content")
	ErrFileChangedExternally = errors.New("fileio: file changed on disk")
)

// LoadDocument reads path, validates it as UTF-8 text, strips the BOM, and
// normalizes line endings to LF in the returned buffer.
func LoadDocument(path string) (*Document, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	sniff := data
	if len(sniff) > binarySniffBytes {
		sniff = sniff[:binarySniffBytes]
	}
	if bytes.IndexByte(sniff, 0) >= 0 || !utf8.Valid(data) {
		return nil, ErrBinary
	}

	meta := Meta{
		EOL:     LF,
		Mode:    info.Mode(),
		ModTime: info.ModTime(),
		Size:    info.Size(),
	}
	if bytes.HasPrefix(data, []byte{0xEF, 0xBB, 0xBF}) {
		meta.BOM = true
		data = data[3:]
	}

	if i := bytes.IndexByte(data, '\n'); i > 0 && data[i-1] == '\r' {
		meta.EOL = CRLF
	}

	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")

	return &Document{
		Buffer: buffer.NewBufferFromString(text),
		Meta:   meta,
	}, nil
}

// SaveDocument writes buf to path atomically, reconstructing BOM and EOL from
// meta. Unless opts.OverwriteExternal is set, a file whose size or mtime
// differs from meta is refused with ErrFileChangedExternally.
func SaveDocument(path string, buf *buffer.Buffer, meta Meta, opts SaveOptions) (Meta, error) {
	if !opts.OverwriteExternal {
		info, err := os.Stat(path)
		switch {
		case err == nil:
			if meta.ModTime.IsZero() ||
				info.Size() != meta.Size ||
				!info.ModTime().Equal(meta.ModTime) {
				return meta, ErrFileChangedExternally
			}
		case os.IsNotExist(err):
			if !meta.ModTime.IsZero() {
				return meta, ErrFileChangedExternally
			}
		default:
			return meta, err
		}
	}

	if meta.EOL == "" {
		meta.EOL = LF
	}
	content := buf.String()
	if meta.EOL == CRLF {
		content = strings.ReplaceAll(content, "\n", "\r\n")
	}
	data := []byte(content)
	if meta.BOM {
		data = append([]byte{0xEF, 0xBB, 0xBF}, data...)
	}

	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".cmdit-*.tmp")
	if err != nil {
		return meta, err
	}
	tmpName := tmp.Name()
	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
	}

	mode := meta.Mode.Perm()
	if mode == 0 {
		mode = 0644
	}
	if err := tmp.Chmod(mode); err != nil && !os.IsPermission(err) {
		cleanup()
		return meta, err
	}
	if _, err := tmp.Write(data); err != nil {
		cleanup()
		return meta, err
	}
	if err := tmp.Sync(); err != nil {
		cleanup()
		return meta, err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return meta, err
	}
	if err := os.Rename(tmpName, path); err != nil {
		_ = os.Remove(tmpName)
		return meta, err
	}

	info, err := os.Stat(path)
	if err != nil {
		return meta, err
	}
	meta.Mode = info.Mode()
	meta.ModTime = info.ModTime()
	meta.Size = info.Size()
	return meta, nil
}

// Load reads a file and returns its buffer. Deprecated: use LoadDocument to
// keep the metadata needed for a safe save.
func Load(path string) (*buffer.Buffer, error) {
	doc, err := LoadDocument(path)
	if err != nil {
		return nil, err
	}
	return doc.Buffer, nil
}

// Save writes the buffer contents to a file. Deprecated: use SaveDocument.
func Save(path string, buf *buffer.Buffer) error {
	meta := Meta{EOL: LF}
	if info, err := os.Stat(path); err == nil {
		meta.Mode = info.Mode()
		meta.ModTime = info.ModTime()
		meta.Size = info.Size()
	}
	_, err := SaveDocument(path, buf, meta, SaveOptions{OverwriteExternal: true})
	return err
}

// Rename renames a file from oldPath to newPath.
// Uses os.Rename which fails on Windows if destination exists,
// but silently overwrites on Unix.
func Rename(oldPath, newPath string) error {
	if newPath == "" {
		return fmt.Errorf("fileio: empty destination name")
	}
	return os.Rename(oldPath, newPath)
}
