package statushttp

import (
	"encoding/json"
	"net/http"
)

func HandlerResOk(w http.ResponseWriter, r *http.Request)  {

	jsonResponse := handlerBodyOk()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(jsonResponse)

}