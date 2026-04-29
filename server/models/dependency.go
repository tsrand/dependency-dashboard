package models

import "time"

const (
	TableDependency = "dependencies"

	ColDependencyID           = "id"
	ColDependencyName         = "name"
	ColDependencyOpenSSFScore = "openssf_score"
	ColDependencyProjectID    = "project_id"

	SortFieldName  = "Name"
	SortFieldScore = "Score"

	SortFieldTypeASC  = "asc"
	SortFieldTypeDESC = "desc"
)

type Dependency struct {
	ID            uint `gorm:"primaryKey"`
	ProjectID     uint
	Name          string `gorm:"index;not null"`
	Version       string
	OpenSSFScore  float32 `gorm:"column:openssf_score"`
	LastUpdatedAt time.Time
}
