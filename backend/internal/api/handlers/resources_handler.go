package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	apierrors "k8s.io/apimachinery/pkg/api/errors"

	"github.com/lixin/k8s-manyclustermanager/backend/internal/api/response"
	resourceSvc "github.com/lixin/k8s-manyclustermanager/backend/internal/service/resources"
)

type ResourcesHandler struct {
	service *resourceSvc.Service
}

func NewResourcesHandler(service *resourceSvc.Service) *ResourcesHandler {
	return &ResourcesHandler{service: service}
}

func (h *ResourcesHandler) ListConfigMaps(c *gin.Context) {
	items, err := h.service.ListConfigMaps(c.Request.Context(), c.Param("clusterId"), c.Param("namespace"), c.Query("search"))
	if err != nil {
		h.fail(c, err, "configmap_list_failed")
		return
	}
	response.OK(c, items)
}

func (h *ResourcesHandler) GetConfigMap(c *gin.Context) {
	item, err := h.service.GetConfigMap(c.Request.Context(), c.Param("clusterId"), c.Param("namespace"), c.Param("name"))
	if err != nil {
		h.fail(c, err, "configmap_get_failed")
		return
	}
	response.OK(c, item)
}

func (h *ResourcesHandler) UpsertConfigMap(c *gin.Context) {
	var req resourceSvc.ConfigMapPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "invalid_request", err.Error(), nil)
		return
	}
	item, err := h.service.UpsertConfigMap(c.Request.Context(), c.Param("clusterId"), req)
	if err != nil {
		h.fail(c, err, "configmap_apply_failed")
		return
	}
	response.OK(c, item)
}

func (h *ResourcesHandler) DeleteConfigMap(c *gin.Context) {
	if err := RequireConfirmation(c, "configmap delete"); err != nil {
		response.Fail(c, http.StatusBadRequest, "confirmation_required", err.Error(), nil)
		return
	}
	if err := h.service.DeleteConfigMap(c.Request.Context(), c.Param("clusterId"), c.Param("namespace"), c.Param("name")); err != nil {
		h.fail(c, err, "configmap_delete_failed")
		return
	}
	response.NoContent(c)
}

func (h *ResourcesHandler) ListSecrets(c *gin.Context) {
	items, err := h.service.ListSecrets(c.Request.Context(), c.Param("clusterId"), c.Param("namespace"), c.Query("search"))
	if err != nil {
		h.fail(c, err, "secret_list_failed")
		return
	}
	response.OK(c, items)
}

func (h *ResourcesHandler) GetSecret(c *gin.Context) {
	item, err := h.service.GetSecret(c.Request.Context(), c.Param("clusterId"), c.Param("namespace"), c.Param("name"), c.Query("reveal") == "true")
	if err != nil {
		h.fail(c, err, "secret_get_failed")
		return
	}
	response.OK(c, item)
}

func (h *ResourcesHandler) UpsertSecret(c *gin.Context) {
	var req resourceSvc.SecretPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "invalid_request", err.Error(), nil)
		return
	}
	item, err := h.service.UpsertSecret(c.Request.Context(), c.Param("clusterId"), req)
	if err != nil {
		h.fail(c, err, "secret_apply_failed")
		return
	}
	response.OK(c, item)
}

func (h *ResourcesHandler) DeleteSecret(c *gin.Context) {
	if err := RequireConfirmation(c, "secret delete"); err != nil {
		response.Fail(c, http.StatusBadRequest, "confirmation_required", err.Error(), nil)
		return
	}
	if err := h.service.DeleteSecret(c.Request.Context(), c.Param("clusterId"), c.Param("namespace"), c.Param("name")); err != nil {
		h.fail(c, err, "secret_delete_failed")
		return
	}
	response.NoContent(c)
}

func (h *ResourcesHandler) ListServices(c *gin.Context) {
	items, err := h.service.ListServices(c.Request.Context(), c.Param("clusterId"), c.Param("namespace"), c.Query("search"))
	if err != nil {
		h.fail(c, err, "service_list_failed")
		return
	}
	response.OK(c, items)
}

func (h *ResourcesHandler) GetService(c *gin.Context) {
	item, err := h.service.GetService(c.Request.Context(), c.Param("clusterId"), c.Param("namespace"), c.Param("name"))
	if err != nil {
		h.fail(c, err, "service_get_failed")
		return
	}
	response.OK(c, item)
}

func (h *ResourcesHandler) UpsertService(c *gin.Context) {
	var req resourceSvc.ServicePayload
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "invalid_request", err.Error(), nil)
		return
	}
	if req.Namespace == "" {
		req.Namespace = c.Param("namespace")
	}
	if req.Name == "" {
		req.Name = c.Param("name")
	}
	item, err := h.service.UpsertService(c.Request.Context(), c.Param("clusterId"), req)
	if err != nil {
		h.fail(c, err, "service_apply_failed")
		return
	}
	response.OK(c, item)
}

func (h *ResourcesHandler) DeleteService(c *gin.Context) {
	if err := RequireConfirmation(c, "service delete"); err != nil {
		response.Fail(c, http.StatusBadRequest, "confirmation_required", err.Error(), nil)
		return
	}
	if err := h.service.DeleteService(c.Request.Context(), c.Param("clusterId"), c.Param("namespace"), c.Param("name")); err != nil {
		h.fail(c, err, "service_delete_failed")
		return
	}
	response.NoContent(c)
}

func (h *ResourcesHandler) ListPVCs(c *gin.Context) {
	items, err := h.service.ListPVCs(c.Request.Context(), c.Param("clusterId"), c.Param("namespace"), c.Query("search"))
	if err != nil {
		h.fail(c, err, "pvc_list_failed")
		return
	}
	response.OK(c, items)
}

func (h *ResourcesHandler) GetPVC(c *gin.Context) {
	item, err := h.service.GetPVC(c.Request.Context(), c.Param("clusterId"), c.Param("namespace"), c.Param("name"))
	if err != nil {
		h.fail(c, err, "pvc_get_failed")
		return
	}
	response.OK(c, item)
}

func (h *ResourcesHandler) CreatePVC(c *gin.Context) {
	var req resourceSvc.PVCRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "invalid_request", err.Error(), nil)
		return
	}
	item, err := h.service.CreatePVC(c.Request.Context(), c.Param("clusterId"), req)
	if err != nil {
		h.fail(c, err, "pvc_create_failed")
		return
	}
	response.Created(c, item)
}

func (h *ResourcesHandler) DeletePVC(c *gin.Context) {
	if err := RequireConfirmation(c, "pvc delete"); err != nil {
		response.Fail(c, http.StatusBadRequest, "confirmation_required", err.Error(), nil)
		return
	}
	if err := h.service.DeletePVC(c.Request.Context(), c.Param("clusterId"), c.Param("namespace"), c.Param("name")); err != nil {
		h.fail(c, err, "pvc_delete_failed")
		return
	}
	response.NoContent(c)
}

func (h *ResourcesHandler) ExportYAML(c *gin.Context) {
	content, err := h.service.ExportYAML(c.Request.Context(), c.Param("clusterId"), c.Param("namespace"), c.Query("kind"), c.Param("name"))
	if err != nil {
		h.fail(c, err, "resource_export_failed")
		return
	}
	response.JSONMessage(c, http.StatusOK, gin.H{"content": content}, "yaml exported")
}

func (h *ResourcesHandler) fail(c *gin.Context, err error, code string) {
	if apierrors.IsNotFound(err) {
		response.Fail(c, http.StatusNotFound, code, err.Error(), nil)
		return
	}
	response.Fail(c, http.StatusBadRequest, code, err.Error(), nil)
}
