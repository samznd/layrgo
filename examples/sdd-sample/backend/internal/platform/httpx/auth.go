package httpx

import (
	"context"
	"net/http"

	strictnethttp "github.com/oapi-codegen/runtime/strictmiddleware/nethttp"
)

// Auth is the auth hook. It runs before every API operation and receives the
// contract's operationId, so it can apply the operation's `security`
// requirement from api/openapi.yaml.
//
// Every operation in the contract is anonymous today (`security: []`), so the
// hook lets every request through. Authentication is a feature to specify and
// build with the SDD workflow, not part of the template: when the first
// protected operation arrives, its plan decides the scheme (sessions, tokens,
// a hosted provider) and this hook enforces it.
func Auth(next strictnethttp.StrictHTTPHandlerFunc, operationID string) strictnethttp.StrictHTTPHandlerFunc {
	return func(ctx context.Context, w http.ResponseWriter, r *http.Request, request any) (any, error) {
		return next(ctx, w, r, request)
	}
}
