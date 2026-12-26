package sdk

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
)

const watermarkDetectionPath = "v1/watermarking/detect"

func (c *MistralClient) DetectWatermark(text string) (*DetectionResponse, error) {
	return requestTyped[DetectionResponse](c, http.MethodPost, map[string]string{"text": text}, watermarkDetectionPath)
}

func (c *MistralClient) DetectWatermarkFile(file io.Reader, filename string) (*DetectionResponse, error) {
	if file == nil || filename == "" {
		return nil, fmt.Errorf("a file reader and filename are required")
	}
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", filepath.Base(filename))
	if err != nil {
		return nil, err
	}
	if _, err := io.Copy(part, file); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(c.requestContext(), http.MethodPost, strings.TrimRight(c.endpoint, "/")+"/"+watermarkDetectionPath, &body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("User-Agent", UserAgent)
	resp, err := c.doRequest(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		data, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, err
		}
		return nil, NewMistralAPIError(string(data), resp.StatusCode, resp.Header)
	}

	var result DetectionResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Deprecated: the Python SDK removed evaluation comparisons in 3.14.0.
func (c *MistralClient) CompareEvaluationRuns(evaluationSlug string, request CompareEvaluationRunsRequest) (*EvaluationRunsComparison, error) {
	path := "v1/observability/evaluations_v2/" + url.PathEscape(evaluationSlug) + "/runs/compare"
	return requestTyped[EvaluationRunsComparison](c, http.MethodPost, request, path)
}
