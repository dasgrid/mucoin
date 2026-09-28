package servertoken

import (
	autocliv1 "cosmossdk.io/api/cosmos/autocli/v1"

	"mucoin/x/servertoken/types"
)

func (am AppModule) AutoCLIOptions() *autocliv1.ModuleOptions {
	return &autocliv1.ModuleOptions{
		Query: &autocliv1.ServiceCommandDescriptor{
			Service: types.Query_serviceDesc.ServiceName,
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{
					RpcMethod: "Params",
					Use:       "params",
					Short:     "Shows the server token module parameters",
				},
				{
					RpcMethod: "Token",
					Use:       "token [server-id]",
					Short:     "Shows a server token by server id",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "server_id"},
					},
				},
			},
		},

		Tx: &autocliv1.ServiceCommandDescriptor{
			Service:              types.Msg_serviceDesc.ServiceName,
			EnhanceCustomCommand: true,
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{
					RpcMethod: "UpdateParams",
					Skip:      true,
				},
				{
					RpcMethod: "CreateServerToken",
					Use: "create-server-token " +
						"[server-id] [name] [symbol] [subdenom] " +
						"[decimals] [max-supply] [initial-supply]",
					Short: "Creates a token for an approved MU server",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "server_id"},
						{ProtoField: "name"},
						{ProtoField: "symbol"},
						{ProtoField: "subdenom"},
						{ProtoField: "decimals"},
						{ProtoField: "max_supply"},
						{ProtoField: "initial_supply"},
					},
				},
				{
					RpcMethod: "MintServerToken",
					Use:       "mint-server-token [server-id] [amount] [recipient]",
					Short:     "Mints server tokens",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "server_id"},
						{ProtoField: "amount"},
						{ProtoField: "recipient"},
					},
				},
				{
					RpcMethod: "BurnServerToken",
					Use:       "burn-server-token [server-id] [amount]",
					Short:     "Burns server tokens",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "server_id"},
						{ProtoField: "amount"},
					},
				},
			},
		},
	}
}
