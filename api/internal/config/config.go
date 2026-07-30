package config

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	rest.RestConf
	UserRpcConf zrpc.RpcClientConf
	ShortUrlDB  struct {
		DSN string
	}
	Sequence struct {
		DSN string
	}
	Redis              redis.RedisConf
	BaseString         string
	ShortDomain        string
	FakeWord           []string
	CacheRedis         cache.CacheConf
	BloomFilterEnabled bool `json:",default=true"`
}
