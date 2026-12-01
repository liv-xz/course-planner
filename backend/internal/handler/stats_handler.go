package handler

import (
	"encoding/csv"
	"fmt"

	"github.com/gin-gonic/gin"

	"sjqu-course-planner/internal/response"
	"sjqu-course-planner/internal/service"
)

// StatsHandler 管理端统计接口
type StatsHandler struct{ svc *service.StatsService }

func NewStatsHandler(svc *service.StatsService) *StatsHandler { return &StatsHandler{svc: svc} }

func (h *StatsHandler) Overview(c *gin.Context) {
	data, err := h.svc.Overview(c.Request.Context())
	if err != nil {
		respondServiceError(c, err)
		return
	}
	response.OK(c, data)
}

func (h *StatsHandler) CreditGap(c *gin.Context) {
	data, err := h.svc.CreditGap(c.Request.Context())
	if err != nil {
		respondServiceError(c, err)
		return
	}
	response.OK(c, data)
}

// ExportCreditGap GET /api/v1/stats/credit-gap/export
func (h *StatsHandler) ExportCreditGap(c *gin.Context) {
	data, err := h.svc.CreditGap(c.Request.Context())
	if err != nil {
		respondServiceError(c, err)
		return
	}
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", `attachment; filename="credit-gap.csv"`)
	_, _ = c.Writer.Write([]byte{0xEF, 0xBB, 0xBF})
	w := csv.NewWriter(c.Writer)
	defer w.Flush()
	_ = w.Write([]string{"培养方案", "类别", "要求学分", "学生数", "有缺口人数", "总缺口", "平均缺口"})
	for _, row := range data {
		_ = w.Write([]string{
			row.PlanName, row.CategoryName,
			fmt.Sprintf("%.1f", row.RequiredCredits),
			fmt.Sprintf("%d", row.StudentCount),
			fmt.Sprintf("%d", row.GapStudentCount),
			fmt.Sprintf("%.1f", row.TotalGap),
			fmt.Sprintf("%.1f", row.AverageGap),
		})
	}
}
