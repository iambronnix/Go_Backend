package users_test

import(
	"backend/internal/users/retrieve"
	"testing"
)

func TestQueryUsers(t *testing.T) {
	tests := []struct {
		name  string // description of this test case
		want  error
		want2 []users.User
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got2 := users.QueryUsers()
			// TODO: update the condition below to compare got with tt.want.
			if true {
				t.Errorf("QueryUsers() = %v, want %v", got, tt.want)
			}
			if true {
				t.Errorf("QueryUsers() = %v, want %v", got2, tt.want2)
			}
		})
	}
}
