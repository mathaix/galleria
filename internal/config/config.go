package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL            string
	Port                   string
	Environment            string
	GCPProjectID           string
	GCSBucketBaseImages    string
	GCSBucketEditions      string
	ReplicateAPIToken      string
	ReplicateTxt2ImgModel  string
	ReplicateImg2ImgModel  string
	JWTSecret              string
	GoogleAPIKey           string
	NanoBananaAPIKey       string
	ValidatorProvider      string
	ValidatorModel         string
	OllamaBaseURL          string
	OpenAIAPIKey           string
}

func Load() (*Config, error) {
	// Load .env file if it exists (ignore error in production)
	_ = godotenv.Load()

	// Try ANTHROPIC_API_KEY first, fall back to GOOGLE_API_KEY
	anthropicKey := getEnv("ANTHROPIC_API_KEY", "")
	if anthropicKey == "" {
		anthropicKey = getEnv("GOOGLE_API_KEY", "")
	}

	cfg := &Config{
		DatabaseURL:            getEnv("DATABASE_URL", ""),
		Port:                   getEnv("PORT", "8080"),
		Environment:            getEnv("ENV", "development"),
		GCPProjectID:           getEnv("GCP_PROJECT_ID", ""),
		GCSBucketBaseImages:    getEnv("GCS_BUCKET_BASE_IMAGES", "prompt-universe-base-images"),
		GCSBucketEditions:      getEnv("GCS_BUCKET_EDITIONS", "prompt-universe-editions"),
		ReplicateAPIToken:      getEnv("REPLICATE_API_TOKEN", ""),
		ReplicateTxt2ImgModel:  getEnv("REPLICATE_TXT2IMG_MODEL", "black-forest-labs/flux-schnell"),
		ReplicateImg2ImgModel:  getEnv("REPLICATE_IMG2IMG_MODEL", "stability-ai/stable-diffusion-img2img"),
		JWTSecret:              getEnv("JWT_SECRET", ""),
		GoogleAPIKey:           anthropicKey,                    // Anthropic API key (for Claude validation)
		NanoBananaAPIKey:       getEnv("GOOGLE_API_KEY", ""),   // Use actual Google API key for Nano Banana
		ValidatorProvider:      getEnv("VALIDATOR_PROVIDER", "anthropic"),
		ValidatorModel:         getEnv("VALIDATOR_MODEL", "claude-3-haiku-20240307"),
		OllamaBaseURL:          getEnv("OLLAMA_BASE_URL", "http://localhost:11434"),
		OpenAIAPIKey:           getEnv("OPENAI_API_KEY", ""),
	}

	return cfg, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
