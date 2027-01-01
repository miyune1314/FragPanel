package server

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"time"

	"github.com/zakonet/FragPanel/internal/store"
)

func shareTokenHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func (s *Server) getShare(w http.ResponseWriter, r *http.Request) {
	item, err := s.manager.Get(r.PathValue("id"))
	if err != nil {
		mapManagerError(w, err)
		return
	}
	s.featuresMu.Lock()
	shares, err := s.store.LoadShares()
	s.featuresMu.Unlock()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	share, ok := shares[item.ID]
	if !ok {
		writeJSON(w, http.StatusOK, map[string]any{"enabled": false})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"enabled": true, "createdAt": share.CreatedAt})
}

func (s *Server) createShare(w http.ResponseWriter, r *http.Request) {
	item, err := s.manager.Get(r.PathValue("id"))
	if err != nil {
		mapManagerError(w, err)
		return
	}
	token, err := s.newToken()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create share token")
		return
	}
	share := store.Share{TokenHash: shareTokenHash(token), CreatedAt: time.Now()}
	s.featuresMu.Lock()
	shares, err := s.store.LoadShares()
	if err == nil {
		shares[item.ID] = share
		err = s.store.SaveShares(shares)
	}
	s.featuresMu.Unlock()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"token": token, "path": "/status/" + token, "createdAt": share.CreatedAt,
	})
}

func (s *Server) deleteShare(w http.ResponseWriter, r *http.Request) {
	item, err := s.manager.Get(r.PathValue("id"))
	if err != nil {
		mapManagerError(w, err)
		return
	}
	s.featuresMu.Lock()
	shares, err := s.store.LoadShares()
	if err == nil {
		delete(shares, item.ID)
		err = s.store.SaveShares(shares)
	}
	s.featuresMu.Unlock()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// publicStatus serves the unauthenticated share link. It only exposes
// non-sensitive fields: never dir, args, rcon password or GSLT.
func (s *Server) publicStatus(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	if token == "" {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	hash := shareTokenHash(token)
	s.featuresMu.Lock()
	shares, err := s.store.LoadShares()
	s.featuresMu.Unlock()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	instanceID := ""
	for id, share := range shares {
		if subtle.ConstantTimeCompare([]byte(share.TokenHash), []byte(hash)) == 1 {
			instanceID = id
			break
		}
	}
	if instanceID == "" {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	item, err := s.manager.Get(instanceID)
	if err != nil {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"name": item.Name, "status": item.Status, "map": item.Map,
		"players": item.Players, "maxPlayers": item.MaxPlayers,
		"port": item.Port, "updatedAt": time.Now(),
	})
}
