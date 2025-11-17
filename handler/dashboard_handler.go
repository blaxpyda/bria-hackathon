package handler

import (
	"html/template"
	"net/http"

	"thugcorp.io/bria_hackathon/logger"
)

type DashboardHandler struct {
	logger *logger.Logger
	templates *template.Template
}

func NewDashboardHandler(logInstance *logger.Logger) *DashboardHandler {
	tmpl := template.Must(template.ParseFiles(
		"templates/dashboard.html",
		"templates/partials/image_container.html",
		"templates/partials/prompt_form.html",
	))
	return &DashboardHandler{
		logger: logInstance,
		templates: tmpl,
	}
}

func (h *DashboardHandler) ServeDashboard(w http.ResponseWriter, r *http.Request) {
	err := h.templates.ExecuteTemplate(w, "dashboard.html", nil)
	if err != nil {
		h.logger.Error("Failed to render dashboard template", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

}

func (h *DashboardHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/", h.ServeDashboard)
}
