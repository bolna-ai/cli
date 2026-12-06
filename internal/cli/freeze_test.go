package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const testCard = "\x1b[1;35mSupport agent\x1b[0m\n"

// freeze picks the output format from the extension. SVG keeps the rendered text
// inspectable, so these tests check what was drawn rather than only that a file exists.
func renderSVG(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("freeze"); err != nil {
		t.Skip("freeze is not on PATH")
	}
	out := filepath.Join(t.TempDir(), "card.svg")
	if err := renderCardToPNG(testCard, out); err != nil {
		t.Fatal(err)
	}
	svg, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	return string(svg)
}

var coloredCardText = regexp.MustCompile(`<tspan[^>]*\bfill="[^"]+"[^>]*>Support agent</tspan>`)

func TestRenderCardToPNGDrawsTheCardInColor(t *testing.T) {
	svg := renderSVG(t)
	if !coloredCardText.MatchString(svg) {
		t.Fatalf("the card's colored text is not in the snapshot:\n%s", svg)
	}
}

func TestRenderCardToPNGWithASpaceInTheTempDir(t *testing.T) {
	spaced := filepath.Join(t.TempDir(), "John Doe")
	if err := os.Mkdir(spaced, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(key, spaced)
	}
	svg := renderSVG(t)
	if !strings.Contains(svg, "Support agent") || strings.Contains(svg, "No such file") {
		t.Fatalf("the snapshot is not the card:\n%s", svg)
	}
}

func TestRenderCardToPNGWritesAPNG(t *testing.T) {
	if _, err := exec.LookPath("freeze"); err != nil {
		t.Skip("freeze is not on PATH")
	}
	out := filepath.Join(t.TempDir(), "card.png")
	if err := renderCardToPNG(testCard, out); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(data), "\x89PNG\r\n\x1a\n") {
		t.Fatalf("%s is not a PNG", out)
	}
}
