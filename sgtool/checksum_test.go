package sgtool

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestVerifySHA256(t *testing.T) {
	// echo -n "binary" | shasum -a 256
	const (
		content  = "binary"
		checksum = "9a3a45d01531a20e89ac6ae10b0b0beb0492acd7216a368aa062d1a5fecaf9cd"
		other    = "fcaedabad6acbd6c4278824799b267faae2c87ad7e96b1fdd3ce4af7fa042a95"
	)
	for _, tt := range []struct {
		name            string
		binaryContent   string
		checksumContent string
		checksumName    string
		wantErr         bool
	}{
		{
			name:            "bare digest",
			binaryContent:   content,
			checksumContent: checksum,
		},
		{
			name:            "bare digest with trailing newline",
			binaryContent:   content,
			checksumContent: checksum + "\n",
		},
		{
			name:            "uppercase digest",
			binaryContent:   content,
			checksumContent: "9A3A45D01531A20E89AC6AE10B0B0BEB0492ACD7216A368AA062D1A5FECAF9CD",
		},
		{
			name:            "sha256sum line",
			binaryContent:   content,
			checksumContent: other + "  tool_linux_arm64\n" + checksum + "  tool_linux_amd64\n",
			checksumName:    "tool_linux_amd64",
		},
		{
			name:            "sha256sum binary mode line",
			binaryContent:   content,
			checksumContent: checksum + " *tool_linux_amd64\n",
			checksumName:    "tool_linux_amd64",
		},
		{
			name:            "mismatch",
			binaryContent:   "tampered with",
			checksumContent: checksum,
			wantErr:         true,
		},
		{
			name:            "truncated",
			binaryContent:   content[:3],
			checksumContent: checksum,
			wantErr:         true,
		},
		{
			name:            "malformed digest",
			binaryContent:   content,
			checksumContent: "not-a-checksum",
			wantErr:         true,
		},
		{
			name:            "non-hex digest of the right length",
			binaryContent:   content,
			checksumContent: "z" + checksum[1:],
			wantErr:         true,
		},
		{
			name:            "sha256sum line for another name",
			binaryContent:   content,
			checksumContent: checksum + "  tool_linux_amd64\n",
			checksumName:    "tool_darwin_arm64",
			wantErr:         true,
		},
		{
			name:            "sha256sum line with mismatching digest",
			binaryContent:   content,
			checksumContent: other + "  tool_linux_amd64\n" + checksum + "  tool_linux_arm64\n",
			checksumName:    "tool_linux_amd64",
			wantErr:         true,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			binary := filepath.Join(dir, "tool")
			checksumFile := filepath.Join(dir, "checksums.txt")
			if err := os.WriteFile(binary, []byte(tt.binaryContent), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(checksumFile, []byte(tt.checksumContent), 0o600); err != nil {
				t.Fatal(err)
			}

			err := VerifySHA256(context.Background(), binary, checksumFile, tt.checksumName)

			if gotErr := err != nil; gotErr != tt.wantErr {
				t.Fatalf("VerifySHA256() = %v, want error %v", err, tt.wantErr)
			}
			_, statErr := os.Stat(binary)
			if gotRemoved := errors.Is(statErr, fs.ErrNotExist); gotRemoved != tt.wantErr {
				t.Errorf("binary removed = %v, want %v", gotRemoved, tt.wantErr)
			}
		})
	}
}
