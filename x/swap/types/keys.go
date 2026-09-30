package types

import "cosmossdk.io/collections"

const (
	// ModuleName defines the module name.
	ModuleName = "swap"

	// StoreKey defines the module KV store key.
	StoreKey = ModuleName

	// GovModuleName is used as the default module authority.
	GovModuleName = "gov"

	// BaseDenom is the native MuCoin denomination.
	BaseDenom = "umuc"
)

var ParamsKey = collections.NewPrefix("p_swap")

var (
	PoolSeqKey             = collections.NewPrefix("swap/pool_seq/")
	PoolKey                = collections.NewPrefix("swap/pool/value/")
	PoolByServerKey        = collections.NewPrefix("swap/pool/by_server/")
	PoolByDenomKey         = collections.NewPrefix("swap/pool/by_denom/")
	LiquidityPositionKey   = collections.NewPrefix("swap/liquidity/")
	LiquidityByProviderKey = collections.NewPrefix("swap/liquidity_by_provider/")
	ProtocolFeeKey         = collections.NewPrefix("swap/protocol_fee/")
)
