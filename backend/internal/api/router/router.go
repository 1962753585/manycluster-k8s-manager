package router

import (
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/lixin/k8s-manyclustermanager/backend/internal/api/handlers"
	"github.com/lixin/k8s-manyclustermanager/backend/internal/api/middleware"
	"github.com/lixin/k8s-manyclustermanager/backend/internal/api/response"
)

func New(
	logger *zap.Logger,
	clusterHandler *handlers.ClustersHandler,
	namespacesHandler *handlers.NamespacesHandler,
	workloadsHandler *handlers.WorkloadsHandler,
	podsHandler *handlers.PodsHandler,
	resourcesHandler *handlers.ResourcesHandler,
	yamlHandler *handlers.YAMLHandler,
	frontendDist string,
) *gin.Engine {
	engine := gin.New()
	engine.Use(middleware.RequestID(), middleware.Logging(logger), middleware.Recovery(logger))

	engine.GET("/healthz", func(c *gin.Context) { response.OK(c, gin.H{"ok": true}) })

	api := engine.Group("/api/v1")
	{
		api.GET("/clusters", clusterHandler.List)
		api.POST("/clusters", clusterHandler.Create)
		api.GET("/clusters/:clusterId", clusterHandler.Get)
		api.PATCH("/clusters/:clusterId", clusterHandler.Update)
		api.DELETE("/clusters/:clusterId", clusterHandler.Delete)
		api.POST("/clusters/:clusterId/recheck", clusterHandler.Recheck)
		api.POST("/clusters/:clusterId/enable", clusterHandler.Enable)
		api.POST("/clusters/:clusterId/disable", clusterHandler.Disable)
		api.GET("/clusters/:clusterId/overview", clusterHandler.Overview)

		api.GET("/clusters/:clusterId/namespaces", namespacesHandler.List)
		api.POST("/clusters/:clusterId/namespaces", namespacesHandler.Create)
		api.PATCH("/clusters/:clusterId/namespaces/:namespace", namespacesHandler.Update)
		api.GET("/clusters/:clusterId/namespaces/:namespace/overview", namespacesHandler.Overview)
		api.GET("/clusters/:clusterId/namespaces/:namespace/delete-risk", namespacesHandler.DeleteRisk)
		api.DELETE("/clusters/:clusterId/namespaces/:namespace", namespacesHandler.Delete)
		api.GET("/clusters/:clusterId/namespaces/:namespace/pvcs", namespacesHandler.ListPVCs)
		api.POST("/clusters/:clusterId/namespaces/:namespace/pvcs", namespacesHandler.CreatePVC)
		api.GET("/clusters/:clusterId/namespaces/:namespace/pvcs/:pvcName", namespacesHandler.GetPVC)
		api.DELETE("/clusters/:clusterId/namespaces/:namespace/pvcs/:pvcName", namespacesHandler.DeletePVC)
		api.GET("/clusters/:clusterId/namespaces/:namespace/workloads", workloadsHandler.List)
		api.GET("/clusters/:clusterId/namespaces/:namespace/workloads/:kind/:name", workloadsHandler.Get)
		api.POST("/clusters/:clusterId/namespaces/:namespace/workloads/:kind/:name/scale", workloadsHandler.Scale)
		api.POST("/clusters/:clusterId/namespaces/:namespace/workloads/:kind/:name/restart", workloadsHandler.Restart)
		api.POST("/clusters/:clusterId/namespaces/:namespace/workloads/:kind/:name/rollback", workloadsHandler.Rollback)
		api.GET("/clusters/:clusterId/namespaces/:namespace/workloads/:kind/:name/export", workloadsHandler.ExportYAML)
		api.PUT("/clusters/:clusterId/namespaces/:namespace/workloads/:kind/:name", workloadsHandler.UpdateYAML)
		api.DELETE("/clusters/:clusterId/namespaces/:namespace/workloads/:kind/:name", workloadsHandler.Delete)
		api.GET("/clusters/:clusterId/namespaces/:namespace/pods/:podName", podsHandler.Get)
		api.GET("/clusters/:clusterId/namespaces/:namespace/pods/:podName/events", podsHandler.Events)
		api.GET("/clusters/:clusterId/namespaces/:namespace/pods/:podName/logs", podsHandler.StreamLogs)

		api.GET("/clusters/:clusterId/namespaces/:namespace/services", resourcesHandler.ListServices)
		api.POST("/clusters/:clusterId/namespaces/:namespace/services", resourcesHandler.UpsertService)
		api.GET("/clusters/:clusterId/namespaces/:namespace/services/:name", resourcesHandler.GetService)
		api.PUT("/clusters/:clusterId/namespaces/:namespace/services/:name", resourcesHandler.UpsertService)
		api.DELETE("/clusters/:clusterId/namespaces/:namespace/services/:name", resourcesHandler.DeleteService)
		api.GET("/clusters/:clusterId/namespaces/:namespace/configmaps", resourcesHandler.ListConfigMaps)
		api.POST("/clusters/:clusterId/namespaces/:namespace/configmaps", resourcesHandler.UpsertConfigMap)
		api.GET("/clusters/:clusterId/namespaces/:namespace/configmaps/:name", resourcesHandler.GetConfigMap)
		api.DELETE("/clusters/:clusterId/namespaces/:namespace/configmaps/:name", resourcesHandler.DeleteConfigMap)
		api.GET("/clusters/:clusterId/namespaces/:namespace/secrets", resourcesHandler.ListSecrets)
		api.POST("/clusters/:clusterId/namespaces/:namespace/secrets", resourcesHandler.UpsertSecret)
		api.GET("/clusters/:clusterId/namespaces/:namespace/secrets/:name", resourcesHandler.GetSecret)
		api.DELETE("/clusters/:clusterId/namespaces/:namespace/secrets/:name", resourcesHandler.DeleteSecret)
		api.GET("/clusters/:clusterId/namespaces/:namespace/resources/:name/export", resourcesHandler.ExportYAML)

		api.POST("/clusters/:clusterId/yaml/apply", yamlHandler.Apply)
		api.POST("/clusters/:clusterId/yaml/format", yamlHandler.Format)
	}

	if serveFrontend(engine, frontendDist) {
		return engine
	}

	engine.NoRoute(func(c *gin.Context) {
		response.Fail(c, http.StatusNotFound, "not_found", "route not found", nil)
	})

	return engine
}

func serveFrontend(engine *gin.Engine, frontendDist string) bool {
	if frontendDist == "" {
		return false
	}

	indexPath := filepath.Join(frontendDist, "index.html")
	info, err := os.Stat(indexPath)
	if err != nil || info.IsDir() {
		return false
	}

	assetsPath := filepath.Join(frontendDist, "assets")
	if info, err := os.Stat(assetsPath); err == nil && info.IsDir() {
		engine.StaticFS("/assets", http.Dir(assetsPath))
	}
	engine.NoRoute(func(c *gin.Context) {
		if c.Request.Method != http.MethodGet || len(c.Errors) > 0 {
			response.Fail(c, http.StatusNotFound, "not_found", "route not found", nil)
			return
		}
		if c.Request.URL.Path == "/favicon.ico" {
			faviconPath := filepath.Join(frontendDist, "favicon.ico")
			if _, err := os.Stat(faviconPath); err == nil {
				c.File(faviconPath)
				return
			}
		}
		if filepath.Ext(c.Request.URL.Path) != "" {
			response.Fail(c, http.StatusNotFound, "not_found", "route not found", nil)
			return
		}
		c.File(indexPath)
	})
	return true
}
