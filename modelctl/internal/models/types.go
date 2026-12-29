package models

import (
	"github.com/canonical/inference-snaps/modelctl/v2/internal/engines"
)

const (
	capabilityText                  string = "text"
	capabilityVision                string = "vision"
	capabilityTools                 string = "tools"
	capabilityThinking              string = "thinking"
	capabilityDecision              string = "decision"
	capabilityTextEmbedding         string = "text-embedding"
	capabilityTranscription         string = "transcription"
	capabilityRealtimeTranscription string = "realtime-transcription"
)

const (
	formatGGUF        string = "GGUF"
	formatOpenVINOIR  string = "OpenVINO_IR"
	formatCTranslate2 string = "CTranslate2"
	formatMediaTekDLA string = "MediaTek_DLA"
)

type CompatibilityReport struct {
	CompatibleDisk     bool
	RequiredDiskSpace  uint64
	AvailableDiskSpace uint64
	RequiredMemory     uint64
	TotalMemory        uint64
	MissingGpu         bool // the engine needs a GPU, but no suitable one was found
	RequiredVram       uint64
	TotalVram          uint64
}

func (report CompatibilityReport) Compatible() bool {
	return report.CompatibleDisk && !report.MissingGpu && report.RequiredMemory <= report.TotalMemory && report.RequiredVram <= report.TotalVram
}

type ScoredManifest struct {
	Manifest            `yaml:",inline"`
	Score               uint64              `yaml:"score" json:"score"`
	CompatibilityReport CompatibilityReport `yaml:"-" json:"-"`
}

type Manifest struct {
	Name  string `json:"name" yaml:"name"`
	Alias string `json:"alias,omitempty" yaml:"alias,omitempty"`

	Description  string   `json:"description" yaml:"description"`
	ModelCardUrl string   `json:"model-card-url" yaml:"model-card-url"`
	Format       string   `json:"format" yaml:"format"`
	Quantization string   `json:"quantization" yaml:"quantization"`
	Capabilities []string `json:"capabilities" yaml:"capabilities"`

	DiskSize       string   `json:"disk-size" yaml:"disk-size"`
	RequiredMemory string   `json:"required-memory,omitempty" yaml:"required-memory,omitempty"`
	Components     []string `json:"components" yaml:"components"`

	Environment []string `json:"environment" yaml:"environment"`

	Layout map[string]engines.Layout `json:"layout,omitempty" yaml:"layout,omitempty"`
}

func SupportedCapabilities() []string {
	return []string{capabilityText, capabilityVision, capabilityTools, capabilityThinking, capabilityDecision,
		capabilityTextEmbedding, capabilityTranscription, capabilityRealtimeTranscription}
}

func SupportedFormats() []string {
	return []string{formatGGUF, formatOpenVINOIR, formatCTranslate2, formatMediaTekDLA}
}
