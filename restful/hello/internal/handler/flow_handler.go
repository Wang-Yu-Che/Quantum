package handler

import (
	"net/http"

	"Quantum/restful/hello/internal/svc"
)

func FlowHandler(_ *svc.ServiceContext) http.HandlerFunc {
	return servePage("dist/index.html", "FocusFlow index not found")
}
