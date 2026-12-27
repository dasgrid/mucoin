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

	RewardWalletKey         = collections.NewPrefix("servertoken/reward_wallet/")
	TokenRewardKey          = collections.NewPrefix("servertoken/reward/value/")
	TokenRewardCountKey     = collections.NewPrefix("servertoken/reward/count/")
	TokenRewardReferenceKey = collections.NewPrefix("servertoken/reward/reference/")
	TokenRewardByServerKey  = collections.NewPrefix("servertoken/reward/by_server/")
	TokenRewardByWalletKey  = collections.NewPrefix("servertoken/reward/by_wallet/")
)
