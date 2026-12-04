package users

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/Parachurami/types"
)

type handler struct {
	service Service
}

func NewHandler(service Service) *handler {
	return &handler{
		service: service,
	}
}

func (h *handler) CreateUser(res http.ResponseWriter, req *http.Request) {
	var params types.CreateUserParams
	if req.Body == nil || req.ContentLength < 1 {
		res.Header().Set("content-type", "application/json")
		res.WriteHeader(400)
		json.NewEncoder(res).Encode(map[string]any{
			"status":  "error",
			"message": "Body cannot be empty",
		})
		return
	}
	decoder := json.NewDecoder(req.Body)
	decoder.DisallowUnknownFields()
	if decodeErr := decoder.Decode(&params); decodeErr != nil {
		res.Header().Set("content-type", "application/json")
		res.WriteHeader(500)
		json.NewEncoder(res).Encode(map[string]any{
			"status":  "error",
			"message": "Internal Server Error",
		})
		log.Printf("Error decoding body: %v\n", decodeErr.Error())
		return

	}
	user, creationErr := h.service.CreateUser(&params)
	if creationErr != nil {
		res.Header().Set("content-type", "application/json")
		res.WriteHeader(400)
		json.NewEncoder(res).Encode(map[string]any{
			"status":  "error",
			"message": creationErr.Error(),
		})
		log.Printf("Error decoding body: %v\n", creationErr.Error())
		return
	}
	res.Header().Set("content-type", "application/json")
	res.WriteHeader(http.StatusCreated)
	json.NewEncoder(res).Encode(map[string]any{
		"status":  "success",
		"message": "User added successfully",
		"data":    *user,
	})
}
