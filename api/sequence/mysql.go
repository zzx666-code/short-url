package sequence

import (
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

const sqlstr = `replace into sequence (stub) values ('a')`

type Mysql struct {
	conn sqlx.SqlConn
}

func NewMysql(dsn string) Sequence {
	return &Mysql{conn: sqlx.NewMysql(dsn)}
}

// Next 获取后续id
func (m *Mysql) Next() (seq uint64, err error) {
	exec, err := m.conn.Exec(sqlstr)
	if err != nil {
		logx.Errorw("conn exec failed", logx.LogField{Key: "err", Value: err})
		return 0, err
	}
	id, err := exec.LastInsertId()
	if err != nil {
		logx.Errorw("get LastInsertId id failed", logx.LogField{Key: "err", Value: err})
		return 0, err
	}
	return uint64(id), nil
}
