package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"edu-gateway/internal/model"
	"edu-gateway/internal/service"
)

type CourseTypeHandler struct {
	svc *service.CourseTypeService
}

func NewCourseTypeHandler() *CourseTypeHandler {
	return &CourseTypeHandler{
		svc: service.NewCourseTypeService(),
	}
}

// Create 创建课程类型
func (h *CourseTypeHandler) Create(c *gin.Context) {
	var req model.CourseTypeCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 从上下文中获取当前用户
	if username, exists := c.Get("username"); exists {
		req.CreatedBy = username.(string)
	} else {
		req.CreatedBy = "unknown"
	}

	resp, err := h.svc.CreateCourseType(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, resp)
}

// Get 获取课程类型
func (h *CourseTypeHandler) Get(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	resp, err := h.svc.GetCourseType(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "course type not found"})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// List 获取所有课程类型
func (h *CourseTypeHandler) List(c *gin.Context) {
	resp, err := h.svc.ListCourseTypes(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": resp})
}

// Update 更新课程类型
func (h *CourseTypeHandler) Update(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req model.CourseTypeUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// TODO: 从上下文获取当前用户ID/名称
	if req.UpdatedBy == "" {
		req.UpdatedBy = "system"
	}

	resp, err := h.svc.UpdateCourseType(c.Request.Context(), id, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}
