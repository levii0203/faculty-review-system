package rdb

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

var (
	ErrUserNotAuthorized = fmt.Errorf("user not authorized")
)

type RedisClient struct {
	Client *redis.Client
	Addr string
}

func NewRedisClient(addr string) *RedisClient {
	client := redis.NewClient(&redis.Options{
		Addr: addr,
		DB: 0,
	})
	return &RedisClient{
		Client: client,
		Addr: addr,
	}
}

func (r *RedisClient) Ping() {
	ctx,cancel := context.WithTimeout(context.Background(),10*time.Second)
	defer cancel()

	if err:=r.Client.Ping(ctx).Err(); err!=nil {
		panic(fmt.Errorf("redis failed: %s",err.Error()))
	}
}

func (r *RedisClient) GetTokenAccessCount(token string) (int,error) {
	ctx, cancel := context.WithTimeout(context.Background(),10*time.Second)
	defer cancel()

	result := r.Client.Get(ctx,token)
	if errors.Is(result.Err(),redis.Nil) {
		return 0, ErrUserNotAuthorized
	}
	if result.Err()!=nil {
		return 0,result.Err()
	}
	val , err := result.Result()
	if err!=nil {
		return 0,fmt.Errorf("runtime error: Get Token Access")
	}
	res,_ := strconv.Atoi(val)
	return res, nil
}

func (r *RedisClient) IncrementTokenAccessCount(token string) error {
	
	return nil
}