package controller

import (
	"net/http"
	"os"

	"github.com/tudemaha/toode/internal/shortener/service"
)

type shortenerController struct {
	ss service.ShortenerService
}

func (sc *shortenerController) shortenerSolverHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		shorten := r.PathValue("shorten")
		if shorten == "" {
			http.Redirect(w, r, os.Getenv("DEFAULT_REDIRECT"), http.StatusSeeOther)
			return
		}

		url, err := sc.ss.GetRedirection(shorten)
		if err != nil {
			http.Redirect(w, r, os.Getenv("DEFAULT_REDIRECT"), http.StatusSeeOther)
			return
		}

		http.Redirect(w, r, *url, http.StatusSeeOther)
	}
}

func (sc *shortenerController) InitializeController() {
	http.Handle("GET /{shorten}", sc.shortenerSolverHandler())
}

func NewShortenerController(ss service.ShortenerService) *shortenerController {
	return &shortenerController{ss: ss}
}
