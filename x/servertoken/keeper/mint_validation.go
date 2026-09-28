package keeper

import (
	"bytes"
	"context"
	"errors"
	"strings"

	"cosmossdk.io/collections"
	errorsmod "cosmossdk.io/errors"
	sdkmath "cosmossdk.io/math"

	servertypes "mucoin/x/server/types"
	"mucoin/x/servertoken/types"
)

type validatedMintServerToken struct {
	Token              types.ServerToken
	Amount             sdkmath.Int
	Recipient          string
	MintedInPeriod     sdkmath.Int
	MintPeriodStart    int64
	UpdateMintTracking bool
}

func (k Keeper) validateMintServerTokenRequest(
	ctx context.Context,
	req *types.MsgMintServerToken,
) (validatedMintServerToken, error) {
	if req == nil {
		return validatedMintServerToken{}, errorsmod.Wrap(
			types.ErrInvalidSigner,
			"nil request",
		)
	}

	if req.ServerId == 0 {
		return validatedMintServerToken{}, errorsmod.Wrap(
			types.ErrTokenNotFound,
			"server id must be greater than zero",
		)
	}

	amount, ok := sdkmath.NewIntFromString(
		strings.TrimSpace(req.Amount),
	)
	if !ok || !amount.IsPositive() {
		return validatedMintServerToken{}, errorsmod.Wrap(
			types.ErrInvalidSupply,
			"amount must be a positive integer",
		)
	}

	token, err := k.ServerToken.Get(
		ctx,
		req.ServerId,
	)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return validatedMintServerToken{}, errorsmod.Wrapf(
				types.ErrTokenNotFound,
				"server token %d not found",
				req.ServerId,
			)
		}

		return validatedMintServerToken{}, err
	}

	if err := validateServerTokenDenom(
		token.Denom,
	); err != nil {
		return validatedMintServerToken{}, err
	}

	if !token.MintEnabled {
		return validatedMintServerToken{}, errorsmod.Wrap(
			types.ErrMintDisabled,
			"minting is disabled for this server token",
		)
	}

	server, err := k.serverKeeper.GetServer(
		ctx,
		req.ServerId,
	)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return validatedMintServerToken{}, errorsmod.Wrapf(
				types.ErrServerNotFound,
				"server %d not found",
				req.ServerId,
			)
		}

		return validatedMintServerToken{}, err
	}

	if server.Status != servertypes.ServerStatus_SERVER_STATUS_ACTIVE {
		return validatedMintServerToken{}, errorsmod.Wrapf(
			types.ErrServerNotActive,
			"server %d is not active",
			req.ServerId,
		)
	}

	creator := strings.TrimSpace(req.Creator)

	creatorBytes, err := k.addressCodec.StringToBytes(
		creator,
	)
	if err != nil {
		return validatedMintServerToken{}, errorsmod.Wrap(
			types.ErrInvalidSigner,
			"invalid creator address",
		)
	}

	adminBytes, err := k.addressCodec.StringToBytes(
		strings.TrimSpace(token.Admin),
	)
	if err != nil {
		return validatedMintServerToken{}, errorsmod.Wrap(
			types.ErrUnauthorized,
			"invalid token admin address",
		)
	}

	if !bytes.Equal(
		creatorBytes,
		adminBytes,
	) {
		return validatedMintServerToken{}, errorsmod.Wrap(
			types.ErrUnauthorized,
			"creator is not the token admin",
		)
	}

	ownerBytes, err := k.addressCodec.StringToBytes(
		strings.TrimSpace(server.Owner),
	)
	if err != nil {
		return validatedMintServerToken{}, errorsmod.Wrap(
			types.ErrUnauthorized,
			"invalid server owner address",
		)
	}

	if !bytes.Equal(
		creatorBytes,
		ownerBytes,
	) {
		return validatedMintServerToken{}, errorsmod.Wrap(
			types.ErrUnauthorized,
			"creator is not the server owner",
		)
	}

	recipient := strings.TrimSpace(req.Recipient)

	if _, err := k.addressCodec.StringToBytes(
		recipient,
	); err != nil {
		return validatedMintServerToken{}, errorsmod.Wrap(
			types.ErrInvalidRecipient,
			"invalid recipient address",
		)
	}

	maxSupply, ok := sdkmath.NewIntFromString(
		strings.TrimSpace(token.MaxSupply),
	)
	if !ok || !maxSupply.IsPositive() {
		return validatedMintServerToken{}, errorsmod.Wrap(
			types.ErrInvalidSupply,
			"stored max supply is invalid",
		)
	}

	currentSupply := k.bankKeeper.GetSupply(
		ctx,
		token.Denom,
	)

	newSupply := currentSupply.Amount.Add(amount)

	if newSupply.GT(maxSupply) {
		return validatedMintServerToken{}, errorsmod.Wrapf(
			types.ErrMaxSupplyExceeded,
			"mint would increase supply to %s above max supply %s",
			newSupply.String(),
			maxSupply.String(),
		)
	}

	updateMintTracking := false
	mintedInPeriod := sdkmath.ZeroInt()
	mintPeriodStart := int64(0)

	switch token.SupplyModel {
	case types.SupplyModel_SUPPLY_MODEL_CAPPED:
		// No periodic emission restriction.

	case types.SupplyModel_SUPPLY_MODEL_CONTROLLED:
		emission, err := validateControlledEmission(
			ctx,
			token,
			amount,
		)
		if err != nil {
			return validatedMintServerToken{}, err
		}

		updateMintTracking = true
		mintedInPeriod = emission.MintedInPeriod
		mintPeriodStart = emission.PeriodStart

	case types.SupplyModel_SUPPLY_MODEL_FIXED:
		return validatedMintServerToken{}, errorsmod.Wrap(
			types.ErrMintDisabled,
			"fixed supply tokens cannot mint",
		)

	default:
		return validatedMintServerToken{}, errorsmod.Wrap(
			types.ErrInvalidSupplyModel,
			"stored supply model is invalid",
		)
	}

	return validatedMintServerToken{
		Token:              token,
		Amount:             amount,
		Recipient:          recipient,
		MintedInPeriod:     mintedInPeriod,
		MintPeriodStart:    mintPeriodStart,
		UpdateMintTracking: updateMintTracking,
	}, nil
}
