package keeper

import (
	"context"

	"mucoin/x/servertoken/types"
)

// GetServerToken returns the token associated with a server ID.
//
// This method is intentionally read-only so other modules can depend on
// x/servertoken without receiving direct access to its collections.
func (k Keeper) GetServerToken(
	ctx context.Context,
	serverID uint64,
) (types.ServerToken, error) {
	return k.ServerToken.Get(ctx, serverID)
}
