package sgwiz

import (
	"slices"
	"testing"
)

func TestIsCI(t *testing.T) {
	for _, tt := range []struct {
		name          string
		ci            string
		githubActions string
		expected      bool
	}{
		{name: "unset", expected: false},
		{name: "CI true", ci: "true", expected: true},
		{name: "CI 1", ci: "1", expected: true},
		{name: "CI false", ci: "false", expected: false},
		{name: "CI empty", ci: "", expected: false},
		{name: "GitHub Actions", githubActions: "true", expected: true},
		{name: "CI disabled in GitHub Actions", ci: "false", githubActions: "true", expected: true},
		{name: "non-boolean value", ci: "yes", expected: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("CI", tt.ci)
			t.Setenv("GITHUB_ACTIONS", tt.githubActions)
			if actual := isCI(); actual != tt.expected {
				t.Errorf("isCI() = %v, expected %v", actual, tt.expected)
			}
		})
	}
}

func TestScanArgs(t *testing.T) {
	t.Run("locally", func(t *testing.T) {
		t.Setenv("CI", "")
		t.Setenv("GITHUB_ACTIONS", "")
		actual := scanArgs()
		for _, arg := range []string{"--use-device-code", "--no-publish", "--by-policy-hits=AUDIT"} {
			if !slices.Contains(actual, arg) {
				t.Errorf("scanArgs() = %v, expected it to contain %s", actual, arg)
			}
		}
		if slices.Contains(actual, "--no-color") {
			t.Errorf("scanArgs() = %v, expected it not to disable styled output locally", actual)
		}
	})
	t.Run("in a CI pipeline", func(t *testing.T) {
		t.Setenv("CI", "true")
		actual := scanArgs()
		for _, arg := range []string{"--no-publish", "--by-policy-hits=AUDIT", "--no-color", "--no-style"} {
			if !slices.Contains(actual, arg) {
				t.Errorf("scanArgs() = %v, expected it to contain %s", actual, arg)
			}
		}
		// In CI the service account credentials are used, not the developer's own.
		if slices.Contains(actual, "--use-device-code") {
			t.Errorf("scanArgs() = %v, expected it not to use the device code flow in CI", actual)
		}
	})
}
