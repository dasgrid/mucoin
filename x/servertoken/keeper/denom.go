package keeper

import (
	"fmt"
	"strconv"
	"strings"

	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"mucoin/x/servertoken/types"
)

const serverTokenDenomPrefix = "server"

// buildServerTokenDenom builds the canonical native denomination for a server.
//
// Format:
//
//	server/<server_id>/<subdenom>
func buildServerTokenDenom(
	serverID uint64,
	subdenom string,
) (string, error) {
	if serverID == 0 {
		return "", errorsmod.Wrap(
			types.ErrInvalidSubdenom,
			"server id must be greater than zero",
		)
	}

	subdenom = strings.TrimSpace(subdenom)

	if subdenom == "" {
		return "", errorsmod.Wrap(
			types.ErrInvalidSubdenom,
			"subdenom cannot be empty",
		)
	}

	// The slash is reserved as the namespace separator:
	// server/<server_id>/<subdenom>
	if strings.Contains(subdenom, "/") {
		return "", errorsmod.Wrap(
			types.ErrInvalidSubdenom,
			"subdenom cannot contain '/'",
		)
	}

	denom := strings.Join(
		[]string{
			serverTokenDenomPrefix,
			strconv.FormatUint(serverID, 10),
			subdenom,
		},
		"/",
	)

	if err := validateServerTokenDenom(denom); err != nil {
		return "", err
	}

	return denom, nil
}

// validateServerTokenDenom validates a fully constructed server-token denom.
//
// Defense in depth: x/servertoken must never operate on MuCoin's native
// denomination, even after the module receives mint/burn permissions.
func validateServerTokenDenom(
	denom string,
) error {
	denom = strings.TrimSpace(denom)

	if denom == "" {
		return errorsmod.Wrap(
			types.ErrInvalidSubdenom,
			"denom cannot be empty",
		)
	}

	if denom == types.BaseDenom {
		return errorsmod.Wrapf(
			types.ErrNativeDenom,
			"x/servertoken cannot operate on %s",
			types.BaseDenom,
		)
	}

	if err := sdk.ValidateDenom(denom); err != nil {
		return errorsmod.Wrap(
			types.ErrInvalidSubdenom,
			fmt.Sprintf("invalid denom %q: %s", denom, err),
		)
	}

	return nil
}
