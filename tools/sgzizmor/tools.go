// Package sgzizmor provides zizmor, a static analysis tool for GitHub Actions.
// See https://zizmor.sh.
package sgzizmor

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"

	"go.einride.tech/sage/sg"
	"go.einride.tech/sage/sgtool"
)

const (
	// renovate: datasource=github-releases depName=zizmorcore/zizmor
	version = "1.33.1"
	name    = "zizmor"
)

// Command returns an *exec.Cmd for the zizmor binary.
func Command(ctx context.Context, args ...string) *exec.Cmd {
	sg.Deps(ctx, PrepareCommand)
	return sg.Command(ctx, sg.FromBinDir(name), args...)
}

// Run audits the GitHub Actions workflows, actions and Dependabot config in the git repository.
func Run(ctx context.Context, args ...string) error {
	return Command(ctx, append(args, ".")...).Run()
}

// PrepareCommand downloads and installs the zizmor binary.
func PrepareCommand(ctx context.Context) error {
	toolDir := sg.FromToolsDir(name, version)
	binary := filepath.Join(toolDir, name)
	var hostArch string
	switch runtime.GOARCH {
	case sgtool.AMD64:
		hostArch = sgtool.X8664
	case sgtool.ARM64:
		hostArch = "aarch64"
	default:
		return fmt.Errorf("unsupported architecture for %s: %s", name, runtime.GOARCH)
	}
	var hostOS string
	switch runtime.GOOS {
	case sgtool.Darwin:
		hostOS = "apple-darwin"
	case "linux":
		hostOS = "unknown-linux-gnu"
	default:
		return fmt.Errorf("unsupported OS for %s: %s", name, runtime.GOOS)
	}
	binURL := fmt.Sprintf(
		"https://github.com/zizmorcore/zizmor/releases/download/v%s/%s-%s-%s.tar.gz",
		version,
		name,
		hostArch,
		hostOS,
	)
	if err := sgtool.FromRemote(
		ctx,
		binURL,
		sgtool.WithDestinationDir(toolDir),
		sgtool.WithUntarGz(),
		sgtool.WithSkipIfFileExists(binary),
		sgtool.WithSymlink(binary),
	); err != nil {
		return fmt.Errorf("unable to download %s: %w", name, err)
	}
	return nil
}
