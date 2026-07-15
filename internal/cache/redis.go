package cache

import (
	"context"
	"fmt"

	"github.com/go-redis/redis"
	"github.com/muthu/cloud-native-book-platform/internal/config"
)

var ctx = context.Background()

func Connect(cfg *config.Config) (*redis.Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf("%s:%s", cfg.RedisHost, cfg.RedisPort),
	})

	err := rdb.Ping().Err()

	if err != nil {
		return nil, err
	}

	return rdb, nil

}
