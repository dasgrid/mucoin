package keeper_test

import (
	"fmt"
	"testing"
	"time"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"

	"mucoin/x/mucoin/keeper"
	"mucoin/x/mucoin/types"
)

func TestRewardLimits(t *testing.T) {
	bank := &mockBankKeeper{}
	f := initFixtureWithBankKeeper(t, bank)
	ms := keeper.NewMsgServerImpl(f.keeper)
	qs := keeper.NewQueryServerImpl(f.keeper)
	issuer, wallet := testAddress(t, f, 1), testAddress(t, f, 2)

	params := types.NewParams(issuer)
	params.MaxRewardAmount = 100
	params.DailyRewardLimit = 250
	require.NoError(t, f.keeper.Params.Set(f.ctx, params))

	day1 := testBlockContext(f).WithBlockTime(time.Date(2026, 12, 27, 23, 59, 59, 0, time.UTC))
	n := 0
	issue := func(ctx sdk.Context, amount uint64) error {
		n++
		msg := validIssueRewardMsg(issuer, wallet)
		msg.Amount = amount
		msg.Reference = fmt.Sprintf("limit-%d", n)
		_, err := ms.IssueReward(ctx, msg)

		return err
	}

	require.ErrorIs(t, issue(day1, 101), types.ErrRewardTooLarge)
	require.ErrorIs(t, issue(day1, ^uint64(0)), types.ErrRewardTooLarge)
	require.Zero(t, bank.calls, "a rejected reward must not move funds")

	require.NoError(t, issue(day1, 100))
	require.NoError(t, issue(day1, 100))
	require.ErrorIs(t, issue(day1, 51), types.ErrDailyLimitExceeded)
	require.NoError(t, issue(day1, 50))
	require.ErrorIs(t, issue(day1, 1), types.ErrDailyLimitExceeded)
	require.Equal(t, 3, bank.calls)

	limits, err := qs.RewardLimits(day1, &types.QueryRewardLimitsRequest{})
	require.NoError(t, err)
	require.Equal(t, uint64(250), limits.IssuedToday)
	require.Zero(t, limits.RemainingToday)
	require.Equal(t, time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC).Unix(), limits.ResetsAt)

	// Governance lowers the limit below today's issuance: no underflow.
	params.DailyRewardLimit = 100
	require.NoError(t, f.keeper.Params.Set(day1, params))
	require.ErrorIs(t, issue(day1, 1), types.ErrDailyLimitExceeded)

	// The next UTC day starts from zero.
	day2 := day1.WithBlockTime(day1.BlockTime().Add(time.Second))
	require.NoError(t, issue(day2, 100))
	require.ErrorIs(t, issue(day2, 1), types.ErrDailyLimitExceeded)
}

func TestRewardLimitNotConsumedByFailedPayment(t *testing.T) {
	bank := &mockBankKeeper{err: fmt.Errorf("spendable balance 0umuc")}
	f := initFixtureWithBankKeeper(t, bank)
	ms := keeper.NewMsgServerImpl(f.keeper)
	issuer, wallet := testAddress(t, f, 1), testAddress(t, f, 2)
	require.NoError(t, f.keeper.Params.Set(f.ctx, types.NewParams(issuer)))

	ctx := testBlockContext(f)
	_, err := ms.IssueReward(ctx, validIssueRewardMsg(issuer, wallet))
	require.ErrorIs(t, err, types.ErrInsufficientFunds)

	limits, err := keeper.NewQueryServerImpl(f.keeper).RewardLimits(ctx, &types.QueryRewardLimitsRequest{})
	require.NoError(t, err)
	require.Zero(t, limits.IssuedToday)
}

func TestParamsRequireLimitsWhenIssuerIsSet(t *testing.T) {
	f := initFixture(t)
	issuer := testAddress(t, f, 1)

	require.NoError(t, types.NewParams(issuer).Validate())
	require.NoError(t, types.Params{}.Validate())
	require.Error(t, types.Params{RewardIssuer: issuer}.Validate())
	require.Error(t, types.Params{RewardIssuer: issuer, MaxRewardAmount: 10, DailyRewardLimit: 9}.Validate())
}

func TestMigrate1to2(t *testing.T) {
	f := initFixture(t)
	issuer := testAddress(t, f, 1)

	// State written by v0.10.0: only the issuer.
	require.NoError(t, f.keeper.Params.Set(f.ctx, types.Params{RewardIssuer: issuer}))
	require.NoError(t, keeper.NewMigrator(f.keeper).Migrate1to2(sdk.UnwrapSDKContext(f.ctx)))

	params, err := f.keeper.Params.Get(f.ctx)
	require.NoError(t, err)
	require.Equal(t, types.NewParams(issuer), params)
}

func TestRewardPeriodGenesisRoundTrip(t *testing.T) {
	f := initFixture(t)
	period := types.RewardPeriod{Day: 20814, Issued: 77}
	genesis := types.DefaultGenesis()
	genesis.RewardPeriod = period

	require.NoError(t, f.keeper.InitGenesis(f.ctx, *genesis))
	exported, err := f.keeper.ExportGenesis(f.ctx)
	require.NoError(t, err)
	require.Equal(t, period, exported.RewardPeriod)
}
