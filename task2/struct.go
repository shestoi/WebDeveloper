package main

type User struct {
	ID    int    `json:id` // ❌ Неправильный тег (нет кавычек, неправильный формат)
	Email string `json:"email,omitempty" xml:"email,omitempty"`
}
