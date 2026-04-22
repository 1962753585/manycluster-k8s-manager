package main

import (
	"context"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"go.uber.org/zap"

	"github.com/lixin/k8s-manyclustermanager/backend/internal/api/handlers"
	"github.com/lixin/k8s-manyclustermanager/backend/internal/api/router"
	"github.com/lixin/k8s-manyclustermanager/backend/internal/cluster/registry"
	"github.com/lixin/k8s-manyclustermanager/backend/internal/config"
	"github.com/lixin/k8s-manyclustermanager/backend/internal/persistence"
	"github.com/lixin/k8s-manyclustermanager/backend/internal/persistence/repositories"
	cryptoSvc "github.com/lixin/k8s-manyclustermanager/backend/internal/security/crypto"
	clusterSvc "github.com/lixin/k8s-manyclustermanager/backend/internal/service/clusters"
	namespaceSvc "github.com/lixin/k8s-manyclustermanager/backend/internal/service/namespaces"
	resourceSvc "github.com/lixin/k8s-manyclustermanager/backend/internal/service/resources"
	workloadSvc "github.com/lixin/k8s-manyclustermanager/backend/internal/service/workloads"
	staticassets "github.com/lixin/k8s-manyclustermanager/backend/static"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	logger, err := zap.NewProduction()
	if cfg.AppEnv != "production" {
		logger, err = zap.NewDevelopment()
	}
	if err != nil {
		log.Fatalf("create logger: %v", err)
	}
	defer func() { _ = logger.Sync() }()

	ctx := context.Background()
	db, err := persistence.OpenSQLite(ctx, cfg.SQLitePath)
	if err != nil {
		logger.Fatal("open sqlite", zap.Error(err))
	}
	defer db.Close()

	if err := persistence.Migrate(ctx, db); err != nil {
		logger.Fatal("migrate sqlite", zap.Error(err))
	}

	cryptoService, err := cryptoSvc.NewService(cfg.EncryptionKeyHex, cfg.EncryptionKeyVer)
	if err != nil {
		logger.Fatal("build crypto service", zap.Error(err))
	}

	clusterRepo := repositories.NewClusterRepository(db)
	clusterRegistry := registry.New(clusterRepo, cryptoService)
	clusterService := clusterSvc.NewService(clusterRepo, clusterRegistry, cryptoService)
	namespaceService := namespaceSvc.NewService(clusterRegistry)
	resourceService := resourceSvc.NewService(clusterRegistry)
	workloadService := workloadSvc.NewService(clusterRegistry)
	podService := workloadSvc.NewPodService(clusterRegistry)

	clusterHandler := handlers.NewClustersHandler(clusterService)
	namespacesHandler := handlers.NewNamespacesHandler(namespaceService)
	workloadsHandler := handlers.NewWorkloadsHandler(workloadService)
	podsHandler := handlers.NewPodsHandler(podService)
	resourcesHandler := handlers.NewResourcesHandler(resourceService)
	yamlHandler := handlers.NewYAMLHandler(resourceService)

	frontendDist := resolveFrontendDist(cfg.FrontendDist)
	engine := router.New(
		logger,
		clusterHandler,
		namespacesHandler,
		workloadsHandler,
		podsHandler,
		resourcesHandler,
		yamlHandler,
		frontendDist,
	)
	handler := http.Handler(engine)
	if frontendDist == "" {
		embeddedHandler, err := newEmbeddedFrontendHandler()
		if err != nil {
			logger.Warn("embedded frontend unavailable", zap.Error(err))
		} else {
			logger.Info("frontend dist missing, serving embedded fallback")
			handler = withEmbeddedFrontend(handler, embeddedHandler)
		}
	}
	server := &http.Server{
		Addr:              cfg.AppAddr,
		Handler:           handler,
		ReadHeaderTimeout: 15 * time.Second,
	}

	go func() {
		logger.Info("server starting", zap.String("addr", cfg.AppAddr))
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("server failed", zap.Error(err))
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", zap.Error(err))
	}
}

func resolveFrontendDist(frontendDist string) string {
	if frontendDist == "" {
		return ""
	}

	info, err := os.Stat(filepath.Join(frontendDist, "index.html"))
	if err != nil || info.IsDir() {
		return ""
	}
	return frontendDist
}

func newEmbeddedFrontendHandler() (http.Handler, error) {
	sub, err := fs.Sub(staticassets.Files, ".")
	if err != nil {
		return nil, err
	}

	fileServer := http.FileServer(http.FS(sub))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assetPath := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if assetPath == "." || assetPath == "" {
			assetPath = "index.html"
		}

		if assetPath != "index.html" {
			if _, err := fs.Stat(sub, assetPath); err == nil {
				fileServer.ServeHTTP(w, r)
				return
			}
		}

		http.ServeFileFS(w, r, sub, "index.html")
	}), nil
}

func withEmbeddedFrontend(next http.Handler, frontend http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if shouldServeEmbeddedFrontend(r) {
			frontend.ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func shouldServeEmbeddedFrontend(r *http.Request) bool {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return false
	}

	switch {
	case r.URL.Path == "/healthz":
		return false
	case strings.HasPrefix(r.URL.Path, "/api/"):
		return false
	default:
		return true
	}
}
