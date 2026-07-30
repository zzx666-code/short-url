package logic

import (
	"context"
	"database/sql"
	"errors"
	"shorturl_service/api/internal/svc"
	"shorturl_service/api/internal/types"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type DisableLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDisableLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DisableLogic {
	return &DisableLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DisableLogic) Disable(req *types.DisableRequest) (*types.DisableResponse, error) {
	shortCode := normalizeShortURL(req.ShortUrl)
	if shortCode == "" {
		return nil, ErrShortURLNotFound
	}

	record, err := l.svcCtx.ShortUrlModel.FindOneBySurl(l.ctx, sql.NullString{String: shortCode, Valid: true})
	if err != nil {
		if errors.Is(err, sqlx.ErrNotFound) {
			return nil, ErrShortURLNotFound
		}
		return nil, err
	}

	now := time.Now()
	record.Status = shortURLStatusDisabled
	record.DisabledAt = sql.NullTime{Time: now, Valid: true}
	if err := l.svcCtx.ShortUrlModel.Update(l.ctx, record); err != nil {
		return nil, err
	}

	return &types.DisableResponse{
		ShortUrl:   shortCode,
		Status:     "disabled",
		DisabledAt: now.Format(time.RFC3339),
	}, nil
}
