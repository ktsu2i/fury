package service

import (
	"maps"
	"slices"
)

var (
	GitOutput     = &gitOutput
	InstallIndex  = &installIndex
	CloseLock     = &closeLock
	MarshalHeader = &marshalHeader
	WriteTemp     = &writeTemp
	PublishNew    = &publishNew
	SettleTime    = &settleTime
	Save          = save
)

func Scan(s *Service) error {
	_, _, err := s.scan()
	return err
}

// Retitle changes a parsed document in place of its file, so a test can tell
// whether scan reused it.
func Retitle(s *Service, name, title string) {
	d := s.parsed[name]
	d.Title = title
	s.parsed[name] = d
}

func Parsed(s *Service) []string {
	return slices.Sorted(maps.Keys(s.parsed))
}
