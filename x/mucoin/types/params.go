package types

import (
	"fmt"
	"strings"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

// NewParams crea los parámetros del módulo.
func NewParams(rewardIssuer ...string) Params {
	issuer := ""
	if len(rewardIssuer) > 0 {
		issuer = rewardIssuer[0]
	}

	return Params{
		RewardIssuer: strings.TrimSpace(issuer),
	}
}

// DefaultParams deja la emisión deshabilitada hasta configurar una wallet.
func DefaultParams() Params {
	return NewParams("")
}

// Validate valida los parámetros del módulo.
func (p Params) Validate() error {
	issuer := strings.TrimSpace(p.RewardIssuer)

	// Vacío significa que la emisión de recompensas está deshabilitada.
	if issuer == "" {
		return nil
	}

	if _, err := sdk.AccAddressFromBech32(issuer); err != nil {
		return fmt.Errorf("invalid reward issuer address: %w", err)
	}

	return nil
}
