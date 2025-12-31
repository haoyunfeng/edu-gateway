package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"edu-gateway/internal/database"
	"edu-gateway/internal/model"
)

var (
	ErrCourseTypeNotFound = errors.New("course type not found")
)

type CourseTypeRepository struct {
	db *sql.DB
}

func NewCourseTypeRepository() *CourseTypeRepository {
	return &CourseTypeRepository{
		db: database.DB,
	}
}

// Create 创建课程类型
func (r *CourseTypeRepository) Create(ctx context.Context, ct *model.CourseType) error {
	query := `
		INSERT INTO course_types (code, name, description, sort_order, status, created_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id
	`

	ct.CreatedAt = time.Now()
	ct.UpdatedAt = time.Now()

	err := r.db.QueryRowContext(ctx, query,
		ct.Code,
		ct.Name,
		ct.Description,
		ct.SortOrder,
		ct.Status,
		ct.CreatedBy,
		ct.CreatedAt,
		ct.UpdatedAt,
	).Scan(&ct.ID)

	if err != nil {
		return fmt.Errorf("failed to create course type: %w", err)
	}

	return nil
}

// GetByID 根据ID获取课程类型
func (r *CourseTypeRepository) GetByID(ctx context.Context, id int) (*model.CourseType, error) {
	query := `
		SELECT id, code, name, description, sort_order, status, created_at, updated_at, created_by, updated_by
		FROM course_types
		WHERE id = $1
	`

	ct := &model.CourseType{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&ct.ID,
		&ct.Code,
		&ct.Name,
		&ct.Description,
		&ct.SortOrder,
		&ct.Status,
		&ct.CreatedAt,
		&ct.UpdatedAt,
		&ct.CreatedBy,
		&ct.UpdatedBy,
	)

	if err == sql.ErrNoRows {
		return nil, ErrCourseTypeNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get course type by id: %w", err)
	}

	return ct, nil
}

// GetByCode 根据代码获取课程类型
func (r *CourseTypeRepository) GetByCode(ctx context.Context, code string) (*model.CourseType, error) {
	query := `
		SELECT id, code, name, description, sort_order, status, created_at, updated_at, created_by, updated_by
		FROM course_types
		WHERE code = $1
	`

	ct := &model.CourseType{}
	err := r.db.QueryRowContext(ctx, query, code).Scan(
		&ct.ID,
		&ct.Code,
		&ct.Name,
		&ct.Description,
		&ct.SortOrder,
		&ct.Status,
		&ct.CreatedAt,
		&ct.UpdatedAt,
		&ct.CreatedBy,
		&ct.UpdatedBy,
	)

	if err == sql.ErrNoRows {
		return nil, ErrCourseTypeNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get course type by code: %w", err)
	}

	return ct, nil
}

// List 获取所有课程类型
func (r *CourseTypeRepository) List(ctx context.Context) ([]*model.CourseType, error) {
	query := `
		SELECT id, code, name, description, sort_order, status, created_at, updated_at, created_by, updated_by
		FROM course_types
		ORDER BY sort_order ASC, id ASC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list course types: %w", err)
	}
	defer rows.Close()

	var courseTypes []*model.CourseType
	for rows.Next() {
		ct := &model.CourseType{}
		err := rows.Scan(
			&ct.ID,
			&ct.Code,
			&ct.Name,
			&ct.Description,
			&ct.SortOrder,
			&ct.Status,
			&ct.CreatedAt,
			&ct.UpdatedAt,
			&ct.CreatedBy,
			&ct.UpdatedBy,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan course type: %w", err)
		}
		courseTypes = append(courseTypes, ct)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return courseTypes, nil
}

// Update 更新课程类型
func (r *CourseTypeRepository) Update(ctx context.Context, ct *model.CourseType) error {
	query := `
		UPDATE course_types
		SET name = $1, description = $2, sort_order = $3, status = $4, updated_by = $5, updated_at = $6
		WHERE id = $7
	`

	ct.UpdatedAt = time.Now()

	result, err := r.db.ExecContext(ctx, query,
		ct.Name,
		ct.Description,
		ct.SortOrder,
		ct.Status,
		ct.UpdatedBy,
		ct.UpdatedAt,
		ct.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to update course type: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return ErrCourseTypeNotFound
	}

	return nil
}
