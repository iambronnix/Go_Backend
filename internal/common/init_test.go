package common_test

import(
	"backend/internal/common"
	"database/sql"
	"testing"
)

func TestConfig(t *testing.T) {
	tests := []struct {
		name    string // description of this test case
		want    *sql.DB
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := common.Config()
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("Config() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("Config() succeeded unexpectedly")
			}
			// TODO: update the condition below to compare got with tt.want.
			if true {
				t.Errorf("Config() = %v, want %v", got, tt.want)
			}
		})
	}
}
