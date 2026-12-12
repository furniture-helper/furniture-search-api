package middleware

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/awslabs/aws-lambda-go-api-proxy/httpadapter"
)

const markMatchingPath = "/products/mark-matching"

type authorizationTestCase struct {
	name                string
	local               bool
	method              string
	path                string
	authorization       string
	authorizer          map[string]interface{}
	withGatewayContext  bool
	wantStatus          int
	wantNextHandlerCall bool
}

func TestRoleAuthorizationMiddleware(t *testing.T) {
	tests := []authorizationTestCase{
		{
			name:                "allows developer from API Gateway authorizer",
			method:              http.MethodPost,
			path:                markMatchingPath,
			authorizer:          map[string]interface{}{"role": "developer"},
			withGatewayContext:  true,
			wantStatus:          http.StatusNoContent,
			wantNextHandlerCall: true,
		},
		{
			name:               "denies other API Gateway role",
			method:             http.MethodPost,
			path:               markMatchingPath,
			authorizer:         map[string]interface{}{"role": "viewer"},
			withGatewayContext: true,
			wantStatus:         http.StatusForbidden,
		},
		{
			name:                "uses Authorization header when authorizer has no role",
			method:              http.MethodPost,
			path:                markMatchingPath,
			authorization:       "Bearer " + testJWT(`{"role":"developer"}`),
			authorizer:          map[string]interface{}{"principalId": "user-123"},
			withGatewayContext:  true,
			wantStatus:          http.StatusNoContent,
			wantNextHandlerCall: true,
		},
		{
			name:                "uses Authorization header when API Gateway authorizer is absent",
			method:              http.MethodPost,
			path:                markMatchingPath,
			authorization:       "Bearer " + testJWT(`{"role":"developer"}`),
			withGatewayContext:  true,
			wantStatus:          http.StatusNoContent,
			wantNextHandlerCall: true,
		},
		{
			name:               "rejects missing API Gateway authorizer",
			method:             http.MethodPost,
			path:               markMatchingPath,
			withGatewayContext: true,
			wantStatus:         http.StatusUnauthorized,
		},
		{
			name:               "rejects malformed API Gateway role",
			method:             http.MethodPost,
			path:               markMatchingPath,
			authorizer:         map[string]interface{}{"role": 42},
			withGatewayContext: true,
			wantStatus:         http.StatusUnauthorized,
		},
		{
			name:                "allows developer from Lambda Authorization header",
			method:              http.MethodPost,
			path:                markMatchingPath,
			authorization:       "Bearer " + testJWT(`{"role":"developer"}`),
			wantStatus:          http.StatusNoContent,
			wantNextHandlerCall: true,
		},
		{
			name:          "denies other role from Lambda Authorization header",
			method:        http.MethodPost,
			path:          markMatchingPath,
			authorization: "Bearer " + testJWT(`{"role":"viewer"}`),
			wantStatus:    http.StatusForbidden,
		},
		{
			name:                "allows developer from local JWT payload",
			local:               true,
			method:              http.MethodPost,
			path:                markMatchingPath,
			authorization:       "Bearer " + testJWT(`{"role":"developer"}`),
			wantStatus:          http.StatusNoContent,
			wantNextHandlerCall: true,
		},
		{
			name:          "denies other local JWT role",
			local:         true,
			method:        http.MethodPost,
			path:          markMatchingPath,
			authorization: "Bearer " + testJWT(`{"role":"viewer"}`),
			wantStatus:    http.StatusForbidden,
		},
		{
			name:          "denies local JWT with missing role",
			local:         true,
			method:        http.MethodPost,
			path:          markMatchingPath,
			authorization: "Bearer " + testJWT(`{}`),
			wantStatus:    http.StatusForbidden,
		},
		{
			name:          "rejects local JWT with malformed role",
			local:         true,
			method:        http.MethodPost,
			path:          markMatchingPath,
			authorization: "Bearer " + testJWT(`{"role":42}`),
			wantStatus:    http.StatusUnauthorized,
		},
		{
			name:       "rejects missing local token",
			local:      true,
			method:     http.MethodPost,
			path:       markMatchingPath,
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:          "rejects malformed local token",
			local:         true,
			method:        http.MethodPost,
			path:          markMatchingPath,
			authorization: "Bearer not-a-jwt",
			wantStatus:    http.StatusUnauthorized,
		},
		{
			name:                "does not protect other routes",
			method:              http.MethodGet,
			path:                "/products/search",
			wantStatus:          http.StatusNoContent,
			wantNextHandlerCall: true,
		},
		{
			name:                "policy is specific to the configured method",
			method:              http.MethodGet,
			path:                markMatchingPath,
			wantStatus:          http.StatusNoContent,
			wantNextHandlerCall: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.local {
				t.Setenv("LOCAL", "1")
			} else {
				t.Setenv("LOCAL", "0")
			}

			req := newAuthorizationRequest(t, tt)
			nextHandlerCalled := false
			handler := RoleAuthorizationMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				nextHandlerCalled = true
				w.WriteHeader(http.StatusNoContent)
			}))

			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, req)

			if recorder.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", recorder.Code, tt.wantStatus)
			}
			if nextHandlerCalled != tt.wantNextHandlerCall {
				t.Fatalf("next handler called = %t, want %t", nextHandlerCalled, tt.wantNextHandlerCall)
			}
		})
	}
}

func newAuthorizationRequest(t *testing.T, tt authorizationTestCase) *http.Request {
	t.Helper()

	if !tt.withGatewayContext {
		req := httptest.NewRequest(tt.method, tt.path, nil)
		if tt.authorization != "" {
			req.Header.Set("Authorization", tt.authorization)
		}
		return req
	}

	headers := make(map[string]string)
	if tt.authorization != "" {
		headers["Authorization"] = tt.authorization
	}

	event := events.APIGatewayProxyRequest{
		HTTPMethod: tt.method,
		Path:       tt.path,
		Headers:    headers,
		RequestContext: events.APIGatewayProxyRequestContext{
			DomainName: "api.example.com",
			Authorizer: tt.authorizer,
		},
	}

	req, err := httpadapter.New(http.NotFoundHandler()).EventToRequestWithContext(context.Background(), event)
	if err != nil {
		t.Fatalf("convert API Gateway event to request: %v", err)
	}

	return req
}

func testJWT(claims string) string {
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none","typ":"JWT"}`))
	payload := base64.RawURLEncoding.EncodeToString([]byte(claims))
	return header + "." + payload + "."
}
