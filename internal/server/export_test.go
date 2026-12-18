package server

var Heartbeat = &heartbeat

var NewWatcher = &newWatcher
var Watch = (*Server).watch

func (s *Server) TestBurst() {
	ch := s.events.subscribe()
	defer s.events.unsubscribe(ch)
	s.changed()
	s.changed()
}
