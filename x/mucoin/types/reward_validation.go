package types

import "strings"

const (
	MaxRewardCharacterLength = 10
	MaxRewardReasonLength    = 64
	MaxRewardReferenceLength = 128
)

// ValidateRewardMetadata validates the non-address fields shared by
// MsgIssueReward and imported reward state.
func ValidateRewardMetadata(
	character string,
	amount uint64,
	reason string,
	reference string,
) error {
	character = strings.TrimSpace(character)
	reason = strings.TrimSpace(reason)
	reference = strings.TrimSpace(reference)

	if amount == 0 {
		return ErrInvalidAmount
	}

	if character == "" || len(character) > MaxRewardCharacterLength {
		return ErrInvalidCharacter
	}

	if reason == "" || len(reason) > MaxRewardReasonLength {
		return ErrInvalidReason
	}

	if reference == "" || len(reference) > MaxRewardReferenceLength {
		return ErrInvalidReference
	}

	return nil
}
