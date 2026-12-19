package store

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"time"

	"aigw-cli/internal/domain"
	"aigw-cli/internal/platform"
)

// VerifiedCheckpoint is the secret-free verified snapshot of a configuration
// that a check of every enabled client proved, with the depth that each
// client reached. It is suitable for rollback, not for credential recovery.
type VerifiedCheckpoint struct {
	Config     domain.Config
	Clients    []VerifiedClient
	VerifiedAt time.Time
}

// checkpointDocument is aigw.verified.json: the verified configuration as the
// exact aigw.toml text that it was, the clients and their depths, and the
// time of the check.
type checkpointDocument struct {
	Configuration string           `json:"configuration"`
	Clients       []VerifiedClient `json:"clients"`
	VerifiedAt    time.Time        `json:"verified_at"`
}

// VerifiedClient is one client that a verified snapshot covers and the depth
// of `aigw check` that it reached: client for a completed session, or less
// for a client that cannot run one, such as Claude Desktop.
type VerifiedClient struct {
	Client string `json:"client"`
	Depth  string `json:"depth"`
}

// verifiedDepths are the depths of `aigw check` that a snapshot records.
var verifiedDepths = []string{"local", "endpoint", "model", "client"}

// SaveVerifiedCheckpoint records a completed check of cfg only while cfg
// remains current: view derives the configuration that the check worked from
// out of the stored one, as MatchesConfiguration takes it, and a nil view is
// the stored one itself. It serializes with AIGW mutations, preserves newer
// checkpoints, and compensates observed external configuration changes.
func (s Store) SaveVerifiedCheckpoint(ctx context.Context, cfg domain.Config, clients []VerifiedClient, view func(domain.Config) domain.Config) (resultErr error) {
	if err := validateCheckpointClients(s.admission, clients); err != nil {
		return err
	}
	if err := validateCheckpointEnabledClients(cfg, clients); err != nil {
		return err
	}
	data, err := encodeConfig(cfg)
	if err != nil {
		return err
	}
	unlock, err := s.Lock(ctx)
	if err != nil {
		return err
	}
	defer func() {
		if err := unlock(); err != nil {
			resultErr = errors.Join(resultErr, fmt.Errorf("release checkpoint lock: %w", err))
		}
	}()
	before, err := platform.CaptureFileSnapshot(s.path)
	if err != nil {
		return err
	}
	if !before.Exists {
		return errors.New("configuration is unavailable; verification checkpoint was not saved")
	}
	current, err := decodeTOMLConfig(before.Data, s.admission)
	if err != nil {
		return err
	}
	if view != nil {
		current = view(current)
	}
	equal, err := configurationsEqual(cfg, current)
	if err != nil {
		return err
	}
	if !equal {
		return errors.New("configuration changed during the check; run `aigw check --depth client` again")
	}
	checkpointBefore, err := platform.CaptureFileSnapshot(s.verifiedPath())
	if err != nil {
		return err
	}
	checkpoint := checkpointDocument{
		Configuration: string(data),
		Clients:       append([]VerifiedClient(nil), clients...),
		VerifiedAt:    time.Now().UTC(),
	}
	encoded, err := json.MarshalIndent(checkpoint, "", "  ")
	if err != nil {
		return fmt.Errorf("encode verified checkpoint: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	checkpointAfter, err := writeConfigurationFileIfUnchanged(s.verifiedPath(), checkpointBefore, append(encoded, '\n'), 0o600)
	if err != nil {
		if !errors.Is(err, platform.ErrCommitted) {
			return err
		}
		return errors.Join(err, platform.Restore(s.verifiedPath(), checkpointBefore, checkpointAfter).Err)
	}
	after, err := platform.CaptureFileSnapshot(s.path)
	if err == nil {
		err = s.verifyWrittenConfiguration(cfg, before, after, view)
	}
	if err == nil {
		return nil
	}
	rollbackErr := platform.Restore(s.verifiedPath(), checkpointBefore, checkpointAfter).Err
	return errors.Join(err, rollbackErr)
}

// verifyWrittenConfiguration compares the working configuration after the
// verified snapshot was written. The view also reads client files, which the
// stored TOML does not hold, so the working configuration is compared again
// from the stored data, so a selection changed during the write is not saved
// as verified.
func (s Store) verifyWrittenConfiguration(cfg domain.Config, before, after platform.FileSnapshot, view func(domain.Config) domain.Config) error {
	changed := errors.New("configuration changed while the verified snapshot was written; run `aigw check --depth client` again")
	if !before.Equal(after) {
		return changed
	}
	if view == nil {
		return nil
	}
	working, err := decodeTOMLConfig(before.Data, s.admission)
	if err != nil {
		return errors.Join(changed, err)
	}
	equal, err := configurationsEqual(cfg, view(working))
	if err != nil {
		return errors.Join(changed, err)
	}
	if !equal {
		return changed
	}
	return nil
}

// LoadVerifiedCheckpoint reads the verified snapshot, with the configuration
// that the check proved.
func (s Store) LoadVerifiedCheckpoint() (VerifiedCheckpoint, error) {
	data, err := os.ReadFile(s.verifiedPath())
	if err != nil {
		return VerifiedCheckpoint{}, fmt.Errorf("read verified checkpoint: %w", err)
	}
	return decodeVerifiedCheckpoint(data, s.admission)
}

func decodeVerifiedCheckpoint(data []byte, admission domain.Admission) (VerifiedCheckpoint, error) {
	var checkpoint checkpointDocument
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&checkpoint); err != nil {
		return VerifiedCheckpoint{}, fmt.Errorf("parse verified checkpoint: %w", err)
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return VerifiedCheckpoint{}, errors.New("parse verified checkpoint: expected one complete JSON document")
	}
	if checkpoint.VerifiedAt.IsZero() {
		return VerifiedCheckpoint{}, errors.New("verified checkpoint is incomplete")
	}
	if err := validateCheckpointClients(admission, checkpoint.Clients); err != nil {
		return VerifiedCheckpoint{}, err
	}
	cfg, err := decodeTOMLConfig([]byte(checkpoint.Configuration), admission)
	if err != nil {
		return VerifiedCheckpoint{}, fmt.Errorf("validate verified checkpoint: %w", err)
	}
	if err := validateCheckpointEnabledClients(cfg, checkpoint.Clients); err != nil {
		return VerifiedCheckpoint{}, err
	}
	return VerifiedCheckpoint{Config: cfg, Clients: checkpoint.Clients, VerifiedAt: checkpoint.VerifiedAt}, nil
}

// validateCheckpointEnabledClients requires the recorded clients to be
// exactly the configuration's enabled clients: a checkpoint that omits one
// would restore it as verified, and one that adds a disabled client would
// restore it as enabled.
func validateCheckpointEnabledClients(cfg domain.Config, clients []VerifiedClient) error {
	enabled := cfg.EnabledClientIDs()
	recorded := make(map[string]bool, len(clients))
	for _, client := range clients {
		recorded[client.Client] = true
	}
	if len(enabled) != len(recorded) {
		return errors.New("verified checkpoint's clients are not the configuration's enabled clients")
	}
	for _, client := range enabled {
		if !recorded[client] {
			return errors.New("verified checkpoint's clients are not the configuration's enabled clients")
		}
	}
	return nil
}

func validateCheckpointClients(admission domain.Admission, clients []VerifiedClient) error {
	if len(clients) == 0 {
		return errors.New("verified checkpoint is incomplete: no clients")
	}
	for index, client := range clients {
		if !admission.Admits(client.Client) {
			return fmt.Errorf("verified checkpoint contains unknown client %q", client.Client)
		}
		if slices.ContainsFunc(clients[:index], func(earlier VerifiedClient) bool { return earlier.Client == client.Client }) {
			return fmt.Errorf("verified checkpoint repeats client %q", client.Client)
		}
		if !slices.Contains(verifiedDepths, client.Depth) {
			return fmt.Errorf("verified checkpoint records client %q at no depth of aigw check", client.Client)
		}
	}
	return nil
}
