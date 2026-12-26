// Code generated from official Mistral Python SDK 3.14.0 models. DO NOT EDIT.
package sdk

import (
	"encoding/json"
	"fmt"
	"time"
)

type CreateDestinationRequestProtocol = string
type Currency = string
type DeleteDocumentsByFilterRequestFilter = any
type DestinationsScope = string
type DocumentProcessErrorCode = string
type EqualValue = any
type EvaluationRunFilterInputStatus = string
type EventProgressStatus = string
type EventType = string
type HTTPValidationErrorCode = any
type InValue = any
type LimitAnchor = string
type LimitPeriod = string
type LimitProduct = string
type LimitSource = string
type MetadataFilterValue1 = any
type MetadataFilterValue2 = any
type ModerationContentChunk = any
type ObservabilityDestinationProtocol = string
type ProcessStatus = string
type RecordExecutionStatus = string
type ServiceAccountKind = string
type StreamEventSsePayloadData = any
type SystemParamFilterValue1 = any
type SystemParamFilterValue2 = any
type TempoTraceAttributeValue = any
type TempoTraceScopeKind = string
type TriggerState = string
type UpdateDestinationRequestProtocol = string
type WorkflowExecutionTraceEventsResponseEvent = any
type WorkflowExecutionTraceSummaryAttributesValues = any
type ActiveRecordProgress struct {
	InputRecordID        string `json:"input_record_id"`
	CompletedGenerations *int   `json:"completed_generations,omitempty"`
	FailedGenerations    *int   `json:"failed_generations,omitempty"`
	RunningGenerations   *int   `json:"running_generations,omitempty"`
	TotalGenerations     *int   `json:"total_generations,omitempty"`
}

func (v ActiveRecordProgress) MarshalJSON() ([]byte, error) {
	type wire ActiveRecordProgress
	if v.CompletedGenerations == nil {
		x := int(0)
		v.CompletedGenerations = &x
	}
	if v.FailedGenerations == nil {
		x := int(0)
		v.FailedGenerations = &x
	}
	if v.RunningGenerations == nil {
		x := int(0)
		v.RunningGenerations = &x
	}
	if v.TotalGenerations == nil {
		x := int(1)
		v.TotalGenerations = &x
	}
	return json.Marshal(wire(v))
}

type AmazonConnectDestination struct {
	Type string `json:"type,omitempty"`
}

func (v AmazonConnectDestination) MarshalJSON() ([]byte, error) {
	type wire AmazonConnectDestination
	if v.Type == "" {
		v.Type = "amazon_connect"
	}
	return json.Marshal(wire(v))
}

type BudgetWindow struct {
	Name            string     `json:"name"`
	CountsFor       string     `json:"counts_for"`
	Amount          *float64   `json:"amount"`
	Used            *float64   `json:"used"`
	UsagePercentage float64    `json:"usage_percentage"`
	Included        bool       `json:"included"`
	ResetsAt        *time.Time `json:"resets_at"`
}
type CreateDestinationRequest struct {
	Name          string                           `json:"name"`
	Slug          string                           `json:"slug"`
	Selectors     []PipelineConfigSelector         `json:"selectors"`
	Protocol      CreateDestinationRequestProtocol `json:"protocol"`
	Endpoint      string                           `json:"endpoint"`
	Sampling      *PipelineConfigSampling          `json:"sampling,omitempty"`
	Insecure      *bool                            `json:"insecure,omitempty"`
	Headers       map[string]string                `json:"headers,omitempty"`
	Enabled       *bool                            `json:"enabled,omitempty"`
	WorkspaceID   *string                          `json:"workspace_id,omitempty"`
	ExplicitNulls []string                         `json:"-"`
}

