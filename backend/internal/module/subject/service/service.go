// Package service 编排学科与阶段的用例。
package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"yunshu/backend/internal/common/errs"
	"yunshu/backend/internal/common/response"
	"yunshu/backend/internal/module/subject/model"
	"yunshu/backend/internal/module/subject/repository"
)

var colorRegexp = regexp.MustCompile(`^#(?:[0-9a-fA-F]{3}|[0-9a-fA-F]{6})$`)

// Service 是学科与阶段用例层。
type Service struct {
	repo *repository.Repository
}

// New 构造服务。
func New(repo *repository.Repository) *Service {
	return &Service{repo: repo}
}

// ListSubjects 分页查询学科。
func (s *Service) ListSubjects(ctx context.Context, keyword string, page, pageSize int) (response.PageResult[model.SubjectDTO], error) {
	rows, total, err := s.repo.ListSubjects(ctx, strings.TrimSpace(keyword), page, pageSize)
	if err != nil {
		return response.PageResult[model.SubjectDTO]{}, errs.ErrInternal.Wrap(err)
	}
	items := make([]model.SubjectDTO, 0, len(rows))
	for i := range rows {
		items = append(items, model.NewSubject(&rows[i]))
	}
	return response.NewPage(items, page, pageSize, total), nil
}

// Stats 返回统计卡数据。
func (s *Service) Stats(ctx context.Context) (*model.SubjectStats, error) {
	stats, err := s.repo.Stats(ctx)
	if err != nil {
		return nil, errs.ErrInternal.Wrap(err)
	}
	return stats, nil
}

// GetSubject 查询学科详情。
func (s *Service) GetSubject(ctx context.Context, id uint64) (*model.SubjectDTO, error) {
	row, err := s.repo.GetSubject(ctx, id)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, errs.ErrNotFound
		}
		return nil, errs.ErrInternal.Wrap(err)
	}
	result := model.NewSubject(row)
	return &result, nil
}

// CreateSubject 新增学科。
func (s *Service) CreateSubject(ctx context.Context, req model.SubjectRequest) (*model.SubjectDTO, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, errs.ErrInvalidParam.WithFields(errs.FieldError{Field: "name", Message: "学科名称不能为空"})
	}
	color, err := normalizeColor(req.Color)
	if err != nil {
		return nil, err
	}
	exists, err := s.repo.SubjectNameExists(ctx, name, 0)
	if err != nil {
		return nil, errs.ErrInternal.Wrap(err)
	}
	if exists {
		return nil, errs.ErrConflict.WithMessage("学科名称已存在")
	}

	sort := 0
	if req.Sort != nil {
		sort = *req.Sort
	} else {
		maxSort, err := s.repo.MaxSubjectSort(ctx)
		if err != nil {
			return nil, errs.ErrInternal.Wrap(err)
		}
		sort = maxSort + 1
	}

	subject := &model.Subject{
		Name:        name,
		Icon:        normalizeOptional(req.Icon),
		Description: normalizeOptional(req.Description),
		Color:       color,
		Sort:        sort,
	}
	if err := s.repo.CreateSubject(ctx, subject); err != nil {
		return nil, errs.ErrInternal.Wrap(err)
	}
	return s.GetSubject(ctx, subject.ID)
}

// UpdateSubject 编辑学科。
func (s *Service) UpdateSubject(ctx context.Context, id uint64, req model.SubjectRequest) (*model.SubjectDTO, error) {
	if _, err := s.GetSubject(ctx, id); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, errs.ErrInvalidParam.WithFields(errs.FieldError{Field: "name", Message: "学科名称不能为空"})
	}
	color, err := normalizeColor(req.Color)
	if err != nil {
		return nil, err
	}
	exists, err := s.repo.SubjectNameExists(ctx, name, id)
	if err != nil {
		return nil, errs.ErrInternal.Wrap(err)
	}
	if exists {
		return nil, errs.ErrConflict.WithMessage("学科名称已存在")
	}

	fields := map[string]any{
		"name":        name,
		"icon":        normalizeOptional(req.Icon),
		"description": normalizeOptional(req.Description),
		"color":       color,
	}
	if req.Sort != nil {
		fields["sort"] = *req.Sort
	}
	if err := s.repo.UpdateSubject(ctx, id, fields); err != nil {
		return nil, errs.ErrInternal.Wrap(err)
	}
	return s.GetSubject(ctx, id)
}

