package web

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"testing"
)

// htmxSHA256 is the SHA-256 of dist/htmx.min.js in the npm tarball htmx.org-2.0.11.tgz, whose npm
// integrity is sha512-Thx/WtpeOQqSrqBCw/A1cwGJGg4UrVa3+sW0GmrM3p4gJgO89ecH4qtbnyzDDWFvBTqjnIMCgELTNt636dtamA==
// (spec/discovery/htmx-strict-csp.md). Changing htmx means changing this value in a reviewed commit.
const htmxSHA256 = "d6fdc75f204e6bdefa99b69bf1e6d4ac69b8a364f77929f45c13476b4000f717"

func TestEmbeddedHtmxIsThePinnedRelease(t *testing.T) {
	content, err := fs.ReadFile(StaticFiles(), "htmx.min.js")
	if err != nil {
		t.Fatalf("htmx.min.js is not embedded: %v", err)
	}
	sum := sha256.Sum256(content)
	if got := hex.EncodeToString(sum[:]); got != htmxSHA256 {
		t.Fatalf("htmx.min.js SHA-256 = %s, want %s (htmx 2.0.11 from the npm tarball)", got, htmxSHA256)
	}
}
