package web

import (
	"net/http"
)

func NewServeMux() *http.ServeMux {
	sm := http.NewServeMux()

	sm.Handle("/static/", http.StripPrefix("/services/web/static/", http.FileServer(http.Dir("services/web/static"))))

	return sm
}
