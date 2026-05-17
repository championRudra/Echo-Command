package models

type Request struct {
	Message string `json:"message"`
}

type Response struct {
	Request  string `json:"request"`
	Response string `json:"response"`
}
