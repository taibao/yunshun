// Package model 定义学科与阶段实体及传输对象。
package model

import (
	"time"

	"gorm.io/gorm"
)

// Subject 对应 subject 表。
type Subject struct {
	ID          uint64         `gorm:"column:id;primaryKey"`
	Name        string         `gorm:"column:name"`
	Icon        *string        `gorm:"column:icon"`
	Description *string        `gorm:"column:description"`
	Color       *string        `gorm:"column:color"`
	Sort        int            `gorm:"column:sort"`
	CreatedAt   time.Time      `gorm:"column:created_at"`
	UpdatedAt   time.Time      `gorm:"column:updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"column:deleted_at"`
}

// TableName 指定表名。
func (Subject) TableName() string { return "subject" }

// Catalog 对应 catalog 表。
type Catalog struct {
	ID        uint64         `gorm:"column:id;primaryKey"`
	SubjectID uint64         `gorm:"column:subject_id"`
	Name      string         `gorm:"column:name"`
	Icon      *string        `gorm:"column:icon"`
	Sort      int            `gorm:"column:sort"`
	CreatedAt time.Time      `gorm:"column:created_at"`
	UpdatedAt time.Time      `gorm:"column:updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at"`
}

// TableName 指定表名。
func (Catalog) TableName() string { return "catalog" }

// SubjectRow 是带统计计数的学科查询结果。
type SubjectRow struct {
	Subject
	CatalogCount  int64 `gorm:"column:catalog_count"`
	CourseCount   int64 `gorm:"column:course_count"`
	RouteCount    int64 `gorm:"column:route_count"`
	QuestionCount int64 `gorm:"column:question_count"`
}

// CatalogRow 是带学科名与题目数的阶段查询结果。
type CatalogRow struct {
	Catalog
	SubjectName   string `gorm:"column:subject_name"`
	QuestionCount int64  `gorm:"column:question_count"`
}

// SubjectStats 是统计卡数据。
type SubjectStats struct {
	TotalSubjects  int64 `gorm:"column:total_subjects" json:"totalSubjects"`
	WithCatalogs   int64 `gorm:"column:with_catalogs" json:"withCatalogs"`
	TotalCatalogs  int64 `gorm:"column:total_catalogs" json:"totalCatalogs"`
	TotalQuestions int64 `gorm:"column:total_questions" json:"totalQuestions"`
}

// SubjectDeleteCounts 是删除学科前的关联计数。
type SubjectDeleteCounts struct {
	Catalogs  int64
	Questions int64
	Courses   int64
	Routes    int64
}
