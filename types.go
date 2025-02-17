package quantumidoauth2

import (
	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/hostwithquantum/tpl"
	"golang.org/x/oauth2"
)

type UserData struct {
	Email      string `json:"email"`
	Username   string `json:"preferred_username"`
	Name       string `json:"name"`
	IsVerified bool   `json:"email_verified"`

	// FIXME(till): quantum specific
	Group   string `json:"group"`
	Role    string `json:"-"`
	IsAdmin bool   `json:"-"`
}

type AppConfig struct {
	AdminGroup    string
	AdminRedirect RedirectURLCallback
	UserRedirect  RedirectURLCallback
}

type OAuth2Handler struct {
	config   *oauth2.Config
	provider *oidc.Provider
	tpl      *tpl.Render

	appConfig *AppConfig
}

// allows customization of where we send the user after redirect
type RedirectURLCallback func(claims UserData) string
