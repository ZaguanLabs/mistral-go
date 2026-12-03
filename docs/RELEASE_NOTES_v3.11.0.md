# Mistral Go SDK v3.11.0

This release targets the official Mistral Python SDK 3.11.0. Use Go 1.26 or newer and import the `github.com/ZaguanLabs/mistral-go/v3` module.

- Request watermarks in chat, speech and realtime speech. Use `DetectWatermark` for text or `DetectWatermarkFile` for media.
- Use `CompareEvaluationRuns` to compare a baseline and candidate runs. Filter records by split with `ListDatasetRecordsWithParams` and use the updated statistics, optimization and retrieval models.
- Select a voice worker with `AudioSessionCreateRequest.WorkerName` and register it with `FetchVoiceWorkerTokenForWorker`. Update speech-to-text turn detection on an existing session.
- Request priority capacity with `RequestedServiceTierPriority` or `RequestedServiceTierFast`. Default telemetry redaction masks card-shaped sequences and preserves UUID groups.

The official PyPI source distribution was verified against its published SHA-256, built with `python -m build` and unpacked under `docs/client-python/`. The offline race suite covers the new REST routes and retains coverage for the existing REST and WebSocket clients. Live requests in the legacy test suite returned HTTP 401 with the configured credentials.
