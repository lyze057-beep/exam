package redis

import (
	"6/work/exam/internal/framwork/config"
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

var ctx = context.Background()
var Rdb *redis.Client

func InitRedis(rdb *config.Redis) {
	Rdb = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", rdb.Host, rdb.Port),
		Password: rdb.Password, // no password set
		DB:       0,            // use default DB
	})

	err := Rdb.Set(ctx, "test", "hello", 0).Err()
	if err != nil {
		panic(err)
	}
	fmt.Println("redis init success")
}
