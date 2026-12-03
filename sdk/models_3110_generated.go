// Code generated from official Mistral Python SDK 3.11.0 models. DO NOT EDIT.
package sdk

import (
	"encoding/json"
	"fmt"
	"time"
)

type AndMatch = any
type ComparabilityCheckCode = string
type ComparisonEvidenceMethod = string
type ComparisonGateDecision = string
type ComparisonGateReasonCode = string
type ComparisonGoalOperator = string
type ComparisonMetricDirection = string
type ComparisonVerdict = string
type ContainsValue = any
type MetadataValid = string
type Mode = string
type NearestNeighbourRetrieverFilter = any
type NotMatch = any
type OrMatch = any
type PassStatisticSpecKind = string
type RRFRetrieverFilter = any
type Threshold = any
type Watermarked = string
type AudioSessionSTTUpdate struct {
	TurnDetection *AudioTurnDetectionConfig `json:"turn_detection,omitempty"`
	ExplicitNulls []string                  `json:"-"`
}

func (v AudioSessionSTTUpdate) MarshalJSON() ([]byte, error) {
	type wire AudioSessionSTTUpdate
	data, err := json.Marshal(wire(v))
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	for _, key := range v.ExplicitNulls {
		switch key {
		case "turn_detection":
			fields[key] = json.RawMessage("null")
		default:
			return nil, fmt.Errorf("field %q does not accept explicit null", key)
		}
	}
	return json.Marshal(fields)
}

type ComparabilityCheck struct {
	Code    ComparabilityCheckCode `json:"code"`
	Message string                 `json:"message"`
}
type CompareEvaluationRunsRequest struct {
	BaselineRunID   string   `json:"baseline_run_id"`
	CandidateRunIds []string `json:"candidate_run_ids"`
}
type ComparedCandidate struct {
	Run           ComparedRun            `json:"run"`
	Summary       string                 `json:"summary"`
	Gate          ComparisonGate         `json:"gate"`
	Comparability []ComparabilityCheck   `json:"comparability"`
	Records       ComparisonRecordCounts `json:"records"`
	Metrics       []ComparisonMetric     `json:"metrics"`
}
type ComparedRun struct {
	ID                string     `json:"id"`
	Name              string     `json:"name"`
	Status            string     `json:"status"`
	Tags              []string   `json:"tags"`
	CreatedAt         *time.Time `json:"created_at"`
	RecordCount       *int       `json:"record_count"`
	FailedRecordCount *int       `json:"failed_record_count"`
	NumGenerations    int        `json:"num_generations"`
}
type ComparisonEvidence struct {
	Pairs          int                       `json:"pairs"`
	Method         *ComparisonEvidenceMethod `json:"method,omitempty"`
	Interval       []*float64                `json:"interval,omitempty"`
	PValue         *float64                  `json:"p_value,omitempty"`
	AdjustedPValue *float64                  `json:"adjusted_p_value,omitempty"`
	Reason         *string                   `json:"reason,omitempty"`
}

func (v ComparisonEvidence) MarshalJSON() ([]byte, error) {
	type wire ComparisonEvidence
	data, err := json.Marshal(wire(v))
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	if v.Interval != nil {
		data, err := json.Marshal(v.Interval)
		if err != nil {
			return nil, err
		}
		fields["interval"] = data
	}
	return json.Marshal(fields)
}

type ComparisonExclusions struct {
	Errors    *int `json:"errors,omitempty"`
	NewErrors *int `json:"new_errors,omitempty"`
	Unscored  *int `json:"unscored,omitempty"`
}

func (v ComparisonExclusions) MarshalJSON() ([]byte, error) {
	type wire ComparisonExclusions
	if v.Errors == nil {
		x := int(0)
		v.Errors = &x
	}
	if v.NewErrors == nil {
		x := int(0)
		v.NewErrors = &x
	}
	if v.Unscored == nil {
		x := int(0)
		v.Unscored = &x
	}
	return json.Marshal(wire(v))
}

type ComparisonFlips struct {
	PassToFail int `json:"pass_to_fail"`
	FailToPass int `json:"fail_to_pass"`
}
type ComparisonGate struct {
	Decision ComparisonGateDecision `json:"decision"`
	Reasons  []ComparisonGateReason `json:"reasons"`
}
type ComparisonGateReason struct {
	Code     ComparisonGateReasonCode `json:"code"`
	Message  string                   `json:"message"`
	MetricID *ComparisonMetricID      `json:"metric_id,omitempty"`
}
type ComparisonGoal struct {
	Baseline  *ComparisonGoalSide `json:"baseline"`
	Candidate *ComparisonGoalSide `json:"candidate"`
	Scope     *string             `json:"scope,omitempty"`
}

