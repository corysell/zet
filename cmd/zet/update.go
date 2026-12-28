package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/corysell/zet-cmd/pkg/ui"
	"github.com/urfave/cli/v2"
	"golang.org/x/mod/semver"
)

const (
	installPath = "github.com/corysell/zet-cmd/cmd/zet"
	releasesURL = "https://github.com/corysell/zet-cmd/releases/latest"
	// The Go proxy reports the version that go install resolves.
	latestURL = "https://proxy.golang.org/github.com/corysell/zet-cmd/@latest"
)

func updateCommand() *cli.Command {
	return &cli.Command{
		Name:        "update",
		Usage:       "Check for a newer version of zet",
		Description: "Asks the Go module proxy for the latest release and shows how to install it.\nzet never checks on its own and never replaces itself.",
		Action: func(c *cli.Context) error {
			latest, err := latestVersion(c.Context, latestURL)
			if err != nil {
				return fmt.Errorf("update: %w", err)
			}
			// An untagged "dev" build is not valid semver, so it sorts first.
			if semver.Compare("v"+c.App.Version, latest) >= 0 {
				ui.PrintSuccess(fmt.Sprintf("zet %s is up to date", c.App.Version))
				return nil
			}
			ui.PrintInfo(fmt.Sprintf("zet %s is available, you have %s", latest[1:], c.App.Version))
			ui.PrintField("with Go", "go install "+installPath+"@latest")
			ui.PrintField("download", releasesURL)
			return nil
		},
	}
}

func latestVersion(ctx context.Context, url string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("the Go proxy returned %s", resp.Status)
	}
	var latest struct{ Version string }
	if err := json.NewDecoder(resp.Body).Decode(&latest); err != nil {
		return "", fmt.Errorf("unexpected answer from the Go proxy: %w", err)
	}
	if !semver.IsValid(latest.Version) {
		return "", fmt.Errorf("the Go proxy returned an invalid version %q", latest.Version)
	}
	return latest.Version, nil
}
