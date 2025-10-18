package product

import (
	"ecommerce/domain"
	"ecommerce/util"
	"encoding/json"
	"net/http"
)

type ReqCreateProduct struct {
	Title       string  `json:"title"`
	Price       float64 `json:"price"`
	Description string  `json:"description"`
	ImgUrl      string  `json:"img_url"`
}

func (h *Handler) CreateProduct(w http.ResponseWriter, r *http.Request) {

	var reqProduct ReqCreateProduct
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&reqProduct)
	if err != nil {
		http.Error(w, "Error decoding JSON", 400)
		return
	}
	createdProduct, err := h.svc.Create(domain.Product{
		Title:       reqProduct.Title,
		Price:       reqProduct.Price,
		Description: reqProduct.Description,
		ImgUrl:      reqProduct.ImgUrl,
	})

	if err != nil {
		util.SendError(w, 500, "Internal server error")
		return
	}

	util.SendData(w, createdProduct, http.StatusCreated)

}