func (v CreateDestinationRequest) MarshalJSON() ([]byte, error) {
	type wire CreateDestinationRequest
	if v.Insecure == nil {
		x := bool(false)
		v.Insecure = &x
	}
	if v.Enabled == nil {
		x := bool(true)
		v.Enabled = &x
	}
	data, err := json.Marshal(wire(v))
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	if v.Headers != nil {
		data, err := json.Marshal(v.Headers)
		if err != nil {
			return nil, err
		}
		fields["headers"] = data
	}
	for _, key := range v.ExplicitNulls {
		switch key {
		case "sampling", "headers", "workspace_id":
			fields[key] = json.RawMessage("null")
		default:
			return nil, fmt.Errorf("field %q does not accept explicit null", key)
		}
	}
	return json.Marshal(fields)
}

type DeleteDocumentsByFilterRequest struct {
	Filter DeleteDocumentsByFilterRequestFilter `json:"filter"`
}
type DeleteDocumentsByFilterResponse struct {
	Matched            int      `json:"matched"`
	DeletedDocumentIds []string `json:"deleted_document_ids"`
	HasMore            bool     `json:"has_more"`
}
type DestinationsResponse struct {
	Destinations PaginatedResultDestination `json:"destinations"`
	Scope        DestinationsScope          `json:"scope"`
}
type ExecutionError struct {
	Code   string `json:"code"`
	Detail string `json:"detail"`
}
type FTModelCard struct {
	ID                          string            `json:"id"`
	Capabilities                ModelCapabilities `json:"capabilities"`
	Job                         string            `json:"job"`
	Root                        string            `json:"root"`
	Object                      *string           `json:"object,omitempty"`
	Created                     *int              `json:"created,omitempty"`
	OwnedBy                     *string           `json:"owned_by,omitempty"`
	Name                        *string           `json:"name,omitempty"`
	Description                 *string           `json:"description,omitempty"`
	MaxContextLength            *int              `json:"max_context_length,omitempty"`
	MaxImages                   *int              `json:"max_images,omitempty"`
	ReasoningEfforts            []string          `json:"reasoning_efforts,omitempty"`
	Aliases                     []string          `json:"aliases,omitempty"`
	Deprecation                 *time.Time        `json:"deprecation,omitempty"`
	DeprecationReplacementModel *string           `json:"deprecation_replacement_model,omitempty"`
	DefaultModelTemperature     *float64          `json:"default_model_temperature,omitempty"`
	Internal                    *bool             `json:"internal,omitempty"`
	BillingModelName            *string           `json:"billing_model_name,omitempty"`
	Type                        string            `json:"type,omitempty"`
	Archived                    *bool             `json:"archived,omitempty"`
}

func (v FTModelCard) MarshalJSON() ([]byte, error) {
	type wire FTModelCard
	if v.Object == nil {
		x := string("model")
		v.Object = &x
	}
	if v.OwnedBy == nil {
		x := string("mistralai")
		v.OwnedBy = &x
	}
	if v.MaxContextLength == nil {
		x := int(32768)
		v.MaxContextLength = &x
	}
	if v.Internal == nil {
		x := bool(false)
		v.Internal = &x
	}
	if v.Type == "" {
		v.Type = "fine-tuned"
	}
	if v.Archived == nil {
		x := bool(false)
		v.Archived = &x
	}
	data, err := json.Marshal(wire(v))
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	if v.ReasoningEfforts != nil {
		data, err := json.Marshal(v.ReasoningEfforts)
		if err != nil {
			return nil, err
		}
		fields["reasoning_efforts"] = data
	}
	if v.Aliases != nil {
		data, err := json.Marshal(v.Aliases)
		if err != nil {
			return nil, err
		}
		fields["aliases"] = data
	}
	return json.Marshal(fields)
}

