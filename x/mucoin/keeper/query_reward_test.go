package keeper_test

import (
	"context"
	"strconv"
	"testing"

	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"github.com/cosmos/cosmos-sdk/types/query"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"mucoin/x/mucoin/keeper"
	"mucoin/x/mucoin/types"
)

func createNReward(keeper keeper.Keeper, ctx context.Context, n int) []types.Reward {
	items := make([]types.Reward, n)
	for i := range items {
		iu := uint64(i)
		items[i].Id = iu
		items[i].Wallet = strconv.Itoa(i)
		items[i].Character = strconv.Itoa(i)
		items[i].Amount = uint64(i)
		items[i].Reason = strconv.Itoa(i)
		items[i].Reference = strconv.Itoa(i)
		items[i].CreatedHeight = uint64(i)
		items[i].CreatedAt = int64(i)
		items[i].Issuer = strconv.Itoa(i)
		_ = keeper.Reward.Set(ctx, iu, items[i])
		_ = keeper.RewardSeq.Set(ctx, iu)
	}
	return items
}

func TestRewardQuerySingle(t *testing.T) {
	f := initFixture(t)
	qs := keeper.NewQueryServerImpl(f.keeper)
	msgs := createNReward(f.keeper, f.ctx, 2)
	tests := []struct {
		desc     string
		request  *types.QueryGetRewardRequest
		response *types.QueryGetRewardResponse
		err      error
	}{
		{
			desc:     "First",
			request:  &types.QueryGetRewardRequest{Id: msgs[0].Id},
			response: &types.QueryGetRewardResponse{Reward: msgs[0]},
		},
		{
			desc:     "Second",
			request:  &types.QueryGetRewardRequest{Id: msgs[1].Id},
			response: &types.QueryGetRewardResponse{Reward: msgs[1]},
		},
		{
			desc:    "KeyNotFound",
			request: &types.QueryGetRewardRequest{Id: uint64(len(msgs))},
			err:     sdkerrors.ErrKeyNotFound,
		},
		{
			desc: "InvalidRequest",
			err:  status.Error(codes.InvalidArgument, "invalid request"),
		},
	}
	for _, tc := range tests {
		t.Run(tc.desc, func(t *testing.T) {
			response, err := qs.GetReward(f.ctx, tc.request)
			if tc.err != nil {
				require.ErrorIs(t, err, tc.err)
			} else {
				require.NoError(t, err)
				require.EqualExportedValues(t, tc.response, response)
			}
		})
	}
}

func TestRewardQueryPaginated(t *testing.T) {
	f := initFixture(t)
	qs := keeper.NewQueryServerImpl(f.keeper)
	msgs := createNReward(f.keeper, f.ctx, 5)

	request := func(next []byte, offset, limit uint64, total bool) *types.QueryAllRewardRequest {
		return &types.QueryAllRewardRequest{
			Pagination: &query.PageRequest{
				Key:        next,
				Offset:     offset,
				Limit:      limit,
				CountTotal: total,
			},
		}
	}
	t.Run("ByOffset", func(t *testing.T) {
		step := 2
		for i := 0; i < len(msgs); i += step {
			resp, err := qs.ListReward(f.ctx, request(nil, uint64(i), uint64(step), false))
			require.NoError(t, err)
			require.LessOrEqual(t, len(resp.Reward), step)
			require.Subset(t, msgs, resp.Reward)
		}
	})
	t.Run("ByKey", func(t *testing.T) {
		step := 2
		var next []byte
		for i := 0; i < len(msgs); i += step {
			resp, err := qs.ListReward(f.ctx, request(next, 0, uint64(step), false))
			require.NoError(t, err)
			require.LessOrEqual(t, len(resp.Reward), step)
			require.Subset(t, msgs, resp.Reward)
			next = resp.Pagination.NextKey
		}
	})
	t.Run("Total", func(t *testing.T) {
		resp, err := qs.ListReward(f.ctx, request(nil, 0, 0, true))
		require.NoError(t, err)
		require.Equal(t, len(msgs), int(resp.Pagination.Total))
		require.EqualExportedValues(t, msgs, resp.Reward)
	})
	t.Run("InvalidRequest", func(t *testing.T) {
		_, err := qs.ListReward(f.ctx, nil)
		require.ErrorIs(t, err, status.Error(codes.InvalidArgument, "invalid request"))
	})
}

func TestRewardQueryByReference(t *testing.T) {
	f := initFixture(t)
	qs := keeper.NewQueryServerImpl(f.keeper)

	reward := types.Reward{
		Id:        7,
		Wallet:    "wallet",
		Character: "ElfTest",
		Amount:    1000000,
		Reason:    "test",
		Reference: "reference-0007",
		Issuer:    "issuer",
	}

	require.NoError(t, f.keeper.Reward.Set(f.ctx, reward.Id, reward))
	require.NoError(
		t,
		f.keeper.RewardReference.Set(
			f.ctx,
			reward.Reference,
			reward.Id,
		),
	)

	tests := []struct {
		name     string
		request  *types.QueryGetRewardByReferenceRequest
		expected *types.QueryGetRewardByReferenceResponse
		err      error
	}{
		{
			name: "found",
			request: &types.QueryGetRewardByReferenceRequest{
				Reference: reward.Reference,
			},
			expected: &types.QueryGetRewardByReferenceResponse{
				Reward: reward,
			},
		},
		{
			name: "trim spaces",
			request: &types.QueryGetRewardByReferenceRequest{
				Reference: "  reference-0007  ",
			},
			expected: &types.QueryGetRewardByReferenceResponse{
				Reward: reward,
			},
		},
		{
			name: "not found",
			request: &types.QueryGetRewardByReferenceRequest{
				Reference: "missing-reference",
			},
			err: sdkerrors.ErrKeyNotFound,
		},
		{
			name:    "nil request",
			request: nil,
			err:     status.Error(codes.InvalidArgument, "invalid request"),
		},
		{
			name: "empty reference",
			request: &types.QueryGetRewardByReferenceRequest{
				Reference: "   ",
			},
			err: status.Error(codes.InvalidArgument, "reference is required"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			response, err := qs.GetRewardByReference(f.ctx, tc.request)

			if tc.err != nil {
				require.ErrorIs(t, err, tc.err)
				return
			}

			require.NoError(t, err)
			require.EqualExportedValues(t, tc.expected, response)
		})
	}
}
