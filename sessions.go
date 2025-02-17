package quantumidoauth2

import (
	"net/http"
	"os"

	gsessions "github.com/gorilla/sessions"
)

var store *gsessions.CookieStore

func init() {
	store = gsessions.NewCookieStore([]byte(os.Getenv("SESSION_KEY")))

	// configure session
	store.Options = &gsessions.Options{
		Path:     "/",
		MaxAge:   3600 * 8,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   false, // FIXME
	}
}

func SessionGet(r *http.Request) (*gsessions.Session, error) {
	return store.Get(r, "oauth2")
}

func SessionSave(r *http.Request, w http.ResponseWriter, session *gsessions.Session) error {
	return store.Save(r, w, session)
}
