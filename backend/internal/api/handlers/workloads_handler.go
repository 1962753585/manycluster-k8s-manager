package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/lixin/k8s-manyclustermanager/backend/internal/api/response"
	workloadSvc "github.com/lixin/k8s-manyclustermanager/backend/internal/service/workloads"
)

type WorkloadsHandler struct {
	service *workloadSvc.Service
}

func NewWorkloadsHandler(service *workloadSvc.Service) *WorkloadsHandler {
	return &WorkloadsHandler{service: service}
}

func (h *WorkloadsHandler) List(c *gin.Context) {
	items, err := h.service.List(c.Request.Context(), c.Param("clusterId"), c.Param("namespace"), c.Query("kind"), c.Query("status"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "workload_list_failed", err.Error(), nil)
		return
	}
	response.OK(c, items)
}

func (h *WorkloadsHandler) Get(c *gin.Context) {
	item, err := h.service.Get(c.Request.Context(), c.Param("clusterId"), c.Param("namespace"), c.Param("kind"), c.Param("name"))
	if err != nil {
		h.fail(c, "workload_get_failed", err)
		return
	}
	response.OK(c, item)
}

func (h *WorkloadsHandler) Scale(c *gin.Context) {
	var req struct {
		Replicas int32 `json:"replicas" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "invalid_request", err.Error(), nil)
		return
	}
	item, err := h.service.Scale(c.Request.Context(), c.Param("clusterId"), c.Param("namespace"), c.Param("kind"), c.Param("name"), req.Replicas)
	if err != nil {
		h.fail(c, "workload_scale_failed", err)
		return
	}
	response.OK(c, item)
}

func (h *WorkloadsHandler) Restart(c *gin.Context) {
	item, err := h.service.Restart(c.Request.Context(), c.Param("clusterId"), c.Param("namespace"), c.Param("kind"), c.Param("name"))
	if err != nil {
		h.fail(c, "workload_restart_failed", err)
		return
	}
	response.OK(c, item)
}

func (h *WorkloadsHandler) Rollback(c *gin.Context) {
	item, err := h.service.Rollback(c.Request.Context(), c.Param("clusterId"), c.Param("namespace"), c.Param("kind"), c.Param("name"))
	if err != nil {
		h.fail(c, "workload_rollback_failed", err)
		return
	}
	response.OK(c, item)
}

func (h *WorkloadsHandler) ExportYAML(c *gin.Context) {
	content, err := h.service.ExportYAML(c.Request.Context(), c.Param("clusterId"), c.Param("namespace"), c.Param("kind"), c.Param("name"))
	if err != nil {
		h.fail(c, "workload_yaml_export_failed", err)
		return
	}
	response.JSONMessage(c, http.StatusOK, gin.H{"content": content}, "yaml exported")
}

func (h *WorkloadsHandler) UpdateYAML(c *gin.Context) {
	var req struct {
		Content string `json:"content" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "invalid_request", err.Error(), nil)
		return
	}
	item, err := h.service.UpdateYAML(c.Request.Context(), c.Param("clusterId"), c.Param("namespace"), []byte(req.Content))
	if err != nil {
		h.fail(c, "workload_yaml_update_failed", err)
		return
	}
	response.OK(c, item)
}

func (h *WorkloadsHandler) Delete(c *gin.Context) {
	if err := RequireConfirmation(c, "workload delete"); err != nil {
		response.Fail(c, http.StatusBadRequest, "confirmation_required", err.Error(), nil)
		return
	}
	if err := h.service.Delete(c.Request.Context(), c.Param("clusterId"), c.Param("namespace"), c.Param("kind"), c.Param("name")); err != nil {
		h.fail(c, "workload_delete_failed", err)
		return
	}
	response.NoContent(c)
}

func (h *WorkloadsHandler) fail(c *gin.Context, code string, err error) {
	status := http.StatusBadRequest
	if workloadSvc.IsNotFound(err) {
		status = http.StatusNotFound
	}
	response.Fail(c, status, code, err.Error(), nil)
}
