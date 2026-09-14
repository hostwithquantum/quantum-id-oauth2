module github.com/hostwithquantum/quantum-id-oauth2

go 1.26.0

require github.com/gorilla/sessions v1.4.0

require github.com/go-jose/go-jose/v4 v4.1.4 // indirect

require (
	github.com/coreos/go-oidc/v3 v3.21.0
	github.com/gorilla/securecookie v1.1.2 // indirect
	github.com/hostwithquantum/tpl v0.0.0-20250214152501-65daf7e047a6
	golang.org/x/oauth2 v0.37.0
)
