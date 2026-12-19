package program

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/netip"
	"net/url"
	"os"
	"slices"
	"strings"
)

// BuildGitHubRelease* identify the public GitHub release source, the only one
// that official artifacts embed. A source build leaves them empty, so remote
// updates require explicit source configuration.
var (
	BuildGitHubReleaseOrigin     string
	BuildGitHubReleaseRepository string
)

// ReleaseProvider identifies the Forge selected as the release metadata source.
type ReleaseProvider string

const (
	// ReleaseProviderGitHub selects GitHub as the release metadata source.
	ReleaseProviderGitHub ReleaseProvider = "github"
)

// ReleaseSourceVariables are the environment variables that configure a
// release source: the public GitHub origin and repository that official builds
// embed. A build or a run that sets another release source variable refuses
// it, naming the variable to unset, rather than ignoring a source the operator
// still expects.
var ReleaseSourceVariables = []string{"AIGW_GITHUB_RELEASE_ORIGIN", "AIGW_GITHUB_RELEASE_REPOSITORY"}

// IsReleaseSourceVariable reports whether name is an
// AIGW_<provider>_RELEASE_ORIGIN or AIGW_<provider>_RELEASE_REPOSITORY
// variable. Variables with other suffixes, such as a changelog tag or a
// signer, are not release sources.
func IsReleaseSourceVariable(name string) bool {
	rest, isAigw := strings.CutPrefix(name, "AIGW_")
	if !isAigw {
		return false
	}
	for _, suffix := range []string{"_RELEASE_ORIGIN", "_RELEASE_REPOSITORY"} {
		if provider, found := strings.CutSuffix(rest, suffix); found && provider != "" {
			return true
		}
	}
	return false
}

// UndeclaredReleaseSourceVariable returns the first non-empty release source
// variable in environ that is not in ReleaseSourceVariables, or "" when there
// is none.
func UndeclaredReleaseSourceVariable(environ []string) string {
	for _, entry := range environ {
		name, value, _ := strings.Cut(entry, "=")
		if strings.TrimSpace(value) == "" || !IsReleaseSourceVariable(name) {
			continue
		}
		if !slices.Contains(ReleaseSourceVariables, name) {
			return name
		}
	}
	return ""
}

// ReleaseSource identifies one release namespace. It contains no credential.
type ReleaseSource struct {
	Provider   ReleaseProvider
	Origin     string
	Repository string
}

// forgeSources returns the release sources of one run. An undeclared release
// source variable in the environment fails here instead of being ignored.
func (u Updater) forgeSources() ([]ReleaseSource, error) {
	if name := UndeclaredReleaseSourceVariable(os.Environ()); name != "" {
		return nil, fmt.Errorf("%s names a release source this program does not admit; unset it", name)
	}
	return []ReleaseSource{u.GitHub.withEnvironment(ReleaseProviderGitHub)}, nil
}

func (s ReleaseSource) withEnvironment(provider ReleaseProvider) ReleaseSource {
	s.Provider = provider
	prefix := "AIGW_" + strings.ToUpper(string(provider)) + "_RELEASE_"
	if origin := strings.TrimSpace(os.Getenv(prefix + "ORIGIN")); origin != "" {
		s.Origin = origin
	}
	if repository := strings.TrimSpace(os.Getenv(prefix + "REPOSITORY")); repository != "" {
		s.Repository = repository
	}
	return s
}

func (s ReleaseSource) empty() bool {
	return strings.TrimSpace(s.Origin) == "" && strings.TrimSpace(s.Repository) == ""
}

func validateReleaseSources(sources ...ReleaseSource) error {
	configured := false
	for _, source := range sources {
		if source.empty() {
			continue
		}
		configured = true
		if err := source.Validate(); err != nil {
			return err
		}
	}
	if !configured {
		return unconfiguredSourceError{}
	}
	return nil
}

// unconfiguredSourceError is a program built without a release source. It is
// a failure of the release sources that states its own fix.
type unconfiguredSourceError struct{}

func (unconfiguredSourceError) Error() string {
	return "release source is not configured; install an official release or use `aigw self update --archive <archive> --checksums <checksums>`"
}

// Is reports the error as a failure of the release sources.
func (unconfiguredSourceError) Is(target error) bool { return target == ErrReleaseSource }

// Validate admits one release peer for embedded metadata and runtime selection.
func (s ReleaseSource) Validate() error {
	origin, repository := strings.TrimSpace(s.Origin), strings.TrimSpace(s.Repository)
	if s.Provider != ReleaseProviderGitHub {
		return fmt.Errorf("unsupported release provider %q", s.Provider)
	}
	if origin == "" || repository == "" {
		return fmt.Errorf("%s release source is incomplete; set provider, origin, and repository together", s.Provider)
	}
	parsed, err := url.Parse(origin)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Hostname() == "" || strings.TrimSuffix(origin, "/") != (&url.URL{Scheme: parsed.Scheme, Host: parsed.Host}).String() {
		return fmt.Errorf("%s release origin must be an HTTP(S) origin without credentials, path, query, or fragment", s.Provider)
	}
	if parsed.Scheme != "https" && !plainHTTPReleaseOriginAllowed(parsed.Hostname()) {
		return fmt.Errorf("%s release origin must use HTTPS", s.Provider)
	}
	if strings.Count(repository, "/") != 1 {
		return fmt.Errorf("GitHub release repository must be an owner/repository path")
	}
	if !fs.ValidPath(repository) || !strings.Contains(repository, "/") || (&url.URL{Path: repository}).EscapedPath() != repository {
		return fmt.Errorf("%s release repository must be a valid namespace/project path", s.Provider)
	}
	return nil
}

func plainHTTPReleaseOriginAllowed(host string) bool {
	if strings.HasSuffix(host, ".test") || host == "localhost" {
		return true
	}
	address, err := netip.ParseAddr(host)
	return err == nil && (address.IsLoopback() || address.IsPrivate() || address.IsLinkLocalUnicast())
}

func (u Updater) latestTagFromSource(ctx context.Context, source ReleaseSource) (string, bool, error) {
	switch source.Provider {
	case ReleaseProviderGitHub:
		tag, err := u.latestTagFromGitHubRelease(ctx, source)
		return tag, isSourceUnavailable(err), err
	default:
		return "", false, fmt.Errorf("unsupported release provider %q", source.Provider)
	}
}

func (u Updater) downloadReleaseAssetsFromExactSource(ctx context.Context, source ReleaseSource, tag, directory string, assets ...string) (bool, error) {
	switch source.Provider {
	case ReleaseProviderGitHub:
		err := u.downloadReleaseAssetsFromGitHub(ctx, source, tag, directory, assets...)
		return isSourceUnavailable(err), err
	default:
		return false, fmt.Errorf("unsupported release provider %q", source.Provider)
	}
}

type sourceUnavailableError struct{ err error }

func (e sourceUnavailableError) Error() string { return e.err.Error() }

func (e sourceUnavailableError) Unwrap() error { return e.err }

func unavailable(err error) error {
	if err == nil {
		return nil
	}
	return sourceUnavailableError{err: err}
}

func isSourceUnavailable(err error) bool {
	var target sourceUnavailableError
	return errors.As(err, &target)
}
