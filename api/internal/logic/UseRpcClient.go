package logic

import (
	"context"
	"shorturl_service/api/internal/svc"
	"shorturl_service/api/internal/types"
	"shorturl_service/rpc/shorturlrpc/shorturlrpc"

	"github.com/zeromicro/go-zero/core/logx"
)

type RpcLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRpcLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RpcLogic {
	return &RpcLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// Show 根据短链接，查询对应的长链接
func (l *RpcLogic) Show(req *types.ShowRequset) (resp *types.ShowResponse, err error) {
	longUrl, err := l.svcCtx.UserRpcClient.GetLongUrl(l.ctx, &shorturlrpc.GetLongUrlReq{ShortUrl: req.ShortUrl})
	if err != nil {
		logx.Errorw("使用 rpc 调用查询短链服务失败", logx.Field("err", err))
		return nil, err
	}
	return &types.ShowResponse{LongUrl: longUrl.GetLongUrl()}, nil
}
