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
	ExpiresIn requestedLifetime `json:"expires_in" swaggertype:"string"`
}

var errExpiresInType = errors.New("expires_in must be a duration string, for example \"720h\"")

// requestedLifetime is the raw expires_in. Decoding it itself lets a JSON null fail instead
// of passing for an absent field.
type requestedLifetime string

// UnmarshalJSON accepts a JSON string only.
func (l *requestedLifetime) UnmarshalJSON(b []byte) error {
	var s *string
	if err := json.Unmarshal(b, &s); err != nil || s == nil {
		return errExpiresInType
	}
	*l = requestedLifetime(*s)
	return nil
}

// createTokenResponse carries the plaintext token, which is shown only here.
type createTokenResponse struct {
	ID    string `json:"id"`
	Token string `json:"token"`
	Name  string `json:"name"`
	// null for a token without expiry
	ExpiresAt *time.Time `json:"expiresAt" validate:"required" format:"date-time" extensions:"x-nullable"`
}

// handleCreateToken creates a new API token for the authenticated user.
//
// @Summary      Create an API token
// @Description  Needs a signed-in session; a Bearer token cannot create tokens. The body is optional. Without expires_in the token gets the default lifetime (USER_TOKEN_DEFAULT_TTL). The token value is returned only once.
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request  body  createTokenRequest  false  "Token name and requested lifetime"
// @Success      201  {object}  createTokenResponse
// @Failure      400  {string}  string  "Invalid body or expires_in, or no user account"
// @Failure      401  {string}  string  "Unauthorized"
// @Failure      403  {string}  string  "Authenticated by a Bearer token"
// @Failure      500  {string}  string  "Error creating token"
// @Router       /auth/tokens [post]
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
		ttl, err = time.ParseDuration(string(body.ExpiresIn))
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

// decodeCreateTokenRequest reads the optional body of a token creation. A body that is empty
// or only white space carries no request.
func decodeCreateTokenRequest(r io.Reader) (createTokenRequest, error) {
	var body createTokenRequest
	target := &body // a body of "null" sets this to nil
	invalid := errors.New("invalid request body")
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&target); err != nil {
		switch {
		case errors.Is(err, io.EOF):
			return body, nil
		case errors.Is(err, errExpiresInType):
			return body, errExpiresInType
		}
		return body, invalid
	}
	if target == nil {
		return body, invalid
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return body, invalid
	}
	return body, nil
}

// handleListTokens lists all API tokens for the authenticated user.
//
// @Summary      List own API tokens
// @Tags         auth
// @Produce      json
// @Param        Authorization  header  string  false  "Bearer token (alternative to a session)"
// @Success      200  {array}   database.UserAPITokenRow
// @Failure      400  {string}  string  "No user account"
// @Failure      401  {string}  string  "Unauthorized"
// @Failure      500  {string}  string  "Error listing tokens"
// @Router       /auth/tokens [get]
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
//
// @Summary      Revoke an API token
// @Tags         auth
// @Param        id             path    string  true   "Token ID"
// @Param        Authorization  header  string  false  "Bearer token (alternative to a session)"
// @Success      204
// @Failure      401  {string}  string  "Unauthorized"
// @Failure      404  {string}  string  "Token not found or not owned by user"
// @Router       /auth/tokens/{id} [delete]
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
