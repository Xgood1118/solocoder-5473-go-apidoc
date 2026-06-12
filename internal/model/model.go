package model

import (
	"time"
)

type API struct {
	ID           string
	Path         string
	Method       string
	Summary      string
	Description  string
	Tags         []string
	Params       []Param
	Responses    map[int]Response
	RouterSource string
	HandlerName  string
	HandlerFile  string
	HandlerLine  int
	ChangeStatus ChangeStatus
	SoftDeleted  bool
	DeletedAt    time.Time
	LastScanned  time.Time
}

type Param struct {
	Name        string
	In          string
	Type        string
	Required    bool
	Description string
	Schema      *Schema
}

type Response struct {
	Description string
	Schema      *Schema
}

type Schema struct {
	Name                 string
	Type                 string
	Format               string
	Description          string
	Required             []string
	Properties           map[string]*Schema
	Items                *Schema
	Ref                  string
	AdditionalProperties *Schema
	Enum                 []string
	Min                  *float64
	Max                  *float64
	IsInt64              bool
	IsIDField            bool
}

type ChangeStatus string

const (
	ChangeUnchanged ChangeStatus = "unchanged"
	ChangeAdded     ChangeStatus = "added"
	ChangeModified  ChangeStatus = "modified"
	ChangeDeleted   ChangeStatus = "deleted"
)

type ScanResult struct {
	APIs     []*API
	Schemas  map[string]*Schema
	ScanTime time.Time
}

type Snapshot struct {
	APIs     map[string]*API
	ScanTime time.Time
}

type Stats struct {
	TotalAPIs       int
	CoverageRate    float64
	Warnings        []string
	IncompleteAPIs  []string
}

type Project struct {
	Name        string
	Description string
	Version     string
	BasePath    string
	ScanDir     string
}

type EnumDef struct {
	Type   string
	Values []string
}