// DeleteSubject 删除学科；存在关联数据时返回关联计数。
func (s *Service) DeleteSubject(ctx context.Context, id uint64) error {
	if _, err := s.GetSubject(ctx, id); err != nil {
		return err
	}
	counts, err := s.repo.SubjectDeleteCounts(ctx, id)
	if err != nil {
		return errs.ErrInternal.Wrap(err)
	}
	if counts.Catalogs > 0 || counts.Questions > 0 || counts.Courses > 0 || counts.Routes > 0 {
		return errs.ErrRelatedData.WithMessage(fmt.Sprintf(
			"学科下仍有 %d 个阶段、%d 道题目、%d 个课程关联、%d 条学习路线，无法删除",
			counts.Catalogs, counts.Questions, counts.Courses, counts.Routes,
		))
	}
	if err := s.repo.SoftDeleteSubject(ctx, id); err != nil {
		return errs.ErrInternal.Wrap(err)
	}
	return nil
}

// ListCatalogs 分页查询阶段，subjectID 为 0 时查询全部。
func (s *Service) ListCatalogs(ctx context.Context, subjectID uint64, page, pageSize int) (response.PageResult[model.CatalogDTO], error) {
	rows, total, err := s.repo.ListCatalogs(ctx, subjectID, page, pageSize)
	if err != nil {
		return response.PageResult[model.CatalogDTO]{}, errs.ErrInternal.Wrap(err)
	}
	items := make([]model.CatalogDTO, 0, len(rows))
	for i := range rows {
		items = append(items, model.NewCatalog(&rows[i]))
	}
	return response.NewPage(items, page, pageSize, total), nil
}

// ListSubjectCatalogs 查询某学科下全部阶段。
func (s *Service) ListSubjectCatalogs(ctx context.Context, subjectID uint64, page, pageSize int) (response.PageResult[model.CatalogDTO], error) {
	if _, err := s.GetSubject(ctx, subjectID); err != nil {
		return response.PageResult[model.CatalogDTO]{}, err
	}
	return s.ListCatalogs(ctx, subjectID, page, pageSize)
}

// CreateCatalog 新增阶段。
func (s *Service) CreateCatalog(ctx context.Context, subjectID uint64, req model.CatalogCreateRequest) (*model.CatalogDTO, error) {
	if _, err := s.GetSubject(ctx, subjectID); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, errs.ErrInvalidParam.WithFields(errs.FieldError{Field: "name", Message: "阶段名称不能为空"})
	}
	exists, err := s.repo.CatalogNameExists(ctx, subjectID, name, 0)
	if err != nil {
		return nil, errs.ErrInternal.Wrap(err)
	}
	if exists {
		return nil, errs.ErrConflict.WithMessage("该学科下已存在同名阶段")
	}

	sort := 0
	if req.Sort != nil {
		sort = *req.Sort
	} else {
		maxSort, err := s.repo.MaxCatalogSort(ctx, subjectID)
		if err != nil {
			return nil, errs.ErrInternal.Wrap(err)
		}
		sort = maxSort + 1
	}

	catalog := &model.Catalog{
		SubjectID: subjectID,
		Name:      name,
		Icon:      normalizeOptional(req.Icon),
		Sort:      sort,
	}
	if err := s.repo.CreateCatalog(ctx, catalog); err != nil {
		return nil, errs.ErrInternal.Wrap(err)
	}
	return s.getCatalog(ctx, catalog.ID)
}