func (v ComparisonGoal) MarshalJSON() ([]byte, error) {
	type wire ComparisonGoal
	if v.Scope == nil {
		x := string("whole_run")
		v.Scope = &x
	}
	return json.Marshal(wire(v))
}

type ComparisonGoalRule struct {
	Statistic   string                 `json:"statistic"`
	Operator    ComparisonGoalOperator `json:"operator"`
	Value       *float64               `json:"value,omitempty"`
	Min         *float64               `json:"min,omitempty"`
	Max         *float64               `json:"max,omitempty"`
	MinCoverage *float64               `json:"min_coverage,omitempty"`
}
type ComparisonGoalSide struct {
	Met   *bool                `json:"met"`
	Rules []ComparisonGoalRule `json:"rules"`
}
type ComparisonMetric struct {
	ID           ComparisonMetricID         `json:"id"`
	CountsInGate bool                       `json:"counts_in_gate"`
	Direction    *ComparisonMetricDirection `json:"direction"`
	Baseline     *float64                   `json:"baseline"`
	Candidate    *float64                   `json:"candidate"`
	Delta        *float64                   `json:"delta"`
	Verdict      ComparisonVerdict          `json:"verdict"`
	Evidence     ComparisonEvidence         `json:"evidence"`
	Excluded     ComparisonExclusions       `json:"excluded"`
	Message      string                     `json:"message"`
	Flips        *ComparisonFlips           `json:"flips,omitempty"`
	Goal         *ComparisonGoal            `json:"goal,omitempty"`
}
type ComparisonMetricID struct {
	Evaluator string `json:"evaluator"`
	Statistic string `json:"statistic"`
}
type ComparisonRecordCounts struct {
	Matched         int  `json:"matched"`
	ContentChanged  int  `json:"content_changed"`
	Ambiguous       int  `json:"ambiguous"`
	OnlyInBaseline  int  `json:"only_in_baseline"`
	OnlyInCandidate int  `json:"only_in_candidate"`
	ContentUnknown  *int `json:"content_unknown,omitempty"`
}

func (v ComparisonRecordCounts) MarshalJSON() ([]byte, error) {
	type wire ComparisonRecordCounts
	if v.ContentUnknown == nil {
		x := int(0)
		v.ContentUnknown = &x
	}
	return json.Marshal(wire(v))
}

type Contains struct {
	Field  string          `json:"field"`
	Values []ContainsValue `json:"values"`
	Mode   Mode            `json:"mode"`
	Type   string          `json:"type,omitempty"`
}

func (v Contains) MarshalJSON() ([]byte, error) {
	type wire Contains
	if v.Type == "" {
		v.Type = "contains"
	}
	return json.Marshal(wire(v))
}

type DatasetQuery struct {
	Offset             *int               `json:"offset,omitempty"`
	Limit              *int               `json:"limit,omitempty"`
	RecordIds          []string           `json:"record_ids,omitempty"`
	Split              *DatasetQuerySplit `json:"split,omitempty"`
	DatasetRecordCount *int               `json:"dataset_record_count,omitempty"`
}

func (v DatasetQuery) MarshalJSON() ([]byte, error) {
	type wire DatasetQuery
	data, err := json.Marshal(wire(v))
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	if v.RecordIds != nil {
		data, err := json.Marshal(v.RecordIds)
		if err != nil {
			return nil, err
		}
		fields["record_ids"] = data
	}
	return json.Marshal(fields)
}

type DatasetQuerySplit struct {
	Key         string  `json:"key"`
	Path        *string `json:"path,omitempty"`
	RecordCount *int    `json:"record_count,omitempty"`
}

func (v DatasetQuerySplit) MarshalJSON() ([]byte, error) {
	type wire DatasetQuerySplit
	if v.Path == nil {
		x := string("properties.split")
		v.Path = &x
	}
	return json.Marshal(wire(v))
}

type DetectionResponse struct {
	Watermarked       *Watermarked   `json:"watermarked,omitempty"`
	WatermarkedReason *string        `json:"watermarked_reason,omitempty"`
	MetadataValid     *MetadataValid `json:"metadata_valid,omitempty"`
	MetadataReason    *string        `json:"metadata_reason,omitempty"`
}
type EvaluationRunsComparison struct {
	Baseline   ComparedRun         `json:"baseline"`
	Candidates []ComparedCandidate `json:"candidates"`
}
type PassStatisticSpec struct {
	Kind      PassStatisticSpecKind `json:"kind"`
	Threshold Threshold             `json:"threshold"`
	K         *int                  `json:"k,omitempty"`
	Goal      *GoalSpec             `json:"goal,omitempty"`
}
