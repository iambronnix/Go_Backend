package delete_test

import(
	"backend/internal/table/delete"
	"database/sql"
	"testing"
)

func TestDelete(t *testing.T) {
	tests := []struct {
		name  string // description of this test case
		want  error
		want2 sql.Result
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got2 := delete.DATABASE()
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
