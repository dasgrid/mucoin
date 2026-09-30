package types

import (
	"fmt"
	"strings"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/bech32"
)

// DefaultGenesis returns the default genesis state
func DefaultGenesis() *GenesisState {
	return &GenesisState{
		Params:     DefaultParams(),
		RewardList: []Reward{},
	}
}

// Validate performs basic genesis state validation returning an error upon any
// failure.
func (gs GenesisState) Validate() error {
	rewardIDMap := make(map[uint64]bool)
	rewardReferenceMap := make(map[string]bool)
	rewardCount := gs.GetRewardCount()

	for _, elem := range gs.RewardList {
		if rewardIDMap[elem.Id] {
			return fmt.Errorf("duplicated id for reward %d", elem.Id)
		}

		if elem.Id >= rewardCount {
			return fmt.Errorf(
				"reward id %d must be lower than reward count %d",
				elem.Id,
				rewardCount,
			)
		}

		wallet := strings.TrimSpace(elem.Wallet)
		character := strings.TrimSpace(elem.Character)
		reason := strings.TrimSpace(elem.Reason)
		reference := strings.TrimSpace(elem.Reference)
		issuer := strings.TrimSpace(elem.Issuer)

		if wallet != elem.Wallet ||
			character != elem.Character ||
			reason != elem.Reason ||
			reference != elem.Reference ||
			issuer != elem.Issuer {
			return fmt.Errorf(
				"reward %d contains non-canonical whitespace",
				elem.Id,
			)
		}

		walletPrefix, walletBytes, err := bech32.DecodeAndConvert(wallet)
		if err != nil || walletPrefix != "muc" {
			return fmt.Errorf(
				"invalid wallet for reward %d",
				elem.Id,
			)
		}

		if err := sdk.VerifyAddressFormat(walletBytes); err != nil {
			return fmt.Errorf(
				"invalid wallet for reward %d: %w",
				elem.Id,
				err,
			)
		}

		issuerPrefix, issuerBytes, err := bech32.DecodeAndConvert(issuer)
		if err != nil || issuerPrefix != "muc" {
			return fmt.Errorf(
				"invalid issuer for reward %d",
				elem.Id,
			)
		}

		if err := sdk.VerifyAddressFormat(issuerBytes); err != nil {
			return fmt.Errorf(
				"invalid issuer for reward %d: %w",
				elem.Id,
				err,
			)
		}

		if err := ValidateRewardMetadata(
			character,
			elem.Amount,
			reason,
			reference,
		); err != nil {
			return fmt.Errorf(
				"invalid reward %d: %w",
				elem.Id,
				err,
			)
		}

		if rewardReferenceMap[reference] {
			return fmt.Errorf(
				"duplicated reference for reward: %s",
				reference,
			)
		}

		rewardIDMap[elem.Id] = true
		rewardReferenceMap[reference] = true
	}

	return gs.Params.Validate()
}
