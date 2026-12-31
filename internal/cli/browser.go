package cli

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
)

func openBrowser(address string) error {
	program := "xdg-open"
	if runtime.GOOS == "darwin" {
		program = "open"
	}
	out, err := exec.Command(program, address).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s: %w %s", program, err, strings.TrimSpace(string(out)))
	}
	return nil
}
