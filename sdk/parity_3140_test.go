package sdk

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func Test3140Routes(t *testing.T) {
	for _, tc := range []struct {
		route string
		call  func(*MistralClient) error
	}{
		{"POST /v1/api-keys/self-revoke", func(c *MistralClient) error { return c.SelfRevokeAPIKey() }},
		{"GET /v1/billing/spending-limits/me", func(c *MistralClient) error { _, e := c.GetMySpendingLimits("dashboard"); return e }},
		{"GET /v1/observability/destinations?page=1&page_size=50", func(c *MistralClient) error { _, e := c.ListDestinations(nil); return e }},
		{"POST /v1/observability/destinations", func(c *MistralClient) error {
			_, e := c.CreateDestination(CreateDestinationRequest{Name: "trace"})
			return e
		}},
		{"GET /v1/observability/destinations/a%2Fb", func(c *MistralClient) error { _, e := c.GetDestination("a/b"); return e }},
		{"PUT /v1/observability/destinations/d", func(c *MistralClient) error { _, e := c.UpdateDestination("d", UpdateDestinationRequest{}); return e }},
		{"DELETE /v1/observability/destinations/d", func(c *MistralClient) error { return c.DeleteDestination("d") }},
		{"GET /v1/observability/scorer-templates", func(c *MistralClient) error { _, e := c.ListScorerTemplates(); return e }},
		{"GET /v1/observability/scorer-templates/t", func(c *MistralClient) error { _, e := c.GetScorerTemplate("t"); return e }},
		{"GET /v1/observability/scorers/x/versions/2", func(c *MistralClient) error { _, e := c.GetScorerVersion("x", 2); return e }},
		{"DELETE /v1/observability/scorers/x", func(c *MistralClient) error { return c.DeleteScorer("x") }},
		{"DELETE /v1/audio/sessions/s", func(c *MistralClient) error { return c.DeleteAudioSession("s") }},
		{"POST /v1/triggers/x/activate", func(c *MistralClient) error { _, e := c.ActivateTrigger("x"); return e }},
		{"POST /v1/triggers/x/deactivate", func(c *MistralClient) error { _, e := c.DeactivateTrigger("x"); return e }},
		{"POST /v1/service-accounts/x/suspend", func(c *MistralClient) error { _, e := c.SuspendServiceAccount("x"); return e }},
		{"POST /v1/service-accounts/x/resume", func(c *MistralClient) error { _, e := c.ResumeServiceAccount("x"); return e }},
		{"POST /v1/context/search-indexes/i/documents/delete", func(c *MistralClient) error {
			_, e := c.DeleteManagedIndexDocumentsByFilter("i", DeleteDocumentsByFilterRequest{Filter: map[string]any{"type": "equal"}})
			return e
		}},
		{"PATCH /v1/context/search-indexes/i/documents/a%2Fb", func(c *MistralClient) error {
			_, e := c.UpdateManagedIndexDocument("i", "a/b", map[string]any{"title": "x"})
			var missing *DocumentNotFoundError
			if errors.As(e, &missing) && missing.DocumentID == "a/b" {
				return nil
			}
			return errors.New("expected typed error")
		}},
		{"GET /v2/prompts?search=a+b", func(c *MistralClient) error {
			q := "a b"
			_, e := c.ListPrompts(&RegistryListParams{Search: &q})
			return e
		}},
	} {
		t.Run(tc.route, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if got := r.Method + " " + r.RequestURI; got != tc.route {
					t.Errorf("got %s", got)
				}
				if strings.Contains(tc.route, "billing") && (r.Header.Get("X-Api-Key") != "dashboard" || r.Header.Get("Authorization") != "") {
					t.Error("wrong billing authentication")
				}
				if r.Method == "PATCH" {
					w.WriteHeader(404)
					io.WriteString(w, `{"type":"document_not_found","document_id":"a/b"}`)
					return
				}
				io.WriteString(w, "{}")
			}))
			defer server.Close()
			if err := tc.call(NewMistralClient("test", server.URL, 1, 0)); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func Test3140History(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.RequestURI != "/v1/workflows/runs/one/history/stream?decode_payloads=false&last_event_id=7" || r.Header.Get("Last-Event-ID") != "8" || r.Header.Get("Accept") != "text/event-stream" {
			t.Error(r.RequestURI, r.Header)
		}
		io.WriteString(w, "id: 9\nevent: history_event\ndata: {}\n\nevent: done\ndata: {}\n\n")
	}))
	defer server.Close()
	h, q := "8", "7"
	stream, err := NewMistralClient("test", server.URL, 1, 0).StreamRunHistory("one", &StreamRunHistoryParams{LastEventID: &h, LastEventIDQueryParameter: &q})
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	event, err := stream.Next()
	if err != nil || event.ID != "9" || event.Event != "history_event" {
		t.Fatal(event, err)
	}
}

