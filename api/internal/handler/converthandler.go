package handler

import (
	"net/http"

	"github.com/go-playground/validator/v10"

	"shorturl_service/api/internal/logic"
	"shorturl_service/api/internal/svc"
	"shorturl_service/api/internal/types"

	"github.com/zeromicro/go-zero/rest/httpx"
)

// ConvertHandler 处理转链路由
func ConvertHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ConvertRequest
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		// 参数规则校验，判断传入的链接是否为空
		if err := validator.New().StructCtx(r.Context(), &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := logic.NewConvertLogic(r.Context(), svcCtx)
		resp, err := l.Convert(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
