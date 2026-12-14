package sgtool

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"go.einride.tech/sage/sg"
)

// VerifySHA256 verifies file against the SHA256 checksum in checksumFile, and removes file on failure, so that a
// tampered with or truncated download can neither be run nor be treated as installed by a later invocation.
//
// With an empty name, checksumFile holds a bare hex digest. Otherwise it holds lines of "<digest>  <name>", as written
// by sha256sum, and the digest on the line for name is used.
//
// This detects a corrupted or truncated download. It does not establish who published file when checksumFile is
// served from the same host, over the same channel, as file itself.
func VerifySHA256(ctx context.Context, file, checksumFile, name string) error {
	if err := verifySHA256(file, checksumFile, name); err != nil {
		if removeErr := os.Remove(file); removeErr != nil {
			return fmt.Errorf("%w (unable to remove %s: %v)", err, file, removeErr)
		}
		return err
	}
	sg.Logger(ctx).Printf("verified %s checksum", filepath.Base(file))
	return nil
}

func verifySHA256(file, checksumFile, name string) error {
	content, err := os.ReadFile(checksumFile)
	if err != nil {
		return err
	}
	expected, err := parseSHA256(string(content), name)
	if err != nil {
		return fmt.Errorf("%s: %w", checksumFile, err)
	}
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()
	digest := sha256.New()
	if _, err := io.Copy(digest, f); err != nil {
		return err
	}
	if actual := hex.EncodeToString(digest.Sum(nil)); actual != expected {
		return fmt.Errorf("checksum mismatch for %s: expected %s, got %s", file, expected, actual)
	}
	return nil
}

// parseSHA256 returns the lowercase hex digest for name in content. See [VerifySHA256].
func parseSHA256(content, name string) (string, error) {
	expected := ""
	if name == "" {
		expected = strings.TrimSpace(content)
	} else {
		for line := range strings.Lines(content) {
			fields := strings.Fields(line)
			// A leading "*" marks a digest computed in binary mode.
			if len(fields) == 2 && strings.TrimPrefix(fields[1], "*") == name {
				expected = fields[0]
				break
			}
		}
		if expected == "" {
			return "", fmt.Errorf("no checksum for %s", name)
		}
	}
	expected = strings.ToLower(expected)
	if _, err := hex.DecodeString(expected); err != nil || len(expected) != hex.EncodedLen(sha256.Size) {
		return "", fmt.Errorf("malformed checksum %q", expected)
	}
	return expected, nil
}
