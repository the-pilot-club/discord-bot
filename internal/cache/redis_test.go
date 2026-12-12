package cache

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"

	"tpc-discord-bot/internal/config"
)

func TestCacheExpiry(t *testing.T) {
	for _, backend := range []string{"memory", "redis"} {
		t.Run(backend, func(t *testing.T) {
			original := config.RedisURL
			t.Cleanup(func() { CloseCache(); config.RedisURL = original })
			config.RedisURL = ""
			if backend == "redis" {
				config.RedisURL = os.Getenv("QA_REDIS_SOCKET")
				if config.RedisURL == "" {
					t.Skip("set QA_REDIS_SOCKET to an isolated Redis socket")
				}
			}
			InitCache()
			if usingRedis != (backend == "redis") {
				t.Fatalf("wrong cache backend")
			}
			ctx := context.Background()
			if err := Set(ctx, "qa:expiring", "sent", 20*time.Millisecond); err != nil {
				t.Fatal(err)
			}
			if err := Set(ctx, "qa:permanent", "sent", 0); err != nil {
				t.Fatal(err)
			}
			time.Sleep(50 * time.Millisecond)
			if _, err := Get(ctx, "qa:expiring"); !errors.Is(err, redis.Nil) {
				t.Errorf("expired key returned %v", err)
			}
			if usingRedis {
				CloseCache()
				InitCache()
			}
			if v, err := Get(ctx, "qa:permanent"); v != "sent" || err != nil {
				t.Fatalf("persistent key %q %v", v, err)
			}
		})
	}
}
