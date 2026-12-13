package create_test

import(
	"backend/internal/table/create"
	"net/http"
	"testing"
)

func TestHandler(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		want http.Handler
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := create.Handler()
			// TODO: update the condition below to compare got with tt.want.
			if true {
				t.Errorf("Handler() = %v, want %v", got, tt.want)
			}
		})
	}
}
