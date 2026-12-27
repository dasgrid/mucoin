package keeper

import (
	"context"
	"errors"
	"testing"

	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"mucoin/x/swap/types"
)

// ledgerBankKeeper moves real balances between one trader and the module.
type ledgerBankKeeper struct {
	trader sdk.Coins
	module sdk.Coins
}

func (l *ledgerBankKeeper) SpendableCoins(context.Context, sdk.AccAddress) sdk.Coins { return l.trader }

func (l *ledgerBankKeeper) GetBalance(_ context.Context, _ sdk.AccAddress, denom string) sdk.Coin {
	return sdk.NewCoin(denom, l.module.AmountOf(denom))
}

func (l *ledgerBankKeeper) SendCoinsFromAccountToModule(_ context.Context, _ sdk.AccAddress, _ string, amt sdk.Coins) error {
	left, negative := l.trader.SafeSub(amt...)
	if negative {
		return errors.New("insufficient trader funds")
	}
	l.trader, l.module = left, l.module.Add(amt...)

	return nil
}

func (l *ledgerBankKeeper) SendCoinsFromModuleToAccount(_ context.Context, _ string, _ sdk.AccAddress, amt sdk.Coins) error {
	left, negative := l.module.SafeSub(amt...)
	if negative {
		return errors.New("insufficient module funds")
	}
	l.module, l.trader = left, l.trader.Add(amt...)

	return nil
}

const (
	routeMuy  = "server/1/muy"
	routeNept = "server/2/nept"
)

func setupRoute(t *testing.T) (*createPoolFixture, *ledgerBankKeeper, string) {
	t.Helper()

	f := setupCreatePoolFixture(t)
	trader := swapTestAddress(t, f, 7)
	bank := &ledgerBankKeeper{
		trader: sdk.NewCoins(sdk.NewInt64Coin(routeMuy, 20_000_000)),
		module: sdk.NewCoins(
			sdk.NewInt64Coin(types.BaseDenom, 263_299_707),
			sdk.NewInt64Coin(routeMuy, 613_052_962),
			sdk.NewInt64Coin(routeNept, 200_000_000),
		),
	}
	f.keeper.bankKeeper = bank

	for _, pool := range []types.Pool{
		{Id: 1, ServerId: 1, TokenDenom: routeMuy, ReserveMuc: "163299707", ReserveToken: "613052962", TotalShares: "316227766"},
		{Id: 2, ServerId: 2, TokenDenom: routeNept, ReserveMuc: "100000000", ReserveToken: "200000000", TotalShares: "141421356"},
	} {
		require.NoError(t, f.keeper.Pool.Set(f.ctx, pool.Id, pool))
		require.NoError(t, f.keeper.PoolByDenom.Set(f.ctx, pool.TokenDenom, pool.Id))
	}

	return f, bank, trader
}

