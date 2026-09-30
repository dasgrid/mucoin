package keeper

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"cosmossdk.io/collections"
	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"mucoin/x/swap/types"
)

func (k msgServer) SwapExactIn(
	ctx context.Context,
	req *types.MsgSwapExactIn,
) (*types.MsgSwapExactInResponse, error) {
	validated, err := k.validateSwapExactInRequest(
		ctx,
		req,
	)
	if err != nil {
		return nil, err
	}

	trader := sdk.AccAddress(
		validated.Creator,
	)

	// Trader -> swap module.
	if err := k.bankKeeper.SendCoinsFromAccountToModule(
		ctx,
		trader,
		types.ModuleName,
		sdk.NewCoins(
			sdk.NewCoin(
				validated.InputDenom,
				validated.AmountIn,
			),
		),
	); err != nil {
		return nil, err
	}

	// swap module -> trader.
	if err := k.bankKeeper.SendCoinsFromModuleToAccount(
		ctx,
		types.ModuleName,
		trader,
		sdk.NewCoins(
			sdk.NewCoin(
				validated.OutputDenom,
				validated.AmountOut,
			),
		),
	); err != nil {
		return nil, err
	}

	pool := validated.Pool

	pool.ReserveMuc =
		validated.NewReserveMuc.String()

	pool.ReserveToken =
		validated.NewReserveToken.String()

	if err := k.Pool.Set(
		ctx,
		pool.Id,
		pool,
	); err != nil {
		return nil, err
	}

	if validated.ProtocolFee.IsPositive() {
		currentProtocolFee := sdkmath.ZeroInt()

		currentString, err := k.ProtocolFees.Get(
			ctx,
			validated.InputDenom,
		)

		if err == nil {
			var ok bool

			currentProtocolFee, ok =
				sdkmath.NewIntFromString(
					strings.TrimSpace(
						currentString,
					),
				)

			if !ok ||
				currentProtocolFee.IsNegative() {
				return nil, fmt.Errorf(
					"invalid stored protocol fee for %s",
					validated.InputDenom,
				)
			}
		} else if !errors.Is(
			err,
			collections.ErrNotFound,
		) {
			return nil, err
		}

		newProtocolFee := currentProtocolFee.Add(
			validated.ProtocolFee,
		)

		if err := k.ProtocolFees.Set(
			ctx,
			validated.InputDenom,
			newProtocolFee.String(),
		); err != nil {
			return nil, err
		}
	}

	traderString, err := k.addressCodec.BytesToString(
		validated.Creator,
	)
	if err != nil {
		return nil, err
	}

	sdkCtx := sdk.UnwrapSDKContext(ctx)

	sdkCtx.EventManager().EmitEvent(
		sdk.NewEvent(
			"swap_exact_in",
			sdk.NewAttribute(
				"pool_id",
				fmt.Sprintf(
					"%d",
					pool.Id,
				),
			),
			sdk.NewAttribute(
				"trader",
				traderString,
			),
			sdk.NewAttribute(
				"input_denom",
				validated.InputDenom,
			),
			sdk.NewAttribute(
				"amount_in",
				validated.AmountIn.String(),
			),
			sdk.NewAttribute(
				"output_denom",
				validated.OutputDenom,
			),
			sdk.NewAttribute(
				"amount_out",
				validated.AmountOut.String(),
			),
			sdk.NewAttribute(
				"total_fee",
				validated.TotalFee.String(),
			),
			sdk.NewAttribute(
				"protocol_fee",
				validated.ProtocolFee.String(),
			),
			sdk.NewAttribute(
				"lp_fee",
				validated.LPFee.String(),
			),
		),
	)

	return &types.MsgSwapExactInResponse{
		OutputDenom: validated.OutputDenom,
		AmountOut:   validated.AmountOut.String(),

		TotalFee:    validated.TotalFee.String(),
		ProtocolFee: validated.ProtocolFee.String(),
		LpFee:       validated.LPFee.String(),
	}, nil
}
