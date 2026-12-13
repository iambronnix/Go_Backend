package update_test

import(
	"backend/internal/user/update"
	"database/sql"
	"testing"
)

func TestUser_UpdatetUser(t *testing.T) {
	tests := []struct {
		name  string // description of this test case
		want  error
		want2 sql.Result
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// TODO: construct the receiver type.
			var usr update.User
			got, got2 := usr.UpdatetUser()
			// TODO: update the condition below to compare got with tt.want.
			if true {
				t.Errorf("UpdatetUser() = %v, want %v", got, tt.want)
			}
			if true {
				t.Errorf("UpdatetUser() = %v, want %v", got2, tt.want2)
			}
		})
	}
}
