package common

import (
	"fmt"
	"io"
	"os"
	"time"

	"github.com/briandowns/spinner"
)

func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

func startProgressSpinner(prefix string, out io.Writer, isTTY bool) (stop func()) {
	if !isTTY {
		fmt.Fprintln(out, prefix)
		return func() {}
	}

	s := spinner.New(spinner.CharSets[9], time.Millisecond*200, spinner.WithWriter(out))
	s.Prefix = prefix + " "
	s.Start()

	return s.Stop
}

func StartProgressSpinner(prefix string) (stop func()) {
	return startProgressSpinner(prefix, os.Stdout, isTerminal(os.Stdout))
}
