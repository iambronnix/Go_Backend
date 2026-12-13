package common_test

import(
	"backend/internal/common"
	"testing"
)

func TestHashFunction(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		plainName     string
		plainPassword string
		want          string
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := common.HashFunction(tt.plainName, tt.plainPassword)
			// TODO: update the condition below to compare got with tt.want.
			if true {
				t.Errorf("HashFunction() = %v, want %v", got, tt.want)
			}
		})
	}
}
