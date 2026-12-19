package domain

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
)

// ProbeRequest constructs the authentication request declared by one admitted
// client's endpoint protocol.
func ProbeRequest(ctx context.Context, admission Admission, client, endpoint, token string, protocols ...EndpointProtocol) (*http.Request, error) {
	spec, ok := admission.Spec(client)
	if !ok {
		return nil, fmt.Errorf("unsupported credential validation client %q", client)
	}
	protocol := EndpointProtocol("")
	if len(protocols) > 1 {
		return nil, fmt.Errorf("credential probe requires one protocol")
	}
	if len(protocols) == 1 {
		protocol = protocols[0]
	}
	if protocol == "" && len(spec.EndpointProtocols) == 1 {
		protocol = spec.EndpointProtocols[0]
	}
	if protocol == "" || !slices.Contains(spec.EndpointProtocols, protocol) {
		return nil, fmt.Errorf("client %q requires an admitted endpoint protocol", client)
	}
	return ModelCatalogRequest(ctx, endpoint, protocol, token)
}

// ModelCatalogRequest constructs the authenticated model-catalog request for
// one exact wire protocol. It does not infer model or inference capabilities.
func ModelCatalogRequest(ctx context.Context, endpoint string, protocol EndpointProtocol, token string) (*http.Request, error) {
	if _, known := protocolWires[protocol]; !known {
		return nil, fmt.Errorf("unsupported model catalog protocol %q", protocol)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, modelsEndpoint(endpoint, protocol), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	authenticate(req, protocol, token)
	return req, nil
}

func authenticate(request *http.Request, protocol EndpointProtocol, token string) {
	if wire, known := protocolWires[protocol]; known {
		wire.authenticate(request, token)
	}
}

// CatalogRequestKey identifies the request that ModelCatalogRequest builds
// for one endpoint and protocol, apart from its Token: its URL and the
// authentication scheme that authenticate gives it. Two protocols with one
// key read one catalog, such as Responses and Chat Completions on one URL. A
// protocol that no table entry names names no request.
func CatalogRequestKey(endpoint string, protocol EndpointProtocol) string {
	wire, known := protocolWires[protocol]
	if !known {
		return ""
	}
	return wire.scheme + " " + modelsEndpoint(endpoint, protocol)
}

func modelsEndpoint(endpoint string, protocol EndpointProtocol) string {
	parsed, err := url.Parse(strings.TrimSpace(endpoint))
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		trimmed := strings.TrimRight(endpoint, "/")
		if strings.HasSuffix(trimmed, "/models") {
			return trimmed
		}
		if protocol == ProtocolAnthropic && !strings.HasSuffix(trimmed, "/v1") {
			return trimmed + "/v1/models"
		}
		return trimmed + "/models"
	}
	parsed.Path = strings.TrimRight(parsed.Path, "/")
	if strings.HasSuffix(parsed.Path, "/models") {
		return parsed.String()
	}
	if protocol == ProtocolAnthropic && !strings.HasSuffix(parsed.Path, "/v1") {
		return parsed.JoinPath("/v1/models").String()
	}
	return parsed.JoinPath("/models").String()
}
