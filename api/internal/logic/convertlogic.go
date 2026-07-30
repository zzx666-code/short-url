package logic

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"path"
	"shorturl_service/api/internal/svc"
	"shorturl_service/api/internal/types"
	"shorturl_service/api/model"
	"shorturl_service/api/pkg"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ConvertLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewConvertLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ConvertLogic {
	return &ConvertLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// Convert 输入长链接，返回短链接
func (l *ConvertLogic) Convert(req *types.ConvertRequest) (resp *types.ConvertResponse, err error) {
	now := time.Now()
	expireAt, err := resolveExpireAt(req, now)
	if err != nil {
		return nil, err
	}

	// 1. 校验数据
	// 不能为空，网址可以被访问，避免循环转链，判断是否之前转链过
	// 使用validator库进行校验 github.com/go-playground/validator/v10
	// 网址必须可以访问，默认取消
	// todo ，如果用户使用的是外国网址怎么办呢？
	//if ok := pkg.CheckUrl(req.LongUrl); !ok {
	//	return nil, errors.New("无效的链接:" + req.LongUrl)
	//}

	// 判断之前是否转链过
	md5String := pkg.Sum([]byte(req.LongUrl))
	existShortUrl, err := l.svcCtx.ShortUrlModel.FindOneByMd5(l.ctx, sql.NullString{String: md5String, Valid: true})
	if err == nil {
		if existShortUrl.Status == shortURLStatusDisabled {
			return nil, errors.New("该长链接对应的短链已被手动禁用，请联系管理员处理")
		}
		if !isShortURLExpired(existShortUrl, now) {
			return buildConvertResponse(l.svcCtx.Config.ShortDomain, existShortUrl), nil
		}

		existShortUrl.Status = shortURLStatusActive
		existShortUrl.ExpireAt = expireAt
		existShortUrl.DisabledAt = sql.NullTime{}
		if err = l.svcCtx.ShortUrlModel.Update(l.ctx, existShortUrl); err != nil {
			logx.Errorw("ShortUrlModel Update failed", logx.LogField{Key: "err", Value: err})
			return nil, err
		}
		return buildConvertResponse(l.svcCtx.Config.ShortDomain, existShortUrl), nil
	}
	if !errors.Is(err, sqlx.ErrNotFound) {
		logx.Errorw("ShortUrlModel FindOneByMd5 failed", logx.LogField{Key: "err", Value: err})
		return nil, err
	}

	// 判断输入的是否是一个短链接
	myUrl, err := url.Parse(req.LongUrl)
	if err != nil {
		return nil, err
	}
	basePath := path.Base(myUrl.Path)
	_, err = l.svcCtx.ShortUrlModel.FindOneBySurl(l.ctx, sql.NullString{String: basePath, Valid: true})
	if err == nil {
		return nil, errors.New("该链接已经是短链了，无需重复转短链")
	}
	if !errors.Is(err, sqlx.ErrNotFound) {
		return nil, err
	}

	//	2. 取号，使用redis的自增实现发号器
	var shortId string
	for {
		nextId, err := l.svcCtx.Sequence.Next()
		if err != nil {
			logx.Errorw("获取nextId failed", logx.LogField{Key: "err", Value: err})
			return nil, err
		}
		//	3. 号码转短链
		shortId = pkg.Int2String(nextId)

		// 如何避免违禁词或者关键字
		if _, ok := l.svcCtx.FakeWord[shortId]; ok {
			logx.Infof("出现违禁词 %s ，重新生成", shortId)
			continue
		}
		// 短链中没有违禁词可以放行，跳出循环
		break
	}
	//	4. 存储长短链接映射关系
	record := &model.ShortUrlMap{
		Status: shortURLStatusActive,
		Lurl: sql.NullString{String: req.LongUrl, Valid: true},
		Surl: sql.NullString{String: shortId, Valid: true},
		Md5:  sql.NullString{String: md5String, Valid: true},
		ExpireAt: expireAt,
	}
	if _, err := l.svcCtx.ShortUrlModel.Insert(l.ctx, record); err != nil {
		logx.Errorw("ShortUrlModel Insert failed", logx.LogField{Key: "err", Value: err})
		return nil, err
	}
	// 4.1 将存在的段链存放到布隆过滤器中
	if err := l.svcCtx.Filter.Add([]byte(shortId)); err != nil {
		logx.Errorw("bloom Insert failed", logx.LogField{Key: "err", Value: err})
	}
	//	5. 返回响应
	return buildConvertResponse(l.svcCtx.Config.ShortDomain, record), nil
}
