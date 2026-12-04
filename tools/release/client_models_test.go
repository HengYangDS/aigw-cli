//go:build client_acceptance

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"aigw-cli/internal/domain"
)

// clientModels serves a native client's two models: the selected model
// through main, and the selection's auxiliary model, when it has one, through
// a responder that requires no effort, because AIGW projects effort for the
// selected model alone. It records each authorized inference request's model
// and the number of tools that it declared, in arrival order.
type clientModels struct {
	main, auxiliary http.Handler
	auxiliaryModel  string
	token           string
	mu              sync.Mutex
	requests        []clientModelRequest
}

// clientModelRequest is one inference request as the fixture received it.
type clientModelRequest struct {
	Model string
	Tools int
}

func newClientModels(protocol domain.EndpointProtocol, main http.Handler, auxiliaryModel, token string) *clientModels {
	models := &clientModels{main: main, auxiliaryModel: auxiliaryModel, token: token}
	if auxiliaryModel != "" {
		models.auxiliary = clientResponseHandler(protocol, map[string]*atomic.Int64{auxiliaryModel: new(atomic.Int64)}, token, "")
	}
	return models
}

func (models *clientModels) ServeHTTP(response http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost || request.Body == nil {
		models.main.ServeHTTP(response, request)
		return
	}
	body, err := io.ReadAll(request.Body)
	if err != nil {
		http.Error(response, "unreadable model request", http.StatusBadRequest)
		return
	}
	request.Body = io.NopCloser(bytes.NewReader(body))
	var input struct {
		Model string            `json:"model"`
		Tools []json.RawMessage `json:"tools"`
	}
	if json.Unmarshal(body, &input) == nil && input.Model != "" && clientFixtureAuthorized(request, models.token) {
		models.mu.Lock()
		models.requests = append(models.requests, clientModelRequest{Model: input.Model, Tools: len(input.Tools)})
		models.mu.Unlock()
	}
	if models.auxiliary != nil && input.Model == models.auxiliaryModel {
		models.auxiliary.ServeHTTP(response, request)
		return
	}
	models.main.ServeHTTP(response, request)
}

// Requests returns the inference requests received so far.
func (models *clientModels) Requests() []clientModelRequest {
	models.mu.Lock()
	defer models.mu.Unlock()
	return slices.Clone(models.requests)
}

// requireAuxiliaryModelServed checks that the fixture answers the auxiliary
// model's stream without the selected model's effort, leaves the selected
// model's turns counted alone, and records both requests.
func requireAuxiliaryModelServed(t *testing.T, protocol domain.EndpointProtocol) {
	t.Helper()
	var completions atomic.Int64
	main := clientResponseHandler(protocol, map[string]*atomic.Int64{"configured-model": &completions}, "synthetic", "high")
	models := newClientModels(protocol, main, "auxiliary-model", "synthetic")
	path, body := streamRequest(protocol, "configured-model")
	withoutEffort := strings.NewReplacer(`"effort":"high"`, `"effort":""`, `"reasoning_effort":"high"`, `"reasoning_effort":""`).Replace(body)
	for _, test := range []struct {
		body   string
		status int
	}{
		{strings.ReplaceAll(withoutEffort, "configured-model", "auxiliary-model"), http.StatusOK},
		{withoutEffort, http.StatusBadRequest},
		{body, http.StatusOK},
	} {
		request := httptest.NewRequest(http.MethodPost, path, strings.NewReader(test.body))
		request.Header.Set("Authorization", "Bearer synthetic")
		response := httptest.NewRecorder()
		models.ServeHTTP(response, request)
		if response.Code != test.status {
			t.Fatalf("%s: status=%d %s", test.body, response.Code, response.Body.String())
		}
	}
	want := []clientModelRequest{{Model: "auxiliary-model"}, {Model: "configured-model"}, {Model: "configured-model"}}
	if got := models.Requests(); completions.Load() != 1 || !slices.Equal(got, want) {
		t.Fatalf("requests %v and %d selected turns, want %v and 1", got, completions.Load(), want)
	}
}

// auxiliaryMarker is the answer that Hermes verification's auxiliary probe
// asks for, and the fixture gives to a request that asks for it.
const auxiliaryMarker = "AIGW_AUX_OK"

// answer is the text that the fixture gives input: the auxiliary marker when
// its messages or input ask for it, and otherwise fallback.
func (input clientInferenceRequest) answer(fallback string) string {
	if bytes.Contains(input.Messages, []byte(auxiliaryMarker)) || bytes.Contains(input.Input, []byte(auxiliaryMarker)) {
		return auxiliaryMarker
	}
	return fallback
}

// TestNativeClientAnswersTheAuxiliaryMarker shows that the fixture gives a
// request that asks for the auxiliary marker that marker, streamed or not, and
// every other request its usual answer.
func TestNativeClientAnswersTheAuxiliaryMarker(t *testing.T) {
	const ask = "Reply with exactly " + auxiliaryMarker + "."
	for _, protocol := range []domain.EndpointProtocol{domain.ProtocolAnthropic, domain.ProtocolResponses, domain.ProtocolChat} {
		t.Run(string(protocol), func(t *testing.T) {
			path, stream := streamRequest(protocol, "configured-model")
			if protocol == domain.ProtocolResponses {
				stream = strings.Replace(stream, `"ping"`, fmt.Sprintf("%q", ask), 1)
			} else {
				stream = strings.Replace(stream, `"stream":true`, fmt.Sprintf(`"stream":true,"messages":[{"role":"user","content":%q}]`, ask), 1)
			}
			plain, err := domain.ModelInferenceRequest(t.Context(), "https://fixture.test/v1", protocol, "synthetic", "configured-model")
			if err != nil {
				t.Fatal(err)
			}
			body, err := io.ReadAll(plain.Body)
			if err != nil {
				t.Fatal(err)
			}
			for _, test := range []struct{ body, want string }{
				{stream, auxiliaryMarker},
				{strings.Replace(string(body), "Reply with exactly pong.", ask, 1), auxiliaryMarker},
				{string(body), "pong"},
			} {
				var completions atomic.Int64
				request := httptest.NewRequest(http.MethodPost, path, strings.NewReader(test.body))
				request.Header.Set("Authorization", "Bearer synthetic")
				response := httptest.NewRecorder()
				clientResponseHandler(protocol, map[string]*atomic.Int64{"configured-model": &completions}, "synthetic", "high").ServeHTTP(response, request)
				if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), fmt.Sprintf("%q", test.want)) {
					t.Fatalf("%s: status=%d, want an answer of %s: %s", test.body, response.Code, test.want, response.Body.String())
				}
			}
		})
	}
}
