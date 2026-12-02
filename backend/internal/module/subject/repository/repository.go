// Package repository 提供学科与阶段的数据访问。
package repository

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"yunshu/backend/internal/module/subject/model"
)

// ErrNoNeighbor 表示已经处于排序边界，没有可交换的相邻项。
var ErrNoNeighbor = errors.New("no neighbor to swap")

const subjectSelect = `SELECT s.*,
	(SELECT COUNT(*) FROM catalog c
		WHERE c.subject_id = s.id AND c.deleted_at IS NULL) AS catalog_count,
	(SELECT COUNT(*) FROM question q
		JOIN catalog c ON c.id = q.catalog_id
		WHERE c.subject_id = s.id AND c.deleted_at IS NULL AND q.deleted_at IS NULL) AS question_count,
	(SELECT COUNT(*) FROM course_subject cs
		JOIN course co ON co.id = cs.course_id
		WHERE cs.subject_id = s.id AND co.deleted_at IS NULL) AS course_count,
	(SELECT COUNT(*) FROM learning_route r
		WHERE r.subject_id = s.id AND r.deleted_at IS NULL) AS route_count
	FROM subject s
	WHERE s.deleted_at IS NULL`

const catalogSelect = `SELECT c.*, s.name AS subject_name,
	(SELECT COUNT(*) FROM question q
		WHERE q.catalog_id = c.id AND q.deleted_at IS NULL) AS question_count
	FROM catalog c
	JOIN subject s ON s.id = c.subject_id AND s.deleted_at IS NULL
	WHERE c.deleted_at IS NULL`

// Repository 是 subject / catalog 的访问层。
type Repository struct {
	db *gorm.DB
}

