package types

import (
	"fmt"
	"strings"

	sdkmath "cosmossdk.io/math"
)

// DefaultGenesis returns the default genesis state.
func DefaultGenesis() *GenesisState {
	return &GenesisState{
		Params:                DefaultParams(),
		PoolSeq:               0,
		PoolList:              []Pool{},
		LiquidityPositionList: []LiquidityPosition{},
		ProtocolFeeList:       []ProtocolFee{},
	}
}

// Validate performs basic validation of the module genesis state.
func (gs GenesisState) Validate() error {
	if err := gs.Params.Validate(); err != nil {
		return err
	}

	poolIDs := make(map[uint64]bool)
	serverIDs := make(map[uint64]bool)
	denoms := make(map[string]bool)

	var highestPoolID uint64

	for _, pool := range gs.PoolList {
		if pool.Id == 0 {
			return fmt.Errorf("swap pool has invalid id 0")
		}

		if pool.ServerId == 0 {
			return fmt.Errorf(
				"swap pool %d has invalid server id 0",
				pool.Id,
			)
		}

		if poolIDs[pool.Id] {
			return fmt.Errorf(
				"duplicated swap pool id: %d",
				pool.Id,
			)
		}

		if serverIDs[pool.ServerId] {
			return fmt.Errorf(
				"duplicated swap pool for server id: %d",
				pool.ServerId,
			)
		}

		denom := strings.TrimSpace(pool.TokenDenom)
		if denom == "" {
			return fmt.Errorf(
				"swap pool %d has empty token denom",
				pool.Id,
			)
		}

		if denom == BaseDenom {
			return fmt.Errorf(
				"swap pool %d cannot use native denom as server token",
				pool.Id,
			)
		}

		if denoms[denom] {
			return fmt.Errorf(
				"duplicated swap pool token denom: %s",
				denom,
			)
		}

		for fieldName, value := range map[string]string{
			"reserve_muc":   pool.ReserveMuc,
			"reserve_token": pool.ReserveToken,
			"total_shares":  pool.TotalShares,
		} {
			amount, ok := sdkmath.NewIntFromString(
				strings.TrimSpace(value),
			)
			if !ok {
				return fmt.Errorf(
					"swap pool %d has invalid %s: %q",
					pool.Id,
					fieldName,
					value,
				)
			}

			if amount.IsNegative() {
				return fmt.Errorf(
					"swap pool %d has negative %s: %s",
					pool.Id,
					fieldName,
					amount.String(),
				)
			}
		}

		if pool.CreatedHeight < 0 {
			return fmt.Errorf(
				"swap pool %d has negative created height: %d",
				pool.Id,
				pool.CreatedHeight,
			)
		}

		poolIDs[pool.Id] = true
		serverIDs[pool.ServerId] = true
		denoms[denom] = true

		if pool.Id > highestPoolID {
			highestPoolID = pool.Id
		}
	}

	if gs.PoolSeq < highestPoolID {
		return fmt.Errorf(
			"pool sequence %d is lower than highest pool id %d",
			gs.PoolSeq,
			highestPoolID,
		)
	}

	positions := make(map[string]bool)

	for _, position := range gs.LiquidityPositionList {
		if position.PoolId == 0 {
			return fmt.Errorf(
				"liquidity position has invalid pool id 0",
			)
		}

		if !poolIDs[position.PoolId] {
			return fmt.Errorf(
				"liquidity position references unknown pool id: %d",
				position.PoolId,
			)
		}

		provider := strings.TrimSpace(position.Provider)
		if provider == "" {
			return fmt.Errorf(
				"liquidity position for pool %d has empty provider",
				position.PoolId,
			)
		}

		shares, ok := sdkmath.NewIntFromString(
			strings.TrimSpace(position.Shares),
		)
		if !ok {
			return fmt.Errorf(
				"liquidity position for pool %d has invalid shares: %q",
				position.PoolId,
				position.Shares,
			)
		}

		if !shares.IsPositive() {
			return fmt.Errorf(
				"liquidity position for pool %d must have positive shares",
				position.PoolId,
			)
		}

		key := fmt.Sprintf(
			"%d/%s",
			position.PoolId,
			provider,
		)

		if positions[key] {
			return fmt.Errorf(
				"duplicated liquidity position for pool %d and provider %s",
				position.PoolId,
				provider,
			)
		}

		positions[key] = true
	}

	fees := make(map[string]bool)

	for _, fee := range gs.ProtocolFeeList {
		denom := strings.TrimSpace(fee.Denom)
		if denom == "" {
			return fmt.Errorf(
				"protocol fee has empty denom",
			)
		}

		if fees[denom] {
			return fmt.Errorf(
				"duplicated protocol fee denom: %s",
				denom,
			)
		}

		amount, ok := sdkmath.NewIntFromString(
			strings.TrimSpace(fee.Amount),
		)
		if !ok {
			return fmt.Errorf(
				"protocol fee for %s has invalid amount: %q",
				denom,
				fee.Amount,
			)
		}

		if amount.IsNegative() {
			return fmt.Errorf(
				"protocol fee for %s cannot be negative",
				denom,
			)
		}

		fees[denom] = true
	}

	return nil
}
