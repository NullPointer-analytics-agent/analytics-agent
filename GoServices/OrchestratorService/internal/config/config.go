package config

import "os"

type Config struct {
	Port            string
	LLMURL          string
	ModelCheckerURL string
}

func Load() Config {
	return Config{
		Port:            getEnv("PORT", "8082"),
		LLMURL:          getEnv("LLM_URL", "http://localhost:5155"),
		ModelCheckerURL: getEnv("MODEL_CHECKER_URL", "http://localhost:8081"),
	}
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
