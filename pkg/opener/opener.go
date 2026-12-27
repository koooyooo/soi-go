package opener

import (
	"fmt"
	"io"
	"os"

	"github.com/koooyooo/soi-go/pkg/model"
)

type Opener interface {
	OpenChrome(*model.SoiData, bool) error
	OpenFirefox(*model.SoiData, bool) error
	OpenSafari(*model.SoiData, bool) error
	OpenEdge(*model.SoiData, bool) error
}

// PrintURLIfRequested reports whether the caller should skip launching a browser,
// even if writing the URL failed.
func PrintURLIfRequested(out io.Writer, uri string) (bool, error) {
	if os.Getenv("SOI_PRINT_URL") != "1" {
		return false, nil
	}
	_, err := fmt.Fprintln(out, uri)
	return true, err
}
