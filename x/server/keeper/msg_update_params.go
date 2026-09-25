package keeper

import (
	"context"
	"strings"

	errorsmod "cosmossdk.io/errors"

	"mucoin/x/server/types"
)

func (k msgServer) UpdateParams(
	ctx context.Context,
	req *types.MsgUpdateParams,
) (*types.MsgUpdateParamsResponse, error) {
	if req == nil {
		return nil, errorsmod.Wrap(
			types.ErrInvalidSigner,
			"empty message",
		)
	}

	// Only the root module authority (normally x/gov) can change Params,
	// including the operational AdminAuthority.
	if err := k.validateRootAuthority(req.Authority); err != nil {
		return nil, err
	}

	if err := req.Params.Validate(); err != nil {
		return nil, err
	}

	adminAuthority := strings.TrimSpace(req.Params.AdminAuthority)

	// Empty intentionally disables operational administration.
	if adminAuthority != "" {
		if _, err := k.addressCodec.StringToBytes(adminAuthority); err != nil {
			return nil, errorsmod.Wrap(
				types.ErrInvalidSigner,
				"invalid server administrative authority",
			)
		}

		req.Params.AdminAuthority = adminAuthority
	}

	if err := k.Params.Set(ctx, req.Params); err != nil {
		return nil, err
	}

	return &types.MsgUpdateParamsResponse{}, nil
}
