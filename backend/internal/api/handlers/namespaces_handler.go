package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/lixin/k8s-manyclustermanager/backend/internal/api/response"
	namespaceSvc "github.com/lixin/k8s-manyclustermanager/backend/internal/service/namespaces"
)

type NamespacesHandler struct {
	service *namespaceSvc.Service
}

func NewNamespacesHandler(service *namespaceSvc.Service) *NamespacesHandler {
	return &NamespacesHandler{service: service}
}

func (h *NamespacesHandler) List(c *gin.Context) {
	items, err := h.service.List(c.Request.Context(), c.Param("clusterId"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "namespace_list_failed", err.Error(), nil)
		return
	}
	response.OK(c, items)
}

func (h *NamespacesHandler) Create(c *gin.Context) {
	var req namespaceSvc.NamespaceCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "invalid_request", err.Error(), nil)
		return
	}
	item, err := h.service.Create(c.Request.Context(), c.Param("clusterId"), req)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "namespace_create_failed", err.Error(), nil)
		return
	}
	response.Created(c, item)
}

func (h *NamespacesHandler) Update(c *gin.Context) {
	var req namespaceSvc.NamespaceUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "invalid_request", err.Error(), nil)
		return
	}
	item, err := h.service.Update(c.Request.Context(), c.Param("clusterId"), c.Param("namespace"), req)
	if err != nil {
		h.fail(c, "namespace_update_failed", err)
		return
	}
	response.OK(c, item)
}

func (h *NamespacesHandler) Overview(c *gin.Context) {
	overview, err := h.service.Overview(c.Request.Context(), c.Param("clusterId"), c.Param("namespace"))
	if err != nil {
		h.fail(c, "namespace_overview_failed", err)
		return
	}
	response.OK(c, overview)
}

func (h *NamespacesHandler) DeleteRisk(c *gin.Context) {
	risk, err := h.service.DeleteRisk(c.Request.Context(), c.Param("clusterId"), c.Param("namespace"))
	if err != nil {
		h.fail(c, "namespace_delete_risk_failed", err)
		return
	}
	response.OK(c, risk)
}

func (h *NamespacesHandler) Delete(c *gin.Context) {
	if err := RequireConfirmation(c, "namespace delete"); err != nil {
		response.Fail(c, http.StatusBadRequest, "confirmation_required", err.Error(), nil)
		return
	}
	if err := h.service.Delete(c.Request.Context(), c.Param("clusterId"), c.Param("namespace")); err != nil {
		h.fail(c, "namespace_delete_failed", err)
		return
	}
	response.NoContent(c)
}

func (h *NamespacesHandler) ListPVCs(c *gin.Context) {
	items, err := h.service.ListPVCs(c.Request.Context(), c.Param("clusterId"), c.Param("namespace"))
	if err != nil {
		h.fail(c, "pvc_list_failed", err)
		return
	}
	response.OK(c, items)
}

func (h *NamespacesHandler) GetPVC(c *gin.Context) {
	item, err := h.service.GetPVC(c.Request.Context(), c.Param("clusterId"), c.Param("namespace"), c.Param("pvcName"))
	if err != nil {
		h.fail(c, "pvc_get_failed", err)
		return
	}
	response.OK(c, item)
}

func (h *NamespacesHandler) CreatePVC(c *gin.Context) {
	var req namespaceSvc.PVCCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "invalid_request", err.Error(), nil)
		return
	}
	item, err := h.service.CreatePVC(c.Request.Context(), c.Param("clusterId"), c.Param("namespace"), req)
	if err != nil {
		h.fail(c, "pvc_create_failed", err)
		return
	}
	response.Created(c, item)
}

func (h *NamespacesHandler) DeletePVC(c *gin.Context) {
	if err := RequireConfirmation(c, "pvc delete"); err != nil {
		response.Fail(c, http.StatusBadRequest, "confirmation_required", err.Error(), nil)
		return
	}
	if err := h.service.DeletePVC(c.Request.Context(), c.Param("clusterId"), c.Param("namespace"), c.Param("pvcName")); err != nil {
		h.fail(c, "pvc_delete_failed", err)
		return
	}
	response.NoContent(c)
}

func (h *NamespacesHandler) fail(c *gin.Context, code string, err error) {
	status := http.StatusBadRequest
	if namespaceSvc.IsNotFound(err) {
		status = http.StatusNotFound
	}
	response.Fail(c, status, code, err.Error(), nil)
}
