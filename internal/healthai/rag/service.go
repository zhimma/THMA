package rag

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/zhimma/grove/internal/datatype"
	"github.com/zhimma/grove/internal/healthai/modelgateway"
	"github.com/zhimma/grove/internal/model"
)

const defaultTopK = 5

type GormService struct {
	db             *gorm.DB
	gateway        modelgateway.Gateway
	embeddingModel string
}

type Option func(*GormService)

func WithEmbeddingModel(name string) Option {
	return func(s *GormService) {
		s.embeddingModel = strings.TrimSpace(name)
	}
}

func NewService(db *gorm.DB, gateway modelgateway.Gateway, opts ...Option) *GormService {
	service := &GormService{
		db:             db,
		gateway:        gateway,
		embeddingModel: "text-embedding-3-small",
	}
	for _, opt := range opts {
		if opt != nil {
			opt(service)
		}
	}
	return service
}

func (s *GormService) PutDocument(ctx context.Context, req PutDocumentRequest) (*Document, error) {
	if s == nil || s.db == nil {
		return nil, fmt.Errorf("rag: service not configured")
	}
	if err := validateScope(req.Scope); err != nil {
		return nil, err
	}

	userID, familyMemberID, err := normalizeScopeOwner(req.Scope, req.UserID, req.FamilyMemberID)
	if err != nil {
		return nil, err
	}
	chunks, err := normalizeChunkInputs(req.Content, req.Chunks)
	if err != nil {
		return nil, err
	}
	if s.gateway == nil {
		return nil, fmt.Errorf("rag: embed gateway is required")
	}

	corpus, err := s.ensureCorpus(ctx, req)
	if err != nil {
		return nil, err
	}

	texts := make([]string, 0, len(chunks))
	for _, chunk := range chunks {
		texts = append(texts, chunk.Content)
	}

	embeddings, err := s.gateway.Embed(ctx, modelgateway.EmbeddingRequest{
		Model: s.embeddingModel,
		Texts: texts,
		Metadata: datatype.JSONMap{
			"corpus_code": req.CorpusCode,
			"scope":       string(req.Scope),
		},
	})
	if err != nil {
		return nil, err
	}
	if len(embeddings.Vectors) > 0 && len(embeddings.Vectors) != len(texts) {
		return nil, fmt.Errorf("rag: embedding count mismatch")
	}

	document := model.RAGDocument{
		CorpusID:       corpus.ID,
		UserID:         userID,
		FamilyMemberID: familyMemberID,
		Title:          strings.TrimSpace(req.Title),
		SourceType:     strings.TrimSpace(req.SourceType),
		SourceID:       strings.TrimSpace(req.SourceID),
		ContentHash:    hashContent(texts),
		Metadata:       nonNilMap(req.Metadata),
	}

	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&document).Error; err != nil {
			return err
		}
		for index, input := range chunks {
			record := model.RAGChunk{
				CorpusID:       corpus.ID,
				DocumentID:     document.ID,
				UserID:         userID,
				FamilyMemberID: familyMemberID,
				ChunkIndex:     index,
				Content:        input.Content,
				EmbeddingModel: s.embeddingModel,
				Metadata:       nonNilMap(input.Metadata),
			}
			if err := tx.Create(&record).Error; err != nil {
				return err
			}
			if len(embeddings.Vectors) == len(chunks) {
				if err := persistVector(tx, record.ID, embeddings.Vectors[index]); err != nil {
					return err
				}
			}
		}
		return nil
	}); err != nil {
		return nil, err
	}

	return &Document{
		ID:             document.ID,
		CorpusCode:     corpus.Code,
		Scope:          req.Scope,
		UserID:         userID,
		FamilyMemberID: familyMemberID,
		Title:          document.Title,
		SourceType:     document.SourceType,
		SourceID:       document.SourceID,
		ChunkCount:     len(chunks),
		Metadata:       document.Metadata,
	}, nil
}

func (s *GormService) Retrieve(ctx context.Context, req RetrievalRequest) ([]Chunk, error) {
	if s == nil || s.db == nil {
		return nil, fmt.Errorf("rag: service not configured")
	}
	if err := validateScope(req.Scope); err != nil {
		return nil, err
	}

	userID, familyMemberID, err := normalizeScopeOwner(req.Scope, req.UserID, req.FamilyMemberID)
	if err != nil {
		return nil, err
	}

	limit := req.TopK
	if limit <= 0 {
		limit = defaultTopK
	}

	if s.db.Dialector.Name() == "postgres" && s.gateway != nil && strings.TrimSpace(req.Query) != "" {
		results, err := s.retrieveByVector(ctx, req, userID, familyMemberID, limit)
		if err == nil && len(results) > 0 {
			return results, nil
		}
	}

	return s.retrieveByText(ctx, req, userID, familyMemberID, limit)
}

