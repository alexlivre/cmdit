package editor

import (
	"os"
	"testing"
	"time"
)

// testTempDir is t.TempDir with a cleanup retry. Windows antivirus scanners can
// briefly hold files created by save/format tests, which makes the built-in
// RemoveAll cleanup fail spuriously.
func testTempDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Cleanup(func() {
		for i := 0; i < 20; i++ {
			if err := os.RemoveAll(dir); err == nil {
				return
			}
			time.Sleep(50 * time.Millisecond)
		}
	})
	return dir
}
