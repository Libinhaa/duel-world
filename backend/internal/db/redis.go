package db

import "github.com/redis/go-redis/v9"

func NewRedis(url string) *redis.Client {
	opts, err := redis.ParseURL(url)
	if err != nil {
		panic("invalid Redis URL: " + err.Error())
	}
	return redis.NewClient(opts)
}
