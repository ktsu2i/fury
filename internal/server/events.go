package server

// broker fans change notifications out to SSE clients (filled in with SSE).
type broker struct{}

func newBroker() *broker { return &broker{} }
