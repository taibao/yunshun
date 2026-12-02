package model

import "strconv"

// SubjectDTO 是对外学科对象。
type SubjectDTO struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	Icon          *string `json:"icon"`
	Description   *string `json:"description"`
	Color         *string `json:"color"`
	Sort          int     `json:"sort"`
	CatalogCount  int64   `json:"catalogCount"`
	CourseCount   int64   `json:"courseCount"`
	RouteCount    int64   `json:"routeCount"`
	QuestionCount int64   `json:"questionCount"`
}

// SubjectRequest 新增/编辑学科。
type SubjectRequest struct {
	Name        string  `json:"name" binding:"required,min=1,max=100"`
	Icon        *string `json:"icon" binding:"omitempty,max=50"`
	Description *string `json:"description" binding:"omitempty,max=500"`
	Color       *string `json:"color" binding:"omitempty,max=20"`
	Sort        *int    `json:"sort" binding:"omitempty,min=0,max=9999"`
}

// CatalogDTO 是对外阶段对象。
type CatalogDTO struct {
	ID            string  `json:"id"`
	SubjectID     string  `json:"subjectId"`
	SubjectName   string  `json:"subjectName"`
	Name          string  `json:"name"`
	Icon          *string `json:"icon"`
	Sort          int     `json:"sort"`
	QuestionCount int64   `json:"questionCount"`
}

// CatalogCreateRequest 新增阶段。
type CatalogCreateRequest struct {
	Name string  `json:"name" binding:"required,min=1,max=100"`
	Icon *string `json:"icon" binding:"omitempty,max=50"`
	Sort *int    `json:"sort" binding:"omitempty,min=0,max=9999"`
}

// CatalogUpdateRequest 编辑阶段，字段均可选。
type CatalogUpdateRequest struct {
	Name *string `json:"name" binding:"omitempty,min=1,max=100"`
	Icon *string `json:"icon" binding:"omitempty,max=50"`
	Sort *int    `json:"sort" binding:"omitempty,min=0,max=9999"`
}

// CatalogSortRequest 阶段上移/下移。
type CatalogSortRequest struct {
	Direction string `json:"direction" binding:"required,oneof=up down"`
}

// NewSubject 转换学科响应。
func NewSubject(row *SubjectRow) SubjectDTO {
	return SubjectDTO{
		ID:            strconv.FormatUint(row.ID, 10),
		Name:          row.Name,
		Icon:          row.Icon,
		Description:   row.Description,
		Color:         row.Color,
		Sort:          row.Sort,
		CatalogCount:  row.CatalogCount,
		CourseCount:   row.CourseCount,
		RouteCount:    row.RouteCount,
		QuestionCount: row.QuestionCount,
	}
}

// NewCatalog 转换阶段响应。
func NewCatalog(row *CatalogRow) CatalogDTO {
	return CatalogDTO{
		ID:            strconv.FormatUint(row.ID, 10),
		SubjectID:     strconv.FormatUint(row.SubjectID, 10),
		SubjectName:   row.SubjectName,
		Name:          row.Name,
		Icon:          row.Icon,
		Sort:          row.Sort,
		QuestionCount: row.QuestionCount,
	}
}
