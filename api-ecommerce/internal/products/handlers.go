package products

import (
	"net/http"

	"github.com/krishnathakkar29/ecom/internal/json"
)

type handler struct {
	svc Service
}

func NewHandler(svc Service) *handler {
	return &handler{
		svc: svc,
	}
}

func (h *handler) ListProducts(w http.ResponseWriter, r *http.Request) {

	err := h.svc.ListProducts(r.Context())

	if err != nil {
		json.Write(w, http.StatusInternalServerError, map[string]string{"error": "failed to fetch products"})
		return
	}

	json.Write(w, http.StatusOK, map[string]string{"message": "products fetched successfully"})
}
