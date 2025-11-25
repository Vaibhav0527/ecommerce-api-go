package order

import (
	"net/http"

	"github.com/gowalillah/ecommerce/rest/middleware"
)

func (h *OrderHandler) RegisterRoutes(mux *http.ServeMux, manager *middleware.Manager) {

	mux.Handle(
		"POST /orders",
		manager.With(
			http.HandlerFunc(
				h.CreateOrder),
			h.middlewares.Authentication,
		),
	)

	mux.Handle(
		"GET /orders/{id}",
		manager.With(
			http.HandlerFunc(
				h.GetOrder),
			h.middlewares.Authentication,
		),
	)

	mux.Handle(
		"GET /orders",
		manager.With(
			http.HandlerFunc(
				h.GetOrders,
			),
			h.middlewares.Authentication,
		),
	)

	mux.Handle(
		"PUT /orders/{id}",
		manager.With(
			http.HandlerFunc(
				h.UpdateOrder,
			),
			h.middlewares.Authentication,
		),
	)

	mux.Handle(
		"DELETE /orders/{id}",
		manager.With(
			http.HandlerFunc(
				h.DeleteOrder,
			),
			h.middlewares.Authentication,
		),
	)

}
