package repositories

import (
	"errors"
	"testing"
)

func TestValidateDualUseGoodWMDTypeIDs(t *testing.T) {
	tests := []struct {
		name string
		ids  []int64
		want error
	}{
		{name: "empty list is valid"},
		{name: "unique positive IDs are valid", ids: []int64{3, 1, 2}},
		{
			name: "zero ID is invalid",
			ids:  []int64{0},
			want: ErrDualUseGoodWMDTypeIDsInvalid,
		},
		{
			name: "negative ID is invalid",
			ids:  []int64{-1},
			want: ErrDualUseGoodWMDTypeIDsInvalid,
		},
		{
			name: "duplicate IDs are invalid",
			ids:  []int64{2, 2},
			want: ErrDualUseGoodWMDTypeIDsInvalid,
		},
		{
			name: "more than 500 IDs are invalid",
			ids:  make([]int64, 501),
			want: ErrDualUseGoodWMDTypeIDsInvalid,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateDualUseGoodWMDTypeIDs(tt.ids)
			if !errors.Is(err, tt.want) {
				t.Fatalf("error = %v, want %v", err, tt.want)
			}
		})
	}
}
