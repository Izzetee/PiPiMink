package server

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/Izzetee/pipimink/internal/database"

	"github.com/gorilla/mux"
)

// createTokenRequest is the optional body of POST /auth/tokens.
type createTokenRequest struct {
	Name string `json:"name"`
	// Go duration string; absent or empty means the default lifetime.
	ExpiresIn string `json:"expires_in"`
}

// createTokenResponse carries the plaintext token, which is shown only here.
type createTokenResponse struct {
	ID    string `json:"id"`
	Token string `json:"token"`
	Name  string `json:"name"`
	// null for a token without expiry
	ExpiresAt *time.Time `json:"expiresAt"`
}

// handleCreateToken creates a new API token for the authenticated user.
// Auth: user (enforced by middleware)
func (s *Server) handleCreateToken(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r)
	if userID == "" || userID == "anonymous" || userID == "admin:api-key" {
		http.Error(w, "Token creation requires a user account (OAuth or local)", http.StatusBadRequest)
		return
	}

	// A stolen token must not be able to mint successors that outlive its revocation.
	if isBearerAuth(r) {
		http.Error(w, "Token creation requires a signed-in session", http.StatusForbidden)
		return
	}

	// Only an empty body means the defaults: a request that cannot be read must not end up
	// with a longer life than the caller asked for.
	body, err := decodeCreateTokenRequest(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	s.settingsMutex.RLock()
	ttl, maxTTL := s.config.UserTokenDefaultTTL, s.config.UserTokenMaxTTL
	s.settingsMutex.RUnlock()

	if body.ExpiresIn != "" {
		ttl, err = time.ParseDuration(body.ExpiresIn)
		if err != nil || ttl <= 0 {
			http.Error(w, "expires_in must be a positive duration, for example 720h", http.StatusBadRequest)
			return
		}
		if maxTTL > 0 && ttl > maxTTL {
			http.Error(w, "expires_in exceeds the maximum of "+maxTTL.String(), http.StatusBadRequest)
			return
		}
	}

	var expiresAt *time.Time
	if ttl > 0 {
		// PostgreSQL keeps microseconds; cut here so the answer equals the stored value.
		t := time.Now().UTC().Add(ttl).Truncate(time.Microsecond)
		expiresAt = &t
	}

	tokenID, plaintext, err := s.db.CreateUserAPIToken(userID, body.Name, expiresAt)
	if err != nil {
		http.Error(w, "error creating token", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(createTokenResponse{
		ID:        tokenID,
		Token:     plaintext,
		Name:      body.Name,
		ExpiresAt: expiresAt,
	})
}

// decodeCreateTokenRequest reads the optional body of a token creation.
func decodeCreateTokenRequest(r io.Reader) (createTokenRequest, error) {
	var body createTokenRequest
	dec := json.NewDecoder(r)
	if err := dec.Decode(&body); err != nil {
		if errors.Is(err, io.EOF) {
			return body, nil
		}
		var typeErr *json.UnmarshalTypeError
		if errors.As(err, &typeErr) && typeErr.Field == "expires_in" {
			return body, errors.New("expires_in must be a duration string, for example \"720h\"")
		}
		return body, errors.New("invalid request body")
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return body, errors.New("invalid request body")
	}
	return body, nil
}

// handleListTokens lists all API tokens for the authenticated user.
// Auth: user (enforced by middleware)
func (s *Server) handleListTokens(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r)
	if userID == "" || userID == "anonymous" || userID == "admin:api-key" {
		http.Error(w, "Token listing requires a user account", http.StatusBadRequest)
		return
	}

	tokens, err := s.db.ListUserAPITokens(userID)
	if err != nil {
		http.Error(w, "error listing tokens", http.StatusInternalServerError)
		return
	}
	if tokens == nil {
		tokens = []database.UserAPITokenRow{}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(tokens)
}

// handleRevokeToken revokes an API token. Users can revoke their own tokens;
// admins can revoke any token.
// Auth: user (enforced by middleware)
func (s *Server) handleRevokeToken(w http.ResponseWriter, r *http.Request) {
	tokenID := mux.Vars(r)["id"]
	userID := getUserID(r)

	// Admin can revoke any token; users can only revoke their own
	ownerFilter := userID
	if getAuthLevel(r) >= AuthAdmin {
		ownerFilter = "" // skip ownership check
	}

	if err := s.db.RevokeUserAPIToken(tokenID, ownerFilter); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
