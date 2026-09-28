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

	return gs.Params.Validate()
}
