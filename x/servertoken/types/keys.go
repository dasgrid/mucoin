package types

import "cosmossdk.io/collections"

const (
	// ModuleName defines the module name.
	ModuleName = "servertoken"

	// StoreKey defines the module KV store key.
	StoreKey = ModuleName

	// GovModuleName is used as the default module authority.
	GovModuleName = "gov"

	// BaseDenom is the native MuCoin denomination.
	BaseDenom = "umuc"
)

var ParamsKey = collections.NewPrefix("p_servertoken")

var (
	ServerTokenKey  = collections.NewPrefix("servertoken/value/")
	TokenByDenomKey = collections.NewPrefix("servertoken/by_denom/")
	TokenByAdminKey = collections.NewPrefix("servertoken/by_admin/")
)
