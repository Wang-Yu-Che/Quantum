package handler

import (
	"io"
	"log"
	"net/http"

	"Quantum/restful/hello/internal/logic"
	"Quantum/restful/hello/internal/svc"
)

func DeepSeekHandler(_ *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authorization := r.Header.Get("Authorization")
		if authorization == "" {
			log.Printf("deepseek request rejected: missing authorization, remote=%s", r.RemoteAddr)
			http.Error(w, "missing authorization", http.StatusUnauthorized)
			return
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			log.Printf("deepseek read request body failed: remote=%s, error=%v", r.RemoteAddr, err)
			http.Error(w, "read body failed", http.StatusBadRequest)
			return
		}

		resp, status, err := logic.ProxyDeepSeek(r.Context(), authorization, body)
		if err != nil {
			http.Error(w, err.Error(), status)
			return
		}
		defer resp.Body.Close()

		w.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
		w.WriteHeader(resp.StatusCode)
		if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
			responseBody, err := io.ReadAll(resp.Body)
			if err != nil {
				log.Printf("deepseek read error response failed: remote=%s, status=%d, error=%v", r.RemoteAddr, resp.StatusCode, err)
				return
			}
			log.Printf("deepseek upstream error: remote=%s, status=%d, body=%s", r.RemoteAddr, resp.StatusCode, responseBody)
			if _, err := w.Write(responseBody); err != nil {
				log.Printf("deepseek write error response failed: remote=%s, error=%v", r.RemoteAddr, err)
			}
			return
		}

		if _, err := io.Copy(w, resp.Body); err != nil {
			log.Printf("deepseek copy response failed: remote=%s, error=%v", r.RemoteAddr, err)
		}
	}
}
