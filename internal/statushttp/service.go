package statushttp

func handlerBodyOk() statusResponse {

	jsonResponse := statusResponse{
		Status: "OK",
		Message: "Server is running",
	}

	return jsonResponse;
}