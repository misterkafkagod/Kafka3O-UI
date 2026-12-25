package middleware

import "context"

// RequestIDFrom returns the request's ID, or "" outside a request that went through NewRequestID.
func RequestIDFrom(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
}
