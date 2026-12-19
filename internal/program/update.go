// Package program owns release resolution, verified artifact retrieval,
// channel-aware installation, and portable rollback.
package program

import (
	"aigw-cli/internal/program/artifact"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"aigw-cli/internal/platform/process"

	"github.com/rogpeppe/go-internal/robustio"
)

const releaseRequestTimeout = 30 * time.Second

// Match [net/http.Client]'s default when composing its unexported redirect policy.
const releaseRedirectLimit = 10

// Updater resolves, verifies, installs, and rolls back signed portable AIGW releases.
type Updater struct {
	GOOS             string
	GOARCH           string
	Executable       string
	Runner           process.CaptureRunner
	HTTPClient       *http.Client
	GitHub           ReleaseSource
	ReleasePublicKey string
}

func (u Updater) releaseHTTPClient() *http.Client {
	base := u.HTTPClient
	if base == nil {
		base = http.DefaultClient
	}
	client := *base
	if client.Timeout == 0 {
		client.Timeout = releaseRequestTimeout
	}
	defaultCheckRedirect := client.CheckRedirect
	client.CheckRedirect = func(request *http.Request, previous []*http.Request) error {
		if defaultCheckRedirect != nil {
			if err := defaultCheckRedirect(request, previous); err != nil {
				return err
			}
		} else if len(previous) >= releaseRedirectLimit {
			return fmt.Errorf("stopped after %d redirects", releaseRedirectLimit)
		}
		for _, prior := range previous {
			if prior.URL.Scheme == "https" && request.URL.Scheme != "https" {
				return fmt.Errorf("refusing release update redirect from HTTPS to HTTP")
			}
			if request.URL.Scheme != prior.URL.Scheme || !strings.EqualFold(request.URL.Host, prior.URL.Host) {
				request.Header.Del("Authorization")
			}
		}
		return nil
	}
	return &client
}

type releaseHTTPError struct {
	provider   ReleaseProvider
	operation  string
	statusCode int
	status     string
}

func (e releaseHTTPError) Error() string {
	return fmt.Sprintf("%s %s: %s", e.provider, e.operation, e.status)
}

func httpFailure(provider ReleaseProvider, operation string, response *http.Response) error {
	err := releaseHTTPError{
		provider:   provider,
		operation:  operation,
		statusCode: response.StatusCode,
		status:     response.Status,
	}
	if response.StatusCode == http.StatusTooManyRequests || response.StatusCode >= http.StatusInternalServerError {
		return unavailable(err)
	}
	if response.StatusCode == http.StatusForbidden && isRateLimited(response.Header) {
		return unavailable(err)
	}
	return err
}

// isRateLimited reports whether a response's headers confirm a rate limit.
func isRateLimited(header http.Header) bool {
	return header.Get("X-Ratelimit-Remaining") == "0" || header.Get("Retry-After") != ""
}

func isHTTPStatus(err error, statusCode int) bool {
	var target releaseHTTPError
	return errors.As(err, &target) && target.statusCode == statusCode
}

// releaseRequest is one GET that a release source serves: its address, the
// media type that it accepts, how the caller authorizes it, and the words of
// its failures. create begins the failure to create the request, transfer
// begins a failed transfer when it is set, and status names the operation
// that an unsuccessful status failed.
type releaseRequest struct {
	provider                 ReleaseProvider
	address, accept          string
	authorize                func(*http.Request) error
	create, transfer, status string
}

// releaseResponse sends one release request and returns its successful
// response, whose body the caller closes.
func (u Updater) releaseResponse(ctx context.Context, release releaseRequest) (*http.Response, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, release.address, nil)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", release.create, err)
	}
	if release.authorize != nil {
		if err := release.authorize(request); err != nil {
			return nil, err
		}
	}
	if release.accept != "" {
		request.Header.Set("Accept", release.accept)
	}
	response, err := u.releaseHTTPClient().Do(request)
	if err != nil {
		if release.transfer != "" {
			err = fmt.Errorf("%s: %w", release.transfer, err)
		}
		return nil, unavailable(err)
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		_ = response.Body.Close()
		return nil, httpFailure(release.provider, release.status, response)
	}
	return response, nil
}

// releaseMetadata decodes the JSON document that a release request returns,
// reading at most limit bytes; parse begins the failure of a document that
// does not decode.
func (u Updater) releaseMetadata(ctx context.Context, release releaseRequest, limit int64, parse string, document any) error {
	response, err := u.releaseResponse(ctx, release)
	if err != nil {
		return err
	}
	defer func() { _ = response.Body.Close() }()
	if err := json.NewDecoder(io.LimitReader(response.Body, limit)).Decode(document); err != nil {
		return fmt.Errorf("%s: %w", parse, err)
	}
	return nil
}

// downloadAsset writes at most 1 GiB of the release asset that a request
// returns to destination, created with mode 0600; asset names it in failures.
var maxDownloadedAssetBytes int64 = 1 << 30

