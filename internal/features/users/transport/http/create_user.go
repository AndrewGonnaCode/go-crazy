package user_transport_http

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type CreateUserDTO struct {
	Fullname    string  `json:"full_name"`
	PhoneNumber *string `json:"phone_number"`
}

type CreateUserResponse struct {
	ID          int     `json:"id"`
	Version     int     `json:"version"`
	Fullname    string  `json:"full_name"`
	PhoneNumber *string `json:"phone_number"`
}

func (h *UserHttpHandler) CreateUser(rw http.ResponseWriter, r *http.Request) CreateUserResponse {
	var request CreateUserDTO

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		fmt.Println("Error in decode")
	}

}
