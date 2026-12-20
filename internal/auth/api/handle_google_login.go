package api

import (
	"creamchart-api/internal/auth/functions"
	"creamchart-api/internal/auth/types"
	"encoding/json"
	"net/http"
	"os"
)

type GoogleTokenVerifier func(idToken string, expectedClientID string) (types.GoogleTokenInfo, error)

func HandleGoogleLogin(store *functions.Store, verifier GoogleTokenVerifier) http.HandlerFunc {
	if verifier == nil {
		verifier = functions.VerifyGoogleIDToken
	}

	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			functions.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		var req types.GoogleLoginRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			functions.WriteError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		expectedClientID := os.Getenv("GOOGLE_CLIENT_ID")
		info, err := verifier(req.IDToken, expectedClientID)
		if err != nil {
			functions.WriteError(w, http.StatusUnauthorized, err.Error())
			return
		}

		user, isNewUser, err := store.FindOrCreateGoogleUser(info)
		if err != nil {
			functions.WriteError(w, http.StatusInternalServerError, "failed to sign in with Google")
			return
		}

		token, err := store.IssueToken(user.ID)
		if err != nil {
			functions.WriteError(w, http.StatusInternalServerError, "failed to issue token")
			return
		}

		functions.WriteJSON(w, http.StatusOK, types.GoogleAuthResponse{
			AccessToken: token,
			TokenType:   "Bearer",
			IsNewUser:   isNewUser,
			User:        user.ToPublic(),
		})
	}
}
