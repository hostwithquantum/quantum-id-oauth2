package quantumidoauth2

import (
	"net/http"
)

func (o *OAuth2Handler) LogoutHandler(w http.ResponseWriter, r *http.Request) {
	session, err := SessionGet(r)
	if err != nil {
		renderError(w, http.StatusInternalServerError, err)
		return
	}

	// invalidate the current session
	session.Options.MaxAge = -1
	delete(session.Values, "user")
	SessionSave(r, w, session)

	o.tpl.Render(w, "logout", nil)
}
