package types

import "cosmossdk.io/collections"

const (
	// ModuleName defines the module name.
	ModuleName = "server"

	// StoreKey defines the module KV store key.
	StoreKey = ModuleName

	// GovModuleName is used as the default module authority.
	GovModuleName = "gov"

	// BaseDenom is the MuCoin base denomination.
	BaseDenom = "umuc"
)

var ParamsKey = collections.NewPrefix("p_server")

var (
	ServerKey         = collections.NewPrefix("server/value/")
	ServerCountKey    = collections.NewPrefix("server/count/")
	ServerByNameKey   = collections.NewPrefix("server/by_name/")
	ServerByOwnerKey  = collections.NewPrefix("server/by_owner/")
	ServerByStatusKey = collections.NewPrefix("server/by_status/")
)
