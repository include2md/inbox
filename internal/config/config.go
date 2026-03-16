package config

import "os"

type Config struct {
	NATSURL   string
	MongoURI  string
	MongoDB   string
	RedisAddr string
	Namespace string
}

func Load() Config {
	return Config{
		NATSURL:   getenv("INBOX_NATS_URL", "nats://localhost:4222"),
		MongoURI:  getenv("INBOX_MONGO_URI", "mongodb://localhost:27017"),
		MongoDB:   getenv("INBOX_MONGO_DB", "inbox"),
		RedisAddr: getenv("INBOX_REDIS_ADDR", "localhost:6379"),
		Namespace: getenv("INBOX_NAMESPACE", "TW.XX"),
	}
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
