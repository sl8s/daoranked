package views

import (
	"general/models"
	"net/http"
)

func HomeView(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	nE := models.NewExample("id2")
	component := homeView(nE.Id())
	component.Render(r.Context(), w)
}
