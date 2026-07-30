package logic

import (
	"context"
	"database/sql"
	"errors"
	"shorturl_service/api/internal/stats"
	"shorturl_service/api/internal/svc"
	"shorturl_service/api/internal/types"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ShowLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewShowLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ShowLogic {
	return &ShowLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// Show 根据短链接，查询对应的长链接
func (l *ShowLogic) Show(req *types.ShowRequset) (resp *types.ShowResponse, err error) {
	stats.IncTotalRequest()

	if l.svcCtx.Config.BloomFilterEnabled && l.svcCtx.Filter != nil {
		isExist := l.svcCtx.Filter.Test([]byte(req.ShortUrl))
		if !isExist {
			stats.IncBloomBlocked()
			return nil, ErrShortURLNotFound
		}
	}

	u, err := l.svcCtx.ShortUrlModel.FindOneBySurlWithStats(l.ctx, sql.NullString{Valid: true, String: req.ShortUrl})
	if err != nil {
		if errors.Is(err, sqlx.ErrNotFound) {
			return nil, ErrShortURLNotFound
		}
		logx.Errorw("查询短链接失败", logx.Field("err", err))
		return nil, err
	}
	if u.Status == shortURLStatusDisabled {
		return nil, ErrShortURLDisabled
	}
	if isShortURLExpired(u, time.Now()) {
		return nil, ErrShortURLExpired
	}
	return &types.ShowResponse{LongUrl: u.Lurl.String}, nil
}
