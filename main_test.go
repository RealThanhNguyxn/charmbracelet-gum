package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestCursorModeHelp(t *testing.T) {
	if command := os.Getenv("GUM_TEST_CURSOR_MODE_HELP"); command != "" {
		os.Args = []string{"gum", command, "--help"}
		main()
		return
	}

	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range []string{"input", "write"} {
		t.Run(command, func(t *testing.T) {
			cmd := exec.Command(binary, "-test.run=^TestCursorModeHelp$")
			cmd.Env = append(os.Environ(), "GUM_TEST_CURSOR_MODE_HELP="+command)
			output, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("gum %s --help: %v\n%s", command, err, output)
			}

			_, styles, ok := strings.Cut(string(output), "\nStyle Flags\n")
			want := `--cursor.mode="blink" Cursor mode: blink,hide,static ($GUM_` + strings.ToUpper(command) + "_CURSOR_MODE)"
			if !ok || !strings.Contains(strings.Join(strings.Fields(styles), " "), want) {
				t.Errorf("expected %q under Style Flags, got:\n%s", want, output)
			}
		})
	}
}