func (s *GormService) retrieveByVector(ctx context.Context, req RetrievalRequest, userID, familyMemberID string, limit int) ([]Chunk, error) {
	embedding, err := s.gateway.Embed(ctx, modelgateway.EmbeddingRequest{
		Model: s.embeddingModel,
		Texts: []string{strings.TrimSpace(req.Query)},
		Metadata: datatype.JSONMap{
			"corpus_code": req.CorpusCode,
			"scope":       string(req.Scope),
			"purpose":     "retrieval",
		},
	})
	if err != nil {
		return nil, err
	}
	if len(embedding.Vectors) == 0 || len(embedding.Vectors[0]) == 0 {
		return nil, fmt.Errorf("rag: query embedding is empty")
	}

	vector := formatVector(embedding.Vectors[0])
	query := s.baseChunkQuery(ctx, req, userID, familyMemberID).
		Select("rag_chunks.id, rag_corpora.code AS corpus_code, rag_chunks.document_id, rag_chunks.user_id, rag_chunks.family_member_id, rag_chunks.content, rag_chunks.metadata, 1 - (rag_chunks.embedding <=> ?::vector) AS score", vector).
		Where("rag_chunks.embedding IS NOT NULL")

	rows := make([]chunkRow, 0)
	if err := query.Order(clause.OrderBy{
		Expression: clause.Expr{SQL: "rag_chunks.embedding <=> ?::vector", Vars: []any{vector}},
	}).Limit(limit).Scan(&rows).Error; err != nil {
		return nil, err
	}
	return chunksFromRows(rows), nil
}

func (s *GormService) retrieveByText(ctx context.Context, req RetrievalRequest, userID, familyMemberID string, limit int) ([]Chunk, error) {
	query := s.db.WithContext(ctx).
		Table("rag_chunks").
		Select("rag_chunks.id, rag_corpora.code AS corpus_code, rag_chunks.document_id, rag_chunks.user_id, rag_chunks.family_member_id, rag_chunks.content, rag_chunks.metadata, 0 AS score").
		Joins("JOIN rag_corpora ON rag_corpora.id = rag_chunks.corpus_id").
		Where("rag_chunks.deleted_at IS NULL").
		Where("rag_corpora.deleted_at IS NULL").
		Where("rag_corpora.scope = ?", string(req.Scope))

	if req.CorpusCode != "" {
		query = query.Where("rag_corpora.code = ?", req.CorpusCode)
	}
	if req.Scope == ScopePersonal {
		query = query.Where("rag_chunks.user_id = ? AND rag_chunks.family_member_id = ?", userID, familyMemberID)
	}

	searchTerm := strings.TrimSpace(req.Query)
	if searchTerm != "" {
		like := "%" + strings.ToLower(searchTerm) + "%"
		query = query.Where("LOWER(rag_chunks.content) LIKE ?", like)
	}

	rows := make([]chunkRow, 0)
	if err := query.Order("rag_chunks.created_at DESC, rag_chunks.chunk_index ASC").Limit(limit).Scan(&rows).Error; err != nil {
		return nil, err
	}

	results := chunksFromRows(rows)
	for i := range results {
		results[i].Score = matchScore(searchTerm, results[i].Content)
	}
	sort.SliceStable(results, func(i, j int) bool {
		if results[i].Score == results[j].Score {
			return results[i].ID < results[j].ID
		}
		return results[i].Score > results[j].Score
	})

	return results, nil
}

type chunkRow struct {
	ID             string
	CorpusCode     string
	DocumentID     string
	UserID         string
	FamilyMemberID string
	Content        string
	Score          float64
	Metadata       datatype.JSONMap
}

func (s *GormService) baseChunkQuery(ctx context.Context, req RetrievalRequest, userID, familyMemberID string) *gorm.DB {
	query := s.db.WithContext(ctx).
		Table("rag_chunks").
		Joins("JOIN rag_corpora ON rag_corpora.id = rag_chunks.corpus_id").
		Where("rag_chunks.deleted_at IS NULL").
		Where("rag_corpora.deleted_at IS NULL").
		Where("rag_corpora.scope = ?", string(req.Scope))

	if req.CorpusCode != "" {
		query = query.Where("rag_corpora.code = ?", req.CorpusCode)
	}
	if req.Scope == ScopePersonal {
		query = query.Where("rag_chunks.user_id = ? AND rag_chunks.family_member_id = ?", userID, familyMemberID)
	}
	return query
}

