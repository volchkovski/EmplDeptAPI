package http

import (
	"net/http"

	"github.com/volchkovski/empl-dept-api/internal/transport/http/handler"
	"github.com/volchkovski/empl-dept-api/internal/transport/http/middleware"
)

type Handlers struct {
	Department *handler.DepartmentHandler
	Employee   *handler.EmployeeHandler
}

func NewRouter(h Handlers) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	mux.HandleFunc("POST /departments/", h.Department.Create)
	mux.HandleFunc("GET /departments/{id}", h.Department.GetByID)
	mux.HandleFunc("PATCH /departments/{id}", h.Department.Update)
	mux.HandleFunc("DELETE /departments/{id}", h.Department.Delete)
	mux.HandleFunc("POST /departments/{id}/employees/", h.Employee.Create)

	return middleware.Logging(mux)
}