type File struct {
	FileName    string  `json:"fileName"`
	Content     any     `json:"content"`
	ContentType *string `json:"Content-Type,omitempty"`
}
type GetMySpendingLimitsResponse struct {
	User    *MyUserSpendingLimits    `json:"user"`
	APIKeys []MyAPIKeySpendingLimits `json:"api_keys"`
	Blocked SpendingBlocksByProduct  `json:"blocked"`
}
type HistogramBin struct {
	Start float64 `json:"start"`
	End   float64 `json:"end"`
	Count int     `json:"count"`
}
type ListScorerTemplatesResponse struct {
	Data []ScorerTemplate `json:"data"`
}
type ManagedDeploymentResponse struct {
	ServiceID            string                       `json:"service_id"`
	Name                 string                       `json:"name"`
	Spec                 DeploymentWorkerSpecResponse `json:"spec"`
	Resources            DeploymentResourceConfig     `json:"resources"`
	Status               DeploymentObservedState      `json:"status"`
	CreatedAt            time.Time                    `json:"created_at"`
	UpdatedAt            time.Time                    `json:"updated_at"`
	Stopped              *bool                        `json:"stopped,omitempty"`
	RolloutStatus        *string                      `json:"rollout_status,omitempty"`
	CreatedBy            *string                      `json:"created_by,omitempty"`
	UpdatedBy            *string                      `json:"updated_by,omitempty"`
	DeployedBy           *string                      `json:"deployed_by,omitempty"`
	DeployedAt           *time.Time                   `json:"deployed_at,omitempty"`
	IsHardened           *bool                        `json:"is_hardened,omitempty"`
	RuntimeCredentialID  *string                      `json:"runtime_credential_id,omitempty"`
	RuntimePrincipalType *PrincipalType               `json:"runtime_principal_type,omitempty"`
}

func (v ManagedDeploymentResponse) MarshalJSON() ([]byte, error) {
	type wire ManagedDeploymentResponse
	if v.Stopped == nil {
		x := bool(false)
		v.Stopped = &x
	}
	if v.IsHardened == nil {
		x := bool(false)
		v.IsHardened = &x
	}
	return json.Marshal(wire(v))
}

type MyAPIKeySpendingLimits struct {
	APIKeyID string            `json:"api_key_id"`
	Limits   []MySpendingLimit `json:"limits"`
}
type MySpendingLimit struct {
	ID          string       `json:"id"`
	Source      LimitSource  `json:"source"`
	Product     LimitProduct `json:"product"`
	Period      LimitPeriod  `json:"period"`
	PeriodCount int          `json:"period_count"`
	Anchor      LimitAnchor  `json:"anchor"`
	Amount      int          `json:"amount"`
	Currency    Currency     `json:"currency"`
	Used        float64      `json:"used"`
	ResetsAt    *time.Time   `json:"resets_at"`
	Reached     bool         `json:"reached"`
	UserGroupID *string      `json:"user_group_id"`
	Locked      bool         `json:"locked"`
	Products    []string     `json:"products"`
}
type MyUserSpendingLimits struct {
	Exempt bool              `json:"exempt"`
	Limits []MySpendingLimit `json:"limits"`
}
type ObservabilityDestination struct {
	ID          string                           `json:"id"`
	WorkspaceID string                           `json:"workspace_id"`
	Name        string                           `json:"name"`
	Slug        string                           `json:"slug"`
	Enabled     bool                             `json:"enabled"`
	Selectors   []PipelineConfigSelector         `json:"selectors"`
	Sampling    *PipelineConfigSampling          `json:"sampling"`
	Protocol    ObservabilityDestinationProtocol `json:"protocol"`
	Endpoint    string                           `json:"endpoint"`
	Insecure    bool                             `json:"insecure"`
	HeaderNames []string                         `json:"header_names"`
	CreatedAt   time.Time                        `json:"created_at"`
	UpdatedAt   time.Time                        `json:"updated_at"`
}
type PaginatedResultDestination struct {
	Count    int                        `json:"count"`
	Results  []ObservabilityDestination `json:"results,omitempty"`
	Next     *string                    `json:"next,omitempty"`
	Previous *string                    `json:"previous,omitempty"`
}

func (v PaginatedResultDestination) MarshalJSON() ([]byte, error) {
	type wire PaginatedResultDestination
	data, err := json.Marshal(wire(v))
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	if v.Results != nil {
		data, err := json.Marshal(v.Results)
		if err != nil {
			return nil, err
		}
		fields["results"] = data
	}
	return json.Marshal(fields)
}

