// Package present maps results to view models; all display formatting happens here.
package present

import (
	"net/http"

	"github.com/misterkafkagod/Kafka3O-UI/internal/view"
)

// PresentErrorPage returns the fixed texts for status and the request reference. It never shows error details,
// which stay in the log under the same reference (F73-B7).
func PresentErrorPage(status int, requestID string) view.ErrorPage {
	page := view.ErrorPage{Status: status, Reference: requestID}
	switch status {
	case http.StatusNotFound:
		page.Title, page.Message = "Page not found", "This page does not exist."
	case http.StatusBadGateway:
		page.Title, page.Message = "The Console is unavailable", "The Console could not be reached. Try again in a moment."
	default:
		page.Title, page.Message = "Something went wrong", "Something went wrong"
	}
	return page
}
