package server

import (
	autocliv1 "cosmossdk.io/api/cosmos/autocli/v1"

	"mucoin/x/server/types"
)

func (am AppModule) AutoCLIOptions() *autocliv1.ModuleOptions {
	return &autocliv1.ModuleOptions{
		Query: &autocliv1.ServiceCommandDescriptor{
			Service: types.Query_serviceDesc.ServiceName,
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{
					RpcMethod: "Params",
					Use:       "params",
					Short:     "Shows the server module parameters",
				},
				{
					RpcMethod:      "Server",
					Use:            "server [id]",
					Short:          "Shows a registered server by id",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "id"}},
				},
				{
					RpcMethod: "Servers",
					Use:       "servers",
					Short:     "Lists registered servers",
				},
				{
					RpcMethod:      "ServersByOwner",
					Use:            "servers-by-owner [owner]",
					Short:          "Lists servers registered by a wallet",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "owner"}},
				},
				{
					RpcMethod: "RegistrationPool",
					Use:       "registration-pool",
					Short:     "Shows the registration pool address and balance",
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
					RpcMethod:      "RegisterServer",
					Use:            "register-server [name] [website] [discord]",
					Short:          "Registers a new MU server",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "name"}, {ProtoField: "website"}, {ProtoField: "discord"}},
				},
				{
					RpcMethod:      "UpdateServer",
					Use:            "update-server [id] [name] [website] [discord]",
					Short:          "Updates server information",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "id"}, {ProtoField: "name"}, {ProtoField: "website"}, {ProtoField: "discord"}},
				},
				{
					RpcMethod:      "ApproveServer",
					Use:            "approve-server [id]",
					Short:          "Approves a pending server",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "id"}},
				},
				{
					RpcMethod:      "RejectServer",
					Use:            "reject-server [id]",
					Short:          "Rejects a pending server",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "id"}},
				},
				{
					RpcMethod:      "SuspendServer",
					Use:            "suspend-server [id]",
					Short:          "Suspends an active server",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "id"}},
				},
				{
					RpcMethod:      "ResumeServer",
					Use:            "resume-server [id]",
					Short:          "Resumes a suspended server",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "id"}},
				},
			},
		},
	}
}