func Test3140WorkerAndSessionFields(t *testing.T) {
	dir := "src"
	spec := DeploymentWorkerSpec{BuildDirectory: &dir, Secrets: []DeploymentSecretBinding{}}
	data, err := json.Marshal(spec)
	if err != nil || bytes.Count(data, []byte(`"build_directory":"src"`)) != 2 || bytes.Count(data, []byte(`"secrets":[]`)) != 2 {
		t.Fatal(string(data), err)
	}
	spec.BackendSpec = map[string]any{"build_directory": "other"}
	if _, err = json.Marshal(spec); err == nil {
		t.Fatal("conflicting spec accepted")
	}
	roles := []string{}
	data, err = json.Marshal(UpdateServiceAccountRequest{RoleIDs: &roles})
	if err != nil || string(data) != `{"role_ids":[]}` {
		t.Fatal(string(data), err)
	}
	data, err = json.Marshal(RealtimeTranscriptionInputAudioFlushNow{})
	if err != nil || string(data) != `{"type":"input_audio.flush_now"}` {
		t.Fatal(string(data), err)
	}
	if got := buildTranscriptionRequestMap(&TranscriptionRequest{Languages: []string{"en", "es"}}); !reflect.DeepEqual(got["languages"], []string{"en", "es"}) {
		t.Fatal(got)
	}
}

func Test3140EncryptedWorkflowBlob(t *testing.T) {
	ctx := context.Background()
	store := memoryWorkflowStore{}
	c, err := NewMistralClientDefault("x").WithWorkflowEncoding(ctx, WorkflowEncodingConfig{Namespace: "ns", EncryptionMode: "full", MainKeyHex: strings.Repeat("12", 32), BlobStore: store, OffloadMinSizeBytes: 24})
	if err != nil {
		t.Fatal(err)
	}
	size, opts, err := c.EstimateEncodedPayloadSize([]byte(`"sensitive"`), WorkflowSizeOptions{ExecutionID: "foo"})
	if err != nil || len(store) != 0 || !reflect.DeepEqual(opts, []string{"encrypted", "offloaded", "encrypted"}) {
		t.Fatal(size, opts, err)
	}
	for range 2 {
		envelope, err := c.workflowEncoding.encode(ctx, "sensitive", "foo", false, false)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := base64.StdEncoding.DecodeString(envelope["b64payload"].(string))
		if err != nil || len(raw) != size || bytes.Contains(raw, []byte("temporal-payload")) || !reflect.DeepEqual(opts, envelope["encoding_options"]) {
			t.Fatal(len(raw), size, err)
		}
		restored, err := c.workflowEncoding.decode(ctx, envelope)
		if err != nil || restored != "sensitive" {
			t.Fatal(restored, err)
		}
	}
	if len(store) != 1 {
		t.Fatal("duplicate blobs")
	}
	for key, data := range store {
		if !strings.HasPrefix(key, "temporal-payload/ns/foo/hmac-sha256:") || bytes.Contains(data, []byte("sensitive")) {
			t.Fatal("unprotected blob")
		}
	}
}
