package keeper

import (
	"context"
	"strings"

	errorsmod "cosmossdk.io/errors"
	sdkmath "cosmossdk.io/math"

	servertypes "mucoin/x/server/types"
	"mucoin/x/swap/types"
)

type validatedCreatePool struct {
	Creator       []byte
	ServerID      uint64
	TokenDenom    string
	MucAmount     sdkmath.Int
	TokenAmount   sdkmath.Int
	TotalShares   sdkmath.Int
	CreatorShares sdkmath.Int
}

func (k Keeper) validateCreatePoolRequest(
	ctx context.Context,
	req *types.MsgCreatePool,
) (validatedCreatePool, error) {
	if req == nil {
		return validatedCreatePool{}, errorsmod.Wrap(
			types.ErrInvalidRequest,
			"request cannot be nil",
		)
	}

	creatorString := strings.TrimSpace(
		req.Creator,
	)

	if creatorString == "" {
		return validatedCreatePool{}, errorsmod.Wrap(
			types.ErrInvalidRequest,
			"creator cannot be empty",
		)
	}

	creator, err := k.addressCodec.StringToBytes(
		creatorString,
	)
	if err != nil {
		return validatedCreatePool{}, errorsmod.Wrapf(
			types.ErrInvalidRequest,
			"invalid creator address: %s",
			err,
		)
	}

	if req.ServerId == 0 {
		return validatedCreatePool{}, errorsmod.Wrap(
			types.ErrInvalidRequest,
			"server id must be greater than zero",
		)
	}

	mucAmount, ok := sdkmath.NewIntFromString(
		strings.TrimSpace(req.MucAmount),
	)
	if !ok || !mucAmount.IsPositive() {
		return validatedCreatePool{}, errorsmod.Wrapf(
			types.ErrInvalidAmount,
			"invalid MUC amount: %q",
			req.MucAmount,
		)
	}

	tokenAmount, ok := sdkmath.NewIntFromString(
		strings.TrimSpace(req.TokenAmount),
	)
	if !ok || !tokenAmount.IsPositive() {
		return validatedCreatePool{}, errorsmod.Wrapf(
			types.ErrInvalidAmount,
			"invalid token amount: %q",
			req.TokenAmount,
		)
	}

	server, err := k.serverKeeper.GetServer(
		ctx,
		req.ServerId,
	)
	if err != nil {
		return validatedCreatePool{}, err
	}

	if server.Status != servertypes.ServerStatus_SERVER_STATUS_ACTIVE {
		return validatedCreatePool{}, errorsmod.Wrapf(
			types.ErrServerNotActive,
			"server %d status is %s",
			req.ServerId,
			server.Status.String(),
		)
	}

	token, err := k.serverTokenKeeper.GetServerToken(
		ctx,
		req.ServerId,
	)
	if err != nil {
		return validatedCreatePool{}, err
	}

	if token.ServerId != req.ServerId {
		return validatedCreatePool{}, errorsmod.Wrapf(
			types.ErrInvalidToken,
			"token server id %d does not match requested server id %d",
			token.ServerId,
			req.ServerId,
		)
	}

	tokenDenom := strings.TrimSpace(
		token.Denom,
	)

	if tokenDenom == "" {
		return validatedCreatePool{}, errorsmod.Wrap(
			types.ErrInvalidToken,
			"server token denom is empty",
		)
	}

	if tokenDenom == types.BaseDenom {
		return validatedCreatePool{}, errorsmod.Wrap(
			types.ErrInvalidToken,
			"server token cannot use native MUC denom",
		)
	}

	if strings.TrimSpace(token.Admin) != creatorString {
		return validatedCreatePool{}, errorsmod.Wrapf(
			types.ErrUnauthorized,
			"creator %s is not token admin",
			creatorString,
		)
	}

	hasPool, err := k.PoolByServer.Has(
		ctx,
		req.ServerId,
	)
	if err != nil {
		return validatedCreatePool{}, err
	}

	if hasPool {
		return validatedCreatePool{}, errorsmod.Wrapf(
			types.ErrPoolAlreadyExists,
			"server %d already has a pool",
			req.ServerId,
		)
	}

	hasPool, err = k.PoolByDenom.Has(
		ctx,
		tokenDenom,
	)
	if err != nil {
		return validatedCreatePool{}, err
	}

	if hasPool {
		return validatedCreatePool{}, errorsmod.Wrapf(
			types.ErrPoolAlreadyExists,
			"token %s already has a pool",
			tokenDenom,
		)
	}

	totalShares, creatorShares, err :=
		calculateInitialShares(
			mucAmount,
			tokenAmount,
		)
	if err != nil {
		return validatedCreatePool{}, errorsmod.Wrap(
			types.ErrInvalidLiquidity,
			err.Error(),
		)
	}

	spendable := k.bankKeeper.SpendableCoins(
		ctx,
		creator,
	)

	if spendable.AmountOf(types.BaseDenom).LT(
		mucAmount,
	) {
		return validatedCreatePool{}, errorsmod.Wrapf(
			types.ErrInsufficientFunds,
			"insufficient %s balance",
			types.BaseDenom,
		)
	}

	if spendable.AmountOf(tokenDenom).LT(
		tokenAmount,
	) {
		return validatedCreatePool{}, errorsmod.Wrapf(
			types.ErrInsufficientFunds,
			"insufficient %s balance",
			tokenDenom,
		)
	}

	return validatedCreatePool{
		Creator:       creator,
		ServerID:      req.ServerId,
		TokenDenom:    tokenDenom,
		MucAmount:     mucAmount,
		TokenAmount:   tokenAmount,
		TotalShares:   totalShares,
		CreatorShares: creatorShares,
	}, nil
}
