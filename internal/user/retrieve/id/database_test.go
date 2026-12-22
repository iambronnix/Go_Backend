package id_test

import(
	"backend/internal/user/retrieve/id"
	"testing"
)

func TestUser_QueryUser(t *testing.T) {
	tests := []struct {
		name  string // description of this test case
		want  error
		want2 id.Details
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// TODO: construct the receiver type.
			var usr id.User
			got, got2 := usr.DATABASE()
			// TODO: update the condition below to compare got with tt.want.
			if true {
				t.Errorf("QueryUser() = %v, want %v", got, tt.want)
			}
			if true {
				t.Errorf("QueryUser() = %v, want %v", got2, tt.want2)
			}
		})
	}
}
