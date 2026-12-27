package types

import errorsmod "cosmossdk.io/errors"

var (
	ErrInvalidSigner       = errorsmod.Register(ModuleName, 1500, "invalid signer")
	ErrUnauthorized        = errorsmod.Register(ModuleName, 1501, "unauthorized")
	ErrInvalidRequest      = errorsmod.Register(ModuleName, 1502, "invalid request")
	ErrServerNotFound      = errorsmod.Register(ModuleName, 1503, "server not found")
	ErrServerNotActive     = errorsmod.Register(ModuleName, 1504, "server is not active")
	ErrCollectionNotFound  = errorsmod.Register(ModuleName, 1505, "collection not found")
	ErrCollectionPaused    = errorsmod.Register(ModuleName, 1506, "collection is paused")
	ErrMaxSupply           = errorsmod.Register(ModuleName, 1507, "collection reached its maximum supply")
	ErrDuplicateReference  = errorsmod.Register(ModuleName, 1508, "reference already exists")
	ErrDuplicateItemSerial = errorsmod.Register(ModuleName, 1509, "item already has a live nft")
	ErrNftNotFound         = errorsmod.Register(ModuleName, 1510, "nft not found")
	ErrInvalidStatus       = errorsmod.Register(ModuleName, 1511, "nft status does not allow this operation")
	ErrInvalidRecipient    = errorsmod.Register(ModuleName, 1512, "invalid recipient")
	ErrInvalidPrice        = errorsmod.Register(ModuleName, 1513, "invalid price")
	ErrPriceMismatch       = errorsmod.Register(ModuleName, 1514, "price does not match the listing")
	ErrInsufficientFunds   = errorsmod.Register(ModuleName, 1515, "insufficient funds")
	ErrNotRedeemable       = errorsmod.Register(ModuleName, 1516, "collection is not redeemable")
)
