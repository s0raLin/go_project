package http

type Student struct {
	Name   string `json:"name"`
	Age    int    `json:"age"`
	Gender bool   `json:"gender"`
}

type Class struct {
	Id       string    `json:"id"`
	Students []Student `json:"studnets"`
}
