package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"yelp/internal/cache"
	"yelp/internal/config"
	"yelp/internal/handler"
	"yelp/internal/middleware"
	pgRepo "yelp/internal/repository/postgres"
	esRepo "yelp/internal/repository/elasticsearch"
	"yelp/internal/service"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("postgres: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("postgres ping: %v", err)
	}
	log.Println("connected to PostgreSQL")

	opts, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		log.Fatalf("redis url: %v", err)
	}
	rdb := redis.NewClient(opts)
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("redis ping: %v", err)
	}
	log.Println("connected to Redis")

	redisCache := cache.NewRedisCache(rdb)

	userRepo := pgRepo.NewUserRepo(pool)
	businessRepo := pgRepo.NewBusinessRepo(pool)
	reviewRepo := pgRepo.NewReviewRepo(pool)
	categoryRepo := pgRepo.NewCategoryRepo(pool)
	searchRepo := esRepo.NewSearchRepo(cfg.ElasticsearchURL)

	authSvc := service.NewAuthService(userRepo, cfg.JWTSecret)
	businessSvc := service.NewBusinessService(businessRepo, redisCache)
	reviewSvc := service.NewReviewService(reviewRepo, redisCache)
	searchSvc := service.NewSearchService(searchRepo, redisCache)

	authHandler := handler.NewAuthHandler(authSvc)
	businessHandler := handler.NewBusinessHandler(businessSvc)
	reviewHandler := handler.NewReviewHandler(reviewSvc)
	searchHandler := handler.NewSearchHandler(searchSvc)
	categoryHandler := handler.NewCategoryHandler(categoryRepo)
	abilitiesHandler := handler.NewAbilitiesHandler()

	r := chi.NewRouter()

	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(chimw.RealIP)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   strings.Split(cfg.AllowedOrigins, ","),
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Use(middleware.RateLimitMiddleware(rdb, 30, time.Minute))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	r.Route("/api", func(r chi.Router) {
		r.Post("/auth/register", authHandler.Register)
		r.Post("/auth/login", authHandler.Login)

		r.Get("/businesses", businessHandler.List)
		r.Get("/businesses/{id}", businessHandler.GetByID)

		r.Get("/businesses/{businessId}/reviews", reviewHandler.ListByBusiness)

		r.Get("/search", searchHandler.Search)
		r.Get("/search/suggest", searchHandler.Suggest)

		r.Get("/categories", categoryHandler.List)

		r.With(middleware.OptionalAuthMiddleware(cfg.JWTSecret)).Get("/abilities", abilitiesHandler.GetAbilities)

		r.Group(func(r chi.Router) {
			r.Use(middleware.AuthMiddleware(cfg.JWTSecret))
			r.Post("/businesses/{businessId}/reviews", reviewHandler.Create)
			r.Put("/reviews/{id}", reviewHandler.Update)
			r.Delete("/reviews/{id}", reviewHandler.Delete)
		})
	})

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
	}

	go func() {
		log.Printf("API server listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutting down...")

	shutCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	srv.Shutdown(shutCtx)
}
