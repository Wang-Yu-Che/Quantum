package handler

import (
	"net/http"

	"Quantum/restful/hello/internal/svc"
)

func IndexHandler(_ *svc.ServiceContext) http.HandlerFunc {
	return servePage("index.html", "index not found")
}
