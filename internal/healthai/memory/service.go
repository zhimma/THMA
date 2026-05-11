package memory

import (
	"context"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/zhimma/grove/internal/datatype"
	"github.com/zhimma/grove/internal/model"
)

const defaultSearchLimit = 5

type GormService struct {
	db  *gorm.DB
	now func() time.Time
}

func NewService(db *gorm.DB) *GormService {
	return &GormService{
		db:  db,
		now: time.Now,
	}
}

func (s *GormService) CreateCandidate(ctx context.Context, candidate Candidate) error {
	if s == nil || s.db == nil {
		return fmt.Errorf("memory: service not configured")
	}
	if err := validateCandidate(candidate); err != nil {
		return err
	}

	record := model.HealthMemoryCandidate{
		UserID:         strings.TrimSpace(candidate.UserID),
		FamilyMemberID: strings.TrimSpace(candidate.FamilyMemberID),
		MemoryType:     string(candidate.MemoryType),
		Content:        strings.TrimSpace(candidate.Content),
		Evidence:       nonNilEvidence(candidate.Evidence),
		Confidence:     candidate.Confidence,
		SourceType:     strings.TrimSpace(candidate.SourceType),
		SourceID:       strings.TrimSpace(candidate.SourceID),
		Status:         "pending",
	}

	return s.db.WithContext(ctx).Create(&record).Error
}

func (s *GormService) PromoteConfirmed(ctx context.Context, candidateID, confirmerID string) (*Item, error) {
	if s == nil || s.db == nil {
		return nil, fmt.Errorf("memory: service not configured")
	}
	candidateID = strings.TrimSpace(candidateID)
	confirmerID = strings.TrimSpace(confirmerID)
	if candidateID == "" {
		return nil, fmt.Errorf("memory: candidate_id is required")
	}
	if confirmerID == "" {
		return nil, fmt.Errorf("memory: confirmer_id is required")
	}

	var promoted Item
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var candidate model.HealthMemoryCandidate
		if err := tx.Where("id = ?", candidateID).First(&candidate).Error; err != nil {
			return err
		}
		if candidate.Status != "pending" {
			return fmt.Errorf("memory: candidate %s is not pending", candidateID)
		}

		now := s.now()
		item := model.HealthMemoryItem{
			UserID:         candidate.UserID,
			FamilyMemberID: candidate.FamilyMemberID,
			MemoryType:     candidate.MemoryType,
			Content:        candidate.Content,
			Evidence:       nonNilEvidence(candidate.Evidence),
			Confidence:     candidate.Confidence,
			SourceType:     candidate.SourceType,
			SourceID:       candidate.SourceID,
			Status:         "active",
			ValidFrom:      now,
		}
		if err := tx.Create(&item).Error; err != nil {
			return err
		}
		if err := tx.Model(&candidate).Updates(map[string]any{
			"status":      "promoted",
			"reviewed_by": confirmerID,
			"reviewed_at": now,
		}).Error; err != nil {
			return err
		}

		promoted = Item{
			ID:             item.ID,
			UserID:         item.UserID,
			FamilyMemberID: item.FamilyMemberID,
			MemoryType:     MemoryType(item.MemoryType),
			Content:        item.Content,
			Evidence:       item.Evidence,
			ValidFrom:      item.ValidFrom,
			ValidTo:        item.ValidTo,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &promoted, nil
}

func (s *GormService) Search(ctx context.Context, userID, familyMemberID, query string, limit int) ([]Item, error) {
	if s == nil || s.db == nil {
		return nil, fmt.Errorf("memory: service not configured")
	}
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return nil, fmt.Errorf("memory: user_id is required")
	}

	if limit <= 0 {
		limit = defaultSearchLimit
	}

	dbQuery := s.db.WithContext(ctx).
		Model(&model.HealthMemoryItem{}).
		Where("user_id = ? AND status = ?", userID, "active")

	familyMemberID = strings.TrimSpace(familyMemberID)
	if familyMemberID != "" {
		dbQuery = dbQuery.Where("COALESCE(family_member_id, '') = ?", familyMemberID)
	} else {
		dbQuery = dbQuery.Where("family_member_id IS NULL OR family_member_id = ''")
	}

	query = strings.TrimSpace(query)
	if query != "" {
		like := "%" + strings.ToLower(query) + "%"
		dbQuery = dbQuery.Where("LOWER(content) LIKE ? OR LOWER(memory_type) LIKE ?", like, like)
	}

	records := make([]model.HealthMemoryItem, 0)
	if err := dbQuery.Order("updated_at DESC, created_at DESC").Limit(limit).Find(&records).Error; err != nil {
		return nil, err
	}

	items := make([]Item, 0, len(records))
	for _, record := range records {
		items = append(items, Item{
			ID:             record.ID,
			UserID:         record.UserID,
			FamilyMemberID: record.FamilyMemberID,
			MemoryType:     MemoryType(record.MemoryType),
			Content:        record.Content,
			Evidence:       record.Evidence,
			ValidFrom:      record.ValidFrom,
			ValidTo:        record.ValidTo,
		})
	}
	return items, nil
}

func validateCandidate(candidate Candidate) error {
	switch {
	case strings.TrimSpace(candidate.UserID) == "":
		return fmt.Errorf("memory: user_id is required")
	case strings.TrimSpace(candidate.SourceType) == "":
		return fmt.Errorf("memory: source_type is required")
	case candidate.MemoryType == "":
		return fmt.Errorf("memory: memory_type is required")
	case strings.TrimSpace(candidate.Content) == "":
		return fmt.Errorf("memory: content is required")
	default:
		return nil
	}
}

func nonNilEvidence(evidence datatype.JSONMap) datatype.JSONMap {
	if evidence == nil {
		return datatype.JSONMap{}
	}
	return evidence
}
