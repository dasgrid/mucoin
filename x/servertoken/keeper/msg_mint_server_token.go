package keeper

import (
	"context"

	"mucoin/x/servertoken/types"
)

func (k msgServer) MintServerToken(
	ctx context.Context,
	req *types.MsgMintServerToken,
) (*types.MsgMintServerTokenResponse, error) {
	validated, err := k.validateMintServerTokenRequest(
		ctx,
		req,
	)
	if err != nil {
		return nil, err
	}

	if err := k.mintServerTokenToAccount(
		ctx,
		req.ServerId,
		validated.Amount,
		validated.Recipient,
	); err != nil {
		return nil, err
	}

	return &types.MsgMintServerTokenResponse{}, nil
}
