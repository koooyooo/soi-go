package opener

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

func TestPrintURLIfRequested(t *testing.T) {
	const uri = "https://example.org/例?q=a%20b&x=2#part"
	for _, tc := range []struct {
		mode    string
		handled bool
		output  string
	}{
		{"", false, ""},
		{"0", false, ""},
		{"1", true, uri + "\n"},
	} {
		t.Run("SOI_PRINT_URL="+tc.mode, func(t *testing.T) {
			t.Setenv("SOI_PRINT_URL", tc.mode)
			var out bytes.Buffer
			handled, err := PrintURLIfRequested(&out, uri)
			if err != nil || handled != tc.handled || out.String() != tc.output {
				t.Errorf("got handled=%v, err=%v, output=%q", handled, err, out.String())
			}
		})
	}
}

func TestPrintURLWriteError(t *testing.T) {
	t.Setenv("SOI_PRINT_URL", "1")
	r, w := io.Pipe()
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = w.Close() }()
	handled, err := PrintURLIfRequested(w, "https://example.org")
	if !handled || !errors.Is(err, io.ErrClosedPipe) {
		t.Errorf("got handled=%v, err=%v", handled, err)
	}
}
