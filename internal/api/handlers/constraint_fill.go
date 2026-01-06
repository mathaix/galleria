package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/mantiz/prompt-universe/internal/config"
)

type ConstraintFillHandler struct {
	config *config.Config
}

func NewConstraintFillHandler(cfg *config.Config) *ConstraintFillHandler {
	return &ConstraintFillHandler{
		config: cfg,
	}
}

// Slot validation request
type SlotValidationRequest struct {
	SlotID  string   `json:"slotId"`
	Value   string   `json:"value"`
	Rule    string   `json:"rule"`
	Options []string `json:"options,omitempty"`
}

type ValidateSlotsRequest struct {
	Slots []SlotValidationRequest `json:"slots"`
}

type SlotValidationResult struct {
	SlotID string `json:"slotId"`
	Valid  bool   `json:"valid"`
	Reason string `json:"reason,omitempty"`
}

type ValidateSlotsResponse struct {
	Success          bool                   `json:"success"`
	Results          []SlotValidationResult `json:"results,omitempty"`
	ValidationErrors []SlotValidationResult `json:"validationErrors,omitempty"`
}

// Image generation request
type GenerateImageRequest struct {
	Prompt    string  `json:"prompt"`
	BaseImage *string `json:"baseImage,omitempty"`
}

type GenerateImageResponse struct {
	Success        bool   `json:"success"`
	ImageURL       string `json:"imageUrl,omitempty"`
	EnhancedPrompt string `json:"enhancedPrompt,omitempty"`
	OriginalPrompt string `json:"originalPrompt,omitempty"`
	Error          string `json:"error,omitempty"`
}

