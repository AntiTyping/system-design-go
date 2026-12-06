package elasticsearch

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/google/uuid"

	"yelp/internal/domain"
)

type SearchRepo struct {
	baseURL string
	client  *http.Client
}

func NewSearchRepo(baseURL string) *SearchRepo {
	return &SearchRepo{
		baseURL: baseURL,
		client:  &http.Client{},
	}
}

func (r *SearchRepo) Search(ctx context.Context, params *domain.SearchParams) (*domain.SearchResult, error) {
	must := []map[string]interface{}{}
	filter := []map[string]interface{}{}

	if params.Query != "" {
		must = append(must, map[string]interface{}{
			"multi_match": map[string]interface{}{
				"query":  params.Query,
				"fields": []string{"name^3", "description", "categories", "city"},
			},
		})
	}

	if params.Category != "" {
		filter = append(filter, map[string]interface{}{
			"term": map[string]interface{}{"categories": params.Category},
		})
	}

	if params.MinRating != nil {
		filter = append(filter, map[string]interface{}{
			"range": map[string]interface{}{"avg_rating": map[string]interface{}{"gte": *params.MinRating}},
		})
	}

	if params.PriceLow != nil || params.PriceHigh != nil {
		priceRange := map[string]interface{}{}
		if params.PriceLow != nil {
			priceRange["gte"] = *params.PriceLow
		}
		if params.PriceHigh != nil {
			priceRange["lte"] = *params.PriceHigh
		}
		filter = append(filter, map[string]interface{}{
			"range": map[string]interface{}{"price_range": priceRange},
		})
	}

	if params.Lat != nil && params.Lng != nil {
		radius := params.Radius
		if radius == "" {
			radius = "5km"
		}
		filter = append(filter, map[string]interface{}{
			"geo_distance": map[string]interface{}{
				"distance": radius,
				"location": map[string]interface{}{
					"lat": *params.Lat,
					"lon": *params.Lng,
				},
			},
		})
	}

	if len(must) == 0 {
		must = append(must, map[string]interface{}{"match_all": map[string]interface{}{}})
	}

	query := map[string]interface{}{
		"from": (params.Page - 1) * params.Size,
		"size": params.Size,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must":   must,
				"filter": filter,
			},
		},
		"sort": []interface{}{
			map[string]interface{}{"avg_rating": "desc"},
			"_score",
		},
	}

	body, err := json.Marshal(query)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", r.baseURL+"/businesses/_search", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := r.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("elasticsearch error %d: %s", resp.StatusCode, string(respBody))
	}

	var esResp esSearchResponse
	if err := json.Unmarshal(respBody, &esResp); err != nil {
		return nil, err
	}

	result := &domain.SearchResult{
		Businesses: make([]*domain.Business, 0, len(esResp.Hits.Hits)),
		Total:      esResp.Hits.Total.Value,
		Page:       params.Page,
		Size:       params.Size,
	}

	for _, hit := range esResp.Hits.Hits {
		b := &domain.Business{
			Name:        hit.Source.Name,
			Description: hit.Source.Description,
			Address:     hit.Source.Address,
			City:        hit.Source.City,
			State:       hit.Source.State,
			ZipCode:     hit.Source.ZipCode,
			Phone:       hit.Source.Phone,
			Website:     hit.Source.Website,
			PriceRange:  hit.Source.PriceRange,
			AvgRating:   hit.Source.AvgRating,
			ReviewCount: hit.Source.ReviewCount,
			Categories:  hit.Source.Categories,
		}
		if hit.Source.Location != nil {
			b.Latitude = hit.Source.Location.Lat
			b.Longitude = hit.Source.Location.Lon
		}
		if id, err := uuid.Parse(hit.Source.ID); err == nil {
			b.ID = id
		}
		result.Businesses = append(result.Businesses, b)
	}

	return result, nil
}

func (r *SearchRepo) Suggest(ctx context.Context, prefix string) (*domain.SuggestResult, error) {
	query := map[string]interface{}{
		"suggest": map[string]interface{}{
			"name-suggest": map[string]interface{}{
				"prefix": prefix,
				"completion": map[string]interface{}{
					"field":           "name_suggest",
					"size":            5,
					"skip_duplicates": true,
				},
			},
		},
	}

	body, err := json.Marshal(query)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", r.baseURL+"/businesses/_search", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := r.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var esResp esSuggestResponse
	if err := json.Unmarshal(respBody, &esResp); err != nil {
		return nil, err
	}

	result := &domain.SuggestResult{}
	for _, option := range esResp.Suggest.NameSuggest {
		for _, opt := range option.Options {
			result.Suggestions = append(result.Suggestions, domain.Suggestion{
				ID:   opt.Source.ID,
				Name: opt.Text,
			})
		}
	}

	return result, nil
}

func (r *SearchRepo) IndexBusiness(ctx context.Context, b *domain.Business) error {
	doc := map[string]interface{}{
		"id":           b.ID.String(),
		"name":         b.Name,
		"description":  b.Description,
		"address":      b.Address,
		"city":         b.City,
		"state":        b.State,
		"zip_code":     b.ZipCode,
		"phone":        b.Phone,
		"website":      b.Website,
		"price_range":  b.PriceRange,
		"avg_rating":   b.AvgRating,
		"review_count": b.ReviewCount,
		"categories":   b.Categories,
		"location": map[string]interface{}{
			"lat": b.Latitude,
			"lon": b.Longitude,
		},
		"name_suggest": map[string]interface{}{
			"input": []string{b.Name},
		},
	}

	body, err := json.Marshal(doc)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, "PUT",
		fmt.Sprintf("%s/businesses/_doc/%s", r.baseURL, b.ID.String()),
		bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := r.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("elasticsearch index error %d: %s", resp.StatusCode, string(respBody))
	}

	return nil
}

func (r *SearchRepo) DeleteBusiness(ctx context.Context, id string) error {
	req, err := http.NewRequestWithContext(ctx, "DELETE",
		fmt.Sprintf("%s/businesses/_doc/%s", r.baseURL, id), nil)
	if err != nil {
		return err
	}

	resp, err := r.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 && resp.StatusCode != 404 {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("elasticsearch delete error %d: %s", resp.StatusCode, string(respBody))
	}

	return nil
}

type esSearchResponse struct {
	Hits struct {
		Total struct {
			Value int `json:"value"`
		} `json:"total"`
		Hits []struct {
			Source esBusinessSource `json:"_source"`
		} `json:"hits"`
	} `json:"hits"`
}

type esBusinessSource struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Description *string       `json:"description"`
	Address     string        `json:"address"`
	City        string        `json:"city"`
	State       string        `json:"state"`
	ZipCode     string        `json:"zip_code"`
	Phone       *string       `json:"phone"`
	Website     *string       `json:"website"`
	PriceRange  *int          `json:"price_range"`
	AvgRating   float64       `json:"avg_rating"`
	ReviewCount int           `json:"review_count"`
	Categories  []string      `json:"categories"`
	Location    *esGeoPoint   `json:"location"`
}

type esGeoPoint struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

type esSuggestResponse struct {
	Suggest struct {
		NameSuggest []struct {
			Options []struct {
				Text   string `json:"text"`
				Source struct {
					ID string `json:"id"`
				} `json:"_source"`
			} `json:"options"`
		} `json:"name-suggest"`
	} `json:"suggest"`
}