func (u Updater) downloadAsset(ctx context.Context, release releaseRequest, destination, asset string) error {
	response, err := u.releaseResponse(ctx, release)
	if err != nil {
		return err
	}
	defer func() { _ = response.Body.Close() }()
	file, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return downloadDestinationError{fmt.Errorf("create downloaded %s: %w", asset, err)}
	}
	_, copyErr := io.Copy(file, io.LimitReader(response.Body, maxDownloadedAssetBytes))
	closeErr := file.Close()
	if copyErr != nil {
		return downloadDestinationError{fmt.Errorf("write downloaded %s: %w", asset, copyErr)}
	}
	if closeErr != nil {
		return downloadDestinationError{fmt.Errorf("close downloaded %s: %w", asset, closeErr)}
	}
	var probe [1]byte
	n, readErr := response.Body.Read(probe[:])
	if n > 0 {
		return fmt.Errorf("downloaded %s is larger than 1 GiB", asset)
	}
	if readErr != nil && !errors.Is(readErr, io.EOF) {
		return fmt.Errorf("read downloaded %s: %w", asset, readErr)
	}
	return nil
}

// downloadDestinationError is a failure to write the downloaded asset to local
// storage, not a failure of the release source.
type downloadDestinationError struct{ err error }

func (e downloadDestinationError) Error() string { return e.err.Error() }
func (e downloadDestinationError) Unwrap() error { return e.err }

type resolvedRelease struct {
	Source ReleaseSource
	Tag    string
}

type downloadedRelease struct {
	Source ReleaseSource
	Asset  string
	Digest string
}

// CandidateArchive is an explicit local-only update input. It has no provider
// configuration and cannot be promoted into a remote source implicitly.
type CandidateArchive struct {
	ArchivePath   string
	ChecksumsPath string
}

// Current constructs an Updater for the current executable and platform.
func Current(executable string) Updater {
	return Updater{
		GOOS:       runtime.GOOS,
		GOARCH:     runtime.GOARCH,
		Executable: executable,
		Runner:     process.Runner{},
		GitHub: ReleaseSource{
			Provider:   ReleaseProviderGitHub,
			Origin:     strings.TrimSpace(BuildGitHubReleaseOrigin),
			Repository: strings.TrimSpace(BuildGitHubReleaseRepository),
		},
	}
}

// Update installs a strictly newer verified release and reports the
// transition.
func (u Updater) Update(ctx context.Context, currentVersion string) (Transition, error) {
	if err := RequirePortableOwnership(u.Executable); err != nil {
		return Transition{}, err
	}
	if u.Runner == nil {
		u.Runner = process.Runner{}
	}
	sources, err := u.forgeSources()
	if err != nil {
		return Transition{}, err
	}
	if err := validateReleaseSources(sources...); err != nil {
		return Transition{}, err
	}
	resolved, err := resolveLatestRelease(ctx, sources, u.latestTagFromSource, "release metadata failed", "no configured release source is reachable")
	if err != nil {
		return Transition{}, releaseSourceFailure(err)
	}
	return u.updateFromResolvedPeers(ctx, resolved, currentVersion)
}

// ErrReleaseSource identifies a failure of the configured release sources:
// reading their metadata, downloading a release or authenticating what they
// serve. A verified local archive installs without them.
var ErrReleaseSource = errors.New("release source failed")

// releaseSourceError marks a failure of the release sources while its
// message stays the cause's.
type releaseSourceError struct{ err error }

func (e releaseSourceError) Error() string   { return e.err.Error() }
func (e releaseSourceError) Unwrap() []error { return []error{e.err, ErrReleaseSource} }

func releaseSourceFailure(err error) error { return releaseSourceError{err: err} }

// resolveLatestRelease reads the latest tag of every configured source through
// latest, which also reports whether a failure leaves its source unreachable,
// and returns the sources that answered; they must name one tag. An
// unreachable source is skipped. failure follows the provider in any other
// failure, and none begins the failure when no source answered.
func resolveLatestRelease(ctx context.Context, sources []ReleaseSource, latest func(context.Context, ReleaseSource) (string, bool, error), failure, none string) ([]resolvedRelease, error) {
	resolved := make([]resolvedRelease, 0, len(sources))
	unreachable := make([]error, 0, len(sources))
	for _, source := range sources {
		if source.empty() {
			continue
		}
		tag, sourceUnreachable, err := latest(ctx, source)
		switch {
		case err == nil:
			resolved = append(resolved, resolvedRelease{Source: source, Tag: tag})
		case sourceUnreachable:
			unreachable = append(unreachable, fmt.Errorf("%s: %w", source.Provider, err))
		default:
			return nil, fmt.Errorf("%s %s: %w", source.Provider, failure, err)
		}
	}
	if len(resolved) == 0 {
		return nil, fmt.Errorf("%s: %w", none, errors.Join(unreachable...))
	}
	for _, candidate := range resolved[1:] {
		if candidate.Tag != resolved[0].Tag {
			return nil, fmt.Errorf("configured release sources disagree on latest tag: %s=%s, %s=%s", resolved[0].Source.Provider, resolved[0].Tag, candidate.Source.Provider, candidate.Tag)
		}
	}
	return resolved, nil
}

