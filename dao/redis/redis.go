package redis

import (
	"context"
	"fmt"
	"gin-demo/settings"

	"github.com/redis/go-redis/v9"
)

var rdb *redis.Client

func Init(cfg *settings.RedisConfig) (err error) {
	//rdb = redis.NewClient(&redis.Options{
	//	Addr:     fmt.Sprintf("%s:%d", viper.GetString("redis.host"), viper.GetString("redis.port")),
	//	Password: viper.GetString("redis.password"),
	//	DB:       viper.GetInt("redis.db"),
	//	PoolSize: viper.GetInt("redis.pool_size"),
	//})
	rdb = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Password: cfg.Password,
		DB:       cfg.DB,
		PoolSize: cfg.PoolSize,
	})

	_, err = rdb.Ping(context.Background()).Result()
	return err
}

func Close() {
	_ = rdb.Close()
}
