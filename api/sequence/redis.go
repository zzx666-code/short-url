package sequence

import (
	"github.com/zeromicro/go-zero/core/stores/redis"
	"shorturl_service/api/internal/config"
)

type Redis struct {
	conn redis.Redis
}

func NewRedis(c config.Config) Sequence {
	conn := redis.MustNewRedis(c.Redis)
	return &Redis{conn: *conn}

}

// Next 获取后续id
func (r *Redis) Next() (seq uint64, err error) {
	id, err := r.conn.Incr("short url:id")
	if err != nil {
		return 0, err
	}
	return uint64(id), nil
}
