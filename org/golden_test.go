package org

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestCanonicalGoldens is the parser's behavioral regression guard: for every
// committed .org input it dumps the canonical S-expression and byte-compares to
// a frozen golden. It needs NO Emacs — the goldens were frozen from the
// ground-truth oracle (adversarial: tools/gen-adversarial-goldens.sh, from live
// Emacs org-element; Tier-1: tools/gen-goldens.sh) and are compared here as
// bytes, so `go test ./...` guards every conquered input on any machine.
//
// A red test means the parser's canonical output moved. If the change is
// intended, regenerate the affected goldens deliberately (re-run the gen script
// and confirm the new output is what Emacs actually emits) — never bless a
// regression by blindly refreshing.
func TestCanonicalGoldens(t *testing.T) {
	type pair struct{ orgPath, goldenPath string }
	var pairs []pair

	// Paths are relative to this package dir (org/); the shared corpus lives at
	// the repo root, hence "../testdata".
	// Tier-1 feature-slice cases: testdata/cases/<base>.org paired with the
	// parallel testdata/oracle/<base>.sexp (these agree with Emacs for the 30).
	cases, err := filepath.Glob("../testdata/cases/*.org")
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range cases {
		base := strings.TrimSuffix(filepath.Base(o), ".org")
		pairs = append(pairs, pair{o, filepath.Join("../testdata", "oracle", base+".sexp")})
	}

	// Adversarial corpus (nested): testdata/adversarial/**/<name>.org paired
	// with a co-located <name>.sexp frozen from live Emacs.
	if err := filepath.WalkDir("../testdata/adversarial", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(p, ".org") {
			pairs = append(pairs, pair{p, strings.TrimSuffix(p, ".org") + ".sexp"})
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	if len(pairs) == 0 {
		t.Fatal("no (.org, golden) pairs found under testdata/")
	}

	for _, pr := range pairs {
		t.Run(pr.orgPath, func(t *testing.T) {
			src, err := os.ReadFile(pr.orgPath)
			if err != nil {
				t.Fatal(err)
			}
			want, err := os.ReadFile(pr.goldenPath)
			if err != nil {
				t.Fatalf("missing golden %s (run tools/gen-adversarial-goldens.sh): %v", pr.goldenPath, err)
			}
			got := DumpCanonical(ParseDocument(string(src)))
			// The oracle prints no trailing newline; tolerate one either way.
			if got != strings.TrimRight(string(want), "\n") {
				t.Errorf("%s: canonical dump does not match golden\n got:  %s\n want: %s",
					pr.orgPath, got, strings.TrimRight(string(want), "\n"))
			}
		})
	}
}
