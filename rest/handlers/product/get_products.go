package product

import (
	"ecommerce/util"
	"net/http"
	"strconv"
	"sync"
)

var cnt int64

func (h *Handler) GetProducts(w http.ResponseWriter, r *http.Request) {

	reqQuery := r.URL.Query()
	pageAsString := reqQuery.Get("page")
	limitAsString := reqQuery.Get("limit")

	// if page is not given we will set default, so ignoring err
	page, _ := strconv.ParseInt(pageAsString, 10, 32)
	limit, _ := strconv.ParseInt(limitAsString, 10, 32)

	if page <= 0 {
		page = 1
	}

	if limit <= 0 {
		limit = 10
	}

	productList, err := h.svc.List(page, limit)

	if err != nil {
		util.SendError(w, 500, "Internal server error")
		return
	}

	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		cnt1, err := h.svc.Count()
		if err != nil {
			util.SendError(w, 500, "Internal server error")
			return
		}
		cnt = cnt1
	}()

	util.SendPage(w, productList, page, limit, cnt)
}
