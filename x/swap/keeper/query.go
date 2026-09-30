package keeper

import "mucoin/x/swap/types"

var _ types.QueryServer = queryServer{}

func NewQueryServerImpl(
	k Keeper,
) types.QueryServer {
	return queryServer{
		k: k,
	}
}

type queryServer struct {
	k Keeper
}
