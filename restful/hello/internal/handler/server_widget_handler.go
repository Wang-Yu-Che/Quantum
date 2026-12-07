// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package handler

import (
	"net/http"

	"Quantum/restful/hello/internal/logic"
	"Quantum/restful/hello/internal/svc"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func ServerWidgetHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		l := logic.NewServerWidgetLogic(r.Context(), svcCtx)
		resp, err := l.ServerWidget()
		if err != nil {
			logx.WithContext(r.Context()).Errorf("server widget: %v", err)
			http.Error(w, "server metrics unavailable", http.StatusServiceUnavailable)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}
