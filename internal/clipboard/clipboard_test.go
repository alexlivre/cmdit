package clipboard

import (
	"bytes"
	"encoding/base64"
	"errors"
	"strings"
	"testing"
)

func TestNewClipboard(t *testing.T) {
	c := New()
	if c.HasText() {
		t.Error("new clipboard should be empty")
	}
}

func TestCopyPaste(t *testing.T) {
	c := New()
	c.Copy("hello")
	if !c.HasText() {
		t.Error("should have text after copy")
	}
	if c.Paste() != "hello" {
		t.Errorf("expected 'hello', got %q", c.Paste())
	}
}

func TestClear(t *testing.T) {
	c := New()
	c.Copy("test")
	c.Clear()
	if c.HasText() {
		t.Error("should be empty after clear")
	}
}

func TestOverwrite(t *testing.T) {
	c := New()
	c.Copy("first")
	c.Copy("second")
	if c.Paste() != "second" {
		t.Errorf("expected 'second', got %q", c.Paste())
	}
}

func TestOSC52Publisher(t *testing.T) {
	var out bytes.Buffer
	p := OSC52Publisher{MaxBytes: 100, W: &out}
	if err := p.Publish("olá"); err != nil {
		t.Fatalf("Publish: %v", err)
	}

	seq := out.String()
	if !strings.HasPrefix(seq, "\x1b]52;") {
		t.Fatalf("not an OSC52 sequence: %q", seq)
	}
	want := base64.StdEncoding.EncodeToString([]byte("olá"))
	if !strings.Contains(seq, want) {
		t.Fatalf("sequence does not contain base64 %q: %q", want, seq)
	}
	if strings.Contains(seq, "olá") {
		t.Fatal("payload must be base64, not plain text")
	}
}

func TestOSC52PublisherCap(t *testing.T) {
	var out bytes.Buffer
	p := OSC52Publisher{MaxBytes: 2, W: &out}
	err := p.Publish("olá")
	if !errors.Is(err, ErrTooLarge) {
		t.Fatalf("err = %v, want ErrTooLarge", err)
	}
	if out.Len() != 0 {
		t.Fatalf("cap exceeded but %d bytes were written", out.Len())
	}
}

func TestOSC52NilWriter(t *testing.T) {
	p := OSC52Publisher{MaxBytes: 10}
	if err := p.Publish("x"); err != nil {
		t.Fatalf("nil writer should be a no-op, got %v", err)
	}
}
