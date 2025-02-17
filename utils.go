package quantumidoauth2

import (
	"fmt"
	"net/http"
)

func renderError(w http.ResponseWriter, code int, err error) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(code)
	fmt.Fprint(w, "<h1>Error occurred</h1>")
	fmt.Fprintf(w, "%#v", err)
}
