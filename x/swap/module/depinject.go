package swap

import (
	"cosmossdk.io/core/address"
	"cosmossdk.io/core/appmodule"
	"cosmossdk.io/core/store"
	"cosmossdk.io/depinject"
	"cosmossdk.io/depinject/appconfig"
	"github.com/cosmos/cosmos-sdk/codec"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"

	serverkeeper "mucoin/x/server/keeper"
	servertokenkeeper "mucoin/x/servertoken/keeper"
	"mucoin/x/swap/keeper"
	"mucoin/x/swap/types"
)

var _ depinject.OnePerModuleType = AppModule{}

func (AppModule) IsOnePerModuleType() {}

func init() {
	appconfig.Register(
		&types.Module{},
		appconfig.Provide(ProvideModule),
	)
}

type ModuleInputs struct {
	depinject.In

	Config       *types.Module
	StoreService store.KVStoreService
	Cdc          codec.Codec
	AddressCodec address.Codec

	BankKeeper        types.BankKeeper
	ServerKeeper      serverkeeper.Keeper
	ServerTokenKeeper servertokenkeeper.Keeper
}

type ModuleOutputs struct {
	depinject.Out

	SwapKeeper keeper.Keeper
	Module     appmodule.AppModule
}

func ProvideModule(
	in ModuleInputs,
) ModuleOutputs {
	authority := authtypes.NewModuleAddress(
		types.GovModuleName,
	)

	if in.Config.Authority != "" {
		authority = authtypes.NewModuleAddressOrBech32Address(
			in.Config.Authority,
		)
	}

	k := keeper.NewKeeper(
		in.StoreService,
		in.Cdc,
		in.AddressCodec,
		in.BankKeeper,
		in.ServerKeeper,
		in.ServerTokenKeeper,
		authority,
	)

	m := NewAppModule(
		in.Cdc,
		k,
	)

	return ModuleOutputs{
		SwapKeeper: k,
		Module:     m,
	}
}
