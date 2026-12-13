package main

import (
	"reflect"
	"testing"
)

func TestParseArgsFiles(t *testing.T) {
	files, code, done := parseArgs([]string{"a.go", "b.md"})
	if done || code != 0 {
		t.Fatalf("done=%v code=%d", done, code)
	}
	if !reflect.DeepEqual(files, []string{"a.go", "b.md"}) {
		t.Fatalf("files = %v", files)
	}
}

func TestParseArgsVersion(t *testing.T) {
	_, code, done := parseArgs([]string{"--version"})
	if !done || code != 0 {
		t.Fatalf("done=%v code=%d", done, code)
	}
}

func TestParseArgsHelp(t *testing.T) {
	for _, flag := range []string{"-h", "--help"} {
		_, code, done := parseArgs([]string{flag})
		if !done || code != 0 {
			t.Fatalf("%s: done=%v code=%d", flag, done, code)
		}
	}
}

func TestParseArgsUnknownFlag(t *testing.T) {
	_, code, done := parseArgs([]string{"--bogus"})
	if !done || code != 2 {
		t.Fatalf("done=%v code=%d, want done with exit 2", done, code)
	}
}
