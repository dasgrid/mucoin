package keeper

import (
	"context"
	"errors"
	"strings"

	"cosmossdk.io/collections"
	"github.com/cosmos/cosmos-sdk/types/query"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"mucoin/x/swap/types"
)

func (q queryServer) ProtocolFee(
	ctx context.Context,
	req *types.QueryProtocolFeeRequest,
) (*types.QueryProtocolFeeResponse, error) {
	if req == nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid request",
		)
	}

	denom := strings.TrimSpace(req.Denom)
	if denom == "" {
		return nil, status.Error(
			codes.InvalidArgument,
			"denom is required",
		)
	}

	amount, err := q.k.ProtocolFees.Get(
		ctx,
		denom,
	)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			amount = "0"
		} else {
			return nil, status.Error(
				codes.Internal,
				"failed to load protocol fee",
			)
		}
	}

	return &types.QueryProtocolFeeResponse{
		Fee: types.ProtocolFee{
			Denom:  denom,
			Amount: amount,
		},
	}, nil
}

func (q queryServer) ProtocolFees(
	ctx context.Context,
	req *types.QueryProtocolFeesRequest,
) (*types.QueryProtocolFeesResponse, error) {
	if req == nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid request",
		)
	}

	fees, pageRes, err := query.CollectionPaginate(
		ctx,
		q.k.ProtocolFees,
		req.Pagination,
		func(
			denom string,
			amount string,
		) (types.ProtocolFee, error) {
			return types.ProtocolFee{
				Denom:  denom,
				Amount: amount,
			}, nil
		},
	)
	if err != nil {
		return nil, status.Error(
			codes.Internal,
			err.Error(),
		)
	}

	return &types.QueryProtocolFeesResponse{
		Fees:       fees,
		Pagination: pageRes,
	}, nil
}
