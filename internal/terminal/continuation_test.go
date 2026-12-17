package terminal

import "testing"

func TestNextStepsSeparatesRunnableCommands(t *testing.T) {
	for _, test := range []struct{ next, action, detail string }{
		{"aigw check", "aigw check", ""},
		{"aigw provider balance team", "aigw provider balance team", ""},
		{"aigw use <client> team/spare", "", "aigw use <client> team/spare"},
		{"Restart Claude Desktop, then run `aigw check`", "", "Restart Claude Desktop, then run `aigw check`"},
		{"run `aigw provider rotate team`", "", "run `aigw provider rotate team`"},
		{"", "", ""},
		// A command that asks a person for a value is a step for that person.
		{"aigw setup", "", "aigw setup"},
		{"aigw setup --from team.toml", "aigw setup --from team.toml", ""},
		{"aigw setup --from team.toml --provider team", "", "aigw setup --from team.toml --provider team"},
		{"aigw setup --from team.toml --provider team --token-stdin", "aigw setup --from team.toml --provider team --token-stdin", ""},
		{"aigw provider add --help", "aigw provider add --help", ""},
		{"aigw provider edit team --balance-token-stdin --balance-user-id 7", "aigw provider edit team --balance-token-stdin --balance-user-id 7", ""},
		{"aigw provider rotate team", "", "aigw provider rotate team"},
		{"aigw provider rotate team --token-stdin", "aigw provider rotate team --token-stdin", ""},
		{"aigw provider add team --endpoint responses=https://api.example.test/v1", "", "aigw provider add team --endpoint responses=https://api.example.test/v1"},
		{"aigw provider show team", "aigw provider show team", ""},
		// Shell-active characters are never runnable as written.
		{"aigw use claude team/foo$(id)", "", "aigw use claude team/foo$(id)"},
		{"aigw use claude team/foo'bar", "", "aigw use claude team/foo'bar"},
		{"aigw use claude team/foo\nbar", "", "aigw use claude team/foo\nbar"},
	} {
		if action, detail := NextSteps(test.next); action != test.action || detail != test.detail {
			t.Errorf("NextSteps(%q) = %q, %q; want %q, %q", test.next, action, detail, test.action, test.detail)
		}
	}
}

// Every character that a shell would interpret outside a plain word keeps the
// step in next_detail, and the punctuation that shells pass through stays
// runnable.
func TestNextStepsRefusesShellActiveCharacters(t *testing.T) {
	for _, tail := range []string{
		"<", ">", "`", ";", ",", "$", "&", "|", "(", ")", "*", "'", "\"", "\\",
		"[", "]", "{", "}", "!", "?", "#", "\r", "\n", "\t", "=~", ":~",
	} {
		next := "aigw use claude team/foo" + tail + "bar"
		if action, detail := NextSteps(next); action != "" || detail != next {
			t.Errorf("NextSteps(%q) = %q, %q; want the prose detail", next, action, detail)
		}
	}
	for _, tail := range []string{"", "=1", ":2", "@3", "+4", "%5", "-6", "~7"} {
		next := "aigw model show team/model" + tail
		if action, detail := NextSteps(next); action != next || detail != "" {
			t.Errorf("NextSteps(%q) = %q, %q; want the command", next, action, detail)
		}
	}
	// A command is words separated by single spaces.
	for _, next := range []string{"aigw  check", " aigw check", "aigw check "} {
		if action, detail := NextSteps(next); action != "" || detail != next {
			t.Errorf("NextSteps(%q) = %q, %q; want the prose detail", next, action, detail)
		}
	}
}