// ValidateSlots validates slot values against rules using configured LLM
func (h *ConstraintFillHandler) ValidateSlots(w http.ResponseWriter, r *http.Request) {
	var req ValidateSlotsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	if len(req.Slots) == 0 {
		http.Error(w, "No slots provided", http.StatusBadRequest)
		return
	}

	// Validate with configured provider
	results, err := h.validateWithLLM(req.Slots)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{
			"error": fmt.Sprintf("Validation failed: %v", err),
		})
		return
	}

	// Check for failures
	var failedValidations []SlotValidationResult
	for _, result := range results {
		if !result.Valid {
			failedValidations = append(failedValidations, result)
		}
	}

	response := ValidateSlotsResponse{
		Success: len(failedValidations) == 0,
		Results: results,
	}

	if len(failedValidations) > 0 {
		response.ValidationErrors = failedValidations
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GenerateImage generates an image from a validated prompt
func (h *ConstraintFillHandler) GenerateImage(w http.ResponseWriter, r *http.Request) {
	var req GenerateImageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	if req.Prompt == "" {
		http.Error(w, "Prompt is required", http.StatusBadRequest)
		return
	}

	// Step 1: Enhance prompt with Claude (if API key available) - OPTIONAL
	enhancedPrompt := req.Prompt
	if h.config.GoogleAPIKey != "" {
		enhanced, err := h.enhancePromptWithClaude(req.Prompt)
		if err != nil {
			// Log error but continue with original prompt
			fmt.Printf("Prompt enhancement failed (continuing with original): %v\n", err)
			enhancedPrompt = req.Prompt
		} else {
			enhancedPrompt = enhanced
			fmt.Printf("Prompt enhanced successfully\n")
		}
	}

	// Step 2: Generate image with Nano Banana
	systemPrompt := fmt.Sprintf("Create a 200 x 300 image that describes this scene where scene is %s", enhancedPrompt)

	imageURL, err := h.generateWithNanoBanana(systemPrompt, req.BaseImage)
	if err != nil {
		http.Error(w, fmt.Sprintf("Image generation failed: %v", err), http.StatusInternalServerError)
		return
	}

	response := GenerateImageResponse{
		Success:        true,
		ImageURL:       imageURL,
		EnhancedPrompt: enhancedPrompt,
		OriginalPrompt: req.Prompt,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// normalizeString removes non-letters and converts to lowercase for comparison
func normalizeString(s string) string {
	var result strings.Builder
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') {
			result.WriteRune(r)
		}
	}
	return result.String()
}

// validateWithLLM validates all slots using the configured LLM provider
func (h *ConstraintFillHandler) validateWithLLM(slots []SlotValidationRequest) ([]SlotValidationResult, error) {
	provider := h.config.ValidatorProvider
	if provider == "" {
		provider = "anthropic"
	}

	switch provider {
	case "anthropic":
		return h.validateWithAnthropic(slots)
	case "openai":
		return h.validateWithOpenAI(slots)
	case "ollama":
		return h.validateWithOllama(slots)
	default:
		return nil, fmt.Errorf("unknown validator provider: %s", provider)
	}
}

// validateWithAnthropic validates using Anthropic API
func (h *ConstraintFillHandler) validateWithAnthropic(slots []SlotValidationRequest) ([]SlotValidationResult, error) {
	if h.config.GoogleAPIKey == "" {
		return nil, fmt.Errorf("Google API key not configured")
	}

	results := make([]SlotValidationResult, len(slots))

	// Validate all slots in parallel for speed
	type validationJob struct {
		index int
		slot  SlotValidationRequest
	}

	jobs := make(chan validationJob, len(slots))
	resultsChan := make(chan struct {
		index  int
		result SlotValidationResult
	}, len(slots))

	// Start worker goroutines
	numWorkers := len(slots)
	if numWorkers > 5 {
		numWorkers = 5 // Limit to 5 concurrent requests
	}

	for w := 0; w < numWorkers; w++ {
		go func() {
			for job := range jobs {
				slot := job.slot
				i := job.index

				// If options are provided and value matches one of them, auto-accept
				if len(slot.Options) > 0 {
					valueNormalized := normalizeString(slot.Value)
					matched := false
					for _, opt := range slot.Options {
						if normalizeString(opt) == valueNormalized {
							resultsChan <- struct {
								index  int
								result SlotValidationResult
							}{
								index: i,
								result: SlotValidationResult{
									SlotID: slot.SlotID,
									Valid:  true,
									Reason: "",
								},
							}
							matched = true
							break
						}
					}
					if matched {
						continue // Skip LLM validation for this slot
					}
					// If options provided but value doesn't match any, reject
					resultsChan <- struct {
						index  int
						result SlotValidationResult
					}{
						index: i,
						result: SlotValidationResult{
							SlotID: slot.SlotID,
							Valid:  false,
							Reason: fmt.Sprintf("Value must be one of: %v", slot.Options),
						},
					}
					continue
				}

				// LLM validation for free-form slots (no options)
				prompt := fmt.Sprintf(`You are a strict validator for creative writing constraints. Validate whether the value properly fits the rule.

Value: "%s"
Rule: "%s"

IMPORTANT: Be strict but fair:
- The value must genuinely fit the rule description
- Accept reasonable and literal interpretations
- Reject values that are metaphorical stretches or don't fit well
- The rule defines what is acceptable

Examples:
- "library" for "a place within a house" → VALID (a library can be a room in a house)
- "balcony" for "a place within a library" → INVALID (balconies are not typically within libraries)
- "blue" for "a color of the sky" → VALID (literal match)
- "purple" for "a color of the sky" → VALID (sunsets can be purple)

Respond in JSON format with this structure:
{
  "valid": true/false,
  "reason": "brief explanation only if invalid"
}

Only respond with valid JSON, nothing else.`, slot.Value, slot.Rule)

		reqBody := map[string]interface{}{
			"model":      h.config.ValidatorModel,
			"max_tokens": 200,
			"messages": []map[string]string{
				{
					"role":    "user",
					"content": prompt,
				},
			},
		}

		jsonData, _ := json.Marshal(reqBody)

		req, err := http.NewRequest("POST", "https://api.anthropic.com/v1/messages", bytes.NewBuffer(jsonData))
		if err != nil {
			results[i] = SlotValidationResult{
				SlotID: slot.SlotID,
				Valid:  false,
				Reason: fmt.Sprintf("Request creation failed: %v", err),
			}
			continue
		}

		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("x-api-key", h.config.GoogleAPIKey)
		req.Header.Set("anthropic-version", "2023-06-01")

		client := &http.Client{}
		resp, err := client.Do(req)
		if err != nil {
			results[i] = SlotValidationResult{
				SlotID: slot.SlotID,
				Valid:  false,
				Reason: fmt.Sprintf("API call failed: %v", err),
			}
			continue
		}
		defer resp.Body.Close()

		var result SlotValidationResult
		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			result = SlotValidationResult{
				SlotID: slot.SlotID,
				Valid:  false,
				Reason: fmt.Sprintf("Anthropic API error: %s - %s", resp.Status, string(body)),
			}
		} else {
			var anthropicResp struct {
				Content []struct {
					Type string `json:"type"`
					Text string `json:"text"`
				} `json:"content"`
			}

			if err := json.NewDecoder(resp.Body).Decode(&anthropicResp); err != nil {
				result = SlotValidationResult{
					SlotID: slot.SlotID,
					Valid:  false,
					Reason: fmt.Sprintf("Failed to parse response: %v", err),
				}
			} else if len(anthropicResp.Content) > 0 {
				var validationResult struct {
					Valid  bool   `json:"valid"`
					Reason string `json:"reason"`
				}

				if err := json.Unmarshal([]byte(anthropicResp.Content[0].Text), &validationResult); err != nil {
					result = SlotValidationResult{
						SlotID: slot.SlotID,
						Valid:  false,
						Reason: "Failed to parse validation JSON",
					}
				} else {
					result = SlotValidationResult{
						SlotID: slot.SlotID,
						Valid:  validationResult.Valid,
						Reason: validationResult.Reason,
					}
				}
			}
		}

				resultsChan <- struct {
					index  int
					result SlotValidationResult
				}{index: i, result: result}
			}
		}()
	}

	// Send jobs
	for i, slot := range slots {
		jobs <- validationJob{index: i, slot: slot}
	}
	close(jobs)

	// Collect results
	for i := 0; i < len(slots); i++ {
		r := <-resultsChan
		results[r.index] = r.result
	}

	return results, nil
}

