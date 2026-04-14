package httpapi

import (
	"net/http"
	"strings"
)

func NewRouter(handler *Handler) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	mux.HandleFunc("/devices", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			handler.CreateDevice(w, r)
		case http.MethodGet:
			handler.ListDevices(w, r)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/devices/", func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/devices/")
		if path == "" {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		parts := strings.Split(strings.Trim(path, "/"), "/")
		if len(parts) == 1 && r.Method == http.MethodGet {
			handler.GetDevice(w, r, parts[0])
			return
		}

		if len(parts) == 2 && parts[1] == "signatures" {
			switch r.Method {
			case http.MethodPost:
				handler.SignTransaction(w, r, parts[0])
				return
			case http.MethodGet:
				handler.ListSignatures(w, r, parts[0])
				return
			}
		}

		if len(parts) == 3 && parts[1] == "signatures" && r.Method == http.MethodGet {
			handler.GetSignature(w, r, parts[0], parts[2])
			return
		}

		w.WriteHeader(http.StatusNotFound)
	})

	return mux
}
