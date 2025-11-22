package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"grphqlApi/internal/config"
	"grphqlApi/internal/domain"
	"io"
	"net/http"
	"time"
)

type BesellerAPI struct {
	config *config.Config
	client *http.Client
}

func NewBesellerAPI(cfg *config.Config) *BesellerAPI {
	return &BesellerAPI{
		config: cfg,
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

func (api *BesellerAPI) GetCategoriesBatch(offset, limit int) ([]domain.Category, error) {
	query := domain.GraphQLRequest{
		Query: fmt.Sprintf(
			`query FilterCategory { 
			filterCategory(first: %d, offset: %d) { 
				id 
				name 
				parentCategory {
					id
					name
				}
			} 
		}`, limit, offset),
	}

	var response domain.CategoryResponse
	err := api.makeGraphQLRequest(query, &response)
	if err != nil {
		return nil, err
	}

	if len(response.Errors) > 0 {
		return nil, fmt.Errorf("GraphQL errors: %v", response.Errors)
	}

	return response.Data.FilterCategory, nil
}

func (api *BesellerAPI) GetProductsBatch(offset, limit int) ([]domain.Product, error) {
	query := domain.GraphQLRequest{
		Query: fmt.Sprintf(`query FilterProduct { 
			filterProduct(first: %d, offset: %d) { 
				id 
				name 
				price 
				oldPrice 
				statusId 
				vendorCode
				images {
					image
				}
				category {
					id
				}
			} 
		}`, limit, offset),
	}

	var response domain.ProductResponse
	err := api.makeGraphQLRequest(query, &response)
	if err != nil {
		return nil, err
	}

	if len(response.Errors) > 0 {
		return nil, fmt.Errorf("GraphQL errors: %v", response.Errors)
	}

	return response.Data.FilterProduct, nil
}

func (api *BesellerAPI) makeGraphQLRequest(query domain.GraphQLRequest, result interface{}) error {
	jsonData, err := json.Marshal(query)
	if err != nil {
		return fmt.Errorf("error marshaling query: %v", err)
	}

	req, err := http.NewRequest("POST", api.config.APIUrl, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := api.client.Do(req)
	if err != nil {
		return fmt.Errorf("error making request: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("error reading response: %v", err)
	}

	err = json.Unmarshal(body, result)
	if err != nil {
		return fmt.Errorf("error parsing response: %v", err)
	}

	return nil
}
