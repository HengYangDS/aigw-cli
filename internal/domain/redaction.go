package domain

import (
	"net/url"
	"regexp"
	"sort"
	"strings"
)

// The redaction rules remove known credentials and the credential forms below
// from text that may reach a user, log, diagnostic, or error boundary. They
// are forms, not a proof: a credential that no form describes and that the
// caller does not supply stays.
const redactionReplacement = "[REDACTED]"

// bearerCredential is the word Bearer with the credential after it on its line.
var bearerCredential = regexp.MustCompile(`(?i)\bbearer[ \t]+[^[:space:],;\}"']+`)

// credentialHeader is an Authorization, Proxy-Authorization, Cookie or
// Set-Cookie header. Its value runs to the end of its line: a scheme and its
// credential, a scheme's parameters, or a cookie's pairs.
var credentialHeader = regexp.MustCompile(`(?i)(\b(?:authorization|cookie)[ \t]*:[ \t]*)[^\r\n]+`)

// credentialAssignment is a credential field with its value: quoted, or a bare
// word, with the authentication scheme when one stands before the credential
// on its line. The field name must be a whole name, so that a flag such as
// has_password stays; compound names are listed beside the short ones. A
// quoted value that has no closing quote runs to the end of the text, because
// a body cut at its size limit can end inside a credential. A bare value stays
// on its line, so that a newline after the separator is not taken for one.
var credentialAssignment = regexp.MustCompile(`(?i)((?:^|[^A-Za-z0-9_-])["']?(?:api[_-]?key|x[_-]?api[_-]?key|token|aws[_-]?secret[_-]?access[_-]?key|secret[_-]?access[_-]?key|secret[_-]?key|secret|access[_-]?key|password|passwd|client[_-]?secret|access[_-]?token|refresh[_-]?token|authorization)["']?[ \t]*[:=][ \t]*)("(?:[^"\\]|\\.)*"|'(?:[^'\\]|\\.)*'|"(?:[^"\\]|\\.)*$|'(?:[^'\\]|\\.)*$|(?:(?:bearer|basic|digest|token)[ \t]+)?[^[:space:],;&}]+)`)

// urlUserinfo is the user of a URL, with or without a password. A port is
// not one: nothing after a ? or a # is the user.
var urlUserinfo = regexp.MustCompile(`(://)[^/[:space:]:@?#]*(?::[^/[:space:]@?#]*)?@`)

// queryKey is a query parameter by which some providers take a credential or
// a signature.
var queryKey = regexp.MustCompile(`(?i)([?&](?:key|sig|signature)=)[^&#[:space:]"']+`)

// prefixedKey is a bare provider key in its sk- form, which is longer than a
// model or a directory name that begins that way.
var prefixedKey = regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{20,}`)

// redactionSpan is one run of text to replace, found on the original value.
type redactionSpan struct {
	start, end  int
	replacement string
}

// Redact removes every supplied secret in its plain and URL-escaped forms, and
// the credential forms that the rules above describe. Every rule reads the
// original text, and overlapping matches become one replacement, so a literal
// secret inside a longer token masks the whole token and no rule depends on
// what an earlier rule replaced.
func Redact(value string, secrets ...string) string {
	spans := redactionSpans(value, secrets)
	if len(spans) == 0 {
		return value
	}
	var out strings.Builder
	out.Grow(len(value))
	last := 0
	for _, span := range spans {
		out.WriteString(value[last:span.start])
		out.WriteString(span.replacement)
		last = span.end
	}
	out.WriteString(value[last:])
	return out.String()
}

func redactionSpans(value string, secrets []string) []redactionSpan {
	var spans []redactionSpan
	for _, secret := range secrets {
		secret = strings.TrimSpace(secret)
		if secret == "" {
			continue
		}
		for _, variant := range []string{secret, url.QueryEscape(secret), url.PathEscape(secret)} {
			if variant == "" {
				continue
			}
			for offset := 0; offset < len(value); {
				index := strings.Index(value[offset:], variant)
				if index < 0 {
					break
				}
				start := offset + index
				spans = append(spans, redactionSpan{start: start, end: start + len(variant), replacement: redactionReplacement})
				offset = start + len(variant)
			}
		}
	}
	spans = append(spans, patternSpans(credentialHeader, value, func(match []int) (int, int, string) {
		return match[3], match[1], redactionReplacement
	})...)
	spans = append(spans, patternSpans(credentialAssignment, value, func(match []int) (int, int, string) {
		return match[3], match[1], redactionReplacement
	})...)
	spans = append(spans, patternSpans(bearerCredential, value, func(match []int) (int, int, string) {
		return match[0], match[1], "Bearer " + redactionReplacement
	})...)
	spans = append(spans, patternSpans(urlUserinfo, value, func(match []int) (int, int, string) {
		return match[3], match[1] - 1, redactionReplacement
	})...)
	spans = append(spans, patternSpans(queryKey, value, func(match []int) (int, int, string) {
		return match[3], match[1], redactionReplacement
	})...)
	spans = append(spans, patternSpans(prefixedKey, value, func(match []int) (int, int, string) {
		return match[0], match[1], redactionReplacement
	})...)
	if len(spans) == 0 {
		return nil
	}
	sort.Slice(spans, func(left, right int) bool {
		if spans[left].start != spans[right].start {
			return spans[left].start < spans[right].start
		}
		return spans[left].end > spans[right].end
	})
	merged := spans[:1]
	for _, span := range spans[1:] {
		last := &merged[len(merged)-1]
		if span.start < last.end {
			if span.end > last.end {
				last.end = span.end
			}
			continue
		}
		merged = append(merged, span)
	}
	return merged
}

func patternSpans(re *regexp.Regexp, value string, span func(match []int) (int, int, string)) []redactionSpan {
	var spans []redactionSpan
	for _, match := range re.FindAllStringSubmatchIndex(value, -1) {
		start, end, replacement := span(match)
		if start < end {
			spans = append(spans, redactionSpan{start: start, end: end, replacement: replacement})
		}
	}
	return spans
}
