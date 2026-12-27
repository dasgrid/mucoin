package types

import (
	"fmt"
	"strings"
)

// DefaultGenesis returns the default genesis state.
func DefaultGenesis() *GenesisState {
	return &GenesisState{
		Params:    DefaultParams(),
		TokenList: []ServerToken{},
	}
}

// Validate performs basic validation of the module genesis state.
func (gs GenesisState) Validate() error {
	serverIDs := make(map[uint64]bool)
	denoms := make(map[string]bool)

	for _, token := range gs.TokenList {
		if token.ServerId == 0 {
			return fmt.Errorf("server token has invalid server id 0")
		}

		if serverIDs[token.ServerId] {
			return fmt.Errorf(
				"duplicated token for server id: %d",
				token.ServerId,
			)
		}

		denom := strings.TrimSpace(token.Denom)
		if denom == "" {
			return fmt.Errorf(
				"server token %d has empty denom",
				token.ServerId,
			)
		}

		if denoms[denom] {
			return fmt.Errorf(
				"duplicated server token denom: %s",
				denom,
			)
		}

		serverIDs[token.ServerId] = true
		denoms[denom] = true
	}

	rewardWallets := make(map[uint64]bool)
	for _, entry := range gs.RewardWallets {
		if entry.ServerId == 0 || strings.TrimSpace(entry.Wallet) == "" {
			return fmt.Errorf("invalid reward wallet for server %d", entry.ServerId)
		}

		if rewardWallets[entry.ServerId] {
			return fmt.Errorf("duplicated reward wallet for server %d", entry.ServerId)
		}

		rewardWallets[entry.ServerId] = true
	}

	rewardIDs := make(map[uint64]bool)
	references := make(map[string]bool)
	for _, reward := range gs.TokenRewards {
		if reward.Id >= gs.TokenRewardCount {
			return fmt.Errorf(
				"token reward id %d must be lower than count %d",
				reward.Id,
				gs.TokenRewardCount,
			)
		}

		if reward.ServerId == 0 || strings.TrimSpace(reward.Wallet) == "" {
			return fmt.Errorf("invalid token reward %d", reward.Id)
		}

		if err := ValidateRewardMetadata(
			reward.Character,
			reward.Reason,
			reward.Reference,
		); err != nil {
			return fmt.Errorf("invalid token reward %d: %w", reward.Id, err)
		}

		reference := fmt.Sprintf("%d/%s", reward.ServerId, reward.Reference)
		if rewardIDs[reward.Id] || references[reference] {
			return fmt.Errorf("duplicated token reward %d", reward.Id)
		}

		rewardIDs[reward.Id] = true
		references[reference] = true
	}

	return gs.Params.Validate()
}
