package web

import (
	"io/fs"
	"os"
	"regexp"
	"testing"
)

// bannedCall matches templ's escape hatches called with anything other than a plain string literal
// (TECH-SPEC "Go console", security design item 6).
var bannedCall = regexp.MustCompile("templ\\.(Raw|SafeURL|SafeCSS|SafeScript|SafeScriptInline)\\(\\s*[^\"`\\s]")

func TestTemplatesUseNoUnsafeTemplCalls(t *testing.T) {
	err := fs.WalkDir(os.DirFS("."), ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || len(path) < 6 || path[len(path)-6:] != ".templ" {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if location := bannedCall.FindIndex(data); location != nil {
			t.Errorf("%s uses %s with a non-literal value", path, data[location[0]:location[1]])
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
