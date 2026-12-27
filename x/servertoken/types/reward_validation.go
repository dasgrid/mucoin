package types

import (
	"strings"

	errorsmod "cosmossdk.io/errors"
)

const (
	MaxRewardCharacterLength = 10
	MaxRewardReasonLength    = 64
	MaxRewardReferenceLength = 128
)

// ValidateRewardMetadata validates already trimmed reward text fields. The
// limits match x/mucoin rewards.
func ValidateRewardMetadata(character, reason, reference string) error {
	for _, field := range []struct {
		name  string
		value string
		max   int
	}{
		{"character", character, MaxRewardCharacterLength},
		{"reason", reason, MaxRewardReasonLength},
		{"reference", reference, MaxRewardReferenceLength},
	} {
		if field.value == "" ||
			field.value != strings.TrimSpace(field.value) ||
			len(field.value) > field.max {
			return errorsmod.Wrapf(
				ErrInvalidReward,
				"%s must have between 1 and %d bytes",
				field.name,
				field.max,
			)
		}
	}

	return nil
}
