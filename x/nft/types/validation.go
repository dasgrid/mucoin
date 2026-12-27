package types

import (
	"encoding/hex"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	errorsmod "cosmossdk.io/errors"
	sdkmath "cosmossdk.io/math"
)

const (
	MaxNameLength        = 64
	MaxDescriptionLength = 512
	MaxURILength         = 256
	MaxAttributes        = 32
	MaxAttributeKey      = 32
	MaxAttributeValue    = 96
	MaxItemSerialLength  = 64
	MaxReferenceLength   = 128
	MaxCharacterLength   = 32
	MaxReasonLength      = 128

	// BasisPoints is the denominator of every percentage of the module.
	BasisPoints = 10_000

	// maxPriceBits keeps price arithmetic far from the 256 bit limit.
	maxPriceBits = 128
)

// DefaultParams returns the default module parameters: 1% network fee on umuc
// sales and royalties of up to 10%.
func DefaultParams() Params {
	return Params{MarketFeeBps: 100, MaxRoyaltyBps: 1000}
}

// Validate keeps the seller with at least half of every sale.
func (p Params) Validate() error {
	if uint64(p.MarketFeeBps)+uint64(p.MaxRoyaltyBps) > BasisPoints/2 {
		return fmt.Errorf("market fee and maximum royalty must not exceed 50%% together")
	}

	return nil
}

// ValidateText accepts trimmed, printable UTF-8 text.
func ValidateText(field, value string, maxLength int, required bool) error {
	if value == "" {
		if required {
			return errorsmod.Wrapf(ErrInvalidRequest, "%s cannot be empty", field)
		}

		return nil
	}

	if len(value) > maxLength ||
		value != strings.TrimSpace(value) ||
		!utf8.ValidString(value) ||
		strings.ContainsFunc(value, func(r rune) bool { return !unicode.IsPrint(r) }) {
		return errorsmod.Wrapf(
			ErrInvalidRequest,
			"%s must be printable text of up to %d bytes without surrounding spaces",
			field,
			maxLength,
		)
	}

	return nil
}

// Validate checks the collection text fields.
func (c Collection) Validate() error {
	if err := ValidateText("name", c.Name, MaxNameLength, true); err != nil {
		return err
	}

	return ValidateText("description", c.Description, MaxDescriptionLength, false)
}

// Validate checks the descriptive fields of an NFT.
func (n Nft) Validate() error {
	for _, field := range []struct {
		name, value string
		max         int
		required    bool
	}{
		{"name", n.Name, MaxNameLength, true},
		{"image uri", n.ImageUri, MaxURILength, false},
		{"item serial", n.ItemSerial, MaxItemSerialLength, false},
		{"reference", n.Reference, MaxReferenceLength, true},
	} {
		if err := ValidateText(field.name, field.value, field.max, field.required); err != nil {
			return err
		}
	}

	if n.ImageUri != "" &&
		!strings.HasPrefix(n.ImageUri, "https://") &&
		!strings.HasPrefix(n.ImageUri, "ipfs://") {
		return errorsmod.Wrap(ErrInvalidRequest, "image uri must start with https:// or ipfs://")
	}

	if n.ImageHash != "" {
		hash, err := hex.DecodeString(n.ImageHash)
		if err != nil || len(hash) != 32 || n.ImageHash != strings.ToLower(n.ImageHash) {
			return errorsmod.Wrap(ErrInvalidRequest, "image hash must be a lowercase SHA-256")
		}
	}

	if len(n.Attributes) > MaxAttributes {
		return errorsmod.Wrapf(ErrInvalidRequest, "an nft can have up to %d attributes", MaxAttributes)
	}

	keys := make(map[string]bool, len(n.Attributes))
	for _, attribute := range n.Attributes {
		if err := ValidateText("attribute key", attribute.Key, MaxAttributeKey, true); err != nil {
			return err
		}
		if err := ValidateText("attribute value", attribute.Value, MaxAttributeValue, true); err != nil {
			return err
		}
		if keys[attribute.Key] {
			return errorsmod.Wrapf(ErrInvalidRequest, "attribute %q is repeated", attribute.Key)
		}
		keys[attribute.Key] = true
	}

	return nil
}

// ParsePrice parses a positive price in base units.
func ParsePrice(value string) (sdkmath.Int, error) {
	price, ok := sdkmath.NewIntFromString(value)
	if !ok || !price.IsPositive() || price.BigInt().BitLen() > maxPriceBits {
		return sdkmath.Int{}, errorsmod.Wrapf(ErrInvalidPrice, "%q", value)
	}

	return price, nil
}
