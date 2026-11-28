package controller

import (
	"html/template"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/tudemaha/toode/internal/auth"
	"github.com/tudemaha/toode/internal/gui/dto"
	"github.com/tudemaha/toode/internal/gui/service"
	"github.com/tudemaha/toode/internal/gui/templates"
)

type guiController struct {
	cs   service.CollectionService
	rs   service.RedirectionService
	tmpl *template.Template
	auth *auth.Manager
}

func getProfileInitial(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "T"
	}
	splittedName := strings.Split(name, " ")
	if len(splittedName) == 1 {
		return strings.ToUpper(string([]rune(splittedName[0])[0]))
	} else {
		return strings.ToUpper(string([]rune(splittedName[0])[0])) +
			strings.ToUpper(string([]rune(splittedName[1])[0]))
	}
}

func (gc *guiController) buildAdminBoardData(errMsg string) dto.BoardViewData {
	profileName := os.Getenv("PROFILE_NAME")
	data := dto.BoardViewData{
		PageTitle:      os.Getenv("PAGE_TITLE"),
		ProfileName:    profileName,
		ProfileInitial: getProfileInitial(profileName),
		ErrorMsg:       errMsg,
	}

	collectionsPtr, err := gc.cs.GetAllWithFilter(nil)
	if err != nil && data.ErrorMsg == "" {
		data.ErrorMsg = err.Error()
	}

	linksPtr, err := gc.rs.GetAll(nil, nil)
	if err != nil && data.ErrorMsg == "" {
		data.ErrorMsg = err.Error()
	}

	var allCollections []dto.CollectionData
	if collectionsPtr != nil {
		allCollections = *collectionsPtr
	}
	data.AllCollections = allCollections

	validCollectionIDs := make(map[string]bool)
	for _, col := range allCollections {
		validCollectionIDs[col.ID] = true
	}

	linksByCollection := make(map[string][]dto.RedirectionData)
	if linksPtr != nil {
		for _, link := range *linksPtr {
			data.TotalLinks++
			data.TotalClicks += link.AccessCount

			if link.CollectionID == "" || !validCollectionIDs[link.CollectionID] {
				data.UncategorizedLinks = append(data.UncategorizedLinks, link)
			} else {
				linksByCollection[link.CollectionID] = append(linksByCollection[link.CollectionID], link)
			}
		}
	}

	for _, col := range allCollections {
		data.Collections = append(data.Collections, dto.CollectionGroup{
			Collection: col,
			Links:      linksByCollection[col.ID],
		})
	}

	return data
}

func (gc *guiController) renderLogin(w http.ResponseWriter, errMsg string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	profileName := os.Getenv("PROFILE_NAME")
	_ = gc.tmpl.ExecuteTemplate(w, "login.html", dto.LoginViewData{
		PageTitle:      os.Getenv("PAGE_TITLE"),
		ProfileName:    profileName,
		ProfileInitial: getProfileInitial(profileName),
		ErrorMsg:       errMsg,
	})
}

func (gc *guiController) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if gc.auth.IsAuthenticated(r) {
			next(w, r)
			return
		}

		if r.Header.Get("HX-Request") == "true" {
			w.Header().Set("HX-Redirect", "/admin/login")
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
	}
}

func (gc *guiController) loginPageHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if gc.auth.IsAuthenticated(r) {
			http.Redirect(w, r, "/admin", http.StatusSeeOther)
			return
		}
		gc.renderLogin(w, "")
	}
}

func (gc *guiController) loginHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()

		if !gc.auth.CheckPassword(r.FormValue("username"), r.FormValue("password")) {
			time.Sleep(350 * time.Millisecond)
			gc.renderLogin(w, "Incorrect credentials")
			return
		}

		secure := r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https"
		http.SetCookie(w, gc.auth.Cookie(gc.auth.Issue(), secure))
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
	}
}

func (gc *guiController) logoutHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, gc.auth.ClearCookie())
		http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
	}
}

func (gc *guiController) renderBoard(w http.ResponseWriter, errMsg string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	data := gc.buildAdminBoardData(errMsg)
	_ = gc.tmpl.ExecuteTemplate(w, "admin_board", data)
}

