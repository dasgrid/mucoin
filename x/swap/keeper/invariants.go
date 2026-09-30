package keeper

import (
	"context"
	"fmt"
	"strings"

	"cosmossdk.io/collections"
	sdkmath "cosmossdk.io/math"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"

	"mucoin/x/swap/types"
)

// ValidateStateInvariants validates the internal accounting relationships of
// x/swap.
//
// Bank custody deliberately uses:
//
//	obligations <= module bank balance
//
// rather than strict equality because coins can be sent directly to the swap
// module account without going through module messages.
func (k Keeper) ValidateStateInvariants(
	ctx context.Context,
) error {
	obligations := make(
		map[string]sdkmath.Int,
	)

	poolTotalShares := make(
		map[uint64]sdkmath.Int,
	)

	positionShares := make(
		map[uint64]sdkmath.Int,
	)

	pools := make(
		map[uint64]types.Pool,
	)

	// ---------------------------------------------------------------------
	// Pools + forward indexes + reserve obligations.
	// ---------------------------------------------------------------------

	err := k.Pool.Walk(
		ctx,
		nil,
		func(
			poolID uint64,
			pool types.Pool,
		) (bool, error) {
			if poolID == 0 ||
				pool.Id != poolID {
				return true, fmt.Errorf(
					"invalid pool id: key=%d value=%d",
					poolID,
					pool.Id,
				)
			}

			if pool.ServerId == 0 {
				return true, fmt.Errorf(
					"pool %d has invalid server id",
					poolID,
				)
			}

			tokenDenom := strings.TrimSpace(
				pool.TokenDenom,
			)

			if tokenDenom == "" ||
				tokenDenom == types.BaseDenom {
				return true, fmt.Errorf(
					"pool %d has invalid token denom %q",
					poolID,
					pool.TokenDenom,
				)
			}

			reserveMuc, ok := sdkmath.NewIntFromString(
				strings.TrimSpace(
					pool.ReserveMuc,
				),
			)
			if !ok || !reserveMuc.IsPositive() {
				return true, fmt.Errorf(
					"pool %d has invalid MUC reserve",
					poolID,
				)
			}

			reserveToken, ok := sdkmath.NewIntFromString(
				strings.TrimSpace(
					pool.ReserveToken,
				),
			)
			if !ok || !reserveToken.IsPositive() {
				return true, fmt.Errorf(
					"pool %d has invalid token reserve",
					poolID,
				)
			}

			totalShares, ok := sdkmath.NewIntFromString(
				strings.TrimSpace(
					pool.TotalShares,
				),
			)
			if !ok || !totalShares.IsPositive() {
				return true, fmt.Errorf(
					"pool %d has invalid total shares",
					poolID,
				)
			}

			indexedPoolID, err :=
				k.PoolByServer.Get(
					ctx,
					pool.ServerId,
				)
			if err != nil {
				return true, fmt.Errorf(
					"pool %d missing server index: %w",
					poolID,
					err,
				)
			}

			if indexedPoolID != poolID {
				return true, fmt.Errorf(
					"pool %d server index points to pool %d",
					poolID,
					indexedPoolID,
				)
			}

			indexedPoolID, err =
				k.PoolByDenom.Get(
					ctx,
					tokenDenom,
				)
			if err != nil {
				return true, fmt.Errorf(
					"pool %d missing denom index: %w",
					poolID,
					err,
				)
			}

			if indexedPoolID != poolID {
				return true, fmt.Errorf(
					"pool %d denom index points to pool %d",
					poolID,
					indexedPoolID,
				)
			}

			pools[poolID] = pool
			poolTotalShares[poolID] = totalShares

			obligations[types.BaseDenom] =
				intMapAdd(
					obligations,
					types.BaseDenom,
					reserveMuc,
				)

			obligations[tokenDenom] =
				intMapAdd(
					obligations,
					tokenDenom,
					reserveToken,
				)

			return false, nil
		},
	)
	if err != nil {
		return err
	}

	// ---------------------------------------------------------------------
	// LP positions.
	// ---------------------------------------------------------------------

	err = k.LiquidityPosition.Walk(
		ctx,
		nil,
		func(
			key collections.Pair[uint64, string],
			sharesString string,
		) (bool, error) {
			poolID := key.K1()
			provider := strings.TrimSpace(
				key.K2(),
			)

			if provider == "" {
				return true, fmt.Errorf(
					"pool %d has liquidity position with empty provider",
					poolID,
				)
			}

			if _, exists := pools[poolID]; !exists {
				return true, fmt.Errorf(
					"liquidity position references missing pool %d",
					poolID,
				)
			}

			shares, ok := sdkmath.NewIntFromString(
				strings.TrimSpace(
					sharesString,
				),
			)
			if !ok || !shares.IsPositive() {
				return true, fmt.Errorf(
					"pool %d provider %s has invalid shares",
					poolID,
					provider,
				)
			}

			hasProviderIndex, err :=
				k.LiquidityByProvider.Has(
					ctx,
					collections.Join(
						provider,
						poolID,
					),
				)
			if err != nil {
				return true, fmt.Errorf(
					"failed to check provider liquidity index for pool %d provider %s: %w",
					poolID,
					provider,
					err,
				)
			}

			if !hasProviderIndex {
				return true, fmt.Errorf(
					"pool %d provider %s missing provider liquidity index",
					poolID,
					provider,
				)
			}

			positionShares[poolID] =
				intMapAddUint64(
					positionShares,
					poolID,
					shares,
				)

			return false, nil
		},
	)
	if err != nil {
		return err
	}

	// Every provider index must point back to a real liquidity position.
	err = k.LiquidityByProvider.Walk(
		ctx,
		nil,
		func(
			key collections.Pair[string, uint64],
		) (bool, error) {
			provider := strings.TrimSpace(
				key.K1(),
			)
			poolID := key.K2()

			if provider == "" {
				return true, fmt.Errorf(
					"provider liquidity index for pool %d has empty provider",
					poolID,
				)
			}

			if _, exists := pools[poolID]; !exists {
				return true, fmt.Errorf(
					"provider liquidity index for %s references missing pool %d",
					provider,
					poolID,
				)
			}

			hasPosition, err :=
				k.LiquidityPosition.Has(
					ctx,
					collections.Join(
						poolID,
						provider,
					),
				)
			if err != nil {
				return true, fmt.Errorf(
					"failed to check liquidity position for pool %d provider %s: %w",
					poolID,
					provider,
					err,
				)
			}

			if !hasPosition {
				return true, fmt.Errorf(
					"provider liquidity index for pool %d provider %s references missing position",
					poolID,
					provider,
				)
			}

			return false, nil
		},
	)
	if err != nil {
		return err
	}

	// TotalShares must equal all user positions plus the one permanently
	// locked initial share.
	locked := sdkmath.NewInt(
		lockedInitialShares,
	)

	for poolID, totalShares := range poolTotalShares {
		userShares := sdkmath.ZeroInt()

		if shares, ok := positionShares[poolID]; ok {
			userShares = shares
		}

		expectedTotal := userShares.Add(
			locked,
		)

		if !totalShares.Equal(
			expectedTotal,
		) {
			return fmt.Errorf(
				"pool %d share mismatch: total=%s positions=%s locked=%s",
				poolID,
				totalShares.String(),
				userShares.String(),
				locked.String(),
			)
		}
	}

	// ---------------------------------------------------------------------
	// Reverse index integrity.
	// ---------------------------------------------------------------------

	err = k.PoolByServer.Walk(
		ctx,
		nil,
		func(
			serverID uint64,
			poolID uint64,
		) (bool, error) {
			pool, exists := pools[poolID]
			if !exists {
				return true, fmt.Errorf(
					"server index %d references missing pool %d",
					serverID,
					poolID,
				)
			}

			if pool.ServerId != serverID {
				return true, fmt.Errorf(
					"server index %d points to pool %d with server %d",
					serverID,
					poolID,
					pool.ServerId,
				)
			}

			return false, nil
		},
	)
	if err != nil {
		return err
	}

	err = k.PoolByDenom.Walk(
		ctx,
		nil,
		func(
			denom string,
			poolID uint64,
		) (bool, error) {
			pool, exists := pools[poolID]
			if !exists {
				return true, fmt.Errorf(
					"denom index %q references missing pool %d",
					denom,
					poolID,
				)
			}

			if pool.TokenDenom != denom {
				return true, fmt.Errorf(
					"denom index %q points to pool %d with denom %q",
					denom,
					poolID,
					pool.TokenDenom,
				)
			}

			return false, nil
		},
	)
	if err != nil {
		return err
	}

	// ---------------------------------------------------------------------
	// Protocol fees are separate obligations held by the same module
	// account.
	// ---------------------------------------------------------------------

	err = k.ProtocolFees.Walk(
		ctx,
		nil,
		func(
			denom string,
			amountString string,
		) (bool, error) {
			denom = strings.TrimSpace(denom)

			if denom == "" {
				return true, fmt.Errorf(
					"protocol fee has empty denom",
				)
			}

			amount, ok := sdkmath.NewIntFromString(
				strings.TrimSpace(
					amountString,
				),
			)
			if !ok || amount.IsNegative() {
				return true, fmt.Errorf(
					"protocol fee for %s is invalid",
					denom,
				)
			}

			obligations[denom] =
				intMapAdd(
					obligations,
					denom,
					amount,
				)

			return false, nil
		},
	)
	if err != nil {
		return err
	}

	// ---------------------------------------------------------------------
	// Module custody.
	// ---------------------------------------------------------------------

	moduleAddress := authtypes.NewModuleAddress(
		types.ModuleName,
	)

	for denom, obligation := range obligations {
		balance := k.bankKeeper.GetBalance(
			ctx,
			moduleAddress,
			denom,
		).Amount

		if balance.LT(obligation) {
			return fmt.Errorf(
				"swap module undercollateralized for %s: balance=%s obligation=%s",
				denom,
				balance.String(),
				obligation.String(),
			)
		}
	}

	return nil
}

func intMapAdd(
	values map[string]sdkmath.Int,
	key string,
	value sdkmath.Int,
) sdkmath.Int {
	current := sdkmath.ZeroInt()

	if existing, ok := values[key]; ok {
		current = existing
	}

	return current.Add(value)
}

func intMapAddUint64(
	values map[uint64]sdkmath.Int,
	key uint64,
	value sdkmath.Int,
) sdkmath.Int {
	current := sdkmath.ZeroInt()

	if existing, ok := values[key]; ok {
		current = existing
	}

	return current.Add(value)
}
