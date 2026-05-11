package contextengine

import (
	"context"

	"github.com/zhimma/grove/internal/datatype"
)

type Query struct {
	UserID         string
	FamilyMemberID string
	Intent         string
	Question       string
	Filters        datatype.JSONMap
}

type Result struct {
	StructuredFacts datatype.JSONMap
	MemoryItems     []datatype.JSONMap
	PersonalChunks  []datatype.JSONMap
	PublicChunks    []datatype.JSONMap
	RecentMessages  []datatype.JSONMap
}

type Engine interface {
	Build(ctx context.Context, query Query) (Result, error)
}
