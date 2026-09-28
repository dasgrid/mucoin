package keeper

import (
	"context"

	"mucoin/x/servertoken/types"
)

func (k msgServer) BurnServerToken(
	ctx context.Context,
	req *types.MsgBurnServerToken,
) (*types.MsgBurnServerTokenResponse, error) {
	validated, err := k.validateBurnServerTokenRequest(
		ctx,
		req,
	)
	if err != nil {
		return nil, err
	}

	if err := k.burnServerTokenFromAccount(
		ctx,
		req.ServerId,
		validated.Amount,
		validated.Creator,
	); err != nil {
		return nil, err
	}

	return &types.MsgBurnServerTokenResponse{}, nil
}
