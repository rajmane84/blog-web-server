package handlers

import (
	"encoding/json"
	"net/http"
)

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// func LoginHandler(w http.ResponseWriter, r *http.Request) {

// 	var body LoginRequest

// 	err := json.NewDecoder(r.Body).Decode(&body)

// 	if err != nil {

// 		http.Error(w, "Invalid request body", http.StatusBadRequest)

// 		return
// 	}

// 	response := map[string]string{
// 		"message": "Login successful",
// 		"email":   body.Email,
// 	}

// 	w.Header().Set("Content-Type", "application/json")

// 	json.NewEncoder(w).Encode(response)
// }

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Login handler"));
}

func RegisterHandler(w http.ResponseWriter, r *http.Request) {

	response := map[string]string{
		"message": "Register successful",
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(response)
}