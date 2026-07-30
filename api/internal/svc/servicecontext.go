package svc

import (
	"context"
	"fmt"
	"shorturl_service/api/internal/config"
	"shorturl_service/api/model"
	"shorturl_service/api/sequence"
	"shorturl_service/rpc/longurl"

	"github.com/bits-and-blooms/bloom/v3"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/zrpc"

	//"github.com/zeromicro/go-zero/core/bloom"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ServiceContext struct {
	Config        config.Config
	ShortUrlModel model.ShortUrlMapModel
	Sequence      sequence.Sequence
	Redis         *redis.Redis
	FakeWord      map[string]struct{}
	CacheRedis    redis.Redis
	// 使用redis实现的bloom
	//Filter        *bloom.Filter

	// 使用内存实现bloom
	Filter        *bloom.BloomFilter
	UserRpcClient longurl.LongUrl
}

func NewServiceContext(c config.Config) *ServiceContext {
	conn := sqlx.NewMysql(c.ShortUrlDB.DSN)
	m := make(map[string]struct{}, len(c.FakeWord))
	for _, v := range c.FakeWord {
		m[v] = struct{}{}
	}
	// 从redis中读取数据
	//store := redis.New(c.Redis.Host, func(r *redis.Redis) {
	//	r.Type = redis.NodeType
	//})
	//filter := bloom.New(store, "bloom_filter", 20*1024*1024)
	// todo 初始化布隆过滤器，从内存中读取
	var filter *bloom.BloomFilter
	if c.BloomFilterEnabled {
		filter = loadDataToBloomFilter(c)
	}
	return &ServiceContext{
		Config:        c,
		ShortUrlModel: model.NewShortUrlMapModel(conn, c.CacheRedis),
		//Sequence:      sequence.NewMysql(c.Sequence.DSN),
		Sequence: sequence.NewRedis(c),
		FakeWord: m, // 短链接黑名单，违禁词不可以作为短链接
		Filter:   filter,

		UserRpcClient: longurl.NewLongUrl(zrpc.MustNewClient(c.UserRpcConf)),
	}
}

// loadDataToBloomFilter 将数据库的内容读取到波隆过滤器
func loadDataToBloomFilter(c config.Config) (filter *bloom.BloomFilter) {
	dsn := c.ShortUrlDB.DSN
	conn := sqlx.NewMysql(dsn)
	filter = bloom.NewWithEstimates(1000000, 0.01)
	sqlstr := "select surl from short_url_map"
	var surls []string
	err := conn.QueryRowsCtx(context.Background(), &surls, sqlstr)
	if err != nil {
		logx.Errorw("search form sql failed", logx.Field("err", err))
	}
	for _, v := range surls {
		fmt.Println(v, "surl")
		filter.Add([]byte(v))
	}
	return filter
}
