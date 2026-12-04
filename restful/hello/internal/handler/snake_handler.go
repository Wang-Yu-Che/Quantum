package handler

import (
	"net/http"

	"Quantum/restful/hello/internal/svc"
)

func SnakeHandler(_ *svc.ServiceContext) http.HandlerFunc {
	return servePage("snake.html", "snake index not found")
}
