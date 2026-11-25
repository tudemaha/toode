package controller

import (
	"net/http"
	"os"
	"strings"

	"github.com/tudemaha/toode/internal/shortener/service"
)

type shortenerController struct {
	ss service.ShortenerService
}

func (sc *shortenerController) shortenerSolverHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			http.Error(w, "Not Found", http.StatusNotFound)
		}

		paths := strings.Split(r.URL.Path, "/")

		// paths[2] is the shorten url
		if len(paths) != 2 || paths[1] == "" {
			http.Redirect(w, r, os.Getenv("DEFAULT_REDIRECT"), http.StatusSeeOther)
			return
		}

		url, err := sc.ss.GetRedirection(paths[1])
		if err != nil {
			http.Redirect(w, r, os.Getenv("DEFAULT_REDIRECT"), http.StatusSeeOther)
			return
		}

		http.Redirect(w, r, *url, http.StatusSeeOther)
	}
}

func (sc *shortenerController) InitializeController() {
	http.Handle("/", sc.shortenerSolverHandler())
}

func NewShortenerController(ss service.ShortenerService) *shortenerController {
	return &shortenerController{ss: ss}
}
