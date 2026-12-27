package types

import (
	"fmt"
	"strings"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

const (
	// DefaultMaxRewardAmount is the largest single reward: 100 MUC in umuc.
	DefaultMaxRewardAmount uint64 = 100_000_000

	// DefaultDailyRewardLimit is the total issuance allowed per UTC day:
	// 2,000 MUC in umuc.
	DefaultDailyRewardLimit uint64 = 2_000_000_000
)

// NewParams crea los parámetros del módulo con los topes por defecto.
func NewParams(rewardIssuer ...string) Params {
	issuer := ""
	if len(rewardIssuer) > 0 {
		issuer = rewardIssuer[0]
	}

	return Params{
		RewardIssuer:     strings.TrimSpace(issuer),
		MaxRewardAmount:  DefaultMaxRewardAmount,
		DailyRewardLimit: DefaultDailyRewardLimit,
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

	// Con la emisión activa los topes son obligatorios. Un MsgUpdateParams que
	// los omita se rechaza en lugar de dejar el fondo sin límite.
	if p.MaxRewardAmount == 0 {
		return fmt.Errorf("max reward amount must be greater than zero")
	}

	if p.DailyRewardLimit < p.MaxRewardAmount {
		return fmt.Errorf(
			"daily reward limit %d must not be lower than max reward amount %d",
			p.DailyRewardLimit,
			p.MaxRewardAmount,
		)
	}

	return nil
}
