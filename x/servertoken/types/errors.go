package types

import errorsmod "cosmossdk.io/errors"

var (
	ErrInvalidSigner      = errorsmod.Register(ModuleName, 1300, "invalid signer")
	ErrServerNotFound     = errorsmod.Register(ModuleName, 1301, "server not found")
	ErrServerNotActive    = errorsmod.Register(ModuleName, 1302, "server is not active")
	ErrUnauthorized       = errorsmod.Register(ModuleName, 1303, "unauthorized")
	ErrTokenAlreadyExists = errorsmod.Register(ModuleName, 1304, "server token already exists")
	ErrTokenNotFound      = errorsmod.Register(ModuleName, 1305, "server token not found")
	ErrInvalidName        = errorsmod.Register(ModuleName, 1306, "invalid token name")
	ErrInvalidSymbol      = errorsmod.Register(ModuleName, 1307, "invalid token symbol")
	ErrInvalidSubdenom    = errorsmod.Register(ModuleName, 1308, "invalid token subdenom")
	ErrInvalidDecimals    = errorsmod.Register(ModuleName, 1309, "invalid token decimals")
	ErrInvalidSupply      = errorsmod.Register(ModuleName, 1310, "invalid token supply")
	ErrMaxSupplyExceeded  = errorsmod.Register(ModuleName, 1311, "maximum token supply exceeded")
	ErrMintDisabled       = errorsmod.Register(ModuleName, 1312, "token minting is disabled")
	ErrBurnDisabled       = errorsmod.Register(ModuleName, 1313, "token burning is disabled")
	ErrInvalidRecipient   = errorsmod.Register(ModuleName, 1314, "invalid recipient")
	ErrNativeDenom        = errorsmod.Register(ModuleName, 1315, "native MuCoin denom is not allowed")
	ErrInvalidSupplyModel = errorsmod.Register(ModuleName, 1316, "invalid supply model")
	ErrInvalidMintLimit   = errorsmod.Register(ModuleName, 1317, "invalid mint limit")
	ErrInvalidMintPeriod  = errorsmod.Register(ModuleName, 1318, "invalid mint period")
	ErrMintLimitExceeded  = errorsmod.Register(ModuleName, 1319, "mint limit exceeded")
	ErrInvalidReward      = errorsmod.Register(ModuleName, 1320, "invalid token reward")
	ErrDuplicateReference = errorsmod.Register(ModuleName, 1321, "token reward reference already exists")
	ErrInsufficientFunds  = errorsmod.Register(ModuleName, 1322, "insufficient reward wallet funds")
)
