package invocation

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestBindTextTakesOneValue(t *testing.T) {
	for _, test := range []struct {
		args []string
		want string
		err  string
	}{
		{[]string{"--label", "Team"}, "Team", ""},
		{[]string{"--label", ""}, "", ""},
		{[]string{"--label", "One", "--label", "Two"}, "", `invalid argument "Two" for "--label" flag: this flag takes one value`},
		{[]string{"--label", "", "--label", "Two"}, "", "this flag takes one value"},
	} {
		var label string
		cmd := &cobra.Command{Use: "demo", RunE: func(*cobra.Command, []string) error { return nil }, SilenceErrors: true, SilenceUsage: true}
		BindText(cmd, &label, "label", "Display name")
		cmd.SetArgs(test.args)
		err := cmd.Execute()
		switch {
		case test.err == "" && (err != nil || label != test.want || !cmd.Flags().Changed("label")):
			t.Errorf("%q: label %q, error %v", test.args, label, err)
		case test.err != "" && (err == nil || !strings.Contains(err.Error(), test.err)):
			t.Errorf("%q: error %v, want %q", test.args, err, test.err)
		}
	}
	// A command line that rebuilds the flag writes its value.
	var label string
	cmd := &cobra.Command{Use: "demo", RunE: func(*cobra.Command, []string) error { return nil }}
	BindText(cmd, &label, "label", "Display name")
	cmd.SetArgs([]string{"--label", "Team"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if line := Rerun(cmd, nil, nil); line != "demo --label Team" {
		t.Fatalf("rebuilt command line = %q", line)
	}
	if usage := cmd.Flags().Lookup("label").Value.Type(); usage != "string" {
		t.Fatalf("type = %q", usage)
	}
}

// GivenText reports a text flag as given even when its value is empty, and
// ActionGiven counts a boolean flag only when it is true.
func TestGivenTextAndActionGivenReadTheParsedFlags(t *testing.T) {
	for _, test := range []struct {
		args    []string
		given   string
		givenOK bool
		action  bool
	}{
		{args: nil},
		{args: []string{"--model", "one/gpt"}, given: "one/gpt", givenOK: true},
		{args: []string{"--model="}, given: "", givenOK: true},
		{args: []string{"--model", " "}, given: " ", givenOK: true},
		{args: []string{"--direct"}, action: true},
		{args: []string{"--direct=false"}},
		{args: []string{"--direct=false", "--model", "one/gpt"}, given: "one/gpt", givenOK: true},
	} {
		var model string
		var direct bool
		cmd := &cobra.Command{Use: "demo", RunE: func(*cobra.Command, []string) error { return nil }, SilenceErrors: true, SilenceUsage: true}
		BindText(cmd, &model, "model", "Model")
		cmd.Flags().BoolVar(&direct, "direct", false, "Direct")
		cmd.SetArgs(test.args)
		if err := cmd.Execute(); err != nil {
			t.Fatalf("%q: %v", test.args, err)
		}
		if value, ok := GivenText(cmd, "model"); value != test.given || ok != test.givenOK {
			t.Errorf("%q: GivenText = %q, %v; want %q, %v", test.args, value, ok, test.given, test.givenOK)
		}
		if got := ActionGiven(cmd, "direct"); got != test.action {
			t.Errorf("%q: ActionGiven(direct) = %v; want %v", test.args, got, test.action)
		}
		if got := ActionGiven(cmd, "model", "direct"); got != (test.givenOK || test.action) {
			t.Errorf("%q: ActionGiven(model, direct) = %v", test.args, got)
		}
	}
}
