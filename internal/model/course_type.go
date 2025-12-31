package model

import (
	"database/sql"
	"time"
)

// CourseType 课程类型模型
type CourseType struct {
	ID          int            `json:"id" db:"id"`
	Code        string         `json:"code" db:"code"`
	Name        string         `json:"name" db:"name"`
	Description sql.NullString `json:"description" db:"description"`
	SortOrder   int            `json:"sort_order" db:"sort_order"`
	Status      int            `json:"status" db:"status"`
	CreatedAt   time.Time      `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at" db:"updated_at"`
	CreatedBy   sql.NullString `json:"created_by" db:"created_by"`
	UpdatedBy   sql.NullString `json:"updated_by" db:"updated_by"`
}

// CourseTypeResponse 课程类型响应
type CourseTypeResponse struct {
	ID          int       `json:"id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	SortOrder   int       `json:"sort_order"`
	Status      int       `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	CreatedBy   string    `json:"created_by,omitempty"`
	UpdatedBy   string    `json:"updated_by,omitempty"`
}

// CourseTypeCreateRequest 创建课程类型请求
type CourseTypeCreateRequest struct {
	Code        string `json:"code" binding:"required"`
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	SortOrder   int    `json:"sort_order"`
	CreatedBy   string `json:"created_by"`
}

// CourseTypeUpdateRequest 更新课程类型请求
type CourseTypeUpdateRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	SortOrder   int    `json:"sort_order"`
	Status      *int   `json:"status"`
	UpdatedBy   string `json:"updated_by"`
}

// 课程类型代码常量
const (
	CourseTypeCET46      = "CET46"      // 四六级
	CourseTypeTeacher    = "TEACHER"    // 教师资格证
	CourseTypeFinance    = "FINANCE"    // 财会类
	CourseTypeExam       = "EXAM"       // 考研考公
	CourseTypeEmployment = "EMPLOYMENT" // 就业服务
	CourseTypeThesis     = "THESIS"     // 论文发表
	CourseTypeCooperation = "COOPERATION" // 校企合作
	CourseTypeOther      = "OTHER"      // 其他证书
)

// GetCourseTypeName 根据代码获取类型名称
func GetCourseTypeName(code string) string {
	typeMap := map[string]string{
		CourseTypeCET46:       "四六级",
		CourseTypeTeacher:     "教师资格证",
		CourseTypeFinance:     "财会类",
		CourseTypeExam:        "考研考公",
		CourseTypeEmployment:  "就业服务",
		CourseTypeThesis:      "论文发表",
		CourseTypeCooperation: "校企合作",
		CourseTypeOther:       "其他证书",
	}
	if name, ok := typeMap[code]; ok {
		return name
	}
	return "未知类型"
}

