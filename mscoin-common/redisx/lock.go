package redisx

import (
	"context"
	"github.com/google/uuid"
	"time"
)

var unlockScript = `
if redis.call("get", KEYS[1]) == ARGV[1] then
	return redis.call("del", KEYS[1])
end
return 0
`

type RedisLock struct {
	client *Client
	key    string
	token  string
	ttl    time.Duration
}

func NewRedisLock(client *Client, key string) *RedisLock {
	return &RedisLock{
		client: client,
		key:    key,
		token:  uuid.NewString(),
		ttl:    30 * time.Second,
	}
}

func (l *RedisLock) Acquire() (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return l.client.Raw().SetNX(ctx, l.key, l.token, l.ttl).Result()
}

func (l *RedisLock) Release() {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_, _ = l.client.Raw().Eval(ctx, unlockScript, []string{l.key}, l.token).Result()
}
