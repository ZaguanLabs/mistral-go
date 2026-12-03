package sdk

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func Test3110WatermarkDetection(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/watermarking/detect" || r.Header.Get("Authorization") != "Bearer key" {
			t.Errorf("unexpected watermark request %s %s", r.Method, r.URL.Path)
		}
		if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/") {
			file, info, err := r.FormFile("file")
			if err != nil {
				t.Error(err)
				http.Error(w, "missing file", http.StatusBadRequest)
				return
			}
			defer file.Close()
			data, err := io.ReadAll(file)
			if err != nil || info.Filename != "test.wav" || string(data) != "audio" {
				t.Errorf("unexpected upload: %q %q %v", info.Filename, data, err)
			}
		} else {
			var body map[string]string
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body["text"] != "sample" {
				t.Errorf("unexpected body: %v %v", body, err)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"watermarked":"false","metadata_valid":null,"metadata_reason":"not tested"}`)
	}))
	defer server.Close()
	client := NewMistralClient("key", server.URL, 1, time.Second)
	for _, call := range []func() (*DetectionResponse, error){
		func() (*DetectionResponse, error) { return client.DetectWatermark("sample") },
		func() (*DetectionResponse, error) {
			return client.DetectWatermarkFile(strings.NewReader("audio"), "test.wav")
		},
	} {
		result, err := call()
		if err != nil || result.Watermarked == nil || *result.Watermarked != "false" || result.MetadataValid != nil {
			t.Fatalf("unexpected result %+v, %v", result, err)
		}
	}
}

func Test3110EvaluationAndAudioWire(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		var want, response string
		switch r.URL.EscapedPath() {
		case "/v1/observability/evaluations_v2/team%2Feval/runs/compare":
			want = `"candidate_run_ids":["candidate"]`
			response = `{"baseline":{"id":"base"},"candidates":[{"gate":{"decision":"pass"}}]}`
		case "/v1/observability/datasets/team%2Fdata/records":
			if r.URL.Query().Get("split") != "held out" || r.URL.Query().Get("split_path") != "payload.group" {
				t.Errorf("unexpected split query: %s", r.URL.RawQuery)
			}
			response = "{}"
		case "/v1/audio/sessions":
			want, response = `"worker_name":""`, "{}"
		case "/v1/audio/sessions/session":
			want, response = `"stt":{"turn_detection":null}`, "{}"
		case "/v1/audio/workers/registration-token":
			want = `"worker_name":"worker"`
			response = `{"ws_url":"wss://example.test/worker"}`
		default:
			t.Errorf("unexpected route: %s", r.URL)
			http.NotFound(w, r)
			return
		}
		body, err := io.ReadAll(r.Body)
		if err != nil || !strings.Contains(string(body), want) {
			t.Errorf("unexpected body %s: %v", body, err)
		}
		fmt.Fprint(w, response)
	}))
	defer server.Close()
	client := NewMistralClient("key", server.URL, 1, time.Second)

	comparison, err := client.CompareEvaluationRuns("team/eval", CompareEvaluationRunsRequest{BaselineRunID: "base", CandidateRunIds: []string{"candidate"}})
	if err != nil || comparison.Baseline.ID != "base" || len(comparison.Candidates) != 1 || comparison.Candidates[0].Gate.Decision != "pass" {
		t.Fatalf("unexpected comparison %+v: %v", comparison, err)
	}
	split, splitPath := "held out", "payload.group"
	if _, err := client.ListDatasetRecordsWithParams("team/data", ListDatasetRecordsParams{Split: &split, SplitPath: &splitPath}); err != nil {
		t.Fatal(err)
	}
	empty, named := "", "worker"
	if _, err := client.CreateAudioSession(&AudioSessionCreateRequest{WorkerName: &empty}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.UpdateAudioSession("session", AudioSessionUpdateRequest{STT: &AudioSessionSTTUpdate{ExplicitNulls: []string{"turn_detection"}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.FetchVoiceWorkerTokenForWorker(context.Background(), &named); err != nil {
		t.Fatal(err)
	}
}

func Test3110TelemetryCardRedaction(t *testing.T) {
	input := "card 4111-1111-1111-1111, trace 91b3a78a-0b20-1234-5678-123456789012"
	want := "card [REDACTED], trace 91b3a78a-0b20-1234-5678-123456789012"
	if got := redactCardNumbers(input); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
