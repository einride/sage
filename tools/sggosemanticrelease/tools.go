package sggosemanticrelease

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"go.einride.tech/sage/sg"
	"go.einride.tech/sage/sgtool"
)

const (
	name    = "go-semantic-release"
	version = "2.30.0"
)

func Command(ctx context.Context, args ...string) *exec.Cmd {
	sg.Deps(ctx, PrepareCommand)
	return sg.Command(ctx, sg.FromBinDir(name), args...)
}

// PrepareCommand downloads and installs go-semantic-release, verifying the download against the
// SHA256 checksums published with the release. See [sgtool.VerifySHA256].
//
// A successful verification is recorded next to the binary, so an already installed
// go-semantic-release is neither re-downloaded nor re-verified.
func PrepareCommand(ctx context.Context) error {
	binDir := sg.FromToolsDir(name, version)
	binary := filepath.Join(binDir, name)
	verified := binary + ".verified"
	if _, err := os.Stat(verified); err == nil {
		_, err := sgtool.CreateSymlink(binary)
		return err
	}
	var hostOS string
	switch strings.Split(runtime.GOOS, "/")[0] {
	case "linux":
		hostOS = "linux"
	case sgtool.Darwin:
		hostOS = sgtool.Darwin
	default:
		return fmt.Errorf("unsupported OS: %s", runtime.GOOS)
	}
	releaseURL := fmt.Sprintf("https://github.com/go-semantic-release/semantic-release/releases/download/v%s", version)
	asset := fmt.Sprintf("semantic-release_v%s_%s_%s", version, hostOS, runtime.GOARCH)
	// The binary is deliberately not symlinked until it has been verified.
	if err := sgtool.FromRemote(
		ctx,
		releaseURL+"/"+asset,
		sgtool.WithDestinationDir(binDir),
		sgtool.WithRenameFile("", name),
	); err != nil {
		return fmt.Errorf("unable to download %s: %w", name, err)
	}
	if err := os.Chmod(binary, 0o755); err != nil {
		return fmt.Errorf("unable to make %s command: %w", name, err)
	}
	checksums := fmt.Sprintf("semantic-release_v%s_checksums.txt", version)
	if err := sgtool.FromRemote(
		ctx,
		releaseURL+"/"+checksums,
		sgtool.WithDestinationDir(binDir),
	); err != nil {
		return fmt.Errorf("unable to download the %s checksums: %w", name, err)
	}
	if err := sgtool.VerifySHA256(ctx, binary, filepath.Join(binDir, checksums), asset); err != nil {
		return err
	}
	if err := os.WriteFile(verified, []byte(version), 0o600); err != nil {
		return err
	}
	_, err := sgtool.CreateSymlink(binary)
	return err
}