func (gc *guiController) adminPageHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		data := gc.buildAdminBoardData("")

		if r.Header.Get("HX-Request") == "true" {
			_ = gc.tmpl.ExecuteTemplate(w, "admin_board", data)
			return
		}

		_ = gc.tmpl.ExecuteTemplate(w, "admin.html", data)
	}
}

func (gc *guiController) createCollectionHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()

		name := strings.TrimSpace(r.FormValue("name"))
		if name == "" {
			gc.renderBoard(w, "Collection name is required")
			return
		}

		err := gc.cs.Create(dto.CreateCollection{
			Name:   name,
			IsShow: r.FormValue("is_show") == "on" || r.FormValue("is_show") == "true",
		})
		if err != nil {
			gc.renderBoard(w, err.Error())
			return
		}

		gc.renderBoard(w, "")
	}
}

func (gc *guiController) updateCollectionHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		_ = r.ParseForm()

		name := strings.TrimSpace(r.FormValue("name"))
		if name == "" {
			gc.renderBoard(w, "Collection name is required")
			return
		}

		err := gc.cs.Update(id, dto.CreateCollection{
			Name:   name,
			IsShow: r.FormValue("is_show") == "on" || r.FormValue("is_show") == "true",
		})
		if err != nil {
			gc.renderBoard(w, err.Error())
			return
		}

		gc.renderBoard(w, "")
	}
}

func (gc *guiController) toggleCollectionShowHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		_ = r.ParseForm()

		isShow := r.FormValue("is_show") == "true"
		if err := gc.cs.ToggleShow(id, isShow); err != nil {
			gc.renderBoard(w, err.Error())
			return
		}

		gc.renderBoard(w, "")
	}
}

func (gc *guiController) deleteCollection() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if err := gc.cs.Delete(id); err != nil {
			gc.renderBoard(w, err.Error())
			return
		}

		gc.renderBoard(w, "")
	}
}

func (gc *guiController) createRedirectionHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()

		title := strings.TrimSpace(r.FormValue("title"))
		if title == "" {
			gc.renderBoard(w, "Redirection title is required")
			return
		}
		shorten := strings.TrimSpace(r.FormValue("shorten"))
		if shorten == "" {
			gc.renderBoard(w, "Shorten URL is required")
			return
		}
		url := strings.TrimSpace(r.FormValue("url"))
		if url == "" {
			gc.renderBoard(w, "Source URL is required")
			return
		}
		var collectionID *string
		if id := strings.TrimSpace(r.FormValue("collection_id")); id != "" {
			collectionID = &id
		}

		err := gc.rs.Create(dto.CreateRedirection{
			Title:        title,
			Shorten:      shorten,
			URL:          url,
			CollectionID: collectionID,
			IsActive:     r.FormValue("is_active") == "on" || r.FormValue("is_active") == "true",
			IsShow:       r.FormValue("is_show") == "on" || r.FormValue("is_show") == "true",
		})
		if err != nil {
			gc.renderBoard(w, err.Error())
			return
		}

		gc.renderBoard(w, "")
	}
}

func (gc *guiController) updateRedirectionHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		_ = r.ParseForm()

		title := strings.TrimSpace(r.FormValue("title"))
		if title == "" {
			gc.renderBoard(w, "Redirection title is required")
			return
		}
		shorten := strings.TrimSpace(r.FormValue("shorten"))
		if shorten == "" {
			gc.renderBoard(w, "Shorten URL is required")
			return
		}
		url := strings.TrimSpace(r.FormValue("url"))
		if url == "" {
			gc.renderBoard(w, "Source URL is required")
			return
		}
		var collectionID *string
		if id := strings.TrimSpace(r.FormValue("collection_id")); id != "" {
			collectionID = &id
		}

		err := gc.rs.Update(id, dto.CreateRedirection{
			Title:        title,
			Shorten:      shorten,
			URL:          url,
			CollectionID: collectionID,
			IsActive:     r.FormValue("is_active") == "on" || r.FormValue("is_active") == "true",
			IsShow:       r.FormValue("is_show") == "on" || r.FormValue("is_show") == "true",
		})
		if err != nil {
			gc.renderBoard(w, err.Error())
			return
		}

		gc.renderBoard(w, "")
	}
}

func (gc *guiController) toggleRedirectionShowHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		_ = r.ParseForm()

		isShow := r.FormValue("is_show") == "true"
		if err := gc.rs.ToggleShow(id, isShow); err != nil {
			gc.renderBoard(w, err.Error())
			return
		}

		gc.renderBoard(w, "")
	}
}

func (gc *guiController) toggleRedirectionActiveHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		_ = r.ParseForm()

		isActive := r.FormValue("is_active") == "true"
		if err := gc.rs.ToggleActive(id, isActive); err != nil {
			gc.renderBoard(w, err.Error())
			return
		}

		gc.renderBoard(w, "")
	}
}

func (gc *guiController) deleteRedirection() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if err := gc.rs.Delete(id); err != nil {
			gc.renderBoard(w, err.Error())
			return
		}

		gc.renderBoard(w, "")
	}
}

func (gc *guiController) buildPublicBoardData() dto.BoardViewData {
	profileName := os.Getenv("PROFILE_NAME")
	data := dto.BoardViewData{
		PageTitle:      os.Getenv("PAGE_TITLE"),
		ProfileName:    profileName,
		ProfileInitial: getProfileInitial(profileName),
	}
	show := true

	collectionsPtr, _ := gc.cs.GetAllWithFilter(&show)
	linksPtr, _ := gc.rs.GetAll(nil, &show)

	linksByCollection := make(map[string][]dto.RedirectionData)
	if linksPtr != nil {
		for _, link := range *linksPtr {
			if !link.IsActive {
				continue
			}

			if link.CollectionID == "" {
				data.UncategorizedLinks = append(data.UncategorizedLinks, link)
			} else {
				linksByCollection[link.CollectionID] = append(linksByCollection[link.CollectionID], link)
			}
		}
	}

	if collectionsPtr != nil {
		for _, col := range *collectionsPtr {
			links := linksByCollection[col.ID]
			if len(links) == 0 {
				continue
			}
			data.Collections = append(data.Collections, dto.CollectionGroup{
				Collection: col,
				Links:      links,
			})
		}
	}

	return data
}

func (gc *guiController) reorderHandler(field string, reorder func([]string) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		ids := r.Form[field]
		if len(ids) == 0 {
			ids = r.Form["id"]
		}
		if err := reorder(ids); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func (gc *guiController) reorderCollectionsHandler() http.HandlerFunc {
	return gc.reorderHandler("col_id", gc.cs.Reorder)
}

func (gc *guiController) reorderRedirectionsHandler() http.HandlerFunc {
	return gc.reorderHandler("link_id", gc.rs.Reorder)
}

func (gc *guiController) publicPageHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		data := gc.buildPublicBoardData()
		_ = gc.tmpl.ExecuteTemplate(w, "public.html", data)
	}
}

func (gc *guiController) InitializeController() {
	http.Handle("GET /{$}", gc.publicPageHandler())

	http.Handle("GET /admin/login", gc.loginPageHandler())
	http.Handle("POST /admin/login", gc.loginHandler())
	http.Handle("POST /admin/logout", gc.logoutHandler())

	admin := func(pattern string, h http.HandlerFunc) {
		http.Handle(pattern, gc.requireAuth(h))
	}

	admin("GET /admin", gc.adminPageHandler())
	admin("POST /admin/collections", gc.createCollectionHandler())
	admin("PATCH /admin/collections/reorder", gc.reorderCollectionsHandler())
	admin("PUT /admin/collections/{id}", gc.updateCollectionHandler())
	admin("PATCH /admin/collections/{id}/toggle-show", gc.toggleCollectionShowHandler())
	admin("DELETE /admin/collections/{id}", gc.deleteCollection())

	admin("POST /admin/redirections", gc.createRedirectionHandler())
	admin("PATCH /admin/redirections/reorder", gc.reorderRedirectionsHandler())
	admin("PUT /admin/redirections/{id}", gc.updateRedirectionHandler())
	admin("PATCH /admin/redirections/{id}/toggle-show", gc.toggleRedirectionShowHandler())
	admin("PATCH /admin/redirections/{id}/toggle-active", gc.toggleRedirectionActiveHandler())
	admin("DELETE /admin/redirections/{id}", gc.deleteRedirection())
}

func NewGUIController(
	cs service.CollectionService,
	rs service.RedirectionService,
	authMgr *auth.Manager,
) *guiController {
	tmpl := template.Must(template.ParseFS(templates.FS, "*.html"))
	return &guiController{cs: cs, rs: rs, auth: authMgr, tmpl: tmpl}
}
