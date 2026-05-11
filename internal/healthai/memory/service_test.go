package memory

import (
	"context"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/zhimma/grove/internal/datatype"
	"github.com/zhimma/grove/internal/model"
)

func TestServiceCreateCandidateAndPromoteConfirmed(t *testing.T) {
	db := openMemoryTestDB(t)
	service := NewService(db)

	err := service.CreateCandidate(context.Background(), Candidate{
		UserID:         "user-1",
		FamilyMemberID: "member-1",
		SourceType:     "report_analysis",
		SourceID:       "trace-1",
		MemoryType:     MemoryAllergy,
		Content:        "Patient is allergic to peanuts.",
		Evidence:       datatype.JSONMap{"material_id": "material-1"},
		Confidence:     0.92,
	})
	require.NoError(t, err)

	var itemCount int64
	require.NoError(t, db.Model(&model.HealthMemoryItem{}).Count(&itemCount).Error)
	require.Zero(t, itemCount)

	beforePromote, err := service.Search(context.Background(), "user-1", "member-1", "peanut", 10)
	require.NoError(t, err)
	require.Empty(t, beforePromote)

	var candidate model.HealthMemoryCandidate
	require.NoError(t, db.Where("source_id = ?", "trace-1").First(&candidate).Error)

	item, err := service.PromoteConfirmed(context.Background(), candidate.ID, "doctor-1")
	require.NoError(t, err)
	require.NotNil(t, item)
	require.Equal(t, "user-1", item.UserID)
	require.Equal(t, "member-1", item.FamilyMemberID)
	require.Equal(t, "Patient is allergic to peanuts.", item.Content)

	require.NoError(t, db.Model(&model.HealthMemoryItem{}).Count(&itemCount).Error)
	require.EqualValues(t, 1, itemCount)

	var refreshed model.HealthMemoryCandidate
	require.NoError(t, db.First(&refreshed, "id = ?", candidate.ID).Error)
	require.Equal(t, "promoted", refreshed.Status)
	require.Equal(t, "doctor-1", refreshed.ReviewedBy)
	require.NotNil(t, refreshed.ReviewedAt)

	results, err := service.Search(context.Background(), "user-1", "member-1", "peanut", 10)
	require.NoError(t, err)
	require.Len(t, results, 1)
	require.Equal(t, item.ID, results[0].ID)

	otherUserResults, err := service.Search(context.Background(), "user-2", "member-1", "peanut", 10)
	require.NoError(t, err)
	require.Empty(t, otherUserResults)
}

func openMemoryTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(t.TempDir()+"/memory.db"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.HealthMemoryCandidate{}, &model.HealthMemoryItem{}))
	return db
}
