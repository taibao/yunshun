// Package repository 提供操作日志的数据访问。
package repository

import (
	"context"
	"encoding/json"
	"errors"

	"gorm.io/gorm"

	"yunshu/backend/internal/common/audit"
	"yunshu/backend/internal/module/oplog/model"
)

// Repository 是 operation_log 的 GORM 访问层。
type Repository struct {
	db *gorm.DB
}

// New 构造仓储。
func New(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// Create 写入日志。
func (r *Repository) Create(ctx context.Context, entity *model.OperationLog) error {
	return r.db.WithContext(ctx).Create(entity).Error
}

// List 分页查询日志。
func (r *Repository) List(ctx context.Context, f model.Filter) ([]model.OperationLog, int64, error) {
	query := r.applyFilter(r.db.WithContext(ctx).Model(&model.OperationLog{}), f)

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var items []model.OperationLog
	err := query.Order("created_at DESC, id DESC").
		Offset((f.Page - 1) * f.PageSize).
		Limit(f.PageSize).
		Find(&items).Error
	return items, total, err
}

// ListForExport 导出用查询，不分页。
func (r *Repository) ListForExport(ctx context.Context, f model.Filter, limit int) ([]model.OperationLog, error) {
	var items []model.OperationLog
	err := r.applyFilter(r.db.WithContext(ctx).Model(&model.OperationLog{}), f).
		Order("created_at DESC, id DESC").
		Limit(limit).
		Find(&items).Error
	return items, err
}

// Get 查询日志详情。
func (r *Repository) Get(ctx context.Context, id uint64) (*model.OperationLog, error) {
	var entity model.OperationLog
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&entity).Error; err != nil {
		return nil, err
	}
	return &entity, nil
}

// ListByAdminUser 查询指定操作人的最近日志。
func (r *Repository) ListByAdminUser(ctx context.Context, adminUserID uint64, limit int) ([]audit.LogItem, error) {
	var entities []model.OperationLog
	if err := r.db.WithContext(ctx).
		Where("admin_user_id = ?", adminUserID).
		Order("created_at DESC, id DESC").
		Limit(limit).
		Find(&entities).Error; err != nil {
		return nil, err
	}
	items := make([]audit.LogItem, 0, len(entities))
	for i := range entities {
		items = append(items, model.ToLogItem(&entities[i]))
	}
	return items, nil
}

// ClearWithAudit 在一个事务里清空旧日志并写入清空记录，返回被删除条数（不含新记录）。
func (r *Repository) ClearWithAudit(ctx context.Context, entry audit.Entry) (int64, error) {
	var deleted int64
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.OperationLog{}).Count(&deleted).Error; err != nil {
			return err
		}
		if err := tx.Exec("DELETE FROM operation_log").Error; err != nil {
			return err
		}

		detail, _ := json.Marshal(map[string]int64{"deletedCount": deleted})
		detailStr := string(detail)
		entity := &model.OperationLog{
			AdminUserID:  nullableID(entry.AdminUserID),
			OperatorName: entry.OperatorName,
			Module:       nullableString("log"),
			Action:       "清空操作日志",
			Target:       nullableString("所有操作日志"),
			Detail:       &detailStr,
			IP:           nullableString(entry.IP),
			UserAgent:    nullableString(entry.UserAgent),
		}
		return tx.Create(entity).Error
	})
	return deleted, err
}

// IsNotFound 判断记录不存在。
func IsNotFound(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}

func (r *Repository) applyFilter(query *gorm.DB, f model.Filter) *gorm.DB {
	if f.Keyword != "" {
		like := "%" + f.Keyword + "%"
		query = query.Where("(operator_name LIKE ? OR action LIKE ? OR target LIKE ?)", like, like, like)
	}
	if f.Module != "" {
		query = query.Where("module = ?", f.Module)
	}
	if f.Action != "" {
		query = query.Where("action LIKE ?", "%"+f.Action+"%")
	}
	if f.StartTime != nil {
		query = query.Where("created_at >= ?", *f.StartTime)
	}
	if f.EndTime != nil {
		query = query.Where("created_at <= ?", *f.EndTime)
	}
	return query
}

func nullableString(v string) *string {
	if v == "" {
		return nil
	}
	return &v
}

func nullableID(v uint64) *uint64 {
	if v == 0 {
		return nil
	}
	return &v
}
