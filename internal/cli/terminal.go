package cli

import (
	"io"
	"os"
)

// isTerminal says whether w is a terminal: an *os.File open on a character
// device (which /dev/null is too: the colours sent there are simply lost).
// NO_COLOR is not looked at here; colorsOn decides for a command.
func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// IsTerminalForTest is isTerminal, for the tests of the package, which live
// outside it.
func IsTerminalForTest(w io.Writer) bool { return isTerminal(w) }

// colorsOn says whether a command colours its output on w: on a terminal
// only, and never when NO_COLOR is set, even empty.
func colorsOn(w io.Writer) bool {
	if _, set := os.LookupEnv("NO_COLOR"); set {
		return false
	}
	return isTerminal(w)
}
