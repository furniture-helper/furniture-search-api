package middleware

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"slices"
	"strings"

	"furniture-search-api/internal/config"
	"furniture-search-api/internal/helpers"

	"github.com/awslabs/aws-lambda-go-api-proxy/core"
)

type routeKey struct {
	method string
	path   string
}

var routeRolePolicies = map[routeKey][]string{
	{method: http.MethodPost, path: "/products/mark-matching"}:         {"developer"},
	{method: http.MethodPost, path: "/products/metadata	"}:             {"developer"},
	{method: http.MethodPost, path: "/products/source-crawled-page"}:   {"developer"},
	{method: http.MethodPost, path: "/products/source-minimized-page"}: {"developer"},
	{method: http.MethodPost, path: "/correct"}:                        {"developer"},
}

// RoleAuthorizationMiddleware enforces role policies for configured routes.
func RoleAuthorizationMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		allowedRoles, protected := routeRolePolicies[routeKey{method: r.Method, path: r.URL.Path}]
		if !protected {
			next.ServeHTTP(w, r)
			return
		}

		role, authenticationDataValid := roleFromRequest(r)
		if !authenticationDataValid {
			helpers.WriteJSONErrorResponse(w, http.StatusUnauthorized, "Unauthorized. Please login to perform this action.")
			return
		}

		if slices.Contains(allowedRoles, role) {
			next.ServeHTTP(w, r)
			return
		}

		helpers.WriteJSONErrorResponse(w, http.StatusForbidden, "Forbidden. You do not have permission to perform this action.")
	})
}

func roleFromRequest(r *http.Request) (string, bool) {
	if !config.IsLocal() {
		if gatewayContext, ok := core.GetAPIGatewayContextFromContext(r.Context()); ok {
			if roleValue, hasRole := gatewayContext.Authorizer["role"]; hasRole {
				role, ok := roleValue.(string)
				return role, ok
			}
		}
	}

	return roleFromAuthorizationHeader(r.Header.Get("Authorization"))
}

// roleFromAuthorizationHeader decodes JWT claims without signature verification.
// Lambda relies on API Gateway to validate tokens; local mode is for development only.
func roleFromAuthorizationHeader(authorizationHeader string) (string, bool) {
	parts := strings.Fields(authorizationHeader)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return "", false
	}

	tokenParts := strings.Split(parts[1], ".")
	if len(tokenParts) != 3 || tokenParts[0] == "" || tokenParts[1] == "" {
		return "", false
	}

	headerBytes, err := base64.RawURLEncoding.DecodeString(tokenParts[0])
	if err != nil {
		return "", false
	}

	var jwtHeader map[string]json.RawMessage
	if err := json.Unmarshal(headerBytes, &jwtHeader); err != nil || jwtHeader == nil {
		return "", false
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(tokenParts[1])
	if err != nil {
		return "", false
	}

	var claims map[string]json.RawMessage
	if err := json.Unmarshal(payloadBytes, &claims); err != nil || claims == nil {
		return "", false
	}

	if tokenParts[2] != "" {
		if _, err := base64.RawURLEncoding.DecodeString(tokenParts[2]); err != nil {
			return "", false
		}
	}

	roleClaim, ok := claims["role"]
	if !ok {
		return "", true
	}

	var role string
	if err := json.Unmarshal(roleClaim, &role); err != nil {
		return "", false
	}

	return role, true
}
