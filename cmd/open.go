/*
Copyright © 2023 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os/exec"
	"runtime"
	"strings"

	"github.com/koooyooo/soi-go/pkg/opener"
	"github.com/spf13/cobra"
)

// openCmd represents the open command
var openCmd = &cobra.Command{
	Use:   "open",
	Short: "Open a bookmark from JSON input",
	Long:  `Read JSON with a "uri" field from stdin and open it in Firefox. Set SOI_PRINT_URL=1 to print the URL.`,
	Run: func(cmd *cobra.Command, args []string) {
		if err := open(cmd.InOrStdin(), cmd.OutOrStdout()); err != nil {
			log.Fatalf("failed to open: %v", err)
		}
	},
}

func init() {
	rootCmd.AddCommand(openCmd)
}

type simpleSoiData struct {
	URI string `json:"uri"`
}

// open reads JSON from stdin and prints or opens the URI.
func open(in io.Reader, out io.Writer) error {
	b, err := io.ReadAll(in)
	if err != nil {
		return fmt.Errorf("fail in reading stdin: %w", err)
	}
	soi, err := loadSoi(b)
	if err != nil {
		return fmt.Errorf("fail in loading soi: %w", err)
	}
	if handled, err := opener.PrintURLIfRequested(out, soi.URI); handled {
		return err
	}
	if err := openFirefox(soi); err != nil {
		return fmt.Errorf("fail in opening browser: %w", err)
	}
	return nil
}

// loadSoi loads the simpleSoiData from the input bytes
func loadSoi(b []byte) (*simpleSoiData, error) {
	var sd simpleSoiData
	if err := json.Unmarshal(b, &sd); err != nil {
		return nil, err
	}
	if !strings.HasPrefix(sd.URI, "http") {
		return nil, fmt.Errorf("invalid uri: %s", sd.URI)
	}
	return &sd, nil
}

// duplicated from pkg/cli/loader/loader.go
func openFirefox(s *simpleSoiData) error {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("open", "-a", "Firefox", s.URI).Start()
	case "linux":
		return exec.Command("firefox", s.URI).Start()
	case "windows":
		return exec.Command("cmd", "/c", "start", "firefox", s.URI).Start()
	default:
		return fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}
}
