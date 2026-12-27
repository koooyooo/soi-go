package cmd

import (
	"strings"
	"testing"
)

func TestOpenPrintURL(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	t.Setenv("SOI_PRINT_URL", "1")
	in := strings.NewReader(`{"uri":"https://example.org/?a=1&b=2#part"}`)
	var out strings.Builder
	if err := open(in, &out); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); got != "https://example.org/?a=1&b=2#part\n" {
		t.Errorf("unexpected output: %q", got)
	}
}
