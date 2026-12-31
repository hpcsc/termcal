package secret

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// The program security gives this exit code when the Keychain has no such item.
const itemNotFound = 44

// security reads one command from a line of 4096 bytes, and cuts a longer line without an error.
const longestCommand = 4000

// Keychain keeps one text in the login Keychain of macOS.
type Keychain struct {
	security string
	service  string
	account  string
}

// NewKeychain uses the program at security, which is /usr/bin/security on macOS.
func NewKeychain(security, service, account string) *Keychain {
	return &Keychain{security: security, service: service, account: account}
}

// Load gives an empty text when the Keychain has none.
func (k *Keychain) Load() (string, error) {
	out, err := exec.Command(k.security, "find-generic-password", "-s", k.service, "-a", k.account, "-w").Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		if exit.ExitCode() == itemNotFound {
			return "", nil
		}
		return "", fmt.Errorf("read the Keychain: %s", strings.TrimSpace(string(exit.Stderr)))
	}
	if err != nil {
		return "", fmt.Errorf("read the Keychain: %w", err)
	}
	text, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(out)))
	if err != nil {
		return "", fmt.Errorf("read the Keychain: %w", err)
	}
	return string(text), nil
}

// Save sends the text on stdin, because all users of the machine can see the arguments of a program.
func (k *Keychain) Save(text string) error {
	line := fmt.Sprintf("add-generic-password -U -s '%s' -a '%s' -w '%s'\n",
		k.service, k.account, base64.StdEncoding.EncodeToString([]byte(text)))
	if len(line) > longestCommand {
		return errors.New("write the Keychain: there are too many accounts for one item. Remove one with `termcal logout`")
	}
	var out bytes.Buffer
	command := exec.Command(k.security, "-i")
	command.Stdin, command.Stdout, command.Stderr = strings.NewReader(line), &out, &out
	if err := command.Run(); err != nil {
		return fmt.Errorf("write the Keychain: %w: %s", err, strings.TrimSpace(out.String()))
	}
	saved, err := k.Load()
	if err != nil {
		return err
	}
	if saved != text {
		return fmt.Errorf("write the Keychain: %s", strings.TrimSpace(out.String()))
	}
	return nil
}