type ProcessingStatus struct {
	DocumentID       string                    `json:"document_id"`
	ProcessStatus    ProcessStatus             `json:"process_status"`
	ProcessingStatus string                    `json:"processing_status"`
	ProcessErrorCode *DocumentProcessErrorCode `json:"process_error_code,omitempty"`
}
type RealtimeTranscriptionInputAudioFlushNow struct {
	Type *string `json:"type,omitempty"`
}

func (v RealtimeTranscriptionInputAudioFlushNow) MarshalJSON() ([]byte, error) {
	type wire RealtimeTranscriptionInputAudioFlushNow
	if v.Type == nil {
		x := string("input_audio.flush_now")
		v.Type = &x
	}
	return json.Marshal(wire(v))
}

type RunProgressSnapshot struct {
	CompletedGenerations *int                   `json:"completed_generations,omitempty"`
	FailedGenerations    *int                   `json:"failed_generations,omitempty"`
	RunningGenerations   *int                   `json:"running_generations,omitempty"`
	TotalGenerations     *int                   `json:"total_generations,omitempty"`
	ActiveRecords        []ActiveRecordProgress `json:"active_records,omitempty"`
	ActiveRecordsTotal   *int                   `json:"active_records_total,omitempty"`
}

func (v RunProgressSnapshot) MarshalJSON() ([]byte, error) {
	type wire RunProgressSnapshot
	if v.CompletedGenerations == nil {
		x := int(0)
		v.CompletedGenerations = &x
	}
	if v.FailedGenerations == nil {
		x := int(0)
		v.FailedGenerations = &x
	}
	if v.RunningGenerations == nil {
		x := int(0)
		v.RunningGenerations = &x
	}
	data, err := json.Marshal(wire(v))
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	if v.ActiveRecords != nil {
		data, err := json.Marshal(v.ActiveRecords)
		if err != nil {
			return nil, err
		}
		fields["active_records"] = data
	}
	return json.Marshal(fields)
}

type ScorerTemplate struct {
	Slug         string                   `json:"slug"`
	Name         string                   `json:"name"`
	Description  string                   `json:"description"`
	Config       LlmJudgeConfig           `json:"config"`
	Variables    []ScorerTemplateVariable `json:"variables"`
	SelectorHint *string                  `json:"selector_hint,omitempty"`
}
type ScorerTemplateVariable struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}
type SpendingBlock struct {
	Reason  string              `json:"reason"`
	Message string              `json:"message"`
	Limit   *SpendingBlockLimit `json:"limit"`
}
type SpendingBlockLimit struct {
	Product  string     `json:"product"`
	Period   string     `json:"period"`
	Amount   float64    `json:"amount"`
	Currency string     `json:"currency"`
	ResetsAt *time.Time `json:"resets_at"`
	Locked   bool       `json:"locked"`
}
type SpendingBlocksByProduct struct {
	API  *SpendingBlock `json:"api"`
	Vibe *SpendingBlock `json:"vibe"`
}
type StreamEventSsePayload struct {
	Stream            string                     `json:"stream"`
	Data              StreamEventSsePayloadData  `json:"data"`
	WorkflowContext   StreamEventWorkflowContext `json:"workflow_context"`
	BrokerSequence    int                        `json:"broker_sequence"`
	TimestampUnixNano *int                       `json:"timestamp_unix_nano,omitempty"`
	Timestamp         *time.Time                 `json:"timestamp,omitempty"`
	Metadata          map[string]any             `json:"metadata,omitempty"`
}

func (v StreamEventSsePayload) MarshalJSON() ([]byte, error) {
	type wire StreamEventSsePayload
	data, err := json.Marshal(wire(v))
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	if v.Metadata != nil {
		data, err := json.Marshal(v.Metadata)
		if err != nil {
			return nil, err
		}
		fields["metadata"] = data
	}
	return json.Marshal(fields)
}

