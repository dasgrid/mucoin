package keeper

import (
	"context"

	errorsmod "cosmossdk.io/errors"

	"mucoin/x/swap/types"
)

func (k msgServer) UpdateParams(
	ctx context.Context,
	req *types.MsgUpdateParams,
) (*types.MsgUpdateParamsResponse, error) {
	if req == nil {
		return nil, errorsmod.Wrap(
			types.ErrInvalidRequest,
			"request cannot be nil",
		)
	}

	authority, err := k.addressCodec.StringToBytes(
		req.Authority,
	)
	if err != nil {
		return nil, errorsmod.Wrapf(
			types.ErrUnauthorized,
			"invalid authority: %s",
			err,
		)
	}

	if string(authority) != string(k.authority) {
		return nil, errorsmod.Wrap(
			types.ErrUnauthorized,
			"invalid authority",
		)
	}

	if err := req.Params.Validate(); err != nil {
		return nil, err
	}

	if err := k.Params.Set(
		ctx,
		req.Params,
	); err != nil {
		return nil, err
	}

	return &types.MsgUpdateParamsResponse{}, nil
}
