package quantumidoauth2

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/coreos/go-oidc/v3/oidc"
	xoauth2 "golang.org/x/oauth2"
)

type tplData struct {
	TargetURL string
	User      *UserData
}

// CallbackHandler handles the callback from the OAuth2 provider.
func (o *OAuth2Handler) CallbackHandler(w http.ResponseWriter, r *http.Request) {
	session, err := SessionGet(r)
	if err != nil {
		renderError(w, http.StatusInternalServerError, err)
		return
	}

	if r.URL.Query().Has("error") {
		errorDescription := r.URL.Query().Get("error_description")
		session.AddFlash(errorDescription)
		SessionSave(r, w, session)
		http.Redirect(w, r, "/oauth2/error", http.StatusTemporaryRedirect)
		return
	}

	if !r.URL.Query().Has("code") {
		renderError(w, http.StatusBadRequest, fmt.Errorf("missing code"))
		return
	}

	ctx := context.Background()

	token, err := o.config.Exchange(ctx, r.URL.Query().Get("code"))
	if err != nil {
		slog.Error(err.Error())
		renderError(w, http.StatusInternalServerError, err)
		return
	}

	if !token.Valid() {
		renderError(w, http.StatusExpectationFailed, fmt.Errorf("invalid token"))
		return
	}

	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok {
		renderError(w, http.StatusBadRequest, fmt.Errorf("couldn't fetch id_token"))
		return
	}

	verifier := o.provider.Verifier(&oidc.Config{ClientID: o.config.ClientID})
	if _, err := verifier.Verify(ctx, rawIDToken); err != nil {
		slog.Error(err.Error())
		renderError(w, http.StatusBadRequest, err)
		return
	}

	userInfo, err := o.provider.UserInfo(ctx, xoauth2.StaticTokenSource(token))
	if err != nil {
		slog.Error(err.Error())
		renderError(w, http.StatusInternalServerError, err)
		return
	}

	claims := UserData{}
	if err := userInfo.Claims(&claims); err != nil {
		slog.Error(err.Error())
		renderError(w, http.StatusInternalServerError, err)
		return
	}

	if !claims.IsVerified {
		renderError(w, http.StatusInternalServerError, fmt.Errorf("please verify your email"))
		return
	}

	// FIXME(till): quantum specific
	claims.Role = "customer"
	claims.IsAdmin = false

	targetURL := o.appConfig.UserRedirect(claims)

	if o.appConfig.AdminGroup != "" {
		if claims.Group == o.appConfig.AdminGroup {
			claims.Role = "admin"
			claims.IsAdmin = true
			targetURL = o.appConfig.AdminRedirect(claims)
		}
	} else {
		slog.Warn("no admin group set")
	}

	session.Values["user"] = &claims
	if err := SessionSave(r, w, session); err != nil {
		slog.Error(err.Error())
		renderError(w, http.StatusInternalServerError, err)
		return
	}

	o.tpl.Render(w, "login", tplData{
		User:      &claims,
		TargetURL: targetURL,
	})
}
