package voices

import (
	"regexp"
	"testing"
)

// The pinned Piper cannot load the voice configs of newer catalog revisions ("Phonemes must be
// one codepoint"), so the catalog must stay on one immutable commit, never `main` or a tag.
func TestCatalogIsPinnedToACommit(t *testing.T) {
	re := regexp.MustCompile(`^https://huggingface\.co/rhasspy/piper-voices/resolve/[0-9a-f]{40}/$`)
	if !re.MatchString(catalogBase) {
		t.Fatalf("catalogBase = %q, want a URL pinned to a 40-hex commit", catalogBase)
	}
	if got := (&Manager{}).catalogBase(); got != catalogBase {
		t.Fatalf("default catalog base = %q, want %q", got, catalogBase)
	}
}
