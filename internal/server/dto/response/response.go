package response

type FactorialResponse struct {
	Factorial string `json:"factorial"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
