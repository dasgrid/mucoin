package keeper

import (
	"context"

	"cosmossdk.io/collections"
	sdk "github.com/cosmos/cosmos-sdk/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"

	"mucoin/x/servertoken/types"
)

func (k msgServer) CreateServerToken(
	ctx context.Context,
	req *types.MsgCreateServerToken,
) (*types.MsgCreateServerTokenResponse, error) {
	params, err := k.Params.Get(ctx)
	if err != nil {
		return nil, err
	}

	validated, err := validateCreateServerTokenRequest(
		req,
		params,
	)
	if err != nil {
		return nil, err
	}

	server, err := k.validateServerForTokenCreation(
		ctx,
		req,
	)
	if err != nil {
		return nil, err
	}

	if err := k.chargeServerTokenCreationFee(
		ctx,
		server.Owner,
		params.TokenCreationFee,
	); err != nil {
		return nil, err
	}

	token := types.ServerToken{
		ServerId:          req.ServerId,
		Denom:             validated.Denom,
		Name:              validated.Name,
		Symbol:            validated.Symbol,
		Subdenom:          validated.Subdenom,
		Decimals:          req.Decimals,
		Admin:             server.Owner,
		MaxSupply:         validated.MaxSupply.String(),
		MintEnabled:       validated.MintEnabled,
		BurnEnabled:       true,
		CreatedHeight:     0,
		SupplyModel:       validated.SupplyModel,
		InitialSupply:     validated.InitialSupply.String(),
		MintLimit:         validated.MintLimit.String(),
		MintPeriodSeconds: validated.MintPeriodSeconds,
		MintedInPeriod:    "0",
		MintPeriodStart:   0,
	}

	sdkCtx := sdk.UnwrapSDKContext(ctx)

	token.CreatedHeight = uint64(
		sdkCtx.BlockHeight(),
	)

	if validated.SupplyModel ==
		types.SupplyModel_SUPPLY_MODEL_CONTROLLED {
		token.MintPeriodStart = sdkCtx.BlockTime().Unix()
	}

	if err := k.ServerToken.Set(
		ctx,
		req.ServerId,
		token,
	); err != nil {
		return nil, err
	}

	if err := k.TokenByDenom.Set(
		ctx,
		token.Denom,
		token.ServerId,
	); err != nil {
		return nil, err
	}

	if err := k.TokenByAdmin.Set(
		ctx,
		collections.Join(token.Admin, token.ServerId),
	); err != nil {
		return nil, err
	}

	k.bankKeeper.SetDenomMetaData(
		ctx,
		banktypes.Metadata{
			Description: validated.Name,
			Base:        validated.Denom,
			Display:     validated.Subdenom,
			Name:        validated.Name,
			Symbol:      validated.Symbol,
			DenomUnits: []*banktypes.DenomUnit{
				{
					Denom:    validated.Denom,
					Exponent: 0,
				},
				{
					Denom:    validated.Subdenom,
					Exponent: req.Decimals,
				},
			},
		},
	)

	if validated.InitialSupply.IsPositive() {
		if err := k.mintServerTokenToAccount(
			ctx,
			req.ServerId,
			validated.InitialSupply,
			server.Owner,
		); err != nil {
			return nil, err
		}
	}

	return &types.MsgCreateServerTokenResponse{
		Denom: validated.Denom,
	}, nil
}
