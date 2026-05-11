package main

import (
	"context"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	_ "task5/docs"
	"task5/internal/auth"
	"task5/internal/client"
	"task5/internal/config"
	"task5/internal/database"
	v1 "task5/internal/handler/http/v1"
	"task5/internal/model"
	"task5/internal/repository"
	"task5/internal/service"
	"time"
)

// @title           Weather Master API
// @version         1.0
// @description     API для отслеживания погоды в разных городах и ведения истории запросов.
// @termsOfService  http://swagger.io/terms/
// @contact.name   Alzhan
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io
// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html
// @host      localhost:8080
// @BasePath  /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and then your personal token.
func main() {
	cfg, err := config.GetConfig(".env")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	db, err := database.NewGormPool(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	err = db.AutoMigrate(
		&model.User{},
		&model.UserCity{},
		&model.WeatherHistory{},
	)
	if err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}
	log.Println("Database migration completed")

	httpClient := &http.Client{
		Timeout: time.Second * 10,
	}
	jwtService := auth.NewJWTService(os.Getenv("JWT_SECRET"))
	weatherClt := client.NewWeatherClient(httpClient, cfg)
	repos := repository.NewRepositories(db)
	services := service.NewServices(repos, weatherClt, cfg, jwtService)

	h := v1.NewHandler(services, jwtService)

	router := chi.NewRouter()
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	h.InitRouter(router)

	router.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
	))

	server := &http.Server{
		Addr:         cfg.Port,
		Handler:      router,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		log.Printf("Server task5 started on port %s", cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	<-stop
	log.Println("Stopping server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server gracefully stopped")
}
