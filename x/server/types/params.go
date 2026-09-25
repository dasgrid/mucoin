package types

const (
	// DefaultRegistrationFee is 100 MUC expressed in umuc.
	DefaultRegistrationFee uint64 = 100_000_000
)

// NewParams creates module parameters.
func NewParams(registrationFee uint64, adminAuthority string) Params {
	return Params{
		RegistrationFee: registrationFee,
		AdminAuthority:  adminAuthority,
	}
}

// DefaultParams returns the default module parameters.
//
// AdminAuthority intentionally starts empty. Governance must explicitly
// configure the first operational server administrator.
func DefaultParams() Params {
	return NewParams(DefaultRegistrationFee, "")
}

// Validate validates module parameters.
func (p Params) Validate() error {
	// A zero fee is intentionally valid so governance can disable
	// the registration charge without requiring a software upgrade.
	//
	// AdminAuthority address validation is performed by the keeper because
	// it has access to the application's address codec.
	return nil
}
