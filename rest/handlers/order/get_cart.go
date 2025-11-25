package order

import (
	"net/http"
	"strconv"

	"github.com/gowalillah/ecommerce/util"
)

func (h *OrderHandler) GetOrder(w http.ResponseWriter, r *http.Request) {
	cartId := r.PathValue("id")
	id, err := strconv.Atoi(cartId)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	order, err := h.svc.Get(id)
	if err != nil || order == nil {
		util.SendError(w, http.StatusNotFound, "order not found")
		return
	}

	util.SendData(w, http.StatusOK, order)
}
