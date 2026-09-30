package keeper

import (
	"context"

	"mucoin/x/swap/types"
)

func (q queryServer) ValidateState(
	ctx context.Context,
	_ *types.QueryValidateStateRequest,
) (*types.QueryValidateStateResponse, error) {
	if err := q.k.ValidateStateInvariants(ctx); err != nil {
		return &types.QueryValidateStateResponse{
			Valid:   false,
			Message: err.Error(),
		}, nil
	}

	return &types.QueryValidateStateResponse{
		Valid:   true,
		Message: "swap state invariants passed",
	}, nil
}