// New 构造仓储。
func New(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// ListSubjects 分页查询学科及统计计数。
func (r *Repository) ListSubjects(ctx context.Context, keyword string, page, pageSize int) ([]model.SubjectRow, int64, error) {
	countQuery := r.db.WithContext(ctx).Table("subject").Where("deleted_at IS NULL")
	query := subjectSelect
	args := make([]any, 0, 3)
	if keyword != "" {
		query += " AND s.name LIKE ?"
		countQuery = countQuery.Where("name LIKE ?", "%"+keyword+"%")
		args = append(args, "%"+keyword+"%")
	}
	query += " ORDER BY s.sort ASC, s.id ASC LIMIT ? OFFSET ?"
	args = append(args, pageSize, (page-1)*pageSize)

	var total int64
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []model.SubjectRow
	if err := r.db.WithContext(ctx).Raw(query, args...).Scan(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

// GetSubject 查询单个学科及统计计数。
func (r *Repository) GetSubject(ctx context.Context, id uint64) (*model.SubjectRow, error) {
	var row model.SubjectRow
	if err := r.db.WithContext(ctx).Raw(subjectSelect+" AND s.id = ?", id).Scan(&row).Error; err != nil {
		return nil, err
	}
	if row.ID == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &row, nil
}

// Stats 返回学科统计卡数据。
func (r *Repository) Stats(ctx context.Context) (*model.SubjectStats, error) {
	var stats model.SubjectStats
	err := r.db.WithContext(ctx).Raw(`SELECT
		(SELECT COUNT(*) FROM subject WHERE deleted_at IS NULL) AS total_subjects,
		(SELECT COUNT(DISTINCT c.subject_id) FROM catalog c
			JOIN subject s ON s.id = c.subject_id AND s.deleted_at IS NULL
			WHERE c.deleted_at IS NULL) AS with_catalogs,
		(SELECT COUNT(*) FROM catalog c
			JOIN subject s ON s.id = c.subject_id AND s.deleted_at IS NULL
			WHERE c.deleted_at IS NULL) AS total_catalogs,
		(SELECT COUNT(*) FROM question WHERE deleted_at IS NULL) AS total_questions`).Scan(&stats).Error
	return &stats, err
}

// SubjectNameExists 判断学科名是否占用（含逻辑删除记录，P3）。
func (r *Repository) SubjectNameExists(ctx context.Context, name string, excludeID uint64) (bool, error) {
	var count int64
	query := r.db.WithContext(ctx).Unscoped().Model(&model.Subject{}).Where("name = ?", name)
	if excludeID > 0 {
		query = query.Where("id <> ?", excludeID)
	}
	if err := query.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// MaxSubjectSort 返回当前最大排序号。
func (r *Repository) MaxSubjectSort(ctx context.Context) (int, error) {
	var max int
	err := r.db.WithContext(ctx).Model(&model.Subject{}).
		Select("COALESCE(MAX(sort), 0)").Scan(&max).Error
	return max, err
}

// CreateSubject 新增学科。
func (r *Repository) CreateSubject(ctx context.Context, subject *model.Subject) error {
	return r.db.WithContext(ctx).Create(subject).Error
}

// UpdateSubject 编辑学科。
func (r *Repository) UpdateSubject(ctx context.Context, id uint64, fields map[string]any) error {
	return r.db.WithContext(ctx).Model(&model.Subject{}).Where("id = ?", id).Updates(fields).Error
}

// SoftDeleteSubject 逻辑删除学科。
func (r *Repository) SoftDeleteSubject(ctx context.Context, id uint64) error {
	return r.db.WithContext(ctx).Delete(&model.Subject{}, id).Error
}

// SubjectDeleteCounts 统计学科下的关联数据。
func (r *Repository) SubjectDeleteCounts(ctx context.Context, id uint64) (*model.SubjectDeleteCounts, error) {
	var counts model.SubjectDeleteCounts
	err := r.db.WithContext(ctx).Raw(`SELECT
		(SELECT COUNT(*) FROM catalog WHERE subject_id = ? AND deleted_at IS NULL) AS catalogs,
		(SELECT COUNT(*) FROM question q
			JOIN catalog c ON c.id = q.catalog_id
			WHERE c.subject_id = ? AND c.deleted_at IS NULL AND q.deleted_at IS NULL) AS questions,
		(SELECT COUNT(*) FROM course_subject cs
			JOIN course co ON co.id = cs.course_id
			WHERE cs.subject_id = ? AND co.deleted_at IS NULL) AS courses,
		(SELECT COUNT(*) FROM learning_route WHERE subject_id = ? AND deleted_at IS NULL) AS routes`,
		id, id, id, id).Scan(&counts).Error
	return &counts, err
}

// ListCatalogs 分页查询阶段。
func (r *Repository) ListCatalogs(ctx context.Context, subjectID uint64, page, pageSize int) ([]model.CatalogRow, int64, error) {
	countQuery := r.db.WithContext(ctx).Table("catalog c").
		Joins("JOIN subject s ON s.id = c.subject_id AND s.deleted_at IS NULL").
		Where("c.deleted_at IS NULL")
	query := catalogSelect
	args := make([]any, 0, 3)
	if subjectID > 0 {
		query += " AND c.subject_id = ?"
		countQuery = countQuery.Where("c.subject_id = ?", subjectID)
		args = append(args, subjectID)
	}
	query += " ORDER BY s.sort ASC, s.id ASC, c.sort ASC, c.id ASC LIMIT ? OFFSET ?"
	args = append(args, pageSize, (page-1)*pageSize)

	var total int64
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []model.CatalogRow
	if err := r.db.WithContext(ctx).Raw(query, args...).Scan(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

// AllCatalogsBySubject 返回学科下全部阶段，按 sort 排序。
func (r *Repository) AllCatalogsBySubject(ctx context.Context, subjectID uint64) ([]model.CatalogRow, error) {
	var rows []model.CatalogRow
	err := r.db.WithContext(ctx).
		Raw(catalogSelect+" AND c.subject_id = ? ORDER BY c.sort ASC, c.id ASC", subjectID).
		Scan(&rows).Error
	return rows, err
}

// GetCatalog 查询单个阶段。
func (r *Repository) GetCatalog(ctx context.Context, id uint64) (*model.Catalog, error) {
	var catalog model.Catalog
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&catalog).Error; err != nil {
		return nil, err
	}
	return &catalog, nil
}

// GetCatalogRow 查询单个阶段及展示字段。
func (r *Repository) GetCatalogRow(ctx context.Context, id uint64) (*model.CatalogRow, error) {
	var row model.CatalogRow
	if err := r.db.WithContext(ctx).Raw(catalogSelect+" AND c.id = ?", id).Scan(&row).Error; err != nil {
		return nil, err
	}
	if row.ID == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &row, nil
}

// CatalogNameExists 判断学科内阶段名是否占用（含逻辑删除记录）。
func (r *Repository) CatalogNameExists(ctx context.Context, subjectID uint64, name string, excludeID uint64) (bool, error) {
	var count int64
	query := r.db.WithContext(ctx).Unscoped().Model(&model.Catalog{}).
		Where("subject_id = ? AND name = ?", subjectID, name)
	if excludeID > 0 {
		query = query.Where("id <> ?", excludeID)
	}
	if err := query.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// MaxCatalogSort 返回学科内最大排序号。
func (r *Repository) MaxCatalogSort(ctx context.Context, subjectID uint64) (int, error) {
	var max int
	err := r.db.WithContext(ctx).Model(&model.Catalog{}).
		Where("subject_id = ?", subjectID).
		Select("COALESCE(MAX(sort), 0)").Scan(&max).Error
	return max, err
}

// CreateCatalog 新增阶段。
func (r *Repository) CreateCatalog(ctx context.Context, catalog *model.Catalog) error {
	return r.db.WithContext(ctx).Create(catalog).Error
}

// UpdateCatalog 编辑阶段。
func (r *Repository) UpdateCatalog(ctx context.Context, id uint64, fields map[string]any) error {
	return r.db.WithContext(ctx).Model(&model.Catalog{}).Where("id = ?", id).Updates(fields).Error
}

// SoftDeleteCatalog 逻辑删除阶段。
func (r *Repository) SoftDeleteCatalog(ctx context.Context, id uint64) error {
	return r.db.WithContext(ctx).Delete(&model.Catalog{}, id).Error
}

// CatalogQuestionCount 统计阶段下未删除题目数。
func (r *Repository) CatalogQuestionCount(ctx context.Context, id uint64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Table("question").
		Where("catalog_id = ? AND deleted_at IS NULL", id).Count(&count).Error
	return count, err
}

// MoveCatalog 在学科内上移/下移阶段，并重排 sort 为连续序号。
func (r *Repository) MoveCatalog(ctx context.Context, id uint64, direction string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var target model.Catalog
		if err := tx.Where("id = ? AND deleted_at IS NULL", id).First(&target).Error; err != nil {
			return err
		}

		var items []model.Catalog
		if err := tx.Where("subject_id = ? AND deleted_at IS NULL", target.SubjectID).
			Order("sort ASC, id ASC").Find(&items).Error; err != nil {
			return err
		}

		index := -1
		for i := range items {
			if items[i].ID == id {
				index = i
				break
			}
		}
		if index < 0 {
			return gorm.ErrRecordNotFound
		}
		neighbor := index - 1
		if direction == "down" {
			neighbor = index + 1
		}
		if neighbor < 0 || neighbor >= len(items) {
			return ErrNoNeighbor
		}

		items[index], items[neighbor] = items[neighbor], items[index]
		for i := range items {
			if err := tx.Model(&model.Catalog{}).Where("id = ?", items[i].ID).
				UpdateColumn("sort", i+1).Error; err != nil {
				return fmt.Errorf("update sort: %w", err)
			}
		}
		return nil
	})
}

// IsNotFound 判断记录不存在。
func IsNotFound(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}
