package diff

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/yourteam/apidoc/internal/model"
)

func createTestAPI(method, path, summary string) *model.API {
	return &model.API{
		ID:      method + path,
		Method:  method,
		Path:    path,
		Summary: summary,
		Responses: map[int]model.Response{
			200: {Description: "OK"},
		},
	}
}

func TestDiff_Added(t *testing.T) {
	detector := NewDetector()

	api1 := createTestAPI("GET", "/users", "Get users")
	result := detector.Diff([]*model.API{api1})

	assert.Len(t, result.Added, 1)
	assert.Equal(t, model.ChangeAdded, result.Added[0].ChangeStatus)
	assert.Len(t, result.All, 1)
}

func TestDiff_Modified(t *testing.T) {
	detector := NewDetector()

	api1 := createTestAPI("GET", "/users", "Get users")
	detector.Diff([]*model.API{api1})

	api2 := createTestAPI("GET", "/users", "Get all users")
	result := detector.Diff([]*model.API{api2})

	assert.Len(t, result.Modified, 1)
	assert.Equal(t, model.ChangeModified, result.Modified[0].ChangeStatus)
	assert.Equal(t, "Get all users", result.Modified[0].Summary)
}

func TestDiff_Deleted(t *testing.T) {
	detector := NewDetector()

	api1 := createTestAPI("GET", "/users", "Get users")
	detector.Diff([]*model.API{api1})

	result := detector.Diff([]*model.API{})

	assert.Len(t, result.Deleted, 1)
	assert.Equal(t, model.ChangeDeleted, result.Deleted[0].ChangeStatus)
	assert.True(t, result.Deleted[0].SoftDeleted)
	assert.False(t, result.Deleted[0].DeletedAt.IsZero())
	assert.Len(t, result.All, 1)
}

func TestDiff_Unchanged(t *testing.T) {
	detector := NewDetector()

	api1 := createTestAPI("GET", "/users", "Get users")
	detector.Diff([]*model.API{api1})

	api2 := createTestAPI("GET", "/users", "Get users")
	result := detector.Diff([]*model.API{api2})

	assert.Len(t, result.Unchanged, 1)
	assert.Equal(t, model.ChangeUnchanged, result.Unchanged[0].ChangeStatus)
}

func TestDiff_RecoverDeleted(t *testing.T) {
	detector := NewDetector()

	api1 := createTestAPI("GET", "/users", "Get users")
	detector.Diff([]*model.API{api1})

	detector.Diff([]*model.API{})

	api3 := createTestAPI("GET", "/users", "Get users")
	result := detector.Diff([]*model.API{api3})

	assert.Len(t, result.Added, 1)
	assert.Equal(t, model.ChangeAdded, result.Added[0].ChangeStatus)
	assert.False(t, result.Added[0].SoftDeleted)
}

func TestCleanupExpired(t *testing.T) {
	detector := NewDetector()
	detector.softDeleteRetention = 1 * time.Millisecond

	api1 := createTestAPI("GET", "/users", "Get users")
	detector.Diff([]*model.API{api1})

	detector.Diff([]*model.API{})
	assert.Len(t, detector.snapshot, 1)

	time.Sleep(5 * time.Millisecond)
	detector.CleanupExpired()
	assert.Len(t, detector.snapshot, 0)
}

func TestCalculateStats(t *testing.T) {
	completeAPI := createTestAPI("GET", "/users", "Get users")
	incompleteAPI := &model.API{
		ID:         "GET/users",
		Method:     "GET",
		Path:       "/users",
		Summary:    "",
		Responses:  map[int]model.Response{},
	}

	apis := []*model.API{completeAPI, incompleteAPI}
	stats := CalculateStats(apis)

	assert.Equal(t, 2, stats.TotalAPIs)
	assert.Equal(t, 0.5, stats.CoverageRate)
	assert.Len(t, stats.Warnings, 2)
	assert.Len(t, stats.IncompleteAPIs, 1)
}

func TestCalculateStats_SoftDeletedIgnored(t *testing.T) {
	api := createTestAPI("GET", "/users", "Get users")
	api.SoftDeleted = true

	stats := CalculateStats([]*model.API{api})
	assert.Equal(t, 0, stats.TotalAPIs)
	assert.Equal(t, 0.0, stats.CoverageRate)
}
