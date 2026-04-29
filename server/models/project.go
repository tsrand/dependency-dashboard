package models

import "time"

const (
	ColProjectID           = "id"
	ColProjectName         = "name"
	ColProjectOpenSSFScore = "openssf_score"
)

type Version struct {
	Name    string
	Version string
	System  string
}

type ProjectScore struct {
	OpenSSFScore  float32
	ExternalID    string
	LastUpdatedAt time.Time
	LastSyncAt    time.Time
}

type Project struct {
	ID                uint   `gorm:"primaryKey"`
	Name              string `gorm:"index;not null"`
	Version           string
	System            string
	ExternalID        string
	DependenciesCount uint
	OpenSSFScore      float32 `gorm:"column:openssf_score"`
	LastUpdatedAt     time.Time
	LastSyncAt        time.Time
}

func (p *Project) ToDependency() *Dependency {
	return &Dependency{
		// ID:            0,
		// ProjectID:     0,
		Name:          p.Name,
		Version:       p.Version,
		OpenSSFScore:  p.OpenSSFScore,
		LastUpdatedAt: p.LastUpdatedAt,
	}
}
