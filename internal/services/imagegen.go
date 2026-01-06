package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type ImageGenService struct {
	apiToken       string
	txt2imgModel   string
	img2imgModel   string
	httpClient     *http.Client
}

func NewImageGenService(apiToken, txt2imgModel, img2imgModel string) *ImageGenService {
	return &ImageGenService{
		apiToken:     apiToken,
		txt2imgModel: txt2imgModel,
		img2imgModel: img2imgModel,
		httpClient: &http.Client{
			Timeout: 120 * time.Second,
		},
	}
}

type Txt2ImgRequest struct {
	Prompt string
}

type Img2ImgRequest struct {
	Image    string
	Prompt   string
	Strength float64
}

// Txt2Img generates an image from text prompt
func (s *ImageGenService) Txt2Img(ctx context.Context, req Txt2ImgRequest) (string, error) {
	payload := map[string]interface{}{
		"version": "latest",
		"input": map[string]interface{}{
			"prompt": req.Prompt,
		},
	}

	return s.callReplicate(ctx, s.txt2imgModel, payload)
}

// Img2Img transforms an image based on prompt
func (s *ImageGenService) Img2Img(ctx context.Context, req Img2ImgRequest) (string, error) {
	if req.Strength == 0 {
		req.Strength = 0.8 // default transformation strength
	}

	payload := map[string]interface{}{
		"version": "latest",
		"input": map[string]interface{}{
			"image":    req.Image,
			"prompt":   req.Prompt,
			"strength": req.Strength,
		},
	}

	return s.callReplicate(ctx, s.img2imgModel, payload)
}

func (s *ImageGenService) callReplicate(ctx context.Context, model string, payload map[string]interface{}) (string, error) {
	url := fmt.Sprintf("https://api.replicate.com/v1/models/%s/predictions", model)

	body, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("marshal payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Authorization", "Token "+s.apiToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("replicate API error: %d - %s", resp.StatusCode, string(bodyBytes))
	}

	var result struct {
		ID     string   `json:"id"`
		Status string   `json:"status"`
		Output []string `json:"output"`
		GetURL string   `json:"urls.get"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode response: %w", err)
	}

	// Poll for completion (simplified - production should use webhooks or better polling)
	imageURL, err := s.pollForCompletion(ctx, result.GetURL)
	if err != nil {
		return "", fmt.Errorf("poll for completion: %w", err)
	}

	return imageURL, nil
}

func (s *ImageGenService) pollForCompletion(ctx context.Context, getURL string) (string, error) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	timeout := time.After(120 * time.Second)

	for {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-timeout:
			return "", fmt.Errorf("timeout waiting for image generation")
		case <-ticker.C:
			req, err := http.NewRequestWithContext(ctx, "GET", getURL, nil)
			if err != nil {
				return "", err
			}
			req.Header.Set("Authorization", "Token "+s.apiToken)

			resp, err := s.httpClient.Do(req)
			if err != nil {
				continue
			}

			var result struct {
				Status string   `json:"status"`
				Output []string `json:"output"`
			}

			if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
				resp.Body.Close()
				continue
			}
			resp.Body.Close()

			if result.Status == "succeeded" && len(result.Output) > 0 {
				return result.Output[0], nil
			}

			if result.Status == "failed" {
				return "", fmt.Errorf("image generation failed")
			}
		}
	}
}
