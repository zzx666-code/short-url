package svc

import (
	"shorturl_service/api/model"
	"shorturl_service/rpc/internal/config"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ServiceContext struct {
	Config config.Config
	Mysql  model.ShortUrlMapModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	conn := sqlx.NewMysql(c.Mysql.DataSource)
	return &ServiceContext{
		Config: c,
		Mysql:  model.NewShortUrlMapModel(conn, c.CacheRedis),
	}
}