type StreamEventWorkflowContext struct {
	Namespace            string  `json:"namespace"`
	WorkflowName         string  `json:"workflow_name"`
	WorkflowExecID       string  `json:"workflow_exec_id"`
	ParentWorkflowExecID *string `json:"parent_workflow_exec_id,omitempty"`
	RootWorkflowExecID   *string `json:"root_workflow_exec_id,omitempty"`
}
type TempoGetTraceResponse struct {
	Batches []TempoTraceBatch `json:"batches,omitempty"`
}

func (v TempoGetTraceResponse) MarshalJSON() ([]byte, error) {
	type wire TempoGetTraceResponse
	data, err := json.Marshal(wire(v))
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	if v.Batches != nil {
		data, err := json.Marshal(v.Batches)
		if err != nil {
			return nil, err
		}
		fields["batches"] = data
	}
	return json.Marshal(fields)
}

type TempoTraceAttribute struct {
	Key   string                   `json:"key"`
	Value TempoTraceAttributeValue `json:"value"`
}
type TempoTraceAttributeArrayContainer struct {
	Values []TempoTraceAttributeArrayElement `json:"values,omitempty"`
}

func (v TempoTraceAttributeArrayContainer) MarshalJSON() ([]byte, error) {
	type wire TempoTraceAttributeArrayContainer
	data, err := json.Marshal(wire(v))
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	if v.Values != nil {
		data, err := json.Marshal(v.Values)
		if err != nil {
			return nil, err
		}
		fields["values"] = data
	}
	return json.Marshal(fields)
}

type TempoTraceAttributeArrayValue struct {
	ArrayValue TempoTraceAttributeArrayContainer `json:"arrayValue"`
}
type TempoTraceAttributeBoolValue struct {
	BoolValue bool `json:"boolValue"`
}
type TempoTraceAttributeIntValue struct {
	IntValue string `json:"intValue"`
}
type TempoTraceAttributeStringValue struct {
	StringValue string `json:"stringValue"`
}
type TempoTraceBatch struct {
	Resource   TempoTraceResource    `json:"resource"`
	ScopeSpans []TempoTraceScopeSpan `json:"scopeSpans,omitempty"`
}

func (v TempoTraceBatch) MarshalJSON() ([]byte, error) {
	type wire TempoTraceBatch
	data, err := json.Marshal(wire(v))
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	if v.ScopeSpans != nil {
		data, err := json.Marshal(v.ScopeSpans)
		if err != nil {
			return nil, err
		}
		fields["scopeSpans"] = data
	}
	return json.Marshal(fields)
}

type TempoTraceEvent struct {
	Name         string                `json:"name"`
	TimeUnixNano string                `json:"timeUnixNano"`
	Attributes   []TempoTraceAttribute `json:"attributes,omitempty"`
}

func (v TempoTraceEvent) MarshalJSON() ([]byte, error) {
	type wire TempoTraceEvent
	data, err := json.Marshal(wire(v))
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	if v.Attributes != nil {
		data, err := json.Marshal(v.Attributes)
		if err != nil {
			return nil, err
		}
		fields["attributes"] = data
	}
	return json.Marshal(fields)
}

type TempoTraceResource struct {
	Attributes []TempoTraceAttribute `json:"attributes,omitempty"`
}

func (v TempoTraceResource) MarshalJSON() ([]byte, error) {
	type wire TempoTraceResource
	data, err := json.Marshal(wire(v))
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	if v.Attributes != nil {
		data, err := json.Marshal(v.Attributes)
		if err != nil {
			return nil, err
		}
		fields["attributes"] = data
	}
	return json.Marshal(fields)
}

type TempoTraceScope struct {
	Name string `json:"name"`
}
type TempoTraceScopeSpan struct {
	Scope TempoTraceScope  `json:"scope"`
	Spans []TempoTraceSpan `json:"spans,omitempty"`
}

func (v TempoTraceScopeSpan) MarshalJSON() ([]byte, error) {
	type wire TempoTraceScopeSpan
	data, err := json.Marshal(wire(v))
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	if v.Spans != nil {
		data, err := json.Marshal(v.Spans)
		if err != nil {
			return nil, err
		}
		fields["spans"] = data
	}
	return json.Marshal(fields)
}

