package product

import (
	"ecommerce/domain"
	"ecommerce/util"
	"encoding/json"
	"net/http"
	"strconv"
)

type ReqUpdateProduct struct {
	Title       string  `json:"title"`
	Price       float64 `json:"price"`
	Description string  `json:"description"`
}

func (h *Handler) UpdateProduct(w http.ResponseWriter, r *http.Request) {

	productID := r.PathValue("id")
	pId, err := strconv.Atoi(productID)

	if err != nil {
		util.SendError(w, http.StatusBadRequest, "Invalid product ID")
		return
	}

	var updatedProduct ReqUpdateProduct

	decoder := json.NewDecoder(r.Body)
	err = decoder.Decode(&updatedProduct)

	if err != nil {
		util.SendError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	_, err = h.svc.Update(domain.Product{
		ID:          pId,
		Title:       updatedProduct.Title,
		Price:       updatedProduct.Price,
		Description: updatedProduct.Description,
	})

	if err != nil {
		util.SendError(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	util.SendData(w, "Product Updated Successfully", http.StatusOK)

}
