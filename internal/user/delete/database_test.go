package delete_test

import(
	"backend/internal/user/delete"
	"database/sql"
	"testing"
)

func TestUser_Delete(t *testing.T) {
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
			var usr delete.User
			got, got2 := usr.DATABASE()
			// TODO: update the condition below to compare got with tt.want.
			if true {
				t.Errorf("Delete() = %v, want %v", got, tt.want)
			}
			if true {
				t.Errorf("Delete() = %v, want %v", got2, tt.want2)
			}
		})
	}
}
