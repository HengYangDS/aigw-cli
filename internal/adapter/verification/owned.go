package verification

import (
	"strings"
)

// OwnedKeys are the configuration keys that one adapter writes for its
// client, as dotted names: `model` and `apiKeyHelper` for Claude Code's
// settings, `env.ANTHROPIC_BASE_URL` for one of its environment variables,
// `features.multi_agent` for a Codex table entry, `model.provider` for a Hermes
// field.
//
// An adapter builds its own from the tables and structures that write them, so
// a key AIGW writes and does not declare is a bug that the adapter's test
// catches, not a verdict that goes wrong on an operator's host. Every entry
// names one concrete key: a wildcard would claim ownership of entries AIGW
// never wrote, such as another provider's table.
type OwnedKeys []string

// Owns reports the first declared key that text names, in the form in which a
// client names a configuration key: inside backticks, as `model_provider` or
// `[features].multi_agent`. A bracketed table path is the same dotted path.
//
// A key outside backticks is not a name: a client's prose says "model" in
// most of its sentences, and one that reported a model problem without
// naming a setting would otherwise read as a complaint about the setting.
// A name that AIGW does not declare is not a name either — that is the
// adapter's declaration doing its work.
func (keys OwnedKeys) Owns(text string) (string, bool) {
	for _, span := range backticked(text) {
		name := normalizeKey(span)
		for _, key := range keys {
			if key == "" {
				continue
			}
			if named, ok := matchKey(name, key); ok {
				return named, true
			}
		}
	}
	return "", false
}

// backticked returns the spans that text encloses in backticks, in order,
// without their delimiters. An unclosed span is not a span.
func backticked(text string) []string {
	var spans []string
	for rest := text; ; {
		open := strings.IndexByte(rest, '`')
		if open < 0 {
			return spans
		}
		rest = rest[open+1:]
		shut := strings.IndexByte(rest, '`')
		if shut < 0 {
			return spans
		}
		if span := rest[:shut]; span != "" {
			spans = append(spans, span)
		}
		rest = rest[shut+1:]
	}
}

// normalizeKey writes a span in the dotted form of a key: a table in brackets
// is one segment, `[features].multi_agent` becoming `features.multi_agent`,
// and surrounding space and quotes go.
func normalizeKey(span string) string {
	name := strings.TrimSpace(span)
	name = strings.Trim(name, `"'`)
	var parts []string
	for segment := range strings.SplitSeq(name, "].") {
		parts = append(parts, strings.Trim(strings.TrimSpace(segment), "[]"))
	}
	return strings.Join(parts, ".")
}

// matchKey reports whether name and key are one key, and returns the form to
// show for it. They are one key when they are equal, or when the name lies
// beneath a declared key, which is then a value that AIGW writes whole:
// Hermes's `providers.X.models` holds the entries AIGW writes, so a warning
// about a field of one of them is AIGW's to repair.
//
// A name is never one key merely because it is a suffix of a declared key or
// a fragment of its path. That direction would make AIGW answer for
// configuration it never wrote: `base_url` alone, or a provider table that the
// operator owns, would read as AIGW's own setting, and the check would fail
// on a fault AIGW cannot repair. A client that prints a key in a shorter form
// than AIGW declares has that form declared beside the longer one.
//
// The match is on whole segments, so that `model` does not name
// `model_provider`.
func matchKey(name, key string) (string, bool) {
	switch {
	case name == key:
		return key, true
	case segmentPrefix(name, key):
		return name, true
	}
	return "", false
}

// segmentPrefix reports whether head is a leading run of name's segments.
func segmentPrefix(name, head string) bool {
	named, declared := strings.Split(name, "."), strings.Split(head, ".")
	if len(declared) >= len(named) {
		return false
	}
	for index, segment := range declared {
		if segment != named[index] {
			return false
		}
	}
	return true
}

// Declaration is what one adapter says it wrote for its client, which decides
// whether the client's own diagnostic is AIGW's to repair.
type Declaration struct {
	// Label names the client in AIGW's own sentences.
	Label string
	// Keys are the configuration keys the adapter writes.
	Keys OwnedKeys
	// Model is the upstream model that the adapter wrote into the client's
	// configuration. A model-metadata warning that names it is about AIGW's
	// own choice; one that names another model is not.
	Model string
}

// Notice is a native client diagnostic that names no configuration key AIGW
// writes. The check reports it, and its verdict rests on the session's answer.
//
// Its message is AIGW's own sentence and carries none of the client's text.
// The client's lines stay behind ClientReport, which reads them only for a
// reader who holds the session's credential.
type Notice struct {
	label  string
	output *string
}

// Label names the client that printed the diagnostic.
func (notice *Notice) Label() string { return notice.label }

// Message is AIGW's sentence for the notice.
func (notice *Notice) Message() string {
	return notice.label + " printed a warning or error that names no configuration AIGW writes; the session's answer decides this check"
}

// ClientReport returns the client's own lines for a reader who holds the
// session's credential, bounded and redacted as a failed session's report is.
func (notice *Notice) ClientReport(credential string) []string {
	if notice.output == nil {
		return nil
	}
	return clientLines(nil, *notice.output, credential)
}

// NoticeLimit is the number of notices that one client's check keeps. A
// client that repeats itself every turn must not grow the document without
// bound, and AIGW's own sentence for each notice is what a reader acts on.
const NoticeLimit = reportLines

// Collect appends add to notices, dropping one whose client text repeats a
// notice that notices already holds: a verification runs several turns of one
// client, and a warning that each of them prints is still one warning about
// one configuration. The comparison is on the client's exact text: a rule that
// ignored the parts that vary between two prints would also read two different
// warnings as one, and a notice dropped that way is a fault no reader sees.
// The list stops at NoticeLimit, so a client that prints a new line every turn
// stays bounded. Prints beyond the limit are not kept: merging them would hide
// a fault, and one client with more than four distinct warnings is a client
// whose report its own `--verbose` run of the client shows whole.
func Collect(notices []*Notice, add ...*Notice) []*Notice {
	for _, notice := range add {
		if notice == nil || len(notices) >= NoticeLimit {
			continue
		}
		repeated := false
		for _, held := range notices {
			if held.label == notice.label && held.text() == notice.text() {
				repeated = true
				break
			}
		}
		if !repeated {
			notices = append(notices, notice)
		}
	}
	return notices
}

// text is the client's own text behind the notice, which two notices share
// when one client printed it twice.
func (notice *Notice) text() string {
	if notice.output == nil {
		return ""
	}
	return *notice.output
}
