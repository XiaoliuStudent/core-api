package schema

type Response struct {
	HttpCode int         `json:"http_code"`
	Code     int         `json:"code"`
	Message  string      `json:"message"`
	Result   interface{} `json:"result"`
}
