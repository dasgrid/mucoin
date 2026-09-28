package types

import "testing"

func TestDefaultParams(t *testing.T) {
	params := DefaultParams()

	if params.MaxDecimals != DefaultMaxDecimals {
		t.Fatalf(
			"expected max decimals %d, got %d",
			DefaultMaxDecimals,
			params.MaxDecimals,
		)
	}

	if params.TokenCreationFee != DefaultTokenCreationFee {
		t.Fatalf(
			"expected token creation fee %q, got %q",
			DefaultTokenCreationFee,
			params.TokenCreationFee,
		)
	}

	if err := params.Validate(); err != nil {
		t.Fatalf(
			"default params should be valid: %v",
			err,
		)
	}
}

func TestParamsValidateTokenCreationFee(
	t *testing.T,
) {
	tests := []struct {
		name    string
		fee     string
		wantErr bool
	}{
		{
			name:    "default",
			fee:     "1000000000",
			wantErr: false,
		},
		{
			name:    "zero",
			fee:     "0",
			wantErr: false,
		},
		{
			name:    "trimmed",
			fee:     " 2500000000 ",
			wantErr: false,
		},
		{
			name:    "negative",
			fee:     "-1",
			wantErr: true,
		},
		{
			name:    "empty",
			fee:     "",
			wantErr: true,
		},
		{
			name:    "invalid",
			fee:     "abc",
			wantErr: true,
		},
		{
			name:    "decimal",
			fee:     "1.5",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params := NewParams(
				DefaultMaxDecimals,
				tt.fee,
			)

			err := params.Validate()

			if tt.wantErr && err == nil {
				t.Fatal("expected validation error")
			}

			if !tt.wantErr && err != nil {
				t.Fatalf(
					"unexpected validation error: %v",
					err,
				)
			}
		})
	}
}

func TestParamsValidateMaxDecimals(
	t *testing.T,
) {
	params := NewParams(
		19,
		DefaultTokenCreationFee,
	)

	if err := params.Validate(); err == nil {
		t.Fatal(
			"expected max decimals validation error",
		)
	}
}