type TempoTraceSpan struct {
	TraceID           string                `json:"traceId"`
	SpanID            string                `json:"spanId"`
	Name              string                `json:"name"`
	Kind              TempoTraceScopeKind   `json:"kind"`
	StartTimeUnixNano string                `json:"startTimeUnixNano"`
	EndTimeUnixNano   string                `json:"endTimeUnixNano"`
	ParentSpanID      *string               `json:"parentSpanId,omitempty"`
	Attributes        []TempoTraceAttribute `json:"attributes,omitempty"`
	Events            []TempoTraceEvent     `json:"events,omitempty"`
}

func (v TempoTraceSpan) MarshalJSON() ([]byte, error) {
	type wire TempoTraceSpan
	data, err := json.Marshal(wire(v))
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	if v.Attributes != nil {
		data, err := json.Marshal(v.Attributes)
		if err != nil {
			return nil, err
		}
		fields["attributes"] = data
	}
	if v.Events != nil {
		data, err := json.Marshal(v.Events)
		if err != nil {
			return nil, err
		}
		fields["events"] = data
	}
	return json.Marshal(fields)
}

type TranscriptionStreamFlushDone struct {
	Type string `json:"type,omitempty"`
}

func (v TranscriptionStreamFlushDone) MarshalJSON() ([]byte, error) {
	type wire TranscriptionStreamFlushDone
	if v.Type == "" {
		v.Type = "transcription.flush_done"
	}
	return json.Marshal(wire(v))
}

type UpdateDestinationRequest struct {
	Name          string                           `json:"name"`
	Slug          string                           `json:"slug"`
	Selectors     []PipelineConfigSelector         `json:"selectors"`
	Protocol      UpdateDestinationRequestProtocol `json:"protocol"`
	Insecure      bool                             `json:"insecure"`
	Endpoint      string                           `json:"endpoint"`
	Enabled       bool                             `json:"enabled"`
	Sampling      *PipelineConfigSampling          `json:"sampling,omitempty"`
	Headers       map[string]string                `json:"headers,omitempty"`
	ExplicitNulls []string                         `json:"-"`
}

func (v UpdateDestinationRequest) MarshalJSON() ([]byte, error) {
	type wire UpdateDestinationRequest
	data, err := json.Marshal(wire(v))
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	if v.Headers != nil {
		data, err := json.Marshal(v.Headers)
		if err != nil {
			return nil, err
		}
		fields["headers"] = data
	}
	for _, key := range v.ExplicitNulls {
		switch key {
		case "sampling", "headers":
			fields[key] = json.RawMessage("null")
		default:
			return nil, fmt.Errorf("field %q does not accept explicit null", key)
		}
	}
	return json.Marshal(fields)
}

type UpdateDocumentResponse struct {
	DocumentID string `json:"document_id"`
	ChunkCount int    `json:"chunk_count"`
}
type WorkflowExecutionProgressTraceEvent struct {
	Name              string                                                    `json:"name"`
	ID                string                                                    `json:"id"`
	TimestampUnixNano int                                                       `json:"timestamp_unix_nano"`
	Attributes        map[string]*WorkflowExecutionTraceSummaryAttributesValues `json:"attributes"`
	StartTimeUnixMs   int                                                       `json:"start_time_unix_ms"`
	Type              *EventType                                                `json:"type,omitempty"`
	Internal          *bool                                                     `json:"internal,omitempty"`
	Status            *EventProgressStatus                                      `json:"status,omitempty"`
	EndTimeUnixMs     *int                                                      `json:"end_time_unix_ms,omitempty"`
	Error             *string                                                   `json:"error,omitempty"`
}

func (v WorkflowExecutionProgressTraceEvent) MarshalJSON() ([]byte, error) {
	type wire WorkflowExecutionProgressTraceEvent
	if v.Internal == nil {
		x := bool(false)
		v.Internal = &x
	}
	return json.Marshal(wire(v))
}

