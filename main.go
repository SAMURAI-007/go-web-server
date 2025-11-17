package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"sync"
)

type User struct {
	Name string `json:"name"`
}

var userDB = make(map[int]User)

var dbMutex sync.RWMutex

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handleRoot)

	mux.HandleFunc("POST /users", createUser)
	mux.HandleFunc("GET /users/{id}", getUser)
	mux.HandleFunc("DELETE /users/{id}", DeleteUser)

	fmt.Println("Server listening at :8080")
	http.ListenAndServe(":8080", mux)
}

func handleRoot(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello world!")
	fmt.Println("New request to: /\n", r.Header, r.Body)
}

func getUser(w http.ResponseWriter, r *http.Request) {
	fmt.Println("New request to: /\n", r.Header, r.Body)
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	dbMutex.RLock()
	user, ok := userDB[id]
	dbMutex.RUnlock()
	if !ok {
		http.Error(w, "User not found!", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	j, err := json.Marshal(user)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write(j)
}

func createUser(w http.ResponseWriter, r *http.Request) {
	fmt.Println("New request to: /\n", r.Header, r.Body)
	var user User
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if user.Name == "" {
		http.Error(w, "Username required!", http.StatusBadRequest)
		return
	}

	dbMutex.Lock()
	userDB[len(userDB)+1] = user
	dbMutex.Unlock()
	w.WriteHeader(http.StatusNoContent)
}

func DeleteUser(w http.ResponseWriter, r *http.Request) {
	fmt.Println("New request to: /\n", r.Header, r.Body)
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if _, ok := userDB[id]; !ok {
		http.Error(w, "User not found!", http.StatusBadRequest)
		return
	}

	dbMutex.Lock()
	delete(userDB, id)
	dbMutex.Unlock()

	w.WriteHeader(http.StatusNoContent)
}
