package swap

import (
	autocliv1 "cosmossdk.io/api/cosmos/autocli/v1"

	"mucoin/x/swap/types"
)

func (am AppModule) AutoCLIOptions() *autocliv1.ModuleOptions {
	return &autocliv1.ModuleOptions{
		Query: &autocliv1.ServiceCommandDescriptor{
			Service: types.Query_serviceDesc.ServiceName,
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{
					RpcMethod: "Params",
					Use:       "params",
					Short:     "Shows the swap module parameters",
				},
				{
					RpcMethod: "Pool",
					Use:       "pool [pool-id]",
					Short:     "Shows a swap pool by id",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "id"},
					},
				},
				{
					RpcMethod: "Pools",
					Use:       "pools",
					Short:     "Lists swap pools",
				},
				{
					RpcMethod: "PoolByServer",
					Use:       "pool-by-server [server-id]",
					Short:     "Shows the swap pool for a server",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "server_id"},
					},
				},
				{
					RpcMethod: "PoolByDenom",
					Use:       "pool-by-denom [denom]",
					Short:     "Shows the swap pool for a ServerToken denom",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "denom"},
					},
				},
				{
					RpcMethod: "QuoteExactIn",
					Use:       "quote-exact-in [pool-id] [input-denom] [amount-in]",
					Short:     "Quotes an exact-input swap",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "pool_id"},
						{ProtoField: "input_denom"},
						{ProtoField: "amount_in"},
					},
				},
				{
					RpcMethod: "QuoteTokens",
					Use:       "quote-tokens [input-denom] [output-denom] [amount-in]",
					Short:     "Quotes a swap between two server tokens",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "input_denom"},
						{ProtoField: "output_denom"},
						{ProtoField: "amount_in"},
					},
				},
				{
					RpcMethod: "LiquidityPosition",
					Use:       "liquidity-position [pool-id] [provider]",
					Short:     "Shows one liquidity position",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "pool_id"},
						{ProtoField: "provider"},
					},
				},
				{
					RpcMethod: "LiquidityPositionsByProvider",
					Use:       "liquidity-by-provider [provider]",
					Short:     "Lists liquidity positions owned by a provider",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "provider"},
					},
				},
				{
					RpcMethod: "SpotPrice",
					Use:       "spot-price [pool-id] [base-denom]",
					Short:     "Shows the exact reserve ratio for a swap pool",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "pool_id"},
						{ProtoField: "base_denom"},
					},
				},
				{
					RpcMethod: "ProtocolFee",
					Use:       "protocol-fee [denom]",
					Short:     "Shows accrued protocol fees for a denom",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "denom"},
					},
				},
				{
					RpcMethod: "ProtocolFees",
					Use:       "protocol-fees",
					Short:     "Lists accrued swap protocol fees",
				},
				{
					RpcMethod: "ValidateState",
					Use:       "validate-state",
					Short:     "Validates the swap module state invariants",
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
					RpcMethod: "WithdrawProtocolFees",
					Skip:      true,
				},
				{
					RpcMethod: "CreatePool",
					Use:       "create-pool [server-id] [muc-amount] [token-amount]",
					Short:     "Creates a MUC/ServerToken pool",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "server_id"},
						{ProtoField: "muc_amount"},
						{ProtoField: "token_amount"},
					},
				},
				{
					RpcMethod: "AddLiquidity",
					Use: "add-liquidity " +
						"[pool-id] [max-muc-amount] [max-token-amount] [min-shares]",
					Short: "Adds liquidity to a swap pool",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "pool_id"},
						{ProtoField: "max_muc_amount"},
						{ProtoField: "max_token_amount"},
						{ProtoField: "min_shares"},
					},
				},
				{
					RpcMethod: "RemoveLiquidity",
					Use: "remove-liquidity " +
						"[pool-id] [shares] [min-muc-amount] [min-token-amount]",
					Short: "Removes liquidity from a swap pool",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "pool_id"},
						{ProtoField: "shares"},
						{ProtoField: "min_muc_amount"},
						{ProtoField: "min_token_amount"},
					},
				},
				{
					RpcMethod: "SwapTokens",
					Use:       "swap-tokens [input-denom] [output-denom] [amount-in] [min-amount-out]",
					Short:     "Swaps one server token for another through MUC",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "input_denom"},
						{ProtoField: "output_denom"},
						{ProtoField: "amount_in"},
						{ProtoField: "min_amount_out"},
					},
				},
				{
					RpcMethod: "SwapExactIn",
					Use: "swap-exact-in " +
						"[pool-id] [input-denom] [amount-in] [min-amount-out]",
					Short: "Swaps an exact input amount",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "pool_id"},
						{ProtoField: "input_denom"},
						{ProtoField: "amount_in"},
						{ProtoField: "min_amount_out"},
					},
				},
			},
		},
	}
}
