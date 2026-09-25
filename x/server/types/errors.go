package types

import errorsmod "cosmossdk.io/errors"

var (
	ErrInvalidSigner       = errorsmod.Register(ModuleName, 1200, "invalid signer")
	ErrInvalidOwner        = errorsmod.Register(ModuleName, 1201, "invalid server owner")
	ErrInvalidName         = errorsmod.Register(ModuleName, 1202, "invalid server name")
	ErrInvalidWebsite      = errorsmod.Register(ModuleName, 1203, "invalid server website")
	ErrInvalidDiscord      = errorsmod.Register(ModuleName, 1204, "invalid server discord")
	ErrDuplicateServerName = errorsmod.Register(ModuleName, 1205, "server name already registered")
	ErrServerNotFound      = errorsmod.Register(ModuleName, 1206, "server not found")
	ErrUnauthorized        = errorsmod.Register(ModuleName, 1207, "unauthorized")
	ErrInvalidStatus       = errorsmod.Register(ModuleName, 1208, "invalid server status")
	ErrInvalidStatusChange = errorsmod.Register(ModuleName, 1209, "invalid server status transition")
	ErrInsufficientFunds   = errorsmod.Register(ModuleName, 1210, "insufficient funds for server registration")
)
