package handler

import (
	"errors"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/zeromicro/go-zero/rest/httpx"

	"shorturl_service/api/internal/logic"
	"shorturl_service/api/internal/svc"
	"shorturl_service/api/internal/types"
)

func DisableHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.DisableRequest
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		if err := validator.New().StructCtx(r.Context(), &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := logic.NewDisableLogic(r.Context(), svcCtx)
		resp, err := l.Disable(&req)
		if err != nil {
			switch {
			case errors.Is(err, logic.ErrShortURLNotFound):
				http.Error(w, err.Error(), http.StatusNotFound)
			default:
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}
