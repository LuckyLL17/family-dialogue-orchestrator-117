package config

import (
	"flag"
	"os"
	"strconv"
)

type Config = struct {
	Addr                  string
	DataFile              string
	TokenTTLHours         int
	DailyTopicHour        int
	WorkerIntervalSeconds int
	MaxRequestsPerMinute  int
	AudioDir              string
}

func Load() Config {
	addr := getenv("FAMILY_ADDR", ":8090")
	dataFile := getenv("FAMILY_DATA", "./data/family.json")
	audioDir := getenv("FAMILY_AUDIO", "./data/audio")
	ttl := getenvInt("FAMILY_TOKEN_TTL_HOURS", 72)
	dailyHour := getenvInt("FAMILY_DAILY_HOUR", 18)
	interval := getenvInt("FAMILY_WORKER_INTERVAL_SECONDS", 3)
	limit := getenvInt("FAMILY_RATE_LIMIT", 120)
	flag.String("addr", addr, "HTTP listen address")
	flag.Parse()
	return Config{Addr: addr, DataFile: dataFile, AudioDir: audioDir, TokenTTLHours: ttl, DailyTopicHour: dailyHour, WorkerIntervalSeconds: interval, MaxRequestsPerMinute: limit}
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getenvInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}
