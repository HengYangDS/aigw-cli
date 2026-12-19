package invocation

import (
	"errors"

	"github.com/spf13/cobra"
)

// errValueRepeated refuses a second value for a flag that takes one.
var errValueRepeated = errors.New("this flag takes one value")

// textFlag is the value of a flag that takes one text value, such as a label.
// A second value is refused while the flags are parsed, as a second
// --protocol is, so the last of two values never wins silently. An empty
// value is a value, such as a label that clears.
type textFlag struct {
	target *string
	given  *bool
}

func (flag textFlag) Set(value string) error {
	if *flag.given {
		return errValueRepeated
	}
	*flag.target, *flag.given = value, true
	return nil
}

// String is the value, which a command line that rebuilds the flag writes.
func (flag textFlag) String() string { return *flag.target }

// Type names the value as help names any other text value.
func (textFlag) Type() string { return "string" }

// BindText adds a flag name to cmd that takes one text value, stored in
// target, and refuses a second one.
func BindText(cmd *cobra.Command, target *string, name, usage string) {
	cmd.Flags().Var(textFlag{target: target, given: new(bool)}, name, usage)
}

// GivenText returns a text flag's value and whether it was given. A flag
// given with an empty value is given, so a command refuses it instead of
// reading the flag as omitted.
func GivenText(cmd *cobra.Command, name string) (string, bool) {
	flag := cmd.Flags().Lookup(name)
	if flag == nil || !flag.Changed {
		return "", false
	}
	return flag.Value.String(), true
}

// ActionGiven reports whether any named flag asks for a change: a flag that
// takes a value asks when it is given, and a boolean flag only when it is
// true. A boolean flag given as false asks for nothing.
func ActionGiven(cmd *cobra.Command, names ...string) bool {
	for _, name := range names {
		flag := cmd.Flags().Lookup(name)
		if flag == nil || !flag.Changed {
			continue
		}
		if flag.Value.Type() == "bool" {
			if value, err := cmd.Flags().GetBool(name); err != nil || !value {
				continue
			}
		}
		return true
	}
	return false
}
