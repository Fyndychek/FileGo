/*реализация сессий*/
package crypto

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
)

var (
	sessions    = make(map[string]string)
	sessionLock sync.Mutex
)

func Createsession(username string) (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	token := hex.EncodeToString(b)
	sessionLock.Lock()
	sessions[token] = username
	sessionLock.Unlock()
	return token, nil
}

func Usernamefromsession(sessiontoken string) (string, bool) {
	sessionLock.Lock()
	defer sessionLock.Unlock()
	username, ok := sessions[sessiontoken]
	return username, ok
}
