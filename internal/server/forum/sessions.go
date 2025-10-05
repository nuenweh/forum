package forum

import "github.com/nuenweh/syncmap"

type Sessions struct {
	tokenSessions *syncmap.SyncMap[string, Session]
	userTokens    *syncmap.SyncMap[int, string]
}

func newSessions() *Sessions {
	return &Sessions{
		tokenSessions: syncmap.New[string, Session](1),
		userTokens:    syncmap.New[int, string](1),
	}
}

func (s *Sessions) Insert(token string, sesh Session) {
	s.tokenSessions.Insert(token, sesh)
	s.userTokens.Insert(int(sesh.UserID), token)
}

func (s *Sessions) GetSession(token string) (Session, bool) {
	return s.tokenSessions.Read(token)
}

func (s *Sessions) GetUserToken(id int) (string, bool) {
	return s.userTokens.Read(id)
}
