package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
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

	engine := router.New(
		logger,
		clusterHandler,
		namespacesHandler,
		workloadsHandler,
		podsHandler,
		resourcesHandler,
		yamlHandler,
		cfg.FrontendDist,
	)
	server := &http.Server{
		Addr:              cfg.AppAddr,
		Handler:           engine,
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
