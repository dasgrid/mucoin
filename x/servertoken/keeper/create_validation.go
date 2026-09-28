package keeper

import (
	"strings"

	errorsmod "cosmossdk.io/errors"
	sdkmath "cosmossdk.io/math"

	"mucoin/x/servertoken/types"
)

type validatedCreateServerToken struct {
	Name          string
	Symbol        string
	Subdenom      string
	Denom         string
	MaxSupply     sdkmath.Int
	InitialSupply sdkmath.Int
}

func validateCreateServerTokenRequest(
	req *types.MsgCreateServerToken,
	params types.Params,
) (validatedCreateServerToken, error) {
	if req == nil {
		return validatedCreateServerToken{}, errorsmod.Wrap(
			types.ErrInvalidSigner,
			"nil request",
		)
	}

	if req.ServerId == 0 {
		return validatedCreateServerToken{}, errorsmod.Wrap(
			types.ErrServerNotFound,
			"server id must be greater than zero",
		)
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		return validatedCreateServerToken{}, errorsmod.Wrap(
			types.ErrInvalidName,
			"name cannot be empty",
		)
	}

	symbol := strings.TrimSpace(req.Symbol)
	if symbol == "" {
		return validatedCreateServerToken{}, errorsmod.Wrap(
			types.ErrInvalidSymbol,
			"symbol cannot be empty",
		)
	}

	subdenom := strings.TrimSpace(req.Subdenom)

	denom, err := buildServerTokenDenom(
		req.ServerId,
		subdenom,
	)
	if err != nil {
		return validatedCreateServerToken{}, err
	}

	if req.Decimals > params.MaxDecimals {
		return validatedCreateServerToken{}, errorsmod.Wrapf(
			types.ErrInvalidDecimals,
			"decimals %d exceeds maximum %d",
			req.Decimals,
			params.MaxDecimals,
		)
	}

	maxSupply, ok := sdkmath.NewIntFromString(
		strings.TrimSpace(req.MaxSupply),
	)
	if !ok || !maxSupply.IsPositive() {
		return validatedCreateServerToken{}, errorsmod.Wrap(
			types.ErrInvalidSupply,
			"max supply must be a positive integer",
		)
	}

	initialSupply, ok := sdkmath.NewIntFromString(
		strings.TrimSpace(req.InitialSupply),
	)
	if !ok || initialSupply.IsNegative() {
		return validatedCreateServerToken{}, errorsmod.Wrap(
			types.ErrInvalidSupply,
			"initial supply must be a non-negative integer",
		)
	}

	if initialSupply.GT(maxSupply) {
		return validatedCreateServerToken{}, errorsmod.Wrapf(
			types.ErrMaxSupplyExceeded,
			"initial supply %s exceeds max supply %s",
			initialSupply.String(),
			maxSupply.String(),
		)
	}

	return validatedCreateServerToken{
		Name:          name,
		Symbol:        symbol,
		Subdenom:      subdenom,
		Denom:         denom,
		MaxSupply:     maxSupply,
		InitialSupply: initialSupply,
	}, nil
}
