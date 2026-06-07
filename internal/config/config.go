package config

import (
	"fmt"
	"os"
	"strings"
)

type S3Config struct {
	Endpoint     string
	Bucket       string
	Region       string
	AccessKey    string
	SecretKey    string
	UsePathStyle bool
}

var (
	databaseDSN       string
	hashServiceAddr   string
	valkeyMetaAddr    string
	valkeyContentAddr string
	s3Config          S3Config
)

// MustLoad loads configuration or panics
func MustLoad() {
	postgresUser := mustLoadSecret("DB_USER")
	postgresPswd := mustLoadSecret("DB_PASSWORD")
	postgresHost := mustGetEnv("DB_HOST")
	postgresDBName := mustGetEnv("DB_NAME")

	databaseDSN = fmt.Sprintf(
		"postgresql://%s:%s@%s/%s?sslmode=disable",
		postgresUser,
		postgresPswd,
		postgresHost,
		postgresDBName,
	)

	hashServiceAddr = mustGetEnv("HASH_SERVICE_ADDR")
	valkeyMetaAddr = mustGetEnv("VALKEY_META_ADDR")
	valkeyContentAddr = mustGetEnv("VALKEY_CONTENT_ADDR")

	s3Config.Endpoint = mustGetEnv("S3_ENDPOINT")
	s3Config.Bucket = getEnvOr("S3_BUCKET", "pastor-blocks")
	s3Config.Region = getEnvOr("S3_REGION", "us-east-1")
	usePathStyle := getEnvOr("S3_USE_PATH_STYLE", "true")
	s3Config.UsePathStyle = usePathStyle == "true"
	s3Config.AccessKey = mustLoadSecret("S3_ACCESS_KEY")
	s3Config.SecretKey = mustLoadSecret("S3_SECRET_KEY")
}

// Tries *_FILE first, then direct env var
func mustLoadSecret(envKey string) string {
	fileEnvKey := envKey + "_FILE"
	if filePath, ok := os.LookupEnv(fileEnvKey); ok {
		value, err := loadFromFile(filePath)
		if err != nil {
			panic(err)
		}
		return value
	}

	if value, ok := os.LookupEnv(envKey); ok {
		return value
	}

	panic(fmt.Sprintf("Neither %s nor %s is set", envKey, fileEnvKey))
}

func mustGetEnv(key string) string {
	value, ok := os.LookupEnv(key)
	if !ok {
		panic(fmt.Sprintf("No %s env", key))
	}
	return value
}

func getEnvOr(key, def string) string {
	value, ok := os.LookupEnv(key)
	if !ok {
		return def
	}
	return value
}

func loadFromFile(filePath string) (string, error) {
	bytes, err := os.ReadFile(filePath)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(bytes)), nil
}

//
// Getters
//

func DatabaseDSN() string {
	return databaseDSN
}

func S3Conf() S3Config {
	return s3Config
}

func HashServiceAddr() string {
	return hashServiceAddr
}

func PasteMetaCacheAddr() string {
	return valkeyMetaAddr
}

func PasteContentCacheAddr() string {
	return valkeyContentAddr
}
