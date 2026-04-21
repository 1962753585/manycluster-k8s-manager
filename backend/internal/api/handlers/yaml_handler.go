package handlers

import (
	"io"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/lixin/k8s-manyclustermanager/backend/internal/api/response"
	resourceSvc "github.com/lixin/k8s-manyclustermanager/backend/internal/service/resources"
)

type YAMLHandler struct {
	service *resourceSvc.Service
}

func NewYAMLHandler(service *resourceSvc.Service) *YAMLHandler {
	return &YAMLHandler{service: service}
}

func (h *YAMLHandler) Apply(c *gin.Context) {
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "invalid_body", err.Error(), nil)
		return
	}
	results, err := h.service.ApplyYAML(c.Request.Context(), c.Param("clusterId"), c.Query("namespace"), body)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "yaml_apply_failed", err.Error(), nil)
		return
	}
	response.OK(c, gin.H{"results": results})
}

func (h *YAMLHandler) Format(c *gin.Context) {
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "invalid_body", err.Error(), nil)
		return
	}
	content, err := h.service.FormatYAML(body)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "yaml_format_failed", err.Error(), nil)
		return
	}
	response.OK(c, gin.H{"content": content})
}
