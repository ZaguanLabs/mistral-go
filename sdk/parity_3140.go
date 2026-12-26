package sdk

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
)

// SelfRevokeAPIKey permanently revokes the API key used for this request.
func (c *MistralClient) SelfRevokeAPIKey() error {
	_, err := c.request(http.MethodPost, nil, "v1/api-keys/self-revoke", false, nil)
	return err
}

func (c *MistralClient) GetMySpendingLimits(dashboardContextKey string) (*GetMySpendingLimitsResponse, error) {
	client, err := c.billingClient(dashboardContextKey)
	if err != nil {
		return nil, err
	}
	return requestTyped[GetMySpendingLimitsResponse](client, http.MethodGet, nil, "v1/billing/spending-limits/me")
}

const destinationsPath = "v1/observability/destinations"

type ListDestinationsParams struct {
	PageSize *int
	Page     *int
	Query    *string
}

func (c *MistralClient) ListDestinations(params *ListDestinationsParams) (*DestinationsResponse, error) {
	if params == nil {
		params = &ListDestinationsParams{}
	}
	page, size := 1, 50
	if params.Page != nil {
		page = *params.Page
	}
	if params.PageSize != nil {
		size = *params.PageSize
	}
	query := queryWithOptionalValues(map[string]any{"page": page, "page_size": size, "q": params.Query})
	return requestTyped[DestinationsResponse](c, http.MethodGet, nil, appendQuery(destinationsPath, query))
}
func (c *MistralClient) CreateDestination(req CreateDestinationRequest) (*ObservabilityDestination, error) {
	return requestTyped[ObservabilityDestination](c, http.MethodPost, req, destinationsPath)
}
func (c *MistralClient) GetDestination(id string) (*ObservabilityDestination, error) {
	return requestTyped[ObservabilityDestination](c, http.MethodGet, nil, destinationsPath+"/"+url.PathEscape(id))
}
func (c *MistralClient) UpdateDestination(id string, req UpdateDestinationRequest) (*ObservabilityDestination, error) {
	return requestTyped[ObservabilityDestination](c, http.MethodPut, req, destinationsPath+"/"+url.PathEscape(id))
}
func (c *MistralClient) DeleteDestination(id string) error {
	_, err := c.request(http.MethodDelete, nil, destinationsPath+"/"+url.PathEscape(id), false, nil)
	return err
}
func (c *MistralClient) DeleteScorer(slug string) error {
	_, err := c.request(http.MethodDelete, nil, "v1/observability/scorers/"+url.PathEscape(slug), false, nil)
	return err
}
func (c *MistralClient) GetScorerVersion(slug string, version int) (*ScorerVersion, error) {
	return requestTyped[ScorerVersion](c, http.MethodGet, nil, "v1/observability/scorers/"+url.PathEscape(slug)+"/versions/"+strconv.Itoa(version))
}
func (c *MistralClient) ListScorerTemplates() (*ListScorerTemplatesResponse, error) {
	return requestTyped[ListScorerTemplatesResponse](c, http.MethodGet, nil, "v1/observability/scorer-templates")
}
func (c *MistralClient) GetScorerTemplate(slug string) (*ScorerTemplate, error) {
	return requestTyped[ScorerTemplate](c, http.MethodGet, nil, "v1/observability/scorer-templates/"+url.PathEscape(slug))
}
func (c *MistralClient) ActivateTrigger(id string) (*Trigger, error) {
	return requestTyped[Trigger](c, http.MethodPost, nil, "v1/triggers/"+url.PathEscape(id)+"/activate")
}
func (c *MistralClient) DeactivateTrigger(id string) (*Trigger, error) {
	return requestTyped[Trigger](c, http.MethodPost, nil, "v1/triggers/"+url.PathEscape(id)+"/deactivate")
}
func (c *MistralClient) SuspendServiceAccount(id string) (*ServiceAccount, error) {
	return requestTyped[ServiceAccount](c, http.MethodPost, nil, "v1/service-accounts/"+url.PathEscape(id)+"/suspend")
}
func (c *MistralClient) ResumeServiceAccount(id string) (*ServiceAccount, error) {
	return requestTyped[ServiceAccount](c, http.MethodPost, nil, "v1/service-accounts/"+url.PathEscape(id)+"/resume")
}
func (c *MistralClient) UpdateManagedIndexDocument(index, id string, fields map[string]any) (*UpdateDocumentResponse, error) {
	if fields == nil {
		return nil, fmt.Errorf("document fields are required")
	}
	return requestTyped[UpdateDocumentResponse](c, http.MethodPatch, fields, managedIndexPath(index)+"/documents/"+url.PathEscape(id))
}
func (c *MistralClient) DeleteManagedIndexDocumentsByFilter(index string, req DeleteDocumentsByFilterRequest) (*DeleteDocumentsByFilterResponse, error) {
	if req.Filter == nil {
		return nil, fmt.Errorf("document filter is required")
	}
	return requestTyped[DeleteDocumentsByFilterResponse](c, http.MethodPost, req, managedIndexPath(index)+"/documents/delete")
}

type StreamRunHistoryParams struct {
	DecodePayloads            bool
	LastEventIDQueryParameter *string
	// LastEventID sets the Last-Event-ID header, which takes precedence over the query parameter.
	LastEventID *string
}

// StreamRunHistory returns history_event, done and error envelopes. Close the stream when finished.
func (c *MistralClient) StreamRunHistory(id string, params *StreamRunHistoryParams) (*EventStream, error) {
	if params == nil {
		params = &StreamRunHistoryParams{}
	}
	client := c.withAccept("text/event-stream")
	if params.LastEventID != nil {
		client.requestHeaders.Set("Last-Event-ID", *params.LastEventID)
	}
	query := queryWithOptionalValues(map[string]any{"decode_payloads": params.DecodePayloads, "last_event_id": params.LastEventIDQueryParameter})
	response, err := client.request(http.MethodGet, nil, appendQuery("v1/workflows/runs/"+url.PathEscape(id)+"/history/stream", query), true, nil)
	if err != nil {
		return nil, err
	}
	return NewEventStream(response.(io.ReadCloser)), nil
}

// MarshalJSON also supplies build settings to workers that still read backend_spec.
func (s DeploymentWorkerSpec) MarshalJSON() ([]byte, error) {
	type wire DeploymentWorkerSpec
	if s.BuildDirectory == nil && s.DockerfilePath == nil && s.Secrets == nil {
		return json.Marshal(wire(s))
	}
	spec, err := structToMap(wire(s))
	if err != nil {
		return nil, err
	}
	if s.Secrets != nil && len(s.Secrets) == 0 {
		spec["secrets"] = []any{}
	}
	backend, ok := spec["backend_spec"].(map[string]any)
	if spec["backend_spec"] == nil {
		backend = map[string]any{"type": "mistral_cloud"}
	} else if !ok {
		return json.Marshal(spec)
	}
	if kind := backend["type"]; kind != nil && kind != "mistral_cloud" && kind != "koyeb" {
		return json.Marshal(spec)
	}
	for _, field := range []string{"build_directory", "dockerfile_path", "secrets"} {
		if value, set := spec[field]; set {
			if old, found := backend[field]; found && !reflect.DeepEqual(old, value) {
				return nil, fmt.Errorf("spec.%s and spec.backend_spec.%s disagree", field, field)
			}
			backend[field] = value
		}
	}
	spec["backend_spec"] = backend
	return json.Marshal(spec)
}
