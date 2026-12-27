package mucoin

import (
	autocliv1 "cosmossdk.io/api/cosmos/autocli/v1"

	"mucoin/x/mucoin/types"
)

// AutoCLIOptions implements the autocli.HasAutoCLIConfig interface.
func (am AppModule) AutoCLIOptions() *autocliv1.ModuleOptions {
	return &autocliv1.ModuleOptions{
		Query: &autocliv1.ServiceCommandDescriptor{
			Service: types.Query_serviceDesc.ServiceName,
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{
					RpcMethod: "Params",
					Use:       "params",
					Short:     "Shows the parameters of the module",
				},
				{
					RpcMethod: "ListReward",
					Use:       "list-reward",
					Short:     "List all reward",
				},
				{
					RpcMethod: "RewardPool",
					Use:       "reward-pool",
					Short:     "Shows the reward pool address and available balance",
				},
				{
					RpcMethod: "RewardLimits",
					Use:       "reward-limits",
					Short:     "Shows the reward limits and today's issuance",
				},
				{
					RpcMethod:      "RewardsByWallet",
					Use:            "rewards-by-wallet [wallet]",
					Short:          "Lists rewards assigned to a MuCoin wallet",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "wallet"}},
				},
				{
					RpcMethod:      "RewardsByCharacter",
					Use:            "rewards-by-character [character]",
					Short:          "Lists rewards assigned to a MU character",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "character"}},
				},
				{
					RpcMethod:      "GetReward",
					Use:            "get-reward [id]",
					Short:          "Gets a reward by id",
					Alias:          []string{"show-reward"},
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "id"}},
				},
				{
					RpcMethod:      "GetRewardByReference",
					Use:            "get-reward-by-reference [reference]",
					Short:          "Gets a reward by its unique reference",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "reference"}},
				},
			},
		},
		Tx: &autocliv1.ServiceCommandDescriptor{
			Service:              types.Msg_serviceDesc.ServiceName,
			EnhanceCustomCommand: true, // only required if you want to use the custom command
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{
					RpcMethod: "UpdateParams",
					Skip:      true, // skipped because authority gated
				},
				{
					RpcMethod:      "IssueReward",
					Use:            "issue-reward [wallet] [character] [amount] [reason] [reference]",
					Short:          "Send a issue-reward tx",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "wallet"}, {ProtoField: "character"}, {ProtoField: "amount"}, {ProtoField: "reason"}, {ProtoField: "reference"}},
				},
			},
		},
	}
}
