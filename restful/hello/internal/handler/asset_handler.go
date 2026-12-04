package handler

import (
	"net/http"
	"path"

	"Quantum/restful/hello/assets"
	"Quantum/restful/hello/internal/svc"
)

func AssetHandler(_ *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := path.Base(r.URL.Path)
		file, err := assets.Files.ReadFile(path.Join("dist/assets", name))
		if err != nil {
			file, err = assets.Files.ReadFile(name)
			if err != nil {
				http.NotFound(w, r)
				return
			}
		}

		switch path.Ext(name) {
		case ".js":
			w.Header().Set("Content-Type", "application/javascript")
		case ".css":
			w.Header().Set("Content-Type", "text/css")
		case ".svg":
			w.Header().Set("Content-Type", "image/svg+xml")
		}
		w.Write(file)
	}
}

func servePage(name, missingMessage string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		file, err := assets.Files.ReadFile(name)
		if err != nil {
			http.Error(w, missingMessage, http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(file)
	}
}
