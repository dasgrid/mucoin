package types

import errorsmod "cosmossdk.io/errors"

// Errores propios del módulo x/mucoin.
var (
	ErrInvalidSigner      = errorsmod.Register(ModuleName, 1100, "invalid signer")
	ErrUnauthorizedIssuer = errorsmod.Register(ModuleName, 1101, "unauthorized reward issuer")
	ErrIssuerDisabled     = errorsmod.Register(ModuleName, 1102, "reward issuance is disabled")
	ErrInvalidWallet      = errorsmod.Register(ModuleName, 1103, "invalid reward wallet")
	ErrInvalidAmount      = errorsmod.Register(ModuleName, 1104, "reward amount must be greater than zero")
	ErrInvalidCharacter   = errorsmod.Register(ModuleName, 1105, "invalid character")
	ErrInvalidReason      = errorsmod.Register(ModuleName, 1106, "invalid reward reason")
	ErrInvalidReference   = errorsmod.Register(ModuleName, 1107, "invalid reward reference")
	ErrDuplicateReference = errorsmod.Register(ModuleName, 1108, "reward reference already exists")
	ErrInsufficientFunds  = errorsmod.Register(ModuleName, 1109, "insufficient reward pool funds")
	ErrRewardTooLarge     = errorsmod.Register(ModuleName, 1110, "reward exceeds the maximum amount")
	ErrDailyLimitExceeded = errorsmod.Register(ModuleName, 1111, "daily reward limit exceeded")
)
