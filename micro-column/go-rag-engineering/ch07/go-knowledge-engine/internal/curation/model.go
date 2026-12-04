package curation

import "time"

const (
	StatusPending  = "pending"
	StatusApproved = "approved"
	StatusRejected = "rejected"
)

// Draft 是提取器生成的知识草稿。
type Draft struct {
	Title   string
	Summary string
	Body    string
}

// Similarity 表示候选与已有文档之间的相似度。
type Similarity struct {
	Path  string  `json:"path"`
	Score float64 `json:"score"`
	Exact bool    `json:"exact"`
}

// Candidate 表示一项待审核的知识变更。
type Candidate struct {
	ID          string       `json:"id"`
	SourcePath  string       `json:"source_path"`
	TargetPath  string       `json:"target_path,omitempty"`
	Title       string       `json:"title"`
	Summary     string       `json:"summary"`
	Content     string       `json:"content"`
	Fingerprint string       `json:"fingerprint"`
	Similar     []Similarity `json:"similar,omitempty"`
	Status      string       `json:"status"`
	CreatedAt   time.Time    `json:"created_at"`
	Reason      string       `json:"reason,omitempty"`
}

// ChangeRecord 表示一次知识变更事件。
type ChangeRecord struct {
	Timestamp   time.Time `json:"timestamp"`
	CandidateID string    `json:"candidate_id"`
	Action      string    `json:"action"`
	SourcePath  string    `json:"source_path"`
	TargetPath  string    `json:"target_path,omitempty"`
	BeforeHash  string    `json:"before_hash,omitempty"`
	AfterHash   string    `json:"after_hash,omitempty"`
	Reason      string    `json:"reason,omitempty"`
}
