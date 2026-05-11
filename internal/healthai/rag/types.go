package rag

import (
	"context"

	"github.com/zhimma/grove/internal/datatype"
)

type Scope string

const (
	ScopePublic   Scope = "public"
	ScopePersonal Scope = "personal"
	ScopeOrg      Scope = "org"
)

type RetrievalRequest struct {
	UserID         string
	FamilyMemberID string
	Scope          Scope
	CorpusCode     string
	Query          string
	TopK           int
	Filters        datatype.JSONMap
}

type PutDocumentRequest struct {
	CorpusCode     string
	CorpusName     string
	Scope          Scope
	Description    string
	UserID         string
	FamilyMemberID string
	Title          string
	SourceType     string
	SourceID       string
	Content        string
	Chunks         []ChunkInput
	Metadata       datatype.JSONMap
	CorpusMetadata datatype.JSONMap
}

type ChunkInput struct {
	Content  string
	Metadata datatype.JSONMap
}

type Document struct {
	ID             string
	CorpusCode     string
	Scope          Scope
	UserID         string
	FamilyMemberID string
	Title          string
	SourceType     string
	SourceID       string
	ChunkCount     int
	Metadata       datatype.JSONMap
}

type Chunk struct {
	ID             string
	CorpusCode     string
	DocumentID     string
	UserID         string
	FamilyMemberID string
	Content        string
	Score          float64
	Metadata       datatype.JSONMap
}

type Retriever interface {
	Retrieve(ctx context.Context, req RetrievalRequest) ([]Chunk, error)
}

type DocumentWriter interface {
	PutDocument(ctx context.Context, req PutDocumentRequest) (*Document, error)
}
