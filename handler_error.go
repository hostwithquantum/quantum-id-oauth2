package quantumidoauth2

import (
	"fmt"
	"net/http"
)

func (o *OAuth2Handler) ErrorHandler(w http.ResponseWriter, r *http.Request) {
	session, err := SessionGet(r)
	if err != nil {
		renderError(w, http.StatusInternalServerError, err)
		return
	}

	flashes := session.Flashes()
	SessionSave(r, w, session)

	if len(flashes) == 0 {
		renderError(w, http.StatusInternalServerError, fmt.Errorf("no flashes"))
		return
	}

	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusInternalServerError)
	fmt.Fprintln(w, "<h1>Errors</h1>")
	for _, f := range flashes {
		fmt.Fprintf(w, "- %s<br>", f)
	}
}
