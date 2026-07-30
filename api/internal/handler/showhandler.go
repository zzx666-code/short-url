package handler

import (
	"errors"
	"net/http"

	"shorturl_service/api/internal/logic"
	"shorturl_service/api/internal/svc"
	"shorturl_service/api/internal/types"

	"github.com/go-playground/validator/v10"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func ShowHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ShowRequset
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		// 参数规则判断，传入的链接不可以为空
		if err := validator.New().Struct(req); err != nil {
			logx.Infow("validator err", logx.LogField{Key: "err", Value: err})
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := logic.NewShowLogic(r.Context(), svcCtx)
		resp, err := l.Show(&req)
		if err != nil {
			switch {
			case errors.Is(err, logic.ErrShortURLNotFound):
				http.Error(w, err.Error(), http.StatusNotFound)
			case errors.Is(err, logic.ErrShortURLExpired):
				http.Error(w, err.Error(), http.StatusGone)
			case errors.Is(err, logic.ErrShortURLDisabled):
				http.Error(w, err.Error(), http.StatusForbidden)
			default:
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
		} else {
			http.Redirect(w, r, resp.LongUrl, http.StatusFound)
		}
	}
}

func ShowRpcHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ShowRequset
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		// 参数规则判断，传入的链接不可以为空
		if err := validator.New().Struct(req); err != nil {
			logx.Infow("validator err", logx.LogField{Key: "err", Value: err})
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := logic.NewShowLogic(r.Context(), svcCtx)
		resp, err := l.Show(&req)
		if err != nil {
			switch {
			case errors.Is(err, logic.ErrShortURLNotFound):
				http.Error(w, err.Error(), http.StatusNotFound)
			case errors.Is(err, logic.ErrShortURLExpired):
				http.Error(w, err.Error(), http.StatusGone)
			case errors.Is(err, logic.ErrShortURLDisabled):
				http.Error(w, err.Error(), http.StatusForbidden)
			default:
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
		} else {
			http.Redirect(w, r, resp.LongUrl, http.StatusFound)
		}
	}
}
