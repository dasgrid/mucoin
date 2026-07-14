package mucoin

import (
	"math/rand"

	"github.com/cosmos/cosmos-sdk/types/module"
	simtypes "github.com/cosmos/cosmos-sdk/types/simulation"
	"github.com/cosmos/cosmos-sdk/x/simulation"

	mucoinsimulation "mucoin/x/mucoin/simulation"
	"mucoin/x/mucoin/types"
)

// GenerateGenesisState creates a randomized GenState of the module.
func (AppModule) GenerateGenesisState(simState *module.SimulationState) {
	accs := make([]string, len(simState.Accounts))
	for i, acc := range simState.Accounts {
		accs[i] = acc.Address.String()
	}
	mucoinGenesis := types.GenesisState{
		Params: types.DefaultParams(),
	}
	simState.GenState[types.ModuleName] = simState.Cdc.MustMarshalJSON(&mucoinGenesis)
}

// RegisterStoreDecoder registers a decoder.
func (am AppModule) RegisterStoreDecoder(_ simtypes.StoreDecoderRegistry) {}

// WeightedOperations returns the all the gov module operations with their respective weights.
func (am AppModule) WeightedOperations(simState module.SimulationState) []simtypes.WeightedOperation {
	operations := make([]simtypes.WeightedOperation, 0)
	const (
		opWeightMsgIssueReward          = "op_weight_msg_mucoin"
		defaultWeightMsgIssueReward int = 100
	)

	var weightMsgIssueReward int
	simState.AppParams.GetOrGenerate(opWeightMsgIssueReward, &weightMsgIssueReward, nil,
		func(_ *rand.Rand) {
			weightMsgIssueReward = defaultWeightMsgIssueReward
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgIssueReward,
		mucoinsimulation.SimulateMsgIssueReward(am.authKeeper, am.bankKeeper, am.keeper, simState.TxConfig),
	))

	return operations
}

// ProposalMsgs returns msgs used for governance proposals for simulations.
func (am AppModule) ProposalMsgs(simState module.SimulationState) []simtypes.WeightedProposalMsg {
	return []simtypes.WeightedProposalMsg{}
}
