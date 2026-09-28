package keeper

import "mucoin/x/servertoken/types"

type msgServer struct {
	types.UnimplementedMsgServer

	Keeper
}

var _ types.MsgServer = (*msgServer)(nil)

func NewMsgServerImpl(
	keeper Keeper,
) types.MsgServer {
	return &msgServer{
		Keeper: keeper,
	}
}
