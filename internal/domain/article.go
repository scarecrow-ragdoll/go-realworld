package domain

import "time"

type Article struct {
	Slug		string 		`json:"slug"`
	Title		string 		`json:"title"`
	Descritpion string 		`json:"description"`
	Body 		string 		`json:"body"`
	CreatedAt	time.Time	`json:"createdAt"`
	UpdatedAt	time.Time	`json:"updatedAt"`
}