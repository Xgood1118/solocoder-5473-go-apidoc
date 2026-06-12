package diff

import (
	"fmt"
	"reflect"
	"time"

	"github.com/yourteam/apidoc/internal/model"
)

type DiffDetector struct {
	snapshot            map[string]*model.API
	softDeleteRetention time.Duration
}

type DiffResult struct {
	Added     []*model.API
	Modified  []*model.API
	Deleted   []*model.API
	Unchanged []*model.API
	All       []*model.API
}

func NewDetector() *DiffDetector {
	return &DiffDetector{
		snapshot:            make(map[string]*model.API),
		softDeleteRetention: 7 * 24 * time.Hour,
	}
}

func (d *DiffDetector) Diff(current []*model.API) *DiffResult {
	result := &DiffResult{
		Added:     make([]*model.API, 0),
		Modified:  make([]*model.API, 0),
		Deleted:   make([]*model.API, 0),
		Unchanged: make([]*model.API, 0),
		All:       make([]*model.API, 0),
	}

	currentMap := make(map[string]*model.API)
	for _, api := range current {
		api.ID = api.Method + api.Path
		currentMap[api.ID] = api
	}

	for id, api := range currentMap {
		if existing, ok := d.snapshot[id]; ok {
			if existing.SoftDeleted {
				api.ChangeStatus = model.ChangeAdded
				api.SoftDeleted = false
				api.DeletedAt = time.Time{}
				result.Added = append(result.Added, api)
			} else if isModified(existing, api) {
				api.ChangeStatus = model.ChangeModified
				result.Modified = append(result.Modified, api)
			} else {
				api.ChangeStatus = model.ChangeUnchanged
				api.SoftDeleted = existing.SoftDeleted
				api.DeletedAt = existing.DeletedAt
				result.Unchanged = append(result.Unchanged, api)
			}
		} else {
			api.ChangeStatus = model.ChangeAdded
			result.Added = append(result.Added, api)
		}
		api.LastScanned = time.Now()
		result.All = append(result.All, api)
	}

	for id, existing := range d.snapshot {
		if _, ok := currentMap[id]; !ok {
			if existing.SoftDeleted {
				if time.Since(existing.DeletedAt) < d.softDeleteRetention {
					result.All = append(result.All, existing)
				}
			} else {
				existing.ChangeStatus = model.ChangeDeleted
				existing.SoftDeleted = true
				existing.DeletedAt = time.Now()
				result.Deleted = append(result.Deleted, existing)
				result.All = append(result.All, existing)
			}
		}
	}

	d.snapshot = make(map[string]*model.API)
	for _, api := range result.All {
		d.snapshot[api.ID] = api
	}

	return result
}

func (d *DiffDetector) CleanupExpired() {
	now := time.Now()
	for id, api := range d.snapshot {
		if api.SoftDeleted && now.Sub(api.DeletedAt) >= d.softDeleteRetention {
			delete(d.snapshot, id)
		}
	}
}

func isModified(old, new *model.API) bool {
	if old.Summary != new.Summary {
		return true
	}
	if old.Description != new.Description {
		return true
	}
	if !reflect.DeepEqual(old.Tags, new.Tags) {
		return true
	}
	if !reflect.DeepEqual(old.Params, new.Params) {
		return true
	}
	if !reflect.DeepEqual(old.Responses, new.Responses) {
		return true
	}
	return false
}

func CalculateStats(apis []*model.API) *model.Stats {
	stats := &model.Stats{
		TotalAPIs:      0,
		CoverageRate:   0,
		Warnings:       make([]string, 0),
		IncompleteAPIs: make([]string, 0),
	}

	completeCount := 0
	incompleteSet := make(map[string]bool)

	for _, api := range apis {
		if api.SoftDeleted {
			continue
		}

		stats.TotalAPIs++

		isComplete := true
		apiID := fmt.Sprintf("%s %s", api.Method, api.Path)

		if api.Summary == "" {
			stats.Warnings = append(stats.Warnings, fmt.Sprintf("[缺少描述] %s: Summary为空", apiID))
			isComplete = false
		}

		if len(api.Responses) == 0 {
			stats.Warnings = append(stats.Warnings, fmt.Sprintf("[缺失响应] %s: 没有响应定义", apiID))
			isComplete = false
		}

		for _, param := range api.Params {
			if param.Description == "" {
				stats.Warnings = append(stats.Warnings, fmt.Sprintf("[缺失参数描述] %s: 参数'%s'缺少描述", apiID, param.Name))
				isComplete = false
			}
		}

		if isComplete {
			completeCount++
		} else if !incompleteSet[apiID] {
			incompleteSet[apiID] = true
			stats.IncompleteAPIs = append(stats.IncompleteAPIs, apiID)
		}
	}

	if stats.TotalAPIs > 0 {
		stats.CoverageRate = float64(completeCount) / float64(stats.TotalAPIs)
	}

	return stats
}
