package keeper_test

import (
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"mucoin/x/mucoin/keeper"
	"mucoin/x/mucoin/types"
)

func TestRewardPoolQuery(t *testing.T) {
	tests := []struct {
		name       string
		spendable  sdk.Coins
		expected   sdk.Coin
		nilRequest bool
		err        error
	}{
		{
			name: "returns available umuc balance",
			spendable: sdk.NewCoins(
				sdk.NewInt64Coin("umuc", 99000000),
			),
			expected: sdk.NewInt64Coin("umuc", 99000000),
		},
		{
			name: "ignores other denoms",
			spendable: sdk.NewCoins(
				sdk.NewInt64Coin("uatom", 5000000),
				sdk.NewInt64Coin("umuc", 25000000),
			),
			expected: sdk.NewInt64Coin("umuc", 25000000),
		},
		{
			name:      "returns zero when pool is empty",
			spendable: nil,
			expected:  sdk.NewInt64Coin("umuc", 0),
		},
		{
			name:       "rejects nil request",
			nilRequest: true,
			err: status.Error(
				codes.InvalidArgument,
				"invalid request",
			),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			bankKeeper := &mockBankKeeper{
				spendable: tc.spendable,
			}

			f := initFixtureWithBankKeeper(t, bankKeeper)
			qs := keeper.NewQueryServerImpl(f.keeper)

			request := &types.QueryRewardPoolRequest{}
			if tc.nilRequest {
				request = nil
			}

			response, err := qs.RewardPool(f.ctx, request)

			if tc.err != nil {
				require.ErrorIs(t, err, tc.err)
				require.Nil(t, response)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, response)

			expectedAddress, err := f.addressCodec.BytesToString(
				authtypes.NewModuleAddress(types.ModuleName),
			)
			require.NoError(t, err)

			require.Equal(t, expectedAddress, response.Address)
			require.Equal(t, tc.expected, response.Balance)
		})
	}
}
