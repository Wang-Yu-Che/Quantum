package handler

import (
	"net/http"
	"time"

	"Quantum/restful/hello/internal/logic"
	"Quantum/restful/hello/internal/svc"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func WidgetHandler(_ *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		response, err := logic.WidgetProgress(time.Now())
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		httpx.OkJsonCtx(r.Context(), w, response)
	}
}
