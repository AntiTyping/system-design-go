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

	"bitly/internal/cache"
	"bitly/internal/config"
	"bitly/internal/handler"
	"bitly/internal/middleware"
	pgRepo "bitly/internal/repository/postgres"
	"bitly/internal/service"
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
	redisCounter := cache.NewRedisCounter(rdb)

	userRepo := pgRepo.NewUserRepo(pool)
	urlRepo := pgRepo.NewURLRepo(pool)
	clickRepo := pgRepo.NewClickRepo(pool)

	authSvc := service.NewAuthService(userRepo, cfg.JWTSecret)
	urlSvc := service.NewURLService(urlRepo, clickRepo, redisCache, redisCounter)
	clickSvc := service.NewClickService(clickRepo)

	authHandler := handler.NewAuthHandler(authSvc)
	redirectHandler := handler.NewRedirectHandler(urlSvc)
	urlHandler := handler.NewURLHandler(urlSvc, clickSvc)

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

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"service":"bitly","version":"1.0.0","endpoints":{` +
			`"health":"GET /health",` +
			`"redirect":"GET /{shortCode}",` +
			`"register":"POST /api/auth/register",` +
			`"login":"POST /api/auth/login",` +
			`"create_url":"POST /api/urls",` +
			`"list_urls":"GET /api/urls",` +
			`"delete_url":"DELETE /api/urls/{id}",` +
			`"url_stats":"GET /api/urls/{id}/stats"` +
			`}}`))
	})

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	r.With(middleware.RateLimitMiddleware(rdb, 100, time.Minute)).
		Get("/{shortCode}", redirectHandler.Redirect)

	r.Route("/api", func(r chi.Router) {
		r.Use(middleware.RateLimitMiddleware(rdb, 30, time.Minute))

		r.Post("/auth/register", authHandler.Register)
		r.Post("/auth/login", authHandler.Login)

		r.Group(func(r chi.Router) {
			r.Use(middleware.AuthMiddleware(cfg.JWTSecret))

			r.With(middleware.RateLimitMiddleware(rdb, 10, time.Minute)).
				Post("/urls", urlHandler.Create)
			r.Get("/urls", urlHandler.List)
			r.Get("/urls/{id}", urlHandler.GetByID)
			r.Delete("/urls/{id}", urlHandler.Delete)
			r.Get("/urls/{id}/stats", urlHandler.Stats)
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
