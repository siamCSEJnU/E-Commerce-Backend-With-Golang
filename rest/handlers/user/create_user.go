package user

import (
	"ecommerce/domain"
	"ecommerce/util"
	"encoding/json"
	"net/http"
)

type ReqCreateUser struct {
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	Email       string `json:"email"`
	Password    string `json:"password"`
	IsShopOwner bool   `json:"is_shop_owner"`
}

func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var reqUser ReqCreateUser

	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&reqUser)

	if err != nil {
		http.Error(w, "Invalid request data", 400)
		return
	}

	createdUser, err := h.svc.Create(domain.User{
		FirstName:   reqUser.FirstName,
		LastName:    reqUser.LastName,
		Email:       reqUser.Email,
		Password:    reqUser.Password,
		IsShopOwner: reqUser.IsShopOwner,
	})

	if err != nil {
		util.SendError(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}
	util.SendData(w, createdUser, 201)
}
