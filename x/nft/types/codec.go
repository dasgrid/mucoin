package types

import (
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/msgservice"
)

func RegisterInterfaces(registrar codectypes.InterfaceRegistry) {
	registrar.RegisterImplementations(
		(*sdk.Msg)(nil),
		&MsgUpdateParams{},
		&MsgSetIssuer{},
		&MsgCreateCollection{},
		&MsgSetCollectionPaused{},
		&MsgMint{},
		&MsgTransfer{},
		&MsgList{},
		&MsgCancelListing{},
		&MsgBuy{},
		&MsgRequestRedeem{},
		&MsgCancelRedeem{},
		&MsgAcceptRedeem{},
		&MsgRejectRedeem{},
	)

	msgservice.RegisterMsgServiceDesc(registrar, &_Msg_serviceDesc)
}
