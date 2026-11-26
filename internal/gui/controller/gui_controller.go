package controller

import (
	"html/template"
	"net/http"
	"os"
	"strings"

	"github.com/tudemaha/toode/internal/gui/dto"
	"github.com/tudemaha/toode/internal/gui/service"
	"github.com/tudemaha/toode/internal/gui/templates"
)

type guiController struct {
	cs   service.CollectionService
	rs   service.RedirectionService
	tmpl *template.Template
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

func (gc *guiController) publicPageHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		data := gc.buildPublicBoardData()
		_ = gc.tmpl.ExecuteTemplate(w, "public.html", data)
	}
}

func (gc *guiController) InitializeController() {
	http.Handle("GET /{$}", gc.publicPageHandler())
	http.Handle("GET /admin", gc.adminPageHandler())
	http.Handle("POST /admin/collections", gc.createCollectionHandler())
	http.Handle("PUT /admin/collections/{id}", gc.updateCollectionHandler())
	http.Handle("PATCH /admin/collections/{id}/toggle-show", gc.toggleCollectionShowHandler())
	http.Handle("DELETE /admin/collections/{id}", gc.deleteCollection())

	http.Handle("POST /admin/redirections", gc.createRedirectionHandler())
	http.Handle("PUT /admin/redirections/{id}", gc.updateRedirectionHandler())
	http.Handle("PATCH /admin/redirections/{id}/toggle-show", gc.toggleRedirectionShowHandler())
	http.Handle("PATCH /admin/redirections/{id}/toggle-active", gc.toggleRedirectionActiveHandler())
	http.Handle("DELETE /admin/redirections/{id}", gc.deleteRedirection())
}

func NewGUIController(
	cs service.CollectionService,
	rs service.RedirectionService,
) *guiController {
	tmpl := template.Must(template.ParseFS(templates.FS, "*.html"))
	return &guiController{cs: cs, rs: rs, tmpl: tmpl}
}
