package syllabus

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"time"
)

const defaultBaseURL = "https://kyoumu.office.uec.ac.jp/syllabus/"

type Config struct {
	BaseURL  *url.URL
	CacheTTL time.Duration
	Timeout  time.Duration
}

func LoadConfig() (Config, error) {
	baseText := envOrDefault("UEC_SYLLABUS_BASE_URL", defaultBaseURL)
	baseURL, err := url.Parse(baseText)
	if err != nil || baseURL.Scheme == "" || baseURL.Host == "" {
		return Config{}, fmt.Errorf("UEC_SYLLABUS_BASE_URL must be an absolute HTTP(S) URL")
	}
	cacheMinutes, err := positiveEnvInt("UEC_SYLLABUS_CACHE_MINUTES", 60)
	if err != nil {
		return Config{}, err
	}
	timeoutSeconds, err := positiveEnvInt("UEC_SYLLABUS_TIMEOUT_SECONDS", 20)
	if err != nil {
		return Config{}, err
	}
	return Config{BaseURL: baseURL, CacheTTL: time.Duration(cacheMinutes) * time.Minute, Timeout: time.Duration(timeoutSeconds) * time.Second}, nil
}

func envOrDefault(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func positiveEnvInt(name string, fallback int) (int, error) {
	value := os.Getenv(name)
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < 1 {
		return 0, fmt.Errorf("%s must be a positive integer, got %q", name, value)
	}
	return parsed, nil
}
