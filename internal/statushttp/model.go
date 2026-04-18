package statushttp

type statusResponse struct {
	Status string `json:"status"`
	Message string `json:"message"`
}