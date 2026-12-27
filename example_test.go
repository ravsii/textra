package textra_test

import (
	"fmt"
	"time"

	"github.com/ravsii/textra"
)

func ExampleExtract() {
	type Event struct {
		Title  string
		Start  *time.Time
		Labels []string
	}

	// A typed nil pointer is enough to inspect the fields.
	for _, field := range textra.Extract((*Event)(nil)) {
		fmt.Println(field.Name, field.Type)
	}
	// Output:
	// Title string
	// Start *time.Time
	// Labels []string
}

func ExampleStruct_OnlyTag() {
	type Book struct {
		Title string `json:"title" sql:"book_title"`
		Notes string `json:"notes"`
		Pages int    `sql:"page_count"`
	}

	fields := textra.Extract(Book{})
	for _, field := range fields.OnlyTag("sql") {
		fmt.Println(field.Name, field.Tag.Value)
	}
	// Output:
	// Title book_title
	// Pages page_count
}

func ExampleTags_ByName() {
	type Product struct {
		Price int `json:"price,omitempty,string" xml:"price"`
	}

	for _, field := range textra.Extract(Product{}) {
		if tag, ok := field.Tags.ByName("json"); ok {
			fmt.Println(tag.Value, tag.Optional)
		}
	}
	// Output:
	// price [omitempty string]
}
