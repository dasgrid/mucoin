package keeper

import (
	"bytes"
	"context"
	"strings"

	errorsmod "cosmossdk.io/errors"

	"mucoin/x/servertoken/types"
)

func (k msgServer) UpdateParams(
	ctx context.Context,
	req *types.MsgUpdateParams,
) (*types.MsgUpdateParamsResponse, error) {
	if req == nil {
		return nil, errorsmod.Wrap(
			types.ErrInvalidSigner,
			"nil request",
		)
	}

	authority := strings.TrimSpace(req.Authority)

	authorityBytes, err := k.addressCodec.StringToBytes(
		authority,
	)
	if err != nil {
		return nil, types.ErrInvalidSigner
	}

	if !bytes.Equal(
		authorityBytes,
		k.authority,
	) {
		return nil, types.ErrUnauthorized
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
