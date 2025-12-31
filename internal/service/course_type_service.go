package service

import (
	"context"
	"database/sql"
	"errors"

	"edu-gateway/internal/model"
	"edu-gateway/internal/repository"
)

type CourseTypeService struct {
	repo *repository.CourseTypeRepository
}

func NewCourseTypeService() *CourseTypeService {
	return &CourseTypeService{
		repo: repository.NewCourseTypeRepository(),
	}
}

// CreateCourseType 创建课程类型
func (s *CourseTypeService) CreateCourseType(ctx context.Context, req *model.CourseTypeCreateRequest) (*model.CourseTypeResponse, error) {
	// 检查 code 是否已存在
	existing, err := s.repo.GetByCode(ctx, req.Code)
	if err == nil && existing != nil {
		return nil, errors.New("course type code already exists")
	}

	ct := &model.CourseType{
		Code:      req.Code,
		Name:      req.Name,
		Description: sql.NullString{
			String: req.Description,
			Valid:  req.Description != "",
		},
		SortOrder: req.SortOrder,
		Status:    1, // 默认启用
		CreatedBy: sql.NullString{
			String: req.CreatedBy,
			Valid:  req.CreatedBy != "",
		},
	}

	if err := s.repo.Create(ctx, ct); err != nil {
		return nil, err
	}

	return s.toResponse(ct), nil
}

// GetCourseType 获取课程类型
func (s *CourseTypeService) GetCourseType(ctx context.Context, id int) (*model.CourseTypeResponse, error) {
	ct, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.toResponse(ct), nil
}

// ListCourseTypes 获取所有课程类型
func (s *CourseTypeService) ListCourseTypes(ctx context.Context) ([]*model.CourseTypeResponse, error) {
	list, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}

	responses := make([]*model.CourseTypeResponse, len(list))
	for i, ct := range list {
		responses[i] = s.toResponse(ct)
	}

	return responses, nil
}

// UpdateCourseType 更新课程类型
func (s *CourseTypeService) UpdateCourseType(ctx context.Context, id int, req *model.CourseTypeUpdateRequest) (*model.CourseTypeResponse, error) {
	ct, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		ct.Name = req.Name
	}
	if req.Description != "" {
		ct.Description = sql.NullString{
			String: req.Description,
			Valid:  req.Description != "",
		}
	}
	if req.SortOrder != 0 {
		ct.SortOrder = req.SortOrder
	}
	if req.Status != nil {
		ct.Status = *req.Status
	}
	if req.UpdatedBy != "" {
		ct.UpdatedBy = sql.NullString{
			String: req.UpdatedBy,
			Valid:  true,
		}
	}

	if err := s.repo.Update(ctx, ct); err != nil {
		return nil, err
	}

	return s.toResponse(ct), nil
}

func (s *CourseTypeService) toResponse(ct *model.CourseType) *model.CourseTypeResponse {
	return &model.CourseTypeResponse{
		ID:          ct.ID,
		Code:        ct.Code,
		Name:        ct.Name,
		Description: ct.Description.String,
		SortOrder:   ct.SortOrder,
		Status:      ct.Status,
		CreatedAt:   ct.CreatedAt,
		UpdatedAt:   ct.UpdatedAt,
		CreatedBy:   ct.CreatedBy.String,
		UpdatedBy:   ct.UpdatedBy.String,
	}
}
