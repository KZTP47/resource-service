package main

import (
	"net/http"
	"strings"
	"os"
)

/*
Mallen för en inloggad användare: bara användarens ID och vilken roll hen har (dvs om personen är en member eller admin).
*/
type AuthUser struct {
	ID   string
	Role string
}

/*
Ett kort smeknamn för typen på vår passkontroll-funktion, så vi slipper skriva "func(token string) (AuthUser, bool)" överallt.
*/
type TokenVerifier func(token string) (AuthUser, bool)

/*
En tillfällig låtsas-passkontroll för lokal testning innan vi kopplar in riktiga Auth0.
Skickar man "dev-admin" blir man admin, skickar man "dev-member" blir man vanlig medlem, annars nekas man.
*/
func devTokenVerifier(token string) (AuthUser, bool) {
	switch token {
	case "dev-admin":
		return AuthUser{ID: "test-admin-1", Role: "admin"}, true
	case "dev-member":
		return AuthUser{ID: "test-member-1", Role: "member"}, true
	case "dev-member-1":
		return AuthUser{ID: "test-member-1", Role: "member"}, true
	case "dev-member-2":
		return AuthUser{ID: "test-member-2", Role: "member"}, true
	default:
		return AuthUser{}, false
	}
}

/*
Vår dörrvakt som kollar om en besökare får komma in på en endpoint.

1) Först kollar den att ett pass finns i Authorization-headern ("Bearer ...") och att passet är giltigt 
annars svarar den 401 och stoppar (return false).


2) Sen kollar den om en viss roll krävs (t.ex. "admin"); har användaren fel roll svarar den 403 (åtkomst nekad) och stoppar.

3) Om allt stämmer släpper den igenom besökaren (return true).
*/
func checkAccess(w http.ResponseWriter, r *http.Request, verify TokenVerifier, requiredRole string) bool {
	authHeader := r.Header.Get("Authorization")
	if !strings.HasPrefix(authHeader, "Bearer ") {
		http.Error(w, "inloggning krävs", http.StatusUnauthorized)
		return false
	}

	token := strings.TrimPrefix(authHeader, "Bearer ")
	user, ok := verify(token)
	if !ok {
		http.Error(w, "ogiltig token", http.StatusUnauthorized)
		return false
	}

	if requiredRole != "" && user.Role != requiredRole {
		http.Error(w, "åtkomst nekad", http.StatusForbidden)
		return false
	}
	return true
	
	
/*
CORS-skydd: talar om för webbläsaren att bara vår egen frontend (som standard http://localhost:5173)
får anropa detta API. Svarar även direkt 204 på webbbläsarens förhandskoll (OPTIONS).
*/
func withCORS(next http.Handler) http.Handler {
	origin := os.Getenv("CORS_ORIGIN")
	if origin == "" {
		origin = "http://localhost:5173"
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
}