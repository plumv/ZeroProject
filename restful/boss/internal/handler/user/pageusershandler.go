// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package user

import (
	"net/http"

	"github.com/plumriver/zeroproject/restful/boss/internal/logic/user"
	"github.com/plumriver/zeroproject/restful/boss/internal/svc"
	"github.com/plumriver/zeroproject/restful/boss/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func PageUsersHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.UserPageReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := user.NewPageUsersLogic(r.Context(), svcCtx)
		resp, err := l.PageUsers(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
