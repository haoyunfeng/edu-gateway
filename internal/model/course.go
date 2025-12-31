package model

import (
	"database/sql"
	"time"
)

// Course 课程模型
type Course struct {
	ID          int64          `json:"id" db:"id"`
	Title       string         `json:"title" db:"title"`
	Content     sql.NullString `json:"content" db:"content"`
	Description sql.NullString `json:"description" db:"description"`
	Price       float64        `json:"price" db:"price"`
	TypeID      int            `json:"type_id" db:"type_id"`
	TypeCode    string         `json:"type_code" db:"type_code"`
	CreatedAt   time.Time      `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at" db:"updated_at"`
	CreatedBy   sql.NullString `json:"created_by" db:"created_by"`
	UpdatedBy   sql.NullString `json:"updated_by" db:"updated_by"`
	Status      int            `json:"status" db:"status"`
	DeletedAt   sql.NullTime   `json:"deleted_at" db:"deleted_at"`
}

// CourseCreateRequest 创建课程请求
type CourseCreateRequest struct {
	Title       string  `json:"title" binding:"required"`
	Content     string  `json:"content"`
	Description string  `json:"description"`
	Price       float64 `json:"price" binding:"required,min=0"`
	TypeID      int     `json:"type_id" binding:"required"`
	TypeCode    string  `json:"type_code" binding:"required"`
	CreatedBy   string  `json:"created_by"`
}

// CourseUpdateRequest 更新课程请求
type CourseUpdateRequest struct {
	Title       string  `json:"title"`
	Content     string  `json:"content"`
	Description string  `json:"description"`
	Price       float64 `json:"price" binding:"min=0"`
	TypeID      *int    `json:"type_id"`
	TypeCode    string  `json:"type_code"`
	UpdatedBy   string  `json:"updated_by"`
	Status      *int    `json:"status"`
}

// CourseResponse 课程响应
type CourseResponse struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Content     string    `json:"content,omitempty"`
	Description string    `json:"description,omitempty"`
	Price       float64   `json:"price"`
	TypeID      int       `json:"type_id"`
	TypeCode    string    `json:"type_code"`
	TypeName    string    `json:"type_name,omitempty"` // 关联查询时填充
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	CreatedBy   string    `json:"created_by,omitempty"`
	UpdatedBy   string    `json:"updated_by,omitempty"`
	Status      int       `json:"status"`
}
