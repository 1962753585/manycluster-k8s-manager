package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/lixin/k8s-manyclustermanager/backend/internal/api/response"
	"github.com/lixin/k8s-manyclustermanager/backend/internal/persistence/repositories"
	"github.com/lixin/k8s-manyclustermanager/backend/internal/security/validation"
	clusterSvc "github.com/lixin/k8s-manyclustermanager/backend/internal/service/clusters"
)

type ClustersHandler struct {
	service *clusterSvc.Service
}

func NewClustersHandler(service *clusterSvc.Service) *ClustersHandler {
	return &ClustersHandler{service: service}
}

func (h *ClustersHandler) List(c *gin.Context) {
	clusters, err := h.service.List(c.Request.Context())
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "cluster_list_failed", err.Error(), nil)
		return
	}
	response.OK(c, clusters)
}

func (h *ClustersHandler) Create(c *gin.Context) {
	var req validation.ClusterCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "invalid_request", err.Error(), nil)
		return
	}
	cluster, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "cluster_create_failed", err.Error(), nil)
		return
	}
	response.Created(c, cluster)
}

func (h *ClustersHandler) Get(c *gin.Context) {
	cluster, err := h.service.Get(c.Request.Context(), c.Param("clusterId"))
	if err != nil {
		h.failLookup(c, err)
		return
	}
	response.OK(c, cluster)
}

func (h *ClustersHandler) Update(c *gin.Context) {
	var req validation.ClusterUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "invalid_request", err.Error(), nil)
		return
	}
	cluster, err := h.service.Update(c.Request.Context(), c.Param("clusterId"), req)
	if err != nil {
		h.failLookup(c, err)
		return
	}
	response.OK(c, cluster)
}

func (h *ClustersHandler) Delete(c *gin.Context) {
	if err := RequireConfirmation(c, "cluster delete"); err != nil {
		response.Fail(c, http.StatusBadRequest, "confirmation_required", err.Error(), nil)
		return
	}
	if err := h.service.Delete(c.Request.Context(), c.Param("clusterId")); err != nil {
		h.failLookup(c, err)
		return
	}
	response.NoContent(c)
}

func (h *ClustersHandler) Recheck(c *gin.Context) {
	cluster, permissions, err := h.service.Recheck(c.Request.Context(), c.Param("clusterId"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "cluster_recheck_failed", err.Error(), map[string]any{"cluster": cluster})
		return
	}
	response.OK(c, gin.H{"cluster": cluster, "permissions": permissions})
}

func (h *ClustersHandler) Disable(c *gin.Context) {
	if err := RequireConfirmation(c, "cluster disable"); err != nil {
		response.Fail(c, http.StatusBadRequest, "confirmation_required", err.Error(), nil)
		return
	}
	cluster, err := h.service.SetEnabled(c.Request.Context(), c.Param("clusterId"), false)
	if err != nil {
		h.failLookup(c, err)
		return
	}
	response.OK(c, cluster)
}

func (h *ClustersHandler) Enable(c *gin.Context) {
	if err := RequireConfirmation(c, "cluster enable"); err != nil {
		response.Fail(c, http.StatusBadRequest, "confirmation_required", err.Error(), nil)
		return
	}
	cluster, err := h.service.SetEnabled(c.Request.Context(), c.Param("clusterId"), true)
	if err != nil {
		h.failLookup(c, err)
		return
	}
	response.OK(c, cluster)
}

func (h *ClustersHandler) Overview(c *gin.Context) {
	overview, err := h.service.Overview(c.Request.Context(), c.Param("clusterId"))
	if err != nil {
		h.failLookup(c, err)
		return
	}
	response.OK(c, overview)
}

func (h *ClustersHandler) failLookup(c *gin.Context, err error) {
	if errors.Is(err, repositories.ErrNotFound) {
		response.Fail(c, http.StatusNotFound, "cluster_not_found", err.Error(), nil)
		return
	}
	response.Fail(c, http.StatusBadRequest, "cluster_operation_failed", err.Error(), nil)
}
