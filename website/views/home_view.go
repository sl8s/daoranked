package views

import (
	"general/models"
	"net/http"
)

var HomeView = func(response http.ResponseWriter, request *http.Request) {
	if request.URL.Path != "/" {
		http.NotFound(response, request)
		return
	}
	nE := models.NewExample("id2")
	component := homeView(nE.Id())
	component.Render(request.Context(), response)
}
