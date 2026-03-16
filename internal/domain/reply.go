package domain

type Reply struct {
	OK      bool `json:"ok"`
	Code    string `json:"code"`
	Message string `json:"message"`
	Data    any `json:"data,omitempty"`
}
