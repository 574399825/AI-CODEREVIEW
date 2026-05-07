package api

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/ai-codereview/pro/internal/api/handler"
	"github.com/ai-codereview/pro/internal/api/middleware"
	"github.com/ai-codereview/pro/internal/repository"
	"github.com/ai-codereview/pro/internal/service"
	gitinfra "github.com/ai-codereview/pro/internal/infrastructure/git"
)

type Router struct {
	engine *gin.Engine
}

func NewRouter(
	authSvc     *service.AuthService,
	reviewSvc   *service.ReviewService,
	projectSvc  *service.ProjectService,
	userSvc     *service.UserService,
	logSvc      *service.LogService,
	gitRegistry *gitinfra.Registry,
	// repos
	roleRepo         *repository.RoleRepo,
	templateRepo     *repository.TemplateRepo,
	ruleRepo         *repository.ReviewRuleRepo,
	aiConfigRepo     *repository.AIConfigRepo,
	imConfigRepo     *repository.IMConfigRepo,
	reviewRepo       *repository.ReviewRepo,
	projectRepo      *repository.ProjectRepo,
	reportConfigRepo *repository.ReportConfigRepo,
	sentinelRepo     *repository.SentinelRepo,
	changeEventRepo  *repository.ChangeEventRepo,
) *Router {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.RequestLogger())
	r.Use(cors.New(cors.Config{
		AllowAllOrigins:  true,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Swagger UI
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Webhook (no auth required) — only records events, does NOT auto-trigger review
	webhookHandler := handler.NewWebhookHandler(gitRegistry, reviewSvc, changeEventRepo, projectRepo)
	r.POST("/webhook/:platform", webhookHandler.Handle)

	// Auth routes (no JWT required)
	authHandler := handler.NewAuthHandler(authSvc)
	auth := r.Group("/api/v1/auth")
	{
		auth.POST("/login", authHandler.Login)
		auth.POST("/refresh", authHandler.Refresh)
	}

	// Protected API routes
	jwtMW := middleware.JWT(authSvc)
	rbacMW := middleware.RBAC(roleRepo)

	api := r.Group("/api/v1", jwtMW, rbacMW)
	{
		// Auth
		api.POST("/auth/logout", authHandler.Logout)

		// Users
		userHandler := handler.NewUserHandler(userSvc)
		users := api.Group("/users")
		{
			users.GET("", userHandler.List)
			users.POST("", userHandler.Create)
			users.PUT("/:id", userHandler.Update)
			users.DELETE("/:id", userHandler.Delete)
		}

		// Roles
		roleHandler := handler.NewRoleHandler(roleRepo)
		roles := api.Group("/roles")
		{
			roles.GET("", roleHandler.List)
			roles.POST("", roleHandler.Create)
			roles.PUT("/:id", roleHandler.Update)
		}

		// Projects
		projectHandler := handler.NewProjectHandler(projectSvc)
		projects := api.Group("/projects")
		{
			projects.GET("", projectHandler.List)
			projects.POST("", projectHandler.Create)
			projects.GET("/:id", projectHandler.Get)
			projects.PUT("/:id", projectHandler.Update)
			projects.DELETE("/:id", projectHandler.Delete)

			// IM configs per project
			imHandler := handler.NewIMConfigHandler(imConfigRepo)
			projects.GET("/:id/im-configs", imHandler.ListByProject)

			// Manual review trigger
			reviewHandler2 := handler.NewReviewHandler(reviewRepo, reviewSvc)
			projects.POST("/:id/trigger-review", reviewHandler2.TriggerManual)
		}

		// Templates
		templateHandler := handler.NewTemplateHandler(templateRepo, ruleRepo)
		templates := api.Group("/templates")
		{
			templates.GET("", templateHandler.List)
			templates.POST("", templateHandler.Create)
			templates.GET("/:id", templateHandler.Get)
			templates.PUT("/:id", templateHandler.Update)
			templates.DELETE("/:id", templateHandler.Delete)
			templates.GET("/:id/rules", templateHandler.ListRules)
			templates.POST("/:id/rules", templateHandler.CreateRule)
			templates.PUT("/:id/rules/:rule_id", templateHandler.UpdateRule)
			templates.DELETE("/:id/rules/:rule_id", templateHandler.DeleteRule)
		}

		// AI Configs
		aiHandler := handler.NewAIConfigHandler(aiConfigRepo)
		aiConfigs := api.Group("/ai-configs")
		{
			aiConfigs.GET("", aiHandler.List)
			aiConfigs.POST("", aiHandler.Create)
			aiConfigs.PUT("/:id", aiHandler.Update)
			aiConfigs.DELETE("/:id", aiHandler.Delete)
			aiConfigs.POST("/:id/set-default", aiHandler.SetDefault)
		}

		// IM Configs (global CRUD)
		imHandler := handler.NewIMConfigHandler(imConfigRepo)
		imConfigs := api.Group("/im-configs")
		{
			imConfigs.POST("", imHandler.Create)
			imConfigs.PUT("/:id", imHandler.Update)
			imConfigs.DELETE("/:id", imHandler.Delete)
		}

		// Reviews
		reviewHandler := handler.NewReviewHandler(reviewRepo, reviewSvc)
		reviews := api.Group("/reviews")
		{
			reviews.GET("", reviewHandler.List)
			reviews.GET("/:id", reviewHandler.Get)
			reviews.POST("/:id/deep", reviewHandler.TriggerDeep)
		}

		// Dashboard
		dashboardHandler := handler.NewDashboardHandler(reviewRepo, projectRepo)
		dashboard := api.Group("/dashboard")
		{
			dashboard.GET("/overview", dashboardHandler.Overview)
			dashboard.GET("/trend", dashboardHandler.Trend)
			dashboard.GET("/members", dashboardHandler.Members)
		}

		// Change Events (webhook received, pending manual review)
		changeEventHandler := handler.NewChangeEventHandler(changeEventRepo, reviewSvc)
		changeEvents := api.Group("/change-events")
		{
			changeEvents.GET("", changeEventHandler.List)
			changeEvents.POST("/:id/trigger-review", changeEventHandler.TriggerReview)
			changeEvents.POST("/:id/ignore", changeEventHandler.Ignore)
		}

		// Logs
		logHandler := handler.NewLogHandler(logSvc)
		api.GET("/logs", logHandler.List)

		// Reports
		reportHandler := handler.NewReportHandler(reportConfigRepo)
		reports := api.Group("/reports")
		{
			reports.GET("", reportHandler.List)
			reports.POST("", reportHandler.Create)
			reports.PUT("/:id", reportHandler.Update)
			reports.DELETE("/:id", reportHandler.Delete)
		}

		// Sentinels
		sentinelHandler := handler.NewSentinelHandler(sentinelRepo)
		sentinels := api.Group("/sentinels")
		{
			sentinels.GET("", sentinelHandler.List)
			sentinels.POST("", sentinelHandler.Create)
			sentinels.PUT("/:id", sentinelHandler.Update)
			sentinels.DELETE("/:id", sentinelHandler.Delete)
		}
	}

	return &Router{engine: r}
}

func (r *Router) Engine() *gin.Engine {
	return r.engine
}
