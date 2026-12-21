package handler

import (
	"errors"
	"net/http"

	"Quantum/restful/hello/internal/logic"
	"Quantum/restful/hello/internal/svc"
	"Quantum/restful/hello/internal/types"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func WeatherWidgetHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.WeatherWidgetReq
		if err := httpx.Parse(r, &req); err != nil {
			http.Error(w, "invalid weather request", http.StatusBadRequest)
			return
		}
		l := logic.NewWeatherWidgetLogic(r.Context(), svcCtx)
		response, err := l.WeatherWidget(&req)
		if errors.Is(err, logic.ErrWeatherLocation) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err != nil {
			http.Error(w, "weather service unavailable", http.StatusServiceUnavailable)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, response)
	}
}
