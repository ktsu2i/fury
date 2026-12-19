package service

var (
	GitOutput     = &gitOutput
	InstallIndex  = &installIndex
	CloseLock     = &closeLock
	MarshalHeader = &marshalHeader
	WriteTemp     = &writeTemp
	PublishNew    = &publishNew
	Save          = save
	UndoLimit     = &undoLimit
)

func Scan(s *Service) error {
	_, _, err := s.scan()
	return err
}
