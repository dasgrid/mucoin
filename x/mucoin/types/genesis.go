package types

import "fmt"

// DefaultGenesis returns the default genesis state
func DefaultGenesis() *GenesisState {
	return &GenesisState{
		Params:     DefaultParams(),
		RewardList: []Reward{}}
}

// Validate performs basic genesis state validation returning an error upon any
// failure.
func (gs GenesisState) Validate() error {
	rewardIdMap := make(map[uint64]bool)
	rewardCount := gs.GetRewardCount()
	for _, elem := range gs.RewardList {
		if _, ok := rewardIdMap[elem.Id]; ok {
			return fmt.Errorf("duplicated id for reward")
		}
		if elem.Id >= rewardCount {
			return fmt.Errorf("reward id should be lower or equal than the last id")
		}
		rewardIdMap[elem.Id] = true
	}

	return gs.Params.Validate()
}
