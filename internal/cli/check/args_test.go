package check

import (
	"strings"
	"testing"
)

// An explicitly empty --depth or --model is refused, never read as omitted.
func TestCheckRefusesAnExplicitlyEmptyDepthOrModel(t *testing.T) {
	runtime, _, out := configuredRuntime(t)
	for _, test := range []struct {
		args []string
		want string
	}{
		{[]string{"--depth="}, "--depth requires a non-empty value; run `check --help`"},
		{[]string{"--depth", " "}, "--depth requires a non-empty value; run `check --help`"},
		{[]string{"--model="}, "--model requires a non-empty value; run `check --help`"},
		{[]string{"--model", " "}, "--model requires a non-empty value; run `check --help`"},
	} {
		out.Reset()
		if err := execute(runtime, test.args...); err == nil || !strings.Contains(err.Error(), test.want) {
			t.Errorf("%q = %v, want %q", test.args, err, test.want)
		}
	}
}
