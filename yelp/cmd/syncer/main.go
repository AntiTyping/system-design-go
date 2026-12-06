package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"yelp/internal/config"
	"yelp/internal/domain"
	esRepo "yelp/internal/repository/elasticsearch"
)

func main() {
	cfg := config.Load()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("postgres: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("postgres ping: %v", err)
	}
	log.Println("syncer: connected to PostgreSQL")

	searchRepo := esRepo.NewSearchRepo(cfg.ElasticsearchURL)
	if err := ensureIndex(cfg.ElasticsearchURL); err != nil {
		log.Printf("syncer: index setup: %v (may already exist)", err)
	}

	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		<-quit
		cancel()
	}()

	log.Println("syncer: starting initial full sync")
	syncFull(ctx, pool, searchRepo)

	log.Println("syncer: starting poll loop (every 5s)")
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			log.Println("syncer: shutting down")
			return
		case <-ticker.C:
			syncRecent(ctx, pool, searchRepo)
		}
	}
}

func syncFull(ctx context.Context, pool *pgxpool.Pool, search domain.SearchRepository) {
	rows, err := pool.Query(ctx, `
		SELECT b.id, b.name, b.description, b.address, b.city, b.state, b.zip_code,
		       b.latitude, b.longitude, b.phone, b.website, b.price_range,
		       b.avg_rating, b.review_count,
		       COALESCE(
		           (SELECT array_agg(c.name) FROM business_categories bc
		            JOIN categories c ON c.id = bc.category_id
		            WHERE bc.business_id = b.id), '{}'
		       ) AS categories
		FROM businesses b
	`)
	if err != nil {
		log.Printf("syncer: full sync query error: %v", err)
		return
	}
	defer rows.Close()
	indexRows(ctx, rows, search, "full sync")
}

func syncRecent(ctx context.Context, pool *pgxpool.Pool, search domain.SearchRepository) {
	rows, err := pool.Query(ctx, `
		SELECT b.id, b.name, b.description, b.address, b.city, b.state, b.zip_code,
		       b.latitude, b.longitude, b.phone, b.website, b.price_range,
		       b.avg_rating, b.review_count,
		       COALESCE(
		           (SELECT array_agg(c.name) FROM business_categories bc
		            JOIN categories c ON c.id = bc.category_id
		            WHERE bc.business_id = b.id), '{}'
		       ) AS categories
		FROM businesses b
		WHERE b.updated_at > NOW() - INTERVAL '10 seconds'
		   OR b.created_at > NOW() - INTERVAL '10 seconds'
	`)
	if err != nil {
		log.Printf("syncer: query error: %v", err)
		return
	}
	defer rows.Close()
	indexRows(ctx, rows, search, "poll")
}

func indexRows(ctx context.Context, rows interface{ Next() bool; Scan(dest ...any) error }, search domain.SearchRepository, label string) {
	count := 0
	for rows.Next() {
		var b domain.Business
		var desc, phone, website *string
		var priceRange *int
		var categories []string

		err := rows.Scan(
			&b.ID, &b.Name, &desc, &b.Address, &b.City, &b.State, &b.ZipCode,
			&b.Latitude, &b.Longitude, &phone, &website, &priceRange,
			&b.AvgRating, &b.ReviewCount, &categories,
		)
		if err != nil {
			log.Printf("syncer: scan error: %v", err)
			continue
		}
		b.Description = desc
		b.Phone = phone
		b.Website = website
		b.PriceRange = priceRange
		b.Categories = categories

		if err := search.IndexBusiness(ctx, &b); err != nil {
			log.Printf("syncer: index error for %s: %v", b.ID, err)
		} else {
			count++
		}
	}
	if count > 0 {
		log.Printf("syncer: %s indexed %d businesses", label, count)
	}
}

func ensureIndex(esURL string) error {
	mapping := map[string]any{
		"mappings": map[string]any{
			"properties": map[string]any{
				"name":           map[string]any{"type": "text", "analyzer": "standard"},
				"name_suggest":   map[string]any{"type": "completion"},
				"description":  map[string]any{"type": "text"},
				"address":      map[string]any{"type": "text"},
				"city":         map[string]any{"type": "keyword"},
				"state":        map[string]any{"type": "keyword"},
				"location":     map[string]any{"type": "geo_point"},
				"categories":   map[string]any{"type": "keyword"},
				"avg_rating":   map[string]any{"type": "float"},
				"review_count": map[string]any{"type": "integer"},
				"price_range":  map[string]any{"type": "integer"},
			},
		},
	}
	body, _ := json.Marshal(mapping)
	req, _ := http.NewRequest("PUT", esURL+"/businesses", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 && resp.StatusCode != 400 {
		return fmt.Errorf("create index: status %d", resp.StatusCode)
	}
	return nil
}