// validateWithOpenAI and validateWithOllama would be similar implementations
func (h *ConstraintFillHandler) validateWithOpenAI(slots []SlotValidationRequest) ([]SlotValidationResult, error) {
	return nil, fmt.Errorf("OpenAI validation not yet implemented")
}

func (h *ConstraintFillHandler) validateWithOllama(slots []SlotValidationRequest) ([]SlotValidationResult, error) {
	return nil, fmt.Errorf("Ollama validation not yet implemented")
}

// enhancePromptWithClaude enhances the prompt using Claude Sonnet
func (h *ConstraintFillHandler) enhancePromptWithClaude(prompt string) (string, error) {
	reqBody := map[string]interface{}{
		"model":      "claude-3-5-sonnet-20241022",
		"max_tokens": 1024,
		"messages": []map[string]string{
			{
				"role":    "user",
				"content": fmt.Sprintf(`You are a prompt enhancement assistant for image generation. Take this constraint-filled prompt and enhance it for better image generation while preserving the core meaning and constraints: "%s"

Return ONLY the enhanced prompt, nothing else.`, prompt),
			},
		},
	}

	jsonData, _ := json.Marshal(reqBody)

	req, err := http.NewRequest("POST", "https://api.anthropic.com/v1/messages", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", h.config.GoogleAPIKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Anthropic API error: %s", resp.Status)
	}

	var anthropicResp struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&anthropicResp); err != nil {
		return "", err
	}

	if len(anthropicResp.Content) > 0 && anthropicResp.Content[0].Type == "text" {
		return anthropicResp.Content[0].Text, nil
	}

	return prompt, nil
}

// generateWithNanoBanana generates an image using Google Gemini Nano Banana (image generation)
func (h *ConstraintFillHandler) generateWithNanoBanana(prompt string, baseImage *string) (string, error) {
	// Use NanoBananaAPIKey (which is set to GOOGLE_API_KEY in config)
	apiKey := h.config.NanoBananaAPIKey
	if apiKey == "" {
		return "", fmt.Errorf("Google API key not configured for image generation")
	}

	// Google Gemini API request format
	reqBody := map[string]interface{}{
		"contents": []map[string]interface{}{
			{
				"parts": []map[string]string{
					{
						"text": prompt,
					},
				},
			},
		},
	}

	jsonData, _ := json.Marshal(reqBody)

	// Google Gemini Nano Banana endpoint
	url := "https://generativelanguage.googleapis.com/v1beta/models/gemini-2.5-flash-image:generateContent?key=" + apiKey
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("Google Gemini API error: %s - %s", resp.Status, string(body))
	}

	// Google Gemini response format
	var geminiResp struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					InlineData struct {
						MimeType string `json:"mimeType"`
						Data     string `json:"data"`
					} `json:"inlineData"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&geminiResp); err != nil {
		return "", fmt.Errorf("failed to parse response: %v", err)
	}

	// Extract base64 image data - check all parts
	if len(geminiResp.Candidates) > 0 {
		for _, part := range geminiResp.Candidates[0].Content.Parts {
			imageData := part.InlineData.Data
			mimeType := part.InlineData.MimeType

			if imageData != "" && mimeType != "" {
				// Return as data URL for display in browser
				return fmt.Sprintf("data:%s;base64,%s", mimeType, imageData), nil
			}
		}
	}

	return "", fmt.Errorf("no image data in response")
}