func chunksFromRows(rows []chunkRow) []Chunk {
	results := make([]Chunk, 0, len(rows))
	for _, row := range rows {
		results = append(results, Chunk{
			ID:             row.ID,
			CorpusCode:     row.CorpusCode,
			DocumentID:     row.DocumentID,
			UserID:         row.UserID,
			FamilyMemberID: row.FamilyMemberID,
			Content:        row.Content,
			Score:          row.Score,
			Metadata:       nonNilMap(row.Metadata),
		})
	}
	return results
}

func (s *GormService) ensureCorpus(ctx context.Context, req PutDocumentRequest) (*model.RAGCorpus, error) {
	var corpus model.RAGCorpus
	err := s.db.WithContext(ctx).Where("code = ?", req.CorpusCode).First(&corpus).Error
	switch {
	case err == nil:
		if Scope(corpus.Scope) != req.Scope {
			return nil, fmt.Errorf("rag: corpus %s already exists with scope %s", req.CorpusCode, corpus.Scope)
		}
		return &corpus, nil
	case err != nil && err != gorm.ErrRecordNotFound:
		return nil, err
	}

	corpus = model.RAGCorpus{
		Code:        strings.TrimSpace(req.CorpusCode),
		Name:        strings.TrimSpace(req.CorpusName),
		Scope:       string(req.Scope),
		Description: strings.TrimSpace(req.Description),
		Metadata:    nonNilMap(req.CorpusMetadata),
	}
	if corpus.Code == "" {
		return nil, fmt.Errorf("rag: corpus code is required")
	}
	if corpus.Name == "" {
		corpus.Name = corpus.Code
	}
	if err := s.db.WithContext(ctx).Create(&corpus).Error; err != nil {
		return nil, err
	}
	return &corpus, nil
}

func validateScope(scope Scope) error {
	switch scope {
	case ScopePublic, ScopePersonal, ScopeOrg:
		return nil
	default:
		return fmt.Errorf("rag: invalid scope %q", scope)
	}
}

func normalizeScopeOwner(scope Scope, userID, familyMemberID string) (string, string, error) {
	if scope != ScopePersonal {
		return "", "", nil
	}

	userID = strings.TrimSpace(userID)
	familyMemberID = strings.TrimSpace(familyMemberID)
	if userID == "" || familyMemberID == "" {
		return "", "", fmt.Errorf("rag: personal scope requires user_id and family_member_id")
	}
	return userID, familyMemberID, nil
}

func normalizeChunkInputs(content string, chunks []ChunkInput) ([]ChunkInput, error) {
	if len(chunks) == 0 {
		content = strings.TrimSpace(content)
		if content == "" {
			return nil, fmt.Errorf("rag: content or chunks is required")
		}
		return []ChunkInput{{Content: content}}, nil
	}

	normalized := make([]ChunkInput, 0, len(chunks))
	for _, chunk := range chunks {
		text := strings.TrimSpace(chunk.Content)
		if text == "" {
			continue
		}
		normalized = append(normalized, ChunkInput{
			Content:  text,
			Metadata: nonNilMap(chunk.Metadata),
		})
	}
	if len(normalized) == 0 {
		return nil, fmt.Errorf("rag: at least one non-empty chunk is required")
	}
	return normalized, nil
}

func nonNilMap(values datatype.JSONMap) datatype.JSONMap {
	if values == nil {
		return datatype.JSONMap{}
	}
	return values
}

func hashContent(chunks []string) string {
	sum := sha256.Sum256([]byte(strings.Join(chunks, "\n")))
	return hex.EncodeToString(sum[:])
}

func persistVector(tx *gorm.DB, chunkID string, vector []float32) error {
	if tx.Dialector.Name() != "postgres" || len(vector) == 0 {
		return nil
	}
	return tx.Exec(
		"UPDATE rag_chunks SET embedding = ?::vector WHERE id = ?",
		formatVector(vector),
		chunkID,
	).Error
}

func formatVector(vector []float32) string {
	parts := make([]string, 0, len(vector))
	for _, value := range vector {
		parts = append(parts, strconv.FormatFloat(float64(value), 'f', -1, 32))
	}
	return "[" + strings.Join(parts, ",") + "]"
}

func matchScore(query, content string) float64 {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return 1
	}
	content = strings.ToLower(content)
	if !strings.Contains(content, query) {
		return 0
	}
	return float64(strings.Count(content, query))
}
