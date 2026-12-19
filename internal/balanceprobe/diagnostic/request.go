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

// AccountQuota reads an account's quota, in the platform's units, from the
// user API that new-api and one-api serve, which answers
// {success, message, data: {quota}}. An answer that refuses the query is a
// RefusedError with its redacted message. An answer without success, or a
// successful one without the quota, is not that API's, so it fails without
// being a refusal and its fix points at the probe's settings rather than at
// the credentials; it is never a balance of zero.
func AccountQuota(sender Sender, request *http.Request, platform string, secrets []string) (int64, error) {
	var user struct {
		Success *bool           `json:"success"`
		Message string          `json:"message"`
		Data    json.RawMessage `json:"data"`
	}
	if err := GetJSON(sender, request, platform, secrets, &user); err != nil {
		return 0, err
	}
	// The success field is read before data is parsed: a refusal may carry
	// data in any shape, such as an empty array, and is still a refusal.
	switch {
	case user.Success == nil:
		return 0, fmt.Errorf("%s answered the balance query without its success field; the balance probe's base URL may not be the account API", platform)
	case !*user.Success:
		message := domain.Redact(user.Message, secrets...)
		if strings.TrimSpace(message) == "" {
			message = "no reason given"
		}
		return 0, &RefusedError{Text: platform + " balance query failed: " + message}
	}
	var data struct {
		Quota *int64 `json:"quota"`
	}
	dataText := strings.TrimSpace(string(user.Data))
	if dataText == "" || dataText == "null" || json.Unmarshal(user.Data, &data) != nil || data.Quota == nil {
		return 0, fmt.Errorf("%s answered the balance query without the account's quota; the balance probe's base URL may not be the account API", platform)
	}
	return *data.Quota, nil
}
