package valyu

import (
	"context"
	"net/http"
	"net/url"
)

// Datasource describes a single Valyu dataset.
type Datasource struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	Description    string   `json:"description"`
	Category       string   `json:"category"`
	Type           string   `json:"type"`
	Modality       []string `json:"modality,omitempty"`
	Topics         []string `json:"topics,omitempty"`
	Languages      []string `json:"languages,omitempty"`
	Source         string   `json:"source,omitempty"`
	ExampleQueries []string `json:"example_queries,omitempty"`
	Pricing        *struct {
		CPM float64 `json:"cpm"`
	} `json:"pricing,omitempty"`
	ResponseSchema  map[string]any `json:"response_schema,omitempty"`
	UpdateFrequency string         `json:"update_frequency,omitempty"`
	Size            *int64         `json:"size,omitempty"`
	Coverage        *struct {
		StartDate *string `json:"start_date,omitempty"`
		EndDate   *string `json:"end_date,omitempty"`
	} `json:"coverage,omitempty"`
}

// DatasourceCategory describes a dataset category.
type DatasourceCategory struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	DatasetCount int    `json:"dataset_count"`
}

// DatasourcesList lists available datasources, optionally filtered by category.
func (c *Client) DatasourcesList(ctx context.Context, category string) ([]Datasource, error) {
	q := url.Values{}
	if category != "" {
		q.Set("category", category)
	}
	var resp struct {
		Datasources []Datasource `json:"datasources"`
	}
	if err := c.doJSON(ctx, http.MethodGet, "/datasources", q, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Datasources, nil
}

// DatasourcesCategories lists available datasource categories.
func (c *Client) DatasourcesCategories(ctx context.Context) ([]DatasourceCategory, error) {
	var resp struct {
		Categories []DatasourceCategory `json:"categories"`
	}
	if err := c.doJSON(ctx, http.MethodGet, "/datasources/categories", nil, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Categories, nil
}
