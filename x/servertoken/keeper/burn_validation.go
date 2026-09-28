package keeper

import (
	"bytes"
	"context"
	"errors"
	"strings"

	"cosmossdk.io/collections"
	errorsmod "cosmossdk.io/errors"
	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"

	servertypes "mucoin/x/server/types"
	"mucoin/x/servertoken/types"
)

type validatedBurnServerToken struct {
	Token   types.ServerToken
	Amount  sdkmath.Int
	Creator sdk.AccAddress
}

func (k Keeper) validateBurnServerTokenRequest(
	ctx context.Context,
	req *types.MsgBurnServerToken,
) (validatedBurnServerToken, error) {
	if req == nil {
		return validatedBurnServerToken{}, errorsmod.Wrap(
			types.ErrInvalidSigner,
			"nil request",
		)
	}

	if req.ServerId == 0 {
		return validatedBurnServerToken{}, errorsmod.Wrap(
			types.ErrTokenNotFound,
			"server id must be greater than zero",
		)
	}

	amount, ok := sdkmath.NewIntFromString(
		strings.TrimSpace(req.Amount),
	)
	if !ok || !amount.IsPositive() {
		return validatedBurnServerToken{}, errorsmod.Wrap(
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
			return validatedBurnServerToken{}, errorsmod.Wrapf(
				types.ErrTokenNotFound,
				"server token %d not found",
				req.ServerId,
			)
		}

		return validatedBurnServerToken{}, err
	}

	if err := validateServerTokenDenom(
		token.Denom,
	); err != nil {
		return validatedBurnServerToken{}, err
	}

	if !token.BurnEnabled {
		return validatedBurnServerToken{}, errorsmod.Wrap(
			types.ErrBurnDisabled,
			"burning is disabled for this server token",
		)
	}

	server, err := k.serverKeeper.GetServer(
		ctx,
		req.ServerId,
	)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return validatedBurnServerToken{}, errorsmod.Wrapf(
				types.ErrServerNotFound,
				"server %d not found",
				req.ServerId,
			)
		}

		return validatedBurnServerToken{}, err
	}

	if server.Status != servertypes.ServerStatus_SERVER_STATUS_ACTIVE {
		return validatedBurnServerToken{}, errorsmod.Wrapf(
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
		return validatedBurnServerToken{}, errorsmod.Wrap(
			types.ErrInvalidSigner,
			"invalid creator address",
		)
	}

	adminBytes, err := k.addressCodec.StringToBytes(
		strings.TrimSpace(token.Admin),
	)
	if err != nil {
		return validatedBurnServerToken{}, errorsmod.Wrap(
			types.ErrUnauthorized,
			"invalid token admin address",
		)
	}

	if !bytes.Equal(
		creatorBytes,
		adminBytes,
	) {
		return validatedBurnServerToken{}, errorsmod.Wrap(
			types.ErrUnauthorized,
			"creator is not the token admin",
		)
	}

	ownerBytes, err := k.addressCodec.StringToBytes(
		strings.TrimSpace(server.Owner),
	)
	if err != nil {
		return validatedBurnServerToken{}, errorsmod.Wrap(
			types.ErrUnauthorized,
			"invalid server owner address",
		)
	}

	if !bytes.Equal(
		creatorBytes,
		ownerBytes,
	) {
		return validatedBurnServerToken{}, errorsmod.Wrap(
			types.ErrUnauthorized,
			"creator is not the server owner",
		)
	}

	creatorAddr := sdk.AccAddress(creatorBytes)

	spendable := k.bankKeeper.SpendableCoins(
		ctx,
		creatorAddr,
	)

	balance := spendable.AmountOf(
		token.Denom,
	)

	if balance.LT(amount) {
		return validatedBurnServerToken{}, errorsmod.Wrapf(
			types.ErrInvalidSupply,
			"insufficient spendable balance: have %s, need %s",
			balance.String(),
			amount.String(),
		)
	}

	return validatedBurnServerToken{
		Token:   token,
		Amount:  amount,
		Creator: creatorAddr,
	}, nil
}
