package keeper

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	errorsmod "cosmossdk.io/errors"
	sdkmath "cosmossdk.io/math"

	"mucoin/x/servertoken/types"
)

const (
	minTokenNameLength     = 2
	maxTokenNameLength     = 32
	maxTokenSymbolLength   = 8
	minTokenSubdenomLength = 3
	maxTokenSubdenomLength = 32
)

var (
	tokenSymbolPattern   = regexp.MustCompile(`^[A-Z][A-Z0-9]{1,7}$`)
	tokenSubdenomPattern = regexp.MustCompile(`^[a-z][a-z0-9]{2,31}$`)
)

func isValidTokenName(name string) bool {
	for _, r := range name {
		if unicode.IsLetter(r) ||
			unicode.IsNumber(r) ||
			r == ' ' ||
			r == '-' ||
			r == '\'' {
			continue
		}

		return false
	}

	return true
}

type validatedCreateServerToken struct {
	Name              string
	Symbol            string
	Subdenom          string
	Denom             string
	MaxSupply         sdkmath.Int
	InitialSupply     sdkmath.Int
	SupplyModel       types.SupplyModel
	MintEnabled       bool
	MintLimit         sdkmath.Int
	MintPeriodSeconds uint64
}

func validateCreateServerTokenRequest(
	req *types.MsgCreateServerToken,
	params types.Params,
) (validatedCreateServerToken, error) {
	if req == nil {
		return validatedCreateServerToken{}, errorsmod.Wrap(
			types.ErrInvalidSigner,
			"nil request",
		)
	}

	if req.ServerId == 0 {
		return validatedCreateServerToken{}, errorsmod.Wrap(
			types.ErrServerNotFound,
			"server id must be greater than zero",
		)
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		return validatedCreateServerToken{}, errorsmod.Wrap(
			types.ErrInvalidName,
			"name cannot be empty",
		)
	}

	nameLength := utf8.RuneCountInString(name)
	if nameLength < minTokenNameLength || nameLength > maxTokenNameLength {
		return validatedCreateServerToken{}, errorsmod.Wrapf(
			types.ErrInvalidName,
			"name must be between %d and %d characters",
			minTokenNameLength,
			maxTokenNameLength,
		)
	}

	if !isValidTokenName(name) {
		return validatedCreateServerToken{}, errorsmod.Wrap(
			types.ErrInvalidName,
			"name may contain only letters, numbers, spaces, hyphens, or apostrophes",
		)
	}

	symbol := strings.TrimSpace(req.Symbol)
	if symbol == "" {
		return validatedCreateServerToken{}, errorsmod.Wrap(
			types.ErrInvalidSymbol,
			"symbol cannot be empty",
		)
	}

	if utf8.RuneCountInString(symbol) > maxTokenSymbolLength {
		return validatedCreateServerToken{}, errorsmod.Wrapf(
			types.ErrInvalidSymbol,
			"symbol cannot exceed %d characters",
			maxTokenSymbolLength,
		)
	}

	if !tokenSymbolPattern.MatchString(symbol) {
		return validatedCreateServerToken{}, errorsmod.Wrap(
			types.ErrInvalidSymbol,
			"symbol must be 2-8 characters, start with A-Z, and contain only A-Z or 0-9",
		)
	}

	subdenom := strings.TrimSpace(req.Subdenom)

	if !tokenSubdenomPattern.MatchString(subdenom) {
		return validatedCreateServerToken{}, errorsmod.Wrapf(
			types.ErrInvalidSubdenom,
			"subdenom must be %d-%d characters, start with a-z, and contain only a-z or 0-9",
			minTokenSubdenomLength,
			maxTokenSubdenomLength,
		)
	}

	denom, err := buildServerTokenDenom(
		req.ServerId,
		subdenom,
	)
	if err != nil {
		return validatedCreateServerToken{}, err
	}

	if req.Decimals > params.MaxDecimals {
		return validatedCreateServerToken{}, errorsmod.Wrapf(
			types.ErrInvalidDecimals,
			"decimals %d exceeds maximum %d",
			req.Decimals,
			params.MaxDecimals,
		)
	}

	maxSupply, ok := sdkmath.NewIntFromString(
		strings.TrimSpace(req.MaxSupply),
	)
	if !ok || !maxSupply.IsPositive() {
		return validatedCreateServerToken{}, errorsmod.Wrap(
			types.ErrInvalidSupply,
			"max supply must be a positive integer",
		)
	}

	initialSupply, ok := sdkmath.NewIntFromString(
		strings.TrimSpace(req.InitialSupply),
	)
	if !ok || initialSupply.IsNegative() {
		return validatedCreateServerToken{}, errorsmod.Wrap(
			types.ErrInvalidSupply,
			"initial supply must be a non-negative integer",
		)
	}

	if initialSupply.GT(maxSupply) {
		return validatedCreateServerToken{}, errorsmod.Wrapf(
			types.ErrMaxSupplyExceeded,
			"initial supply %s exceeds max supply %s",
			initialSupply.String(),
			maxSupply.String(),
		)
	}

	mintLimit := sdkmath.ZeroInt()
	mintEnabled := false

	switch req.SupplyModel {
	case types.SupplyModel_SUPPLY_MODEL_FIXED:
		if !initialSupply.Equal(maxSupply) {
			return validatedCreateServerToken{}, errorsmod.Wrap(
				types.ErrInvalidSupply,
				"fixed supply requires initial supply to equal max supply",
			)
		}

		if strings.TrimSpace(req.MintLimit) != "" &&
			strings.TrimSpace(req.MintLimit) != "0" {
			return validatedCreateServerToken{}, errorsmod.Wrap(
				types.ErrInvalidMintLimit,
				"fixed supply cannot define a mint limit",
			)
		}

		if req.MintPeriodSeconds != 0 {
			return validatedCreateServerToken{}, errorsmod.Wrap(
				types.ErrInvalidMintPeriod,
				"fixed supply cannot define a mint period",
			)
		}

		mintEnabled = false

	case types.SupplyModel_SUPPLY_MODEL_CAPPED:
		if strings.TrimSpace(req.MintLimit) != "" &&
			strings.TrimSpace(req.MintLimit) != "0" {
			return validatedCreateServerToken{}, errorsmod.Wrap(
				types.ErrInvalidMintLimit,
				"capped supply cannot define a mint limit",
			)
		}

		if req.MintPeriodSeconds != 0 {
			return validatedCreateServerToken{}, errorsmod.Wrap(
				types.ErrInvalidMintPeriod,
				"capped supply cannot define a mint period",
			)
		}

		mintEnabled = true

	case types.SupplyModel_SUPPLY_MODEL_CONTROLLED:
		mintLimitString := strings.TrimSpace(
			req.MintLimit,
		)

		parsedMintLimit, ok := sdkmath.NewIntFromString(
			mintLimitString,
		)
		if !ok || !parsedMintLimit.IsPositive() {
			return validatedCreateServerToken{}, errorsmod.Wrap(
				types.ErrInvalidMintLimit,
				"controlled supply requires a positive mint limit",
			)
		}

		if req.MintPeriodSeconds == 0 {
			return validatedCreateServerToken{}, errorsmod.Wrap(
				types.ErrInvalidMintPeriod,
				"controlled supply requires a positive mint period",
			)
		}

		mintLimit = parsedMintLimit
		mintEnabled = true

	default:
		return validatedCreateServerToken{}, errorsmod.Wrap(
			types.ErrInvalidSupplyModel,
			"supply model must be fixed, capped, or controlled",
		)
	}

	return validatedCreateServerToken{
		Name:              name,
		Symbol:            symbol,
		Subdenom:          subdenom,
		Denom:             denom,
		MaxSupply:         maxSupply,
		InitialSupply:     initialSupply,
		SupplyModel:       req.SupplyModel,
		MintEnabled:       mintEnabled,
		MintLimit:         mintLimit,
		MintPeriodSeconds: req.MintPeriodSeconds,
	}, nil
}