type WorkflowExecutionResponse struct {
	WorkflowName      string                   `json:"workflow_name"`
	ExecutionID       string                   `json:"execution_id"`
	RootExecutionID   string                   `json:"root_execution_id"`
	Status            *WorkflowExecutionStatus `json:"status"`
	StartTime         time.Time                `json:"start_time"`
	EndTime           *time.Time               `json:"end_time"`
	Result            any                      `json:"result"`
	WorkflowID        *string                  `json:"workflow_id,omitempty"`
	DeploymentName    *string                  `json:"deployment_name,omitempty"`
	ParentExecutionID *string                  `json:"parent_execution_id,omitempty"`
	RunID             *string                  `json:"run_id,omitempty"`
	UserID            *string                  `json:"user_id,omitempty"`
	TotalDurationMs   *int                     `json:"total_duration_ms,omitempty"`
	SearchKeys        map[string]*string       `json:"search_keys,omitempty"`
	Error             *ExecutionError          `json:"error,omitempty"`
}

func (v WorkflowExecutionResponse) MarshalJSON() ([]byte, error) {
	type wire WorkflowExecutionResponse
	data, err := json.Marshal(wire(v))
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	if v.SearchKeys != nil {
		data, err := json.Marshal(v.SearchKeys)
		if err != nil {
			return nil, err
		}
		fields["search_keys"] = data
	}
	return json.Marshal(fields)
}

type WorkflowExecutionTraceEvent struct {
	Name              string                                                    `json:"name"`
	ID                string                                                    `json:"id"`
	TimestampUnixNano int                                                       `json:"timestamp_unix_nano"`
	Attributes        map[string]*WorkflowExecutionTraceSummaryAttributesValues `json:"attributes"`
	Type              *EventType                                                `json:"type,omitempty"`
	Internal          *bool                                                     `json:"internal,omitempty"`
}

func (v WorkflowExecutionTraceEvent) MarshalJSON() ([]byte, error) {
	type wire WorkflowExecutionTraceEvent
	if v.Internal == nil {
		x := bool(false)
		v.Internal = &x
	}
	return json.Marshal(wire(v))
}

type WorkflowExecutionTraceEventsResponse struct {
	WorkflowName      string                                      `json:"workflow_name"`
	ExecutionID       string                                      `json:"execution_id"`
	RootExecutionID   string                                      `json:"root_execution_id"`
	Status            *WorkflowExecutionStatus                    `json:"status"`
	StartTime         time.Time                                   `json:"start_time"`
	EndTime           *time.Time                                  `json:"end_time"`
	Result            any                                         `json:"result"`
	WorkflowID        *string                                     `json:"workflow_id,omitempty"`
	DeploymentName    *string                                     `json:"deployment_name,omitempty"`
	ParentExecutionID *string                                     `json:"parent_execution_id,omitempty"`
	RunID             *string                                     `json:"run_id,omitempty"`
	UserID            *string                                     `json:"user_id,omitempty"`
	TotalDurationMs   *int                                        `json:"total_duration_ms,omitempty"`
	SearchKeys        map[string]*string                          `json:"search_keys,omitempty"`
	Error             *ExecutionError                             `json:"error,omitempty"`
	Events            []WorkflowExecutionTraceEventsResponseEvent `json:"events,omitempty"`
}

func (v WorkflowExecutionTraceEventsResponse) MarshalJSON() ([]byte, error) {
	type wire WorkflowExecutionTraceEventsResponse
	data, err := json.Marshal(wire(v))
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	if v.SearchKeys != nil {
		data, err := json.Marshal(v.SearchKeys)
		if err != nil {
			return nil, err
		}
		fields["search_keys"] = data
	}
	if v.Events != nil {
		data, err := json.Marshal(v.Events)
		if err != nil {
			return nil, err
		}
		fields["events"] = data
	}
	return json.Marshal(fields)
}

