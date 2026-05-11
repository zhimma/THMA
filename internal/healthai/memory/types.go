package memory

import (
	"context"
	"time"

	"github.com/zhimma/grove/internal/datatype"
)

type MemoryType string

const (
	MemoryProfile      MemoryType = "profile"
	MemoryCondition    MemoryType = "condition"
	MemoryMedication   MemoryType = "medication"
	MemoryAllergy      MemoryType = "allergy"
	MemoryMetricSignal MemoryType = "metric_signal"
	MemoryPreference   MemoryType = "preference"
	MemorySummary      MemoryType = "summary"
)

type Candidate struct {
	UserID         string
	FamilyMemberID string
	SourceType     string
	SourceID       string
	MemoryType     MemoryType
	Content        string
	Evidence       datatype.JSONMap
	Confidence     float64
}

type Item struct {
	ID             string
	UserID         string
	FamilyMemberID string
	MemoryType     MemoryType
	Content        string
	Evidence       datatype.JSONMap
	ValidFrom      time.Time
	ValidTo        *time.Time
}

type Service interface {
	CreateCandidate(ctx context.Context, candidate Candidate) error
	PromoteConfirmed(ctx context.Context, candidateID, confirmerID string) (*Item, error)
	Search(ctx context.Context, userID, familyMemberID, query string, limit int) ([]Item, error)
}
