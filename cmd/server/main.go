package main

import (
	"net/http"

	"github.com/GetseDev/cloud_pulse_mock_errors/internal/router"
)

func main()  {
	router.Setup(http.DefaultServeMux)

	http.ListenAndServe(":8080", nil)
}