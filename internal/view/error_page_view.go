// Package view holds the view models that templ components render. They carry display-ready values only.
package view

// ErrorPage is the generic error page: a fixed title and message for the status, and the request reference.
type ErrorPage struct {
	Status    int
	Title     string
	Message   string
	Reference string
}