func (u Updater) updateFromResolvedPeers(ctx context.Context, releases []resolvedRelease, currentVersion string) (result Transition, resultErr error) {
	selected := releases[0]
	comparison, err := compareVersions(selected.Tag, currentVersion)
	if err != nil {
		return Transition{}, err
	}
	if comparison == 0 {
		return Transition{State: TransitionCurrent, Version: normalizeVersion(selected.Tag),
			Summary: "already running the latest version " + selected.Tag}, nil
	}
	if comparison < 0 {
		return Transition{}, fmt.Errorf("refusing to replace %s with older release %s", currentVersion, selected.Tag)
	}
	// The replaced program becomes the rollback copy, so a directory at its
	// path stops the update before anything downloads.
	rollback, err := RollbackPath(u.Executable)
	if err != nil {
		return Transition{}, err
	}
	if err := refuseRollbackDirectory(rollback); err != nil {
		return Transition{}, err
	}
	asset := (artifact.Target{OS: u.GOOS, Arch: u.GOARCH}).ArchiveName(normalizeVersion(selected.Tag))
	directory, err := os.MkdirTemp("", "aigw-update-")
	if err != nil {
		return Transition{}, fmt.Errorf("create update workspace: %w", err)
	}
	defer func() {
		if err := robustio.RemoveAll(directory); err != nil {
			cleanupErr := fmt.Errorf("remove update workspace %s: %w", directory, err)
			if result.State != "" {
				cleanupErr = fmt.Errorf("program update completed; %w", cleanupErr)
			}
			resultErr = errors.Join(resultErr, cleanupErr)
		}
	}()
	downloads, err := u.downloadPeerAssets(ctx, releases, asset, directory)
	if err != nil {
		return Transition{}, err
	}
	for _, candidate := range downloads[1:] {
		if candidate.Digest != downloads[0].Digest {
			return Transition{}, releaseSourceFailure(fmt.Errorf("reachable release sources disagree on %s asset bytes: %s != %s", asset, downloads[0].Source.Provider, candidate.Source.Provider))
		}
	}
	archive := downloads[0].Asset
	checksums := filepath.Join(filepath.Dir(archive), "checksums.txt")
	activated, err := u.installPortableArchive(ctx, archive, checksums, normalizeVersion(selected.Tag))
	if !activated {
		return Transition{}, err
	}
	return Transition{State: TransitionUpdated, Version: normalizeVersion(selected.Tag),
		Summary: "updated to " + selected.Tag + " verified from " + releaseProviders(downloads)}, err
}

func (u Updater) downloadPeerAssets(ctx context.Context, releases []resolvedRelease, asset, root string) ([]downloadedRelease, error) {
	downloads := make([]downloadedRelease, 0, len(releases))
	unavailableSources := make([]error, 0, len(releases))
	for _, release := range releases {
		directory, err := os.MkdirTemp(root, string(release.Source.Provider)+"-")
		if err != nil {
			return nil, fmt.Errorf("create peer download directory: %w", err)
		}
		unavailable, err := u.downloadReleaseAssetsFromExactSource(ctx, release.Source, release.Tag, directory, asset, "checksums.txt", "checksums.txt.sig")
		if err != nil {
			if _, local := errors.AsType[downloadDestinationError](err); local {
				return nil, err
			}
			if unavailable {
				unavailableSources = append(unavailableSources, fmt.Errorf("%s: %w", release.Source.Provider, err))
				continue
			}
			return nil, releaseSourceFailure(fmt.Errorf("%s release assets failed: %w", release.Source.Provider, err))
		}
		path := filepath.Join(directory, asset)
		key := u.ReleasePublicKey
		if key == "" {
			key = artifact.BuildReleasePublicKey
		}
		if err := artifact.VerifySignature(filepath.Join(directory, "checksums.txt"), filepath.Join(directory, "checksums.txt.sig"), key); err != nil {
			return nil, releaseSourceFailure(fmt.Errorf("%s release authentication failed: %w", release.Source.Provider, err))
		}
		digest, err := artifact.VerifyChecksum(path, filepath.Join(directory, "checksums.txt"), asset)
		if err != nil {
			return nil, releaseSourceFailure(fmt.Errorf("%s release checksum failed: %w", release.Source.Provider, err))
		}
		downloads = append(downloads, downloadedRelease{Source: release.Source, Asset: path, Digest: digest})
	}
	if len(downloads) == 0 {
		return nil, releaseSourceFailure(fmt.Errorf("all reachable release sources failed while downloading %s: %w", asset, errors.Join(unavailableSources...)))
	}
	return downloads, nil
}

func releaseProviders(downloads []downloadedRelease) string {
	providers := make([]string, 0, len(downloads))
	for _, download := range downloads {
		providers = append(providers, string(download.Source.Provider))
	}
	return strings.Join(providers, " and ")
}

func (u Updater) captureReleaseCommand(ctx context.Context, plan process.Plan) ([]byte, error) {
	output, err := u.Runner.RunCapture(ctx, plan)
	if err != nil {
		return nil, fmt.Errorf("%s failed: %w: %s", plan.Executable, err, strings.TrimSpace(string(output)))
	}
	return output, nil
}
