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

func (s *Sessions) Save(token string, sesh Session) {
	s.tokenSessions.Insert(token, sesh)
	s.userTokens.Insert(int(sesh.UserID), token)
}

func (s *Sessions) GetSession(token string) (Session, bool) {
	return s.tokenSessions.Read(token)
}

func (s *Sessions) GetUserToken(id int) (string, bool) {
	return s.userTokens.Read(id)
}

func (s *Sessions) RemoveSession(token string) bool {
	sesh, ok := s.GetSession(token)
	if !ok {
		return false
	}
	s.tokenSessions.Delete(token)
	s.userTokens.Delete(int(sesh.UserID))
	return true
}
