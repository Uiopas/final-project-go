package server

import (
	"net/http"

	"web/pkg/api"
	"web/pkg/config"
)

func Run(cfg config.Config) error {
	api.Init(cfg)

	http.Handle("/", http.FileServer(http.Dir(cfg.WebDir)))
	return http.ListenAndServe(":"+cfg.Port, nil)
}
