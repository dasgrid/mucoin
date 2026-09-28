package keeper

import (
	"errors"
	"testing"

	"mucoin/x/servertoken/types"
)

func TestBuildServerTokenDenom(t *testing.T) {
	tests := []struct {
		name      string
		serverID  uint64
		subdenom  string
		want      string
		wantError error
	}{
		{
			name:     "valid denom",
			serverID: 1,
			subdenom: "gold",
			want:     "server/1/gold",
		},
		{
			name:     "trim spaces",
			serverID: 25,
			subdenom: "  lemuria  ",
			want:     "server/25/lemuria",
		},
		{
			name:      "zero server id",
			serverID:  0,
			subdenom:  "gold",
			wantError: types.ErrInvalidSubdenom,
		},
		{
			name:      "empty subdenom",
			serverID:  1,
			subdenom:  "",
			wantError: types.ErrInvalidSubdenom,
		},
		{
			name:      "spaces only",
			serverID:  1,
			subdenom:  "   ",
			wantError: types.ErrInvalidSubdenom,
		},
		{
			name:      "slash in subdenom",
			serverID:  1,
			subdenom:  "foo/bar",
			wantError: types.ErrInvalidSubdenom,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := buildServerTokenDenom(
				tt.serverID,
				tt.subdenom,
			)

			if tt.wantError != nil {
				if err == nil {
					t.Fatalf(
						"expected error %v, got nil",
						tt.wantError,
					)
				}

				if !errors.Is(err, tt.wantError) {
					t.Fatalf(
						"expected error %v, got %v",
						tt.wantError,
						err,
					)
				}

				return
			}

			if err != nil {
				t.Fatalf(
					"unexpected error: %v",
					err,
				)
			}

			if got != tt.want {
				t.Fatalf(
					"expected %q, got %q",
					tt.want,
					got,
				)
			}
		})
	}
}

func TestValidateServerTokenDenomRejectsNativeDenom(
	t *testing.T,
) {
	err := validateServerTokenDenom(types.BaseDenom)

	if err == nil {
		t.Fatal("expected native denom to be rejected")
	}

	if !errors.Is(err, types.ErrNativeDenom) {
		t.Fatalf(
			"expected ErrNativeDenom, got %v",
			err,
		)
	}
}

func TestValidateServerTokenDenom(t *testing.T) {
	err := validateServerTokenDenom(
		"server/123/neptune",
	)

	if err != nil {
		t.Fatalf(
			"unexpected error: %v",
			err,
		)
	}
}
