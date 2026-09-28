package keeper

import (
	"context"

	"mucoin/x/server/types"
)

// GetServer returns a registered server by ID.
//
// This method is intentionally read-only so other modules can depend on
// x/server without receiving direct access to its collections.
func (k Keeper) GetServer(
	ctx context.Context,
	id uint64,
) (types.Server, error) {
	return k.Server.Get(ctx, id)
}
