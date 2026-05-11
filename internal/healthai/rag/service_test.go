package rag

import (
	"context"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/zhimma/grove/internal/datatype"
	"github.com/zhimma/grove/internal/healthai/modelgateway"
	"github.com/zhimma/grove/internal/model"
)

func TestServiceRetrievePersonalScopeIsolation(t *testing.T) {
	db := openRAGTestDB(t)
	gateway := &stubGateway{}
	service := NewService(db, gateway, WithEmbeddingModel("test-embedding"))

	_, err := service.PutDocument(context.Background(), PutDocumentRequest{
		CorpusCode:     "personal-reports",
		CorpusName:     "Personal Reports",
		Scope:          ScopePersonal,
		UserID:         "user-1",
		FamilyMemberID: "member-1",
		Title:          "Blood Routine",
		SourceType:     "medical_document",
		SourceID:       "doc-1",
		Chunks: []ChunkInput{
			{Content: "Hemoglobin is 12.5 and white blood cells are stable."},
		},
		Metadata: datatype.JSONMap{"tag": "lab"},
	})
	require.NoError(t, err)
	require.Equal(t, 1, gateway.embedCalls)

	matched, err := service.Retrieve(context.Background(), RetrievalRequest{
		Scope:          ScopePersonal,
		UserID:         "user-1",
		FamilyMemberID: "member-1",
		CorpusCode:     "personal-reports",
		Query:          "hemoglobin",
		TopK:           5,
	})
	require.NoError(t, err)
	require.Len(t, matched, 1)
	require.Equal(t, "user-1", matched[0].UserID)
	require.Equal(t, "member-1", matched[0].FamilyMemberID)

	otherMember, err := service.Retrieve(context.Background(), RetrievalRequest{
		Scope:          ScopePersonal,
		UserID:         "user-1",
		FamilyMemberID: "member-2",
		CorpusCode:     "personal-reports",
		Query:          "hemoglobin",
		TopK:           5,
	})
	require.NoError(t, err)
	require.Empty(t, otherMember)

	otherUser, err := service.Retrieve(context.Background(), RetrievalRequest{
		Scope:          ScopePersonal,
		UserID:         "user-2",
		FamilyMemberID: "member-1",
		CorpusCode:     "personal-reports",
		Query:          "hemoglobin",
		TopK:           5,
	})
	require.NoError(t, err)
	require.Empty(t, otherUser)
}

func TestServiceRetrievePublicCorpus(t *testing.T) {
	db := openRAGTestDB(t)
	service := NewService(db, modelgateway.MockGateway{}, WithEmbeddingModel("test-embedding"))

	_, err := service.PutDocument(context.Background(), PutDocumentRequest{
		CorpusCode: "public-guides",
		CorpusName: "Public Guides",
		Scope:      ScopePublic,
		Title:      "Diet Guide",
		SourceType: "knowledge_base",
		SourceID:   "guide-1",
		Chunks: []ChunkInput{
			{Content: "Ibuprofen should be taken after meals when appropriate."},
		},
	})
	require.NoError(t, err)

	results, err := service.Retrieve(context.Background(), RetrievalRequest{
		Scope:      ScopePublic,
		CorpusCode: "public-guides",
		Query:      "ibuprofen",
		TopK:       3,
	})
	require.NoError(t, err)
	require.Len(t, results, 1)
	require.Equal(t, "public-guides", results[0].CorpusCode)
}

func openRAGTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(t.TempDir()+"/rag.db"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.RAGCorpus{}, &model.RAGDocument{}, &model.RAGChunk{}))
	return db
}

type stubGateway struct {
	embedCalls int
}

func (g *stubGateway) GenerateText(ctx context.Context, req modelgateway.TextRequest) (modelgateway.TextResponse, error) {
	return modelgateway.TextResponse{}, nil
}

func (g *stubGateway) AnalyzeVision(ctx context.Context, req modelgateway.VisionRequest) (modelgateway.VisionResponse, error) {
	return modelgateway.VisionResponse{}, nil
}

func (g *stubGateway) Embed(ctx context.Context, req modelgateway.EmbeddingRequest) (modelgateway.EmbeddingResponse, error) {
	g.embedCalls++
	vectors := make([][]float32, 0, len(req.Texts))
	for range req.Texts {
		vectors = append(vectors, []float32{0.1, 0.2, 0.3})
	}
	return modelgateway.EmbeddingResponse{Vectors: vectors}, nil
}

func (g *stubGateway) Rerank(ctx context.Context, req modelgateway.RerankRequest) (modelgateway.RerankResponse, error) {
	return modelgateway.RerankResponse{}, nil
}
