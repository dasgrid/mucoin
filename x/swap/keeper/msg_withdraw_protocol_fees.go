package keeper

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"

	"cosmossdk.io/collections"
	errorsmod "cosmossdk.io/errors"
	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"mucoin/x/swap/types"
)

func (k msgServer) WithdrawProtocolFees(
	ctx context.Context,
	req *types.MsgWithdrawProtocolFees,
) (*types.MsgWithdrawProtocolFeesResponse, error) {
	if req == nil {
		return nil, errorsmod.Wrap(
			types.ErrInvalidRequest,
			"request cannot be nil",
		)
	}

	authority := strings.TrimSpace(
		req.Authority,
	)

	authorityBytes, err := k.addressCodec.StringToBytes(
		authority,
	)
	if err != nil {
		return nil, errorsmod.Wrapf(
			types.ErrUnauthorized,
			"invalid authority: %s",
			err,
		)
	}

	if !bytes.Equal(
		authorityBytes,
		k.authority,
	) {
		return nil, types.ErrUnauthorized
	}

	denom := strings.TrimSpace(
		req.Denom,
	)
	if denom == "" {
		return nil, errorsmod.Wrap(
			types.ErrInvalidRequest,
			"denom is required",
		)
	}

	amount, ok := sdkmath.NewIntFromString(
		strings.TrimSpace(
			req.Amount,
		),
	)
	if !ok || !amount.IsPositive() {
		return nil, errorsmod.Wrap(
			types.ErrInvalidAmount,
			"amount must be a positive integer",
		)
	}

	recipientString := strings.TrimSpace(
		req.Recipient,
	)
	if recipientString == "" {
		return nil, errorsmod.Wrap(
			types.ErrInvalidRequest,
			"recipient is required",
		)
	}

	recipientBytes, err := k.addressCodec.StringToBytes(
		recipientString,
	)
	if err != nil {
		return nil, errorsmod.Wrap(
			types.ErrInvalidRequest,
			"invalid recipient address",
		)
	}

	currentString, err := k.ProtocolFees.Get(
		ctx,
		denom,
	)
	if err != nil {
		if errors.Is(
			err,
			collections.ErrNotFound,
		) {
			return nil, errorsmod.Wrap(
				types.ErrInsufficientProtocolFees,
				"no protocol fees available for denom",
			)
		}

		return nil, err
	}

	current, ok := sdkmath.NewIntFromString(
		strings.TrimSpace(
			currentString,
		),
	)
	if !ok || current.IsNegative() {
		return nil, fmt.Errorf(
			"invalid stored protocol fee for %s",
			denom,
		)
	}

	if current.LT(amount) {
		return nil, errorsmod.Wrapf(
			types.ErrInsufficientProtocolFees,
			"available=%s requested=%s",
			current.String(),
			amount.String(),
		)
	}

	recipient := sdk.AccAddress(
		recipientBytes,
	)

	if err := k.bankKeeper.SendCoinsFromModuleToAccount(
		ctx,
		types.ModuleName,
		recipient,
		sdk.NewCoins(
			sdk.NewCoin(
				denom,
				amount,
			),
		),
	); err != nil {
		return nil, err
	}

	remaining := current.Sub(
		amount,
	)

	if remaining.IsZero() {
		if err := k.ProtocolFees.Remove(
			ctx,
			denom,
		); err != nil &&
			!errors.Is(
				err,
				collections.ErrNotFound,
			) {
			return nil, err
		}
	} else {
		if err := k.ProtocolFees.Set(
			ctx,
			denom,
			remaining.String(),
		); err != nil {
			return nil, err
		}
	}

	sdkCtx := sdk.UnwrapSDKContext(
		ctx,
	)

	sdkCtx.EventManager().EmitEvent(
		sdk.NewEvent(
			"swap_protocol_fees_withdrawn",
			sdk.NewAttribute(
				"authority",
				authority,
			),
			sdk.NewAttribute(
				"recipient",
				recipientString,
			),
			sdk.NewAttribute(
				"denom",
				denom,
			),
			sdk.NewAttribute(
				"amount",
				amount.String(),
			),
			sdk.NewAttribute(
				"remaining_amount",
				remaining.String(),
			),
		),
	)

	return &types.MsgWithdrawProtocolFeesResponse{
		Denom:           denom,
		Amount:          amount.String(),
		Recipient:       recipientString,
		RemainingAmount: remaining.String(),
	}, nil
}
