package create_test

import(
	"backend/internal/table/create"
	"database/sql"
	"testing"
)

func TestNewTable(t *testing.T) {
	tests := []struct {
		name  string // description of this test case
		want  error
		want2 sql.Result
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got2 := create.NewTable()
			// TODO: update the condition below to compare got with tt.want.
			if true {
				t.Errorf("NewTable() = %v, want %v", got, tt.want)
			}
			if true {
				t.Errorf("NewTable() = %v, want %v", got2, tt.want2)
			}
		})
	}
}
