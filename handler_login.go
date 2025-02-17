package quantumidoauth2

import (
	"fmt"
	"net/http"

	xoauth2 "golang.org/x/oauth2"
)

func (o *OAuth2Handler) LoginHandler(w http.ResponseWriter, r *http.Request) {
	if o.appConfig == nil {
		renderError(w, http.StatusInternalServerError, fmt.Errorf("missing app config"))
		return
	}

	url := o.config.AuthCodeURL("state-token", xoauth2.AccessTypeOffline)
	http.Redirect(w, r, url, http.StatusTemporaryRedirect)
}
