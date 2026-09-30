package types

import errorsmod "cosmossdk.io/errors"

var (
	ErrInvalidRequest = errorsmod.Register(
		ModuleName,
		1,
		"invalid request",
	)

	ErrInvalidAmount = errorsmod.Register(
		ModuleName,
		2,
		"invalid amount",
	)

	ErrServerNotActive = errorsmod.Register(
		ModuleName,
		3,
		"server is not active",
	)

	ErrUnauthorized = errorsmod.Register(
		ModuleName,
		4,
		"unauthorized",
	)

	ErrPoolAlreadyExists = errorsmod.Register(
		ModuleName,
		5,
		"pool already exists",
	)

	ErrInsufficientFunds = errorsmod.Register(
		ModuleName,
		6,
		"insufficient funds",
	)

	ErrInvalidToken = errorsmod.Register(
		ModuleName,
		7,
		"invalid server token",
	)

	ErrInvalidLiquidity = errorsmod.Register(
		ModuleName,
		8,
		"invalid initial liquidity",
	)

	ErrPoolNotFound = errorsmod.Register(
		ModuleName,
		9,
		"pool not found",
	)

	ErrSlippage = errorsmod.Register(
		ModuleName,
		10,
		"slippage limit exceeded",
	)

	ErrInsufficientShares = errorsmod.Register(
		ModuleName,
		11,
		"insufficient liquidity shares",
	)

	ErrInvalidSwapDenom = errorsmod.Register(
		ModuleName,
		12,
		"invalid swap denom",
	)

	ErrInsufficientLiquidity = errorsmod.Register(
		ModuleName,
		13,
		"insufficient pool liquidity",
	)

	ErrInsufficientProtocolFees = errorsmod.Register(
		ModuleName,
		14,
		"insufficient protocol fees",
	)
)
