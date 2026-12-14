package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// runMain makes the test binary run the command instead of its tests.
const runMain = "RUN_MAIN"

func TestMain(m *testing.M) {
	if os.Getenv(runMain) != "" {
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestHelpNeedsNoSettings(t *testing.T) {
	cmd := exec.Command(os.Args[0], "-h")
	cmd.Env = []string{runMain + "=1"}

	out, err := cmd.CombinedOutput()

	if err != nil || !strings.Contains(string(out), "-env-file") {
		t.Errorf("-h = %v, %q; want the usage", err, out)
	}
}
