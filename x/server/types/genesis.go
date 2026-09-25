package types

import "fmt"

// DefaultGenesis returns the default genesis state.
func DefaultGenesis() *GenesisState {
	return &GenesisState{
		Params:      DefaultParams(),
		ServerList:  []Server{},
		ServerCount: 1,
	}
}

// Validate performs basic validation of the module genesis state.
func (gs GenesisState) Validate() error {
	serverIDMap := make(map[uint64]bool)
	serverNameMap := make(map[string]bool)

	serverCount := gs.GetServerCount()

	for _, server := range gs.ServerList {
		if serverIDMap[server.Id] {
			return fmt.Errorf("duplicated id for server: %d", server.Id)
		}

		if server.Id >= serverCount {
			return fmt.Errorf(
				"server id %d must be lower than server count %d",
				server.Id,
				serverCount,
			)
		}

		normalizedName := NormalizeServerName(server.Name)
		if normalizedName == "" {
			return fmt.Errorf("server %d has an empty name", server.Id)
		}

		if serverNameMap[normalizedName] {
			return fmt.Errorf("duplicated server name: %s", server.Name)
		}

		serverIDMap[server.Id] = true
		serverNameMap[normalizedName] = true
	}

	return gs.Params.Validate()
}
