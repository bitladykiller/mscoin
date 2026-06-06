package redisx

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	goredis "github.com/go-redis/redis/v8"
	"github.com/zeromicro/go-zero/core/stores/cache"
	"reflect"
	"time"
)

type Client struct {
	raw goredis.UniversalClient
}

func New(conf cache.CacheConf) *Client {
	if len(conf) == 0 {
		panic("redis config is empty")
	}
	addrs := make([]string, 0, len(conf))
	for _, node := range conf {
		addrs = append(addrs, node.Host)
	}
	first := conf[0]
	raw := goredis.NewUniversalClient(&goredis.UniversalOptions{
		Addrs:    addrs,
		DB:       0,
		Password: first.Pass,
	})
	return &Client{raw: raw}
}

func (c *Client) Raw() goredis.UniversalClient {
	return c.raw
}

func (c *Client) Get(key string, value any) error {
	return c.GetCtx(context.Background(), key, value)
}

func (c *Client) GetCtx(ctx context.Context, key string, value any) error {
	bytes, err := c.raw.Get(ctx, key).Bytes()
	if err != nil {
		return err
	}
	return decode(bytes, value)
}

func (c *Client) Set(key string, value any) error {
	return c.SetCtx(context.Background(), key, value)
}

func (c *Client) SetCtx(ctx context.Context, key string, value any) error {
	return c.set(ctx, key, value, 0)
}

func (c *Client) SetWithExpireCtx(ctx context.Context, key string, value any, ttl time.Duration) error {
	return c.set(ctx, key, value, ttl)
}

func (c *Client) set(ctx context.Context, key string, value any, ttl time.Duration) error {
	encoded, err := encode(value)
	if err != nil {
		return err
	}
	return c.raw.Set(ctx, key, encoded, ttl).Err()
}

func encode(value any) (string, error) {
	switch v := value.(type) {
	case string:
		return v, nil
	case []byte:
		return string(v), nil
	case fmt.Stringer:
		return v.String(), nil
	}
	rv := reflect.ValueOf(value)
	if !rv.IsValid() {
		return "", nil
	}
	switch rv.Kind() {
	case reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return fmt.Sprint(value), nil
	}
	bytes, err := json.Marshal(value)
	return string(bytes), err
}

func decode(data []byte, value any) error {
	switch v := value.(type) {
	case *string:
		*v = string(data)
		return nil
	case *[]byte:
		*v = append((*v)[:0], data...)
		return nil
	}
	if err := json.Unmarshal(data, value); err == nil {
		return nil
	}
	return errors.New("redis decode failed")
}
