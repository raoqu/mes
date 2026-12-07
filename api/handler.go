package api

import (
	"net/http"
	"time"

	"mes/biz"
	"mes/codesys"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	svc      *codesys.CodeService
	registry *biz.Registry
}

func NewHandler(svc *codesys.CodeService, registry *biz.Registry) *Handler {
	return &Handler{
		svc:      svc,
		registry: registry,
	}
}

type RegisterRequest struct {
	BizType    string         `json:"biz_type" binding:"required"`
	BizName    string         `json:"biz_name" binding:"required"`
	Template   string         `json:"template" binding:"required"`
	SeqName    string         `json:"seq_name" binding:"required"`
	ResetCycle string         `json:"reset_cycle" binding:"required"` // none/day/month/year
	Remark     string         `json:"remark"`
	Vars       map[string]any `json:"vars"`
}

type BusinessResponse struct {
	BizType    string         `json:"biz_type"`
	BizName    string         `json:"biz_name"`
	Template   string         `json:"template"`
	SeqName    string         `json:"seq_name"`
	ResetCycle string         `json:"reset_cycle"`
	Remark     string         `json:"remark"`
	Vars       map[string]any `json:"vars"`
}

type GenerateRequest struct {
	BizType string         `json:"biz_type" binding:"required"`
	Vars    map[string]any `json:"vars"`
	Count   int            `json:"count"`
	Time    *time.Time     `json:"time"`
}

type GenerateResponse struct {
	Codes []string `json:"codes"`
}

func (h *Handler) RegisterRoutes(r *gin.Engine) {
	api := r.Group("/api/v1")
	{
		api.POST("/business/register", h.RegisterBusiness)
		api.GET("/business/list", h.ListBusiness)
		api.GET("/business/:type", h.GetBusiness)
		api.POST("/code/generate", h.GenerateCode)
		api.POST("/code/test", h.TestGenerate)
	}
}

func (h *Handler) RegisterBusiness(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	b := biz.NewSimpleBusiness(
		req.BizType,
		req.BizName,
		req.Template,
		req.SeqName,
		req.ResetCycle,
		req.Remark,
		req.Vars,
	)

	if err := h.registry.Register(b); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.registry.EnsureDefaults(c.Request.Context()); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "registered", "biz_type": req.BizType})
}

func (h *Handler) ListBusiness(c *gin.Context) {
	list := h.registry.List()
	resp := make([]BusinessResponse, 0, len(list))
	for _, b := range list {
		resp = append(resp, BusinessResponse{
			BizType:    b.BizType(),
			BizName:    b.BizName(),
			Template:   b.Template(),
			SeqName:    b.SeqName(),
			ResetCycle: b.ResetCycle(),
			Remark:     b.Remark(),
			Vars:       b.Vars(),
		})
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) GetBusiness(c *gin.Context) {
	bizType := c.Param("type")
	b, ok := h.registry.Get(bizType)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "business type not found"})
		return
	}

	c.JSON(http.StatusOK, BusinessResponse{
		BizType:    b.BizType(),
		BizName:    b.BizName(),
		Template:   b.Template(),
		SeqName:    b.SeqName(),
		ResetCycle: b.ResetCycle(),
		Remark:     b.Remark(),
		Vars:       b.Vars(),
	})
}

func (h *Handler) GenerateCode(c *gin.Context) {
	var req GenerateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	genReq := codesys.GenerateRequest{
		BizType: req.BizType,
		Vars:    req.Vars,
		Time:    time.Now(),
	}
	if req.Time != nil {
		genReq.Time = *req.Time
	}

	var codes []string
	var err error

	if req.Count > 1 {
		genReq.Count = req.Count
		codes, err = h.svc.GenerateBatch(c.Request.Context(), genReq)
	} else {
		var code string
		code, err = h.svc.Generate(c.Request.Context(), genReq)
		if err == nil {
			codes = []string{code}
		}
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, GenerateResponse{Codes: codes})
}

func (h *Handler) TestGenerate(c *gin.Context) {
	var req GenerateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	testTime := time.Now()
	if req.Time != nil {
		testTime = *req.Time
	}

	genReq := codesys.GenerateRequest{
		BizType: req.BizType,
		Vars:    req.Vars,
		Time:    testTime,
	}

	var codes []string
	var err error

	if req.Count > 1 {
		genReq.Count = req.Count
		codes, err = h.svc.GenerateBatch(c.Request.Context(), genReq)
	} else {
		var code string
		code, err = h.svc.Generate(c.Request.Context(), genReq)
		if err == nil {
			codes = []string{code}
		}
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"test":       true,
		"biz_type":   req.BizType,
		"template":   h.getTemplate(req.BizType),
		"vars":       req.Vars,
		"time":       testTime.Format(time.RFC3339),
		"codes":      codes,
		"count":      len(codes),
	})
}

func (h *Handler) getTemplate(bizType string) string {
	if b, ok := h.registry.Get(bizType); ok {
		return b.Template()
	}
	return ""
}
