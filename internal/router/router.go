package router

import (
	"net/http"

	"github.com/GetseDev/cloud_pulse_mock_errors/internal/statushttp"
)

func Setup(mux *http.ServeMux) {

	mux.HandleFunc("GET /health", statushttp.HandlerResOk)

}