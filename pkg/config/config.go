package config

import (
	"log"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort string
	DBUrl   string
	Redis   string
	JWTSecret string 

	CDNStorageRoot string
	CDNBaseURL     string

	R2Endpoint        string
	R2Bucket          string
	R2AccessKeyID     string
	R2SecretAccessKey string
	VideoURLExpires   time.Duration
}

func LoadConfig() Config {

	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found")
	}

	return Config{
		AppPort: os.Getenv("APP_PORT"),

		DBUrl: "postgres://" +
			os.Getenv("DB_USER") + ":" +
			os.Getenv("DB_PASS") + "@" +
			os.Getenv("DB_HOST") + ":" +
			os.Getenv("DB_PORT") + "/" +
			os.Getenv("DB_NAME"),

		Redis: os.Getenv("REDIS_HOST") + ":" + os.Getenv("REDIS_PORT"),

		JWTSecret: os.Getenv("JWT_SECRET"),

		CDNStorageRoot: os.Getenv("CDN_STORAGE_ROOT"),
		CDNBaseURL:     os.Getenv("CDN_BASE_URL"),

		R2Endpoint:        os.Getenv("R2_ENDPOINT"),
		R2Bucket:          os.Getenv("R2_BUCKET"),
		R2AccessKeyID:     os.Getenv("R2_ACCESS_KEY_ID"),
		R2SecretAccessKey: os.Getenv("R2_SECRET_ACCESS_KEY"),
		VideoURLExpires:   videoURLExpires(),
	}
}

// VIDEO_URL_EXPIRES dalam detik, default 3 jam (samakan dengan api-ukai-syndrome).
func videoURLExpires() time.Duration {
	if n, err := strconv.Atoi(os.Getenv("VIDEO_URL_EXPIRES")); err == nil && n > 0 {
		return time.Duration(n) * time.Second
	}
	return 3 * time.Hour
}
