package types_test

import (
	"strings"
	"testing"

	"mucoin/x/mucoin/types"

	"github.com/stretchr/testify/require"
)

const (
	testWallet = "muc1q883l2j0esjtcq6pz8ue4hvm9wnz5cfqyw4f80"
	testIssuer = "muc1q883l2j0esjtcq6pz8ue4hvm9wnz5cfqyw4f80"
)

func validGenesisReward(
	id uint64,
	reference string,
) types.Reward {
	return types.Reward{
		Id:            id,
		Wallet:        testWallet,
		Character:     "TestChar",
		Amount:        100000,
		Reason:        "test",
		Reference:     reference,
		CreatedHeight: 100,
		CreatedAt:     1,
		Issuer:        testIssuer,
	}
}

func TestGenesisState_Validate(t *testing.T) {
	tests := []struct {
		desc     string
		genState *types.GenesisState
		valid    bool
	}{
		{
			desc:     "default is valid",
			genState: types.DefaultGenesis(),
			valid:    true,
		},
		{
			desc: "valid genesis state",
			genState: &types.GenesisState{
				RewardList: []types.Reward{
					validGenesisReward(0, "reward-0001"),
					validGenesisReward(1, "reward-0002"),
				},
				RewardCount: 2,
			},
			valid: true,
		},
		{
			desc: "duplicated reward id",
			genState: &types.GenesisState{
				RewardList: []types.Reward{
					validGenesisReward(0, "reward-0001"),
					validGenesisReward(0, "reward-0002"),
				},
				RewardCount: 2,
			},
			valid: false,
		},
		{
			desc: "invalid reward count",
			genState: &types.GenesisState{
				RewardList: []types.Reward{
					validGenesisReward(1, "reward-0001"),
				},
				RewardCount: 1,
			},
			valid: false,
		},
		{
			desc: "duplicated reward reference",
			genState: &types.GenesisState{
				RewardList: []types.Reward{
					validGenesisReward(0, "reward-0001"),
					validGenesisReward(1, "reward-0001"),
				},
				RewardCount: 2,
			},
			valid: false,
		},
		{
			desc: "invalid wallet",
			genState: &types.GenesisState{
				RewardList: []types.Reward{
					func() types.Reward {
						reward := validGenesisReward(0, "reward-0001")
						reward.Wallet = "invalid"
						return reward
					}(),
				},
				RewardCount: 1,
			},
			valid: false,
		},
		{
			desc: "invalid issuer",
			genState: &types.GenesisState{
				RewardList: []types.Reward{
					func() types.Reward {
						reward := validGenesisReward(0, "reward-0001")
						reward.Issuer = "invalid"
						return reward
					}(),
				},
				RewardCount: 1,
			},
			valid: false,
		},
		{
			desc: "zero reward amount",
			genState: &types.GenesisState{
				RewardList: []types.Reward{
					func() types.Reward {
						reward := validGenesisReward(0, "reward-0001")
						reward.Amount = 0
						return reward
					}(),
				},
				RewardCount: 1,
			},
			valid: false,
		},
		{
			desc: "character too long",
			genState: &types.GenesisState{
				RewardList: []types.Reward{
					func() types.Reward {
						reward := validGenesisReward(0, "reward-0001")
						reward.Character = strings.Repeat(
							"A",
							types.MaxRewardCharacterLength+1,
						)
						return reward
					}(),
				},
				RewardCount: 1,
			},
			valid: false,
		},
		{
			desc: "reason too long",
			genState: &types.GenesisState{
				RewardList: []types.Reward{
					func() types.Reward {
						reward := validGenesisReward(0, "reward-0001")
						reward.Reason = strings.Repeat(
							"A",
							types.MaxRewardReasonLength+1,
						)
						return reward
					}(),
				},
				RewardCount: 1,
			},
			valid: false,
		},
		{
			desc: "reference too long",
			genState: &types.GenesisState{
				RewardList: []types.Reward{
					func() types.Reward {
						reward := validGenesisReward(0, "reward-0001")
						reward.Reference = strings.Repeat(
							"A",
							types.MaxRewardReferenceLength+1,
						)
						return reward
					}(),
				},
				RewardCount: 1,
			},
			valid: false,
		},
		{
			desc: "non canonical whitespace",
			genState: &types.GenesisState{
				RewardList: []types.Reward{
					func() types.Reward {
						reward := validGenesisReward(0, "reward-0001")
						reward.Character = " TestChar "
						return reward
					}(),
				},
				RewardCount: 1,
			},
			valid: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.desc, func(t *testing.T) {
			err := tc.genState.Validate()

			if tc.valid {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
			}
		})
	}
}
