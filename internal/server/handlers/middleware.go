package handlers

import (
	"net/http"
	"time"
)

func (m *Mux) identifyUser(r *http.Request) (user string, ok bool) {
	cookie, err := r.Cookie("sessionid")
	if err != nil {
		return
	}

	sesh, ok := m.sessions.Read(cookie.Value)
	return sesh.Username, ok && time.Now().Before(sesh.Expires)
}
