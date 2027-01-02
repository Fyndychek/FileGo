/*реализация файлового сервера*/
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/Fyndychek/FileGo.git/crypto"
	"github.com/Fyndychek/FileGo.git/internal/config"
)

var (
	data     []string
	userDB   map[string]string
	authLock sync.Mutex
)

func loadData() error {
	file, err := os.Open("allbridges.txt")
	if err != nil {
		return err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return err
	}

	data = lines
	return nil
}

func authenticate(username, password string) bool {
	authLock.Lock()
	defer authLock.Unlock()

	expectedPassword, exists := userDB[username]
	if !exists {
		return false
	}
	return expectedPassword == password
}

func addNewUser(username, password string) error {
	authLock.Lock()
	defer authLock.Unlock()

	if _, exists := userDB[username]; exists {
		return fmt.Errorf("user already exists")
	}

	userDB[username] = password
	return nil
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			return
		}

		next.ServeHTTP(w, r)
	})
}

func authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		/*if username, password, ok := r.BasicAuth(); ok && authenticate(username, password) {
			next.ServeHTTP(w, r)
			return
		}*/
		var (
			c   *http.Cookie
			err error
			ok  bool
		)
		if c, err = r.Cookie("session"); err == nil {
			if _, ok = crypto.Usernamefromsession(c.Value); ok {
				next.ServeHTTP(w, r)
				return
			}
		}
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
	})
}

func dataHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "text/plain")
	fmt.Fprintln(w, strings.Join(data, "\n"))
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	/*json-type
	var loginData struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	err := json.NewDecoder(r.Body).Decode(&loginData)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}*/

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return
	}
	Username := r.FormValue("username")
	Password := r.FormValue("password")

	if authenticate(Username, Password) {
		token, err := crypto.Createsession(Username)
		if err != nil {
			http.Error(w, "Failed to create session token", http.StatusInternalServerError)
			return
		}
		http.SetCookie(w, &http.Cookie{
			Name:     "session",
			Value:    token,
			Expires:  time.Now().Add(24 * time.Hour),
			Path:     "/",
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
		})
		http.Redirect(w, r, "/data", http.StatusSeeOther)
	} else {
		http.Error(w, "Invalid username or password", http.StatusUnauthorized)
	}
}

func registerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	/*json-type
	var registerData struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	err := json.NewDecoder(r.Body).Decode(&registerData)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}*/

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return
	}
	Username := r.FormValue("username")
	Password := r.FormValue("password")

	if err := addNewUser(Username, Password); err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}

	token, err := crypto.Createsession(Username)
	if err != nil {
		http.Error(w, "Failed to create session token", http.StatusInternalServerError)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    token,
		Expires:  time.Now().Add(24 * time.Hour),
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	http.Redirect(w, r, "/data", http.StatusSeeOther)
}

func mainHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "front.html")
}

func server_start() {
	conf, _ := config.Load_config()
	fmt.Println("Server started at ", conf.Addr)
	if err := http.ListenAndServe(conf.Addr, nil); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to start server: %v\n", err)
		os.Exit(1)
	}
}

func main() {
	/////////////////////////prep
	if err := loadData(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load data: %v\n", err)
		os.Exit(1)
	}

	userFile, err := os.Open("users.json")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to open users.json: %v\n", err)
		os.Exit(1)
	}
	defer userFile.Close()

	var userDBData map[string]interface{}
	if err := json.NewDecoder(userFile).Decode(&userDBData); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to decode users.json: %v\n", err)
		os.Exit(1)
	}

	userDB = make(map[string]string)
	for user, password := range userDBData["users"].(map[string]interface{}) {
		userDB[user] = password.(string)
	}
	////////////////////////////prep

	////////////////////////////hands
	http.HandleFunc("/data", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			authMiddleware(http.HandlerFunc(dataHandler)).ServeHTTP(w, r)
		} else {
			http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		}
	})
	http.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			loginHandler(w, r)
		} else {
			http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		}
	})
	http.HandleFunc("/register", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			registerHandler(w, r)
		} else {
			http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		}
	})
	http.HandleFunc("/main", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			mainHandler(w, r)
		} else {
			http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		}
	})
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/main", http.StatusSeeOther)
	})
	/////////////////////hands
	server_start()
}
