# Mistral Go SDK v3.14.0

Targets [Mistral Python 3.14.0](https://pypi.org/project/mistralai/3.14.0/). The module remains `github.com/ZaguanLabs/mistral-go/v3`.

- Manage observability destinations, query scorer templates and versions, set trigger state, search prompts and update or filter-delete managed index documents.
- Suspend and resume service accounts, edit roles, read spending limits and revoke the calling API key. Revocation is permanent.
- Use `StreamRunHistory` with an optional event ID to resume a workflow stream. Flat deployment build options also reach older workers. Conflicting nested options return an error.
- With full workflow encryption, new offloads encrypt both the stored payload and its reference. Existing blobs are unchanged. `EstimateEncodedPayloadSize` estimates sizes without accessing storage. Compression estimates for partially encrypted data include a margin and can vary across implementations.
- `CloseAudioSession` now posts to the close endpoint. Use `DeleteAudioSession` for deletion. Supply candidate languages in transcription requests and use `FlushNow` to receive pending words without ending a realtime stream.
- Filter evaluation runs by lifecycle state or update time and read progress snapshots. The previous comparison method remains available for compatibility with older servers.

All 1,717 rebuilt Python modules matched the published wheel. Verification used local HTTP and WebSocket fixtures and the offline race suite. No live operations were performed.
