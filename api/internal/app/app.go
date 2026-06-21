package app

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"user-dashboard/api/internal/audit"
	"user-dashboard/api/internal/auth"
	"user-dashboard/api/internal/platform/config"
	"user-dashboard/api/internal/platform/middleware"
	"user-dashboard/api/internal/platform/util"
	"user-dashboard/api/internal/user"
)

type Application struct {
	cfg        *config.Config
	server     *http.Server
	auditMod   *audit.Module
	mongoClient *mongo.Client
}

func New(cfg *config.Config) (*Application, error) {
	gin.SetMode(cfg.GinMode)

	db, err := gorm.Open(postgres.Open(cfg.PostgresDSN()), &gorm.Config{
		Logger: logger.New(log.New(os.Stdout, "\r\n", log.LstdFlags), logger.Config{
			SlowThreshold:             200 * time.Millisecond,
			LogLevel:                  logger.Info,
			IgnoreRecordNotFoundError: true,
			Colorful:                  true,
		}),
	})
	if err != nil {
		return nil, fmt.Errorf("postgres: %w", err)
	}

	if err := db.AutoMigrate(&user.User{}); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}

	mongoClient, err := mongo.Connect(context.Background(), options.Client().ApplyURI(cfg.MongoURI))
	if err != nil {
		return nil, fmt.Errorf("mongo connect: %w", err)
	}

	mongoDB := mongoClient.Database(cfg.MongoDatabase)
	fmt.Println("Connected to MongoDB")
	auditMod, err := audit.NewModule(mongoDB, cfg)
	if err != nil {
		_ = mongoClient.Disconnect(context.Background())
		return nil, fmt.Errorf("audit module: %w", err)
	}
	fmt.Println("Audit module created")
	jwtManager := util.NewJWTManager(cfg.JWTSecret, cfg.JWTExpiryHours)
	fmt.Println("JWT manager created")
	userMod := user.NewModule(db, auditMod.Publisher)
	fmt.Println("User module created")
	authMod := auth.NewModule(userMod.Repo, jwtManager)

	router := buildRouter(cfg, authMod, userMod, auditMod, jwtManager)
	fmt.Println("Router created")
	return &Application{
		cfg: cfg,
		server: &http.Server{
			Addr:    fmt.Sprintf(":%d", cfg.AppPort),
			Handler: router,
		},
		auditMod:    auditMod,
		mongoClient: mongoClient,
	}, nil
}

func buildRouter(cfg *config.Config, authMod *auth.Module, userMod *user.Module, auditMod *audit.Module, jwtManager *util.JWTManager) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(gin.Logger())
	r.Use(middleware.CORS(cfg.CORSAllowedOrigins))

	healthHandler := func(c *gin.Context) {
		if c.Request.Method == http.MethodHead {
			c.Status(http.StatusOK)
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	}
	r.GET("/health", healthHandler)
	r.HEAD("/health", healthHandler)

	v1 := r.Group("/api/v1")
	jwtAuth := middleware.JWTAuth(jwtManager)
	requireAdmin := middleware.RequireRole(string(user.RoleAdmin), string(user.RoleSuperAdmin))
	requireSuperAdmin := middleware.RequireRole(string(user.RoleSuperAdmin))
	auth.RegisterRoutes(v1, authMod.Handler, jwtAuth)
	user.RegisterRoutes(v1, userMod.Handler, jwtAuth, requireAdmin)
	audit.RegisterRoutes(v1, auditMod.Handler, jwtAuth, requireSuperAdmin)

	return r
}

func (a *Application) Run() error {
	fmt.Println("Running server")
	defer a.shutdown()

	go func() {
		log.Printf("server listening on :%d", a.cfg.AppPort)
		if err := a.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return a.server.Shutdown(ctx)
}

func (a *Application) shutdown() {
	a.auditMod.Close(5 * time.Second)
	if a.mongoClient != nil {
		_ = a.mongoClient.Disconnect(context.Background())
	}
}
