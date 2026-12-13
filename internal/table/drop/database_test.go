package drop_test

import(
	"backend/internal/table/drop"
	"database/sql"
	"testing"
)

func TestDropTable(t *testing.T) {
	tests := []struct {
		name  string // description of this test case
		want  error
		want2 sql.Result
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got2 := drop.DropTable()
			// TODO: update the condition below to compare got with tt.want.
			if true {
				t.Errorf("DropTable() = %v, want %v", got, tt.want)
			}
			if true {
				t.Errorf("DropTable() = %v, want %v", got2, tt.want2)
			}
		})
	}
}
