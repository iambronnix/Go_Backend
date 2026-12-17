package middleware_test

import (
	"backend/internal/middleware"
	"net/http"
	"testing"
)

func TestGetUrlInspector(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		want http.Handler
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := middleware.GetUrlInspector()
			// TODO: update the condition below to compare got with tt.want.
			if true {
				t.Errorf("GetUrlInspector() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPostUrlInspector(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		want http.Handler
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := middleware.PostUrlInspector()
			// TODO: update the condition below to compare got with tt.want.
			if true {
				t.Errorf("PostUrlInspector() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPutUrlInspector(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		want http.Handler
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := middleware.PutUrlInspector()
			// TODO: update the condition below to compare got with tt.want.
			if true {
				t.Errorf("PutUrlInspector() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDeleteUrlInspector(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		want http.Handler
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := middleware.DeleteUrlInspector()
			// TODO: update the condition below to compare got with tt.want.
			if true {
				t.Errorf("DeleteUrlInspector() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAuthenticate(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		next http.HandlerFunc
		want http.HandlerFunc
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := middleware.Authenticate(tt.next)
			// TODO: update the condition below to compare got with tt.want.
			if true {
				t.Errorf("Authenticate() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAuthorize(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		role string
		next http.HandlerFunc
		want http.HandlerFunc
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := middleware.Authorize(tt.role, tt.next)
			// TODO: update the condition below to compare got with tt.want.
			if true {
				t.Errorf("Authorize() = %v, want %v", got, tt.want)
			}
		})
	}
}
