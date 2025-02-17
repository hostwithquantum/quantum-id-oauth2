package quantumidoauth2

import (
	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/hostwithquantum/tpl"
	"golang.org/x/oauth2"
)

// TODO(till): odd mixture of authz and authn
func NewHandler(config *oauth2.Config, appConfig *AppConfig, provider *oidc.Provider, tpl *tpl.Render) *OAuth2Handler {
	return &OAuth2Handler{
		config:    config,
		appConfig: appConfig,
		provider:  provider,
		tpl:       tpl,
	}
}