func TestSwapTokensMatchesQuoteAndKeepsFundsBacked(t *testing.T) {
	f, bank, trader := setupRoute(t)
	total := bank.trader.Add(bank.module...)

	quote, err := NewQueryServerImpl(f.keeper).QuoteTokens(f.ctx, &types.QueryQuoteTokensRequest{
		InputDenom: routeMuy, OutputDenom: routeNept, AmountIn: "10000000",
	})
	require.NoError(t, err)

	response, err := NewMsgServerImpl(f.keeper).SwapTokens(f.ctx, &types.MsgSwapTokens{
		Creator: trader, InputDenom: routeMuy, OutputDenom: routeNept,
		AmountIn: "10000000", MinAmountOut: quote.AmountOut,
	})
	require.NoError(t, err)
	require.Equal(t, quote.AmountOut, response.AmountOut)
	require.Equal(t, quote.MucAmount, response.MucAmount)
	require.Equal(t, quote.InputFee, response.InputFee)
	require.Equal(t, quote.MucFee, response.MucFee)

	// The trader ends without MUC and no coin was created or lost.
	require.True(t, bank.trader.AmountOf(types.BaseDenom).IsZero())
	require.Equal(t, "10000000", bank.trader.AmountOf(routeMuy).String())
	require.Equal(t, response.AmountOut, bank.trader.AmountOf(routeNept).String())
	require.Equal(t, total, bank.trader.Add(bank.module...))

	// The module balance equals the reserves plus the protocol fees.
	muy, err := f.keeper.Pool.Get(f.ctx, 1)
	require.NoError(t, err)
	nept, err := f.keeper.Pool.Get(f.ctx, 2)
	require.NoError(t, err)
	feeMuy, err := f.keeper.ProtocolFees.Get(f.ctx, routeMuy)
	require.NoError(t, err)
	feeMuc, err := f.keeper.ProtocolFees.Get(f.ctx, types.BaseDenom)
	require.NoError(t, err)
	sum := func(values ...string) string {
		out := sdkmath.ZeroInt()
		for _, value := range values {
			amount, ok := sdkmath.NewIntFromString(value)
			require.True(t, ok)
			out = out.Add(amount)
		}

		return out.String()
	}
	require.Equal(t, sum(muy.ReserveToken, feeMuy), bank.module.AmountOf(routeMuy).String())
	require.Equal(t, sum(muy.ReserveMuc, nept.ReserveMuc, feeMuc), bank.module.AmountOf(types.BaseDenom).String())
	require.Equal(t, nept.ReserveToken, bank.module.AmountOf(routeNept).String())
}

func TestSwapTokensRejections(t *testing.T) {
	f, _, trader := setupRoute(t)
	ms := NewMsgServerImpl(f.keeper)
	before1, err := f.keeper.Pool.Get(f.ctx, 1)
	require.NoError(t, err)

	for _, tc := range []struct {
		name, in, out, amount, min string
		want                       error
	}{
		{"same token", routeMuy, routeMuy, "1000", "1", types.ErrInvalidSwapDenom},
		{"muc input", types.BaseDenom, routeNept, "1000", "1", types.ErrInvalidSwapDenom},
		{"muc output", routeMuy, types.BaseDenom, "1000", "1", types.ErrInvalidSwapDenom},
		{"no pool", routeMuy, "server/9/none", "1000", "1", types.ErrPoolNotFound},
		{"no minimum", routeMuy, routeNept, "1000", "0", types.ErrInvalidAmount},
		{"negative amount", routeMuy, routeNept, "-1", "1", types.ErrInvalidAmount},
		{"insufficient funds", routeMuy, routeNept, "20000001", "1", types.ErrInsufficientFunds},
		{"too small", routeMuy, routeNept, "1", "1", types.ErrInsufficientLiquidity},
		{"slippage in the second pool", routeMuy, routeNept, "10000000", "6000000", types.ErrSlippage},
	} {
		_, err := ms.SwapTokens(f.ctx, &types.MsgSwapTokens{
			Creator: trader, InputDenom: tc.in, OutputDenom: tc.out,
			AmountIn: tc.amount, MinAmountOut: tc.min,
		})
		require.ErrorIs(t, err, tc.want, tc.name)

		// Even when the second swap fails, the first one is discarded.
		after, err := f.keeper.Pool.Get(f.ctx, 1)
		require.NoError(t, err)
		require.Equal(t, before1, after, tc.name)
	}

	qs := NewQueryServerImpl(f.keeper)
	_, err = qs.QuoteTokens(f.ctx, &types.QueryQuoteTokensRequest{InputDenom: routeMuy, OutputDenom: "server/9/none", AmountIn: "1"})
	require.Equal(t, codes.NotFound, status.Code(err))
	_, err = qs.QuoteTokens(f.ctx, &types.QueryQuoteTokensRequest{InputDenom: routeMuy, OutputDenom: routeMuy, AmountIn: "1"})
	require.Equal(t, codes.InvalidArgument, status.Code(err))
}
