package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"sjqu-course-planner/internal/dto"
	"sjqu-course-planner/internal/middleware"
	"sjqu-course-planner/internal/response"
	"sjqu-course-planner/internal/service"
)

// StudentHandler 学生端接口
type StudentHandler struct {
	svc *service.StudentService
}

func NewStudentHandler(svc *service.StudentService) *StudentHandler {
	return &StudentHandler{svc: svc}
}

// Records GET /api/v1/records
func (h *StudentHandler) Records(c *gin.Context) {
	userID := c.GetInt64(middleware.CtxUserID)
	list, err := h.svc.MyRecords(c.Request.Context(), userID)
	if err != nil {
		respondServiceError(c, err)
		return
	}
	response.OK(c, list)
}

// Audit GET /api/v1/audit/me
func (h *StudentHandler) Audit(c *gin.Context) {
	userID := c.GetInt64(middleware.CtxUserID)
	res, err := h.svc.MyAudit(c.Request.Context(), userID)
	if err != nil {
		respondServiceError(c, err)
		return
	}
	response.OK(c, res)
}

// Recommendations GET /api/v1/recommendations?semester=
func (h *StudentHandler) Recommendations(c *gin.Context) {
	userID := c.GetInt64(middleware.CtxUserID)
	pref := recommendationPreference(c)
	list, err := h.svc.MyRecommendations(c.Request.Context(), userID, c.Query("semester"), pref)
	if err != nil {
		respondServiceError(c, err)
		return
	}
	response.OK(c, list)
}

func recommendationPreference(c *gin.Context) dto.RecommendationPreference {
	pref := dto.RecommendationPreference{
		PreferSemester: c.Query("prefer_semester"),
	}
	for _, v := range strings.Split(c.Query("interests"), ",") {
		if t := strings.TrimSpace(v); t != "" {
			pref.Interests = append(pref.Interests, t)
		}
	}
	if v := c.Query("prefer_easy"); v != "" {
		pref.PreferEasy, _ = strconv.ParseBool(v)
	}
	if v, err := strconv.Atoi(c.Query("prefer_nature")); err == nil {
		pref.PreferNature = int8(v)
	}
	return pref
}

// CreateRecord POST /api/v1/my/records
func (h *StudentHandler) CreateRecord(c *gin.Context) {
	var req dto.RecordCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 40001, "参数错误: "+err.Error())
		return
	}
	userID := c.GetInt64(middleware.CtxUserID)
	item, err := h.svc.CreateMyRecord(c.Request.Context(), userID, req)
	if err != nil {
		respondServiceError(c, err)
		return
	}
	response.OK(c, item)
}

// UpdateRecord PUT /api/v1/my/records/:id
func (h *StudentHandler) UpdateRecord(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req dto.RecordUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 40001, "参数错误: "+err.Error())
		return
	}
	userID := c.GetInt64(middleware.CtxUserID)
	item, err := h.svc.UpdateMyRecord(c.Request.Context(), userID, id, req)
	if err != nil {
		respondServiceError(c, err)
		return
	}
	response.OK(c, item)
}

// DeleteRecord DELETE /api/v1/my/records/:id
func (h *StudentHandler) DeleteRecord(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	userID := c.GetInt64(middleware.CtxUserID)
	if err := h.svc.DeleteMyRecord(c.Request.Context(), userID, id); err != nil {
		respondServiceError(c, err)
		return
	}
	response.OKMessage(c, "删除成功")
}