// UpdateCatalog 编辑阶段。
func (s *Service) UpdateCatalog(ctx context.Context, id uint64, req model.CatalogUpdateRequest) (*model.CatalogDTO, error) {
	catalog, err := s.repo.GetCatalog(ctx, id)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, errs.ErrNotFound
		}
		return nil, errs.ErrInternal.Wrap(err)
	}

	fields := make(map[string]any)
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			return nil, errs.ErrInvalidParam.WithFields(errs.FieldError{Field: "name", Message: "阶段名称不能为空"})
		}
		exists, err := s.repo.CatalogNameExists(ctx, catalog.SubjectID, name, id)
		if err != nil {
			return nil, errs.ErrInternal.Wrap(err)
		}
		if exists {
			return nil, errs.ErrConflict.WithMessage("该学科下已存在同名阶段")
		}
		fields["name"] = name
	}
	if req.Icon != nil {
		fields["icon"] = normalizeOptional(req.Icon)
	}
	if req.Sort != nil {
		fields["sort"] = *req.Sort
	}
	if len(fields) > 0 {
		if err := s.repo.UpdateCatalog(ctx, id, fields); err != nil {
			return nil, errs.ErrInternal.Wrap(err)
		}
	}
	return s.getCatalog(ctx, id)
}

// DeleteCatalog 删除阶段；阶段下存在题目时拒绝。
func (s *Service) DeleteCatalog(ctx context.Context, id uint64) error {
	if _, err := s.repo.GetCatalog(ctx, id); err != nil {
		if repository.IsNotFound(err) {
			return errs.ErrNotFound
		}
		return errs.ErrInternal.Wrap(err)
	}
	count, err := s.repo.CatalogQuestionCount(ctx, id)
	if err != nil {
		return errs.ErrInternal.Wrap(err)
	}
	if count > 0 {
		return errs.ErrRelatedData.WithMessage(fmt.Sprintf("该阶段下仍有 %d 道题目，无法删除", count))
	}
	if err := s.repo.SoftDeleteCatalog(ctx, id); err != nil {
		return errs.ErrInternal.Wrap(err)
	}
	return nil
}

// SortCatalog 上移/下移阶段，返回该学科最新的阶段列表。
func (s *Service) SortCatalog(ctx context.Context, id uint64, direction string) ([]model.CatalogDTO, error) {
	catalog, err := s.repo.GetCatalog(ctx, id)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, errs.ErrNotFound
		}
		return nil, errs.ErrInternal.Wrap(err)
	}
	if err := s.repo.MoveCatalog(ctx, id, direction); err != nil {
		if errors.Is(err, repository.ErrNoNeighbor) {
			return nil, errs.ErrInvalidState.WithMessage("已处于排序边界，无法继续移动")
		}
		if repository.IsNotFound(err) {
			return nil, errs.ErrNotFound
		}
		return nil, errs.ErrInternal.Wrap(err)
	}

	rows, err := s.repo.AllCatalogsBySubject(ctx, catalog.SubjectID)
	if err != nil {
		return nil, errs.ErrInternal.Wrap(err)
	}
	items := make([]model.CatalogDTO, 0, len(rows))
	for i := range rows {
		items = append(items, model.NewCatalog(&rows[i]))
	}
	return items, nil
}

// GetCatalog 查询阶段详情（供审计与后续接口复用）。
func (s *Service) GetCatalog(ctx context.Context, id uint64) (*model.CatalogDTO, error) {
	return s.getCatalog(ctx, id)
}

func (s *Service) getCatalog(ctx context.Context, id uint64) (*model.CatalogDTO, error) {
	row, err := s.repo.GetCatalogRow(ctx, id)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, errs.ErrNotFound
		}
		return nil, errs.ErrInternal.Wrap(err)
	}
	result := model.NewCatalog(row)
	return &result, nil
}

func normalizeColor(value *string) (*string, error) {
	trimmed := trim(value)
	if trimmed == "" {
		return nil, nil
	}
	if !colorRegexp.MatchString(trimmed) {
		return nil, errs.ErrInvalidParam.WithFields(errs.FieldError{
			Field: "color", Message: "主题色需为 #RGB 或 #RRGGBB 格式",
		})
	}
	return &trimmed, nil
}

func normalizeOptional(value *string) *string {
	trimmed := trim(value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func trim(value *string) string {
	if value == nil {
		return ""
	}
	return strings.TrimSpace(*value)
}
