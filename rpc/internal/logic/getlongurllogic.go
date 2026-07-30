package logic

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"shorturl_service/rpc/internal/svc"
	"shorturl_service/rpc/shorturlrpc/shorturlrpc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetLongUrlLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetLongUrlLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetLongUrlLogic {
	return &GetLongUrlLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// GetLongUrl 调用方传入短链，返回对应的长链
func (l *GetLongUrlLogic) GetLongUrl(in *shorturlrpc.GetLongUrlReq) (*shorturlrpc.GetLongUrlResp, error) {
	// 得到用户点击的短链接
	surl := in.GetShortUrl()
	fmt.Println(surl)
	// 通过短链接返回长链接
	longurlmap, err := l.svcCtx.Mysql.FindOneBySurl(l.ctx, sql.NullString{
		String: surl,
		Valid:  true,
	})
	if errors.Is(err, sql.ErrNoRows) {
		fmt.Println("数据库中没有对应的短链")
		return nil, nil
	}
	if err != nil {
		logx.Errorw("查询短链接失败", logx.Field("err", err))
		return nil, err
	}
	lurl := longurlmap.Lurl.String
	return &shorturlrpc.GetLongUrlResp{LongUrl: lurl}, nil
}
