package common

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

// readLine reads one byte at a time so input past the line stays unread for other readers of stdin.
func readLine(r io.Reader) (string, error) {
	var line strings.Builder
	b := make([]byte, 1)
	for {
		n, err := r.Read(b)
		if n > 0 {
			line.WriteByte(b[0])
			if b[0] == '\n' {
				return line.String(), nil
			}
		}
		if err != nil {
			return line.String(), err
		}
	}
}

// PromptYN prompts the user and returns true for 'y', false for 'n'.
func PromptYN(out io.Writer, prompt string, defaultResponse bool) (bool, error) {
	for {
		if defaultResponse {
			fmt.Fprintf(out, "%s [Y/n] ", prompt)
		} else {
			fmt.Fprintf(out, "%s [y/N] ", prompt)
		}

		input, err := readLine(os.Stdin)
		inputEnded := errors.Is(err, io.EOF)
		if err != nil && !inputEnded {
			fmt.Fprintln(out)
			return false, fmt.Errorf("%w: %v", ErrNoPromptResponse, err)
		}

		switch strings.ToLower(strings.TrimSpace(input)) {
		case "y":
			return true, nil
		case "n":
			return false, nil
		case "":
			if !inputEnded {
				return defaultResponse, nil
			}
		default:
			if !inputEnded {
				fmt.Fprintln(out, `Invalid input. Please enter "y" or "n".`)
				continue
			}
		}

		fmt.Fprintln(out)
		return false, ErrNoPromptResponse
	}
}

// PromptlnEnter prompts the user for Enter in a new line
func PromptlnEnter(out io.Writer, action string) bool {
	fmt.Fprintf(out, "Press [Enter] to %s, or [Ctrl+C] to abort. ", action)

	_, err := readLine(os.Stdin)
	if err != nil {
		fmt.Fprintf(out, "\nError reading input: %v\n", err)
		return false
	}

	return true
}

func PromptRestartToApplyChanges(ctx *Context, assumeYes bool) error {
	if !assumeYes {
		msg := fmt.Sprintf("Restart %s to apply the changes?", ctx.Snap.InstanceName())
		restart, err := PromptYN(ctx.OutOrStdout(), msg, true)
		if err != nil {
			return fmt.Errorf("changes are saved but %s was not restarted to apply them: %w", ctx.Snap.InstanceName(), err)
		}
		if !restart {
			return nil
		}
	}

	if err := ctx.Snap.Restart(); err != nil {
		return fmt.Errorf("restarting snap: %v", err)
	}
	return nil
}
