package web

import (
	"net/http"
)

func NewServeMux() *http.ServeMux {
	sm := http.NewServeMux()

	sm.Handle("/", http.StripPrefix("/", http.FileServer(http.Dir("./services/web/static"))))

	return sm
}
