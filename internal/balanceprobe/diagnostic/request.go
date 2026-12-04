package diagnostic

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"aigw-cli/internal/domain"
)

// responseLimit bounds the platform API response that a probe decodes.
const responseLimit = 2 << 20

// GetJSON sends a probe's prepared request through sender and decodes the
// JSON body of its response into target. platform names the API in errors,
// and every value in secrets is redacted from them. A request that receives no
// response is an UnreachableError, a status outside 2xx a StatusError with the
// start of the body, and a body over 2 MiB a failure.
func GetJSON(sender Sender, request *http.Request, platform string, secrets []string, target any) (resultErr error) {
	resp, err := sender.Send(request)
	if err != nil {
		return &UnreachableError{Err: err}
	}
	defer func() { resultErr = errors.Join(resultErr, resp.Body.Close()) }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 4096))
		status := &StatusError{Status: resp.StatusCode}
		return errors.Join(fmt.Errorf("%s platform API returned %w: %s", platform, status, domain.Redact(strings.TrimSpace(string(body)), secrets...)), readErr)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, responseLimit+1))
	if err != nil {
		return err
	}
	if len(body) > responseLimit {
		return fmt.Errorf("%s response exceeds %d bytes", platform, responseLimit)
	}
	return json.Unmarshal(body, target)
}
