package handlers

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/lixin/k8s-manyclustermanager/backend/internal/api/response"
	workloadSvc "github.com/lixin/k8s-manyclustermanager/backend/internal/service/workloads"
)

type PodsHandler struct {
	service *workloadSvc.PodService
}

func NewPodsHandler(service *workloadSvc.PodService) *PodsHandler {
	return &PodsHandler{service: service}
}

func (h *PodsHandler) Get(c *gin.Context) {
	item, err := h.service.Get(c.Request.Context(), c.Param("clusterId"), c.Param("namespace"), c.Param("podName"))
	if err != nil {
		h.fail(c, "pod_get_failed", err)
		return
	}
	response.OK(c, item)
}

func (h *PodsHandler) Events(c *gin.Context) {
	items, err := h.service.Events(c.Request.Context(), c.Param("clusterId"), c.Param("namespace"), c.Param("podName"))
	if err != nil {
		h.fail(c, "pod_events_failed", err)
		return
	}
	response.OK(c, items)
}

func (h *PodsHandler) StreamLogs(c *gin.Context) {
	tailLines, err := parseOptionalInt64(c.Query("tailLines"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "invalid_request", err.Error(), nil)
		return
	}
	sinceSeconds, err := parseOptionalInt64(c.Query("sinceSeconds"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "invalid_request", err.Error(), nil)
		return
	}
	stream, err := h.service.OpenLogStream(c.Request.Context(), c.Param("clusterId"), c.Param("namespace"), c.Param("podName"), c.Query("container"), tailLines, sinceSeconds)
	if err != nil {
		h.fail(c, "pod_logs_failed", err)
		return
	}
	defer stream.Close()

	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.WriteHeader(http.StatusOK)
	c.Writer.Flush()

	err = workloadSvc.StreamLogLines(stream, func(line string) error {
		if _, writeErr := fmt.Fprintf(c.Writer, "data: %s\n\n", line); writeErr != nil {
			return writeErr
		}
		c.Writer.Flush()
		return nil
	})
	if err != nil && c.Request.Context().Err() == nil {
		_, _ = fmt.Fprintf(c.Writer, "event: error\ndata: %s\n\n", err.Error())
		c.Writer.Flush()
	}
}

func (h *PodsHandler) fail(c *gin.Context, code string, err error) {
	status := http.StatusBadRequest
	if workloadSvc.IsNotFound(err) {
		status = http.StatusNotFound
	}
	response.Fail(c, status, code, err.Error(), nil)
}

func parseOptionalInt64(value string) (*int64, error) {
	if value == "" {
		return nil, nil
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid integer value %q", value)
	}
	return &parsed, nil
}
