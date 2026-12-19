package github

var GHTokenCmd = &ghTokenCmd

var LookupToken = lookupToken

func ResetToken() {
	tokenMu.Lock()
	defer tokenMu.Unlock()
	token = ""
}