type WorkflowExecutionTraceOTelResponse struct {
	WorkflowName      string                   `json:"workflow_name"`
	ExecutionID       string                   `json:"execution_id"`
	RootExecutionID   string                   `json:"root_execution_id"`
	Status            *WorkflowExecutionStatus `json:"status"`
	StartTime         time.Time                `json:"start_time"`
	EndTime           *time.Time               `json:"end_time"`
	Result            any                      `json:"result"`
	DataSource        string                   `json:"data_source"`
	WorkflowID        *string                  `json:"workflow_id,omitempty"`
	DeploymentName    *string                  `json:"deployment_name,omitempty"`
	ParentExecutionID *string                  `json:"parent_execution_id,omitempty"`
	RunID             *string                  `json:"run_id,omitempty"`
	UserID            *string                  `json:"user_id,omitempty"`
	TotalDurationMs   *int                     `json:"total_duration_ms,omitempty"`
	SearchKeys        map[string]*string       `json:"search_keys,omitempty"`
	Error             *ExecutionError          `json:"error,omitempty"`
	OtelTraceID       *string                  `json:"otel_trace_id,omitempty"`
	OtelTraceData     *TempoGetTraceResponse   `json:"otel_trace_data,omitempty"`
}

func (v WorkflowExecutionTraceOTelResponse) MarshalJSON() ([]byte, error) {
	type wire WorkflowExecutionTraceOTelResponse
	data, err := json.Marshal(wire(v))
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	if v.SearchKeys != nil {
		data, err := json.Marshal(v.SearchKeys)
		if err != nil {
			return nil, err
		}
		fields["search_keys"] = data
	}
	return json.Marshal(fields)
}

type WorkflowExecutionTraceSummaryResponse struct {
	WorkflowName      string                             `json:"workflow_name"`
	ExecutionID       string                             `json:"execution_id"`
	RootExecutionID   string                             `json:"root_execution_id"`
	Status            *WorkflowExecutionStatus           `json:"status"`
	StartTime         time.Time                          `json:"start_time"`
	EndTime           *time.Time                         `json:"end_time"`
	Result            any                                `json:"result"`
	WorkflowID        *string                            `json:"workflow_id,omitempty"`
	DeploymentName    *string                            `json:"deployment_name,omitempty"`
	ParentExecutionID *string                            `json:"parent_execution_id,omitempty"`
	RunID             *string                            `json:"run_id,omitempty"`
	UserID            *string                            `json:"user_id,omitempty"`
	TotalDurationMs   *int                               `json:"total_duration_ms,omitempty"`
	SearchKeys        map[string]*string                 `json:"search_keys,omitempty"`
	Error             *ExecutionError                    `json:"error,omitempty"`
	SpanTree          *WorkflowExecutionTraceSummarySpan `json:"span_tree,omitempty"`
}

func (v WorkflowExecutionTraceSummaryResponse) MarshalJSON() ([]byte, error) {
	type wire WorkflowExecutionTraceSummaryResponse
	data, err := json.Marshal(wire(v))
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	if v.SearchKeys != nil {
		data, err := json.Marshal(v.SearchKeys)
		if err != nil {
			return nil, err
		}
		fields["search_keys"] = data
	}
	return json.Marshal(fields)
}

type WorkflowExecutionTraceSummarySpan struct {
	SpanID            string                                                    `json:"span_id"`
	Name              string                                                    `json:"name"`
	StartTimeUnixNano int                                                       `json:"start_time_unix_nano"`
	EndTimeUnixNano   *int                                                      `json:"end_time_unix_nano"`
	Attributes        map[string]*WorkflowExecutionTraceSummaryAttributesValues `json:"attributes"`
	Events            []WorkflowExecutionTraceEvent                             `json:"events"`
	Children          []WorkflowExecutionTraceSummarySpan                       `json:"children,omitempty"`
}

func (v WorkflowExecutionTraceSummarySpan) MarshalJSON() ([]byte, error) {
	type wire WorkflowExecutionTraceSummarySpan
	data, err := json.Marshal(wire(v))
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	if v.Children != nil {
		data, err := json.Marshal(v.Children)
		if err != nil {
			return nil, err
		}
		fields["children"] = data
	}
	return json.Marshal(fields)
}
