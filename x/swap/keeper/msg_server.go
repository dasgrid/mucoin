package keeper

import "mucoin/x/swap/types"

type msgServer struct {
	Keeper
}

func NewMsgServerImpl(
	keeper Keeper,
) types.MsgServer {
	return &msgServer{
		Keeper: keeper,
	}
}
