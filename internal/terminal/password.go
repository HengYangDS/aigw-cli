package terminal

import (
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/term"
)

type passwordInput struct {
	isTerminal func() bool
	read       func() ([]byte, error)
}

func currentPasswordInput() passwordInput {
	return passwordInput{
		isTerminal: func() bool { return term.IsTerminal(int(os.Stdin.Fd())) },
		read:       func() ([]byte, error) { return term.ReadPassword(int(os.Stdin.Fd())) },
	}
}

// ReadHiddenToken reads and optionally confirms one token without echoing its value.
func ReadHiddenToken(out io.Writer, confirm bool) (string, error) {
	return readHiddenToken(out, confirm, currentPasswordInput())
}

func readHiddenToken(out io.Writer, confirm bool, input passwordInput) (string, error) {
	if !input.isTerminal() {
		return "", fmt.Errorf("hidden token input requires an interactive terminal; use --token-stdin")
	}
	value, err := readHiddenRaw(out, "Token: ", "token", input)
	if err != nil {
		return "", err
	}
	if value == "" {
		return "", fmt.Errorf("empty token is not accepted")
	}
	if !validToken(value) {
		return "", fmt.Errorf("Token input must contain one visible ASCII value")
	}
	if !confirm {
		return value, nil
	}
	second, err := readHiddenRaw(out, "Confirm token: ", "token confirmation", input)
	if err != nil {
		return "", err
	}
	if value != second {
		return "", fmt.Errorf("token entries do not match")
	}
	return value, nil
}

// validToken reports whether value is the Token input that every path
// accepts: one non-empty value of visible ASCII characters, with no space.
func validToken(value string) bool {
	for _, character := range value {
		if character < '!' || character > '~' {
			return false
		}
	}
	return true
}

// readHiddenLine renders label, reads one terminal line with echo disabled,
// ends the prompt line and trims the value.
func readHiddenLine(out io.Writer, label, subject string, input passwordInput) (string, error) {
	value, err := readHiddenRaw(out, label, subject, input)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(value), nil
}

// readHiddenRaw renders label, reads one terminal line with echo disabled and
// ends the prompt line, keeping the value as it was entered.
func readHiddenRaw(out io.Writer, label, subject string, input passwordInput) (string, error) {
	if _, err := fmt.Fprint(out, label); err != nil {
		return "", fmt.Errorf("prompt for %s: %w", subject, err)
	}
	value, err := input.read()
	if _, writeErr := fmt.Fprintln(out); writeErr != nil {
		return "", fmt.Errorf("finish %s prompt: %w", subject, writeErr)
	}
	if err != nil {
		return "", fmt.Errorf("read hidden %s: %w", subject, err)
	}
	return string(value), nil
}
