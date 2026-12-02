// Package service 提供操作日志写入、查询、导出与清空。
package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/xuri/excelize/v2"

	"yunshu/backend/internal/common/audit"
	"yunshu/backend/internal/common/errs"
	"yunshu/backend/internal/common/response"
	"yunshu/backend/internal/module/oplog/model"
	"yunshu/backend/internal/module/oplog/repository"
)

const exportLimit = 10000

// Service 是操作日志用例层，同时实现 audit.Recorder / audit.LogReader。
type Service struct {
	repo *repository.Repository
	log  *slog.Logger
}

// New 构造日志服务。
func New(repo *repository.Repository, log *slog.Logger) *Service {
	return &Service{repo: repo, log: log}
}

// Record 写入一条审计日志。
func (s *Service) Record(ctx context.Context, entry audit.Entry) error {
	var detail *string
	if entry.Detail != nil {
		raw, err := json.Marshal(entry.Detail)
		if err != nil {
			return fmt.Errorf("marshal audit detail: %w", err)
		}
		value := string(raw)
		detail = &value
	}

	entity := &model.OperationLog{
		AdminUserID:  nullableID(entry.AdminUserID),
		OperatorName: entry.OperatorName,
		Module:       nullableString(entry.Module),
		Action:       entry.Action,
		Target:       nullableString(entry.Target),
		Detail:       detail,
		IP:           nullableString(entry.IP),
		UserAgent:    nullableString(entry.UserAgent),
	}
	return s.repo.Create(ctx, entity)
}

// List 分页查询。
func (s *Service) List(ctx context.Context, f model.Filter) (response.PageResult[audit.LogItem], error) {
	entities, total, err := s.repo.List(ctx, f)
	if err != nil {
		return response.PageResult[audit.LogItem]{}, errs.ErrInternal.Wrap(err)
	}
	items := make([]audit.LogItem, 0, len(entities))
	for i := range entities {
		items = append(items, model.ToLogItem(&entities[i]))
	}
	return response.NewPage(items, f.Page, f.PageSize, total), nil
}

// Get 查询日志详情。
func (s *Service) Get(ctx context.Context, id uint64) (*audit.LogItem, error) {
	entity, err := s.repo.Get(ctx, id)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, errs.ErrNotFound
		}
		return nil, errs.ErrInternal.Wrap(err)
	}
	item := model.ToLogItem(entity)
	return &item, nil
}

// ListByAdminUser 查询指定操作人的最近日志。
func (s *Service) ListByAdminUser(ctx context.Context, adminUserID uint64, limit int) ([]audit.LogItem, error) {
	items, err := s.repo.ListByAdminUser(ctx, adminUserID, limit)
	if err != nil {
		return nil, errs.ErrInternal.Wrap(err)
	}
	if items == nil {
		items = make([]audit.LogItem, 0)
	}
	return items, nil
}

// Clear 清空日志并保留一条清空审计记录。
func (s *Service) Clear(ctx context.Context, entry audit.Entry) (int64, error) {
	deleted, err := s.repo.ClearWithAudit(ctx, entry)
	if err != nil {
		return 0, errs.ErrInternal.Wrap(err)
	}
	return deleted, nil
}

// Export 导出筛选结果为 .xlsx。
func (s *Service) Export(ctx context.Context, f model.Filter) ([]byte, string, error) {
	entities, err := s.repo.ListForExport(ctx, f, exportLimit)
	if err != nil {
		return nil, "", errs.ErrInternal.Wrap(err)
	}

	book := excelize.NewFile()
	sheet := "操作日志"
	index, err := book.NewSheet(sheet)
	if err != nil {
		return nil, "", errs.ErrInternal.Wrap(err)
	}
	book.SetActiveSheet(index)
	if err := book.DeleteSheet("Sheet1"); err != nil {
		return nil, "", errs.ErrInternal.Wrap(err)
	}

	headers := []string{"ID", "操作人", "模块", "动作", "操作对象", "IP 地址", "操作时间"}
	for i, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		if err := book.SetCellValue(sheet, cell, header); err != nil {
			return nil, "", errs.ErrInternal.Wrap(err)
		}
	}

	for row, entity := range entities {
		item := model.ToLogItem(&entity)
		values := []string{
			item.ID,
			item.OperatorName,
			deref(item.Module),
			item.Action,
			deref(item.Target),
			deref(item.IP),
			item.CreatedAt,
		}
		for col, value := range values {
			cell, _ := excelize.CoordinatesToCellName(col+1, row+2)
			if err := book.SetCellValue(sheet, cell, value); err != nil {
				return nil, "", errs.ErrInternal.Wrap(err)
			}
		}
	}

	buf, err := book.WriteToBuffer()
	if err != nil {
		return nil, "", errs.ErrInternal.Wrap(err)
	}
	filename := fmt.Sprintf("操作日志_%s.xlsx", time.Now().Format("20060102150405"))
	return buf.Bytes(), filename, nil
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

func deref(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}
