package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/rafael-takahashi/boba/domain"
	"github.com/rafael-takahashi/boba/units"
)

type FDCClient struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

func NewFDCClient(apiKey string) *FDCClient {
	return &FDCClient{
		baseURL:    "https://api.nal.usda.gov/fdc/v1",
		apiKey:     apiKey,
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

type nutrient string

const (
	Protein        nutrient = "203"
	Fat            nutrient = "204"
	Carbs          nutrient = "205"
	EnergyGeneral  nutrient = "957"
	EnergySpecific nutrient = "958"
)

type fdcFood struct {
	Description   string `json:"description"`
	FoodNutrients []struct {
		NutrientNumber nutrient `json:"nutrientNumber"`
		Value          float64  `json:"value"`
	} `json:"foodNutrients"`
}

type fdcSearchResponse struct {
	Foods []fdcFood `json:"foods"`
}

func toDomain(f fdcFood) domain.Food {
	out := domain.Food{Name: f.Description}

	var energyGeneral, energySpecific units.Tenths

	for _, nut := range f.FoodNutrients {
		v := max(units.FromFloat(nut.Value), 0)
		switch nut.NutrientNumber {
		case Protein:
			out.Protein = v
		case Fat:
			out.Fat = v
		case Carbs:
			out.Carbs = v
		case EnergyGeneral:
			energyGeneral = v
		case EnergySpecific:
			energySpecific = v
		}
	}

	if energySpecific != 0 {
		out.Calories = energySpecific
	} else if energyGeneral != 0 {
		out.Calories = energyGeneral
	}

	return out
}

func (c *FDCClient) Ping(ctx context.Context) error {
	params := url.Values{}
	params.Set("api_key", c.apiKey)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		c.baseURL+"?"+params.Encode(),
		nil,
	)
	if err != nil {
		return err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("pinging FDC: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return &StatusError{Code: resp.StatusCode}
	}

	return nil
}

func (c *FDCClient) Search(ctx context.Context, query string) ([]domain.Food, error) {
	params := url.Values{}
	params.Set("query", query)
	params.Set("dataType", "Foundation")
	params.Set("api_key", c.apiKey)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		c.baseURL+"/foods/search?"+params.Encode(),
		nil,
	)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("searching FDC: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("searching FDC: unexpected status %s", resp.Status)
	}

	var body fdcSearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, fmt.Errorf("decoding FDC response: %w", err)
	}

	out := make([]domain.Food, 0, len(body.Foods))
	for _, f := range body.Foods {
		out = append(out, toDomain(f))
	}

	return out, nil
}
