package keeper

import (
	"context"
	"strings"

	"cosmossdk.io/collections"
	errorsmod "cosmossdk.io/errors"

	"mucoin/x/nft/types"
)

// Redeeming takes two steps so that the item and the NFT never exist at the
// same time. The owner can cancel only until the server accepts, and the server
// must deliver the item only after its acceptance is final.

func (k msgServer) RequestRedeem(ctx context.Context, req *types.MsgRequestRedeem) (*types.MsgRequestRedeemResponse, error) {
	nft, err := k.owned(ctx, req.Creator, req.NftId, types.NFT_STATUS_OWNED)
	if err != nil {
		return nil, err
	}
	collection, err := k.getCollection(ctx, nft.CollectionId)
	if err != nil {
		return nil, err
	}
	if !collection.Redeemable {
		return nil, errorsmod.Wrapf(types.ErrNotRedeemable, "collection %d", collection.Id)
	}
	character := strings.TrimSpace(req.Character)
	if err := types.ValidateText("character", character, types.MaxCharacterLength, true); err != nil {
		return nil, err
	}

	nft.Status = types.NFT_STATUS_REDEEMING
	nft.RedeemCharacter = character
	if err := k.Nft.Set(ctx, nft.Id, nft); err != nil {
		return nil, err
	}
	if err := k.Redeeming.Set(ctx, collections.Join(nft.ServerId, nft.Id)); err != nil {
		return nil, err
	}
	emit(ctx, "nft_redeem_requested", "nft_id", id(nft.Id), "server_id", id(nft.ServerId), "owner", nft.Owner, "character", character)

	return &types.MsgRequestRedeemResponse{}, nil
}

// releaseRedeem ends a request and leaves the NFT free in its wallet.
func (k Keeper) releaseRedeem(ctx context.Context, nft types.Nft) error {
	nft.Status = types.NFT_STATUS_OWNED
	nft.RedeemCharacter = ""
	if err := k.Redeeming.Remove(ctx, collections.Join(nft.ServerId, nft.Id)); err != nil {
		return err
	}

	return k.Nft.Set(ctx, nft.Id, nft)
}

func (k msgServer) CancelRedeem(ctx context.Context, req *types.MsgCancelRedeem) (*types.MsgCancelRedeemResponse, error) {
	nft, err := k.owned(ctx, req.Creator, req.NftId, types.NFT_STATUS_REDEEMING)
	if err != nil {
		return nil, err
	}
	if err := k.releaseRedeem(ctx, nft); err != nil {
		return nil, err
	}
	emit(ctx, "nft_redeem_canceled", "nft_id", id(nft.Id), "server_id", id(nft.ServerId), "owner", nft.Owner)

	return &types.MsgCancelRedeemResponse{}, nil
}

// pendingRedeem loads a request that the signer can answer. Suspended servers
// can still answer, so players are able to recover their items.
func (k Keeper) pendingRedeem(ctx context.Context, creator string, nftID uint64) (types.Nft, error) {
	nft, err := k.getNft(ctx, nftID)
	if err != nil {
		return types.Nft{}, err
	}
	if _, err := k.authorize(ctx, creator, nft.ServerId, true); err != nil {
		return types.Nft{}, err
	}
	if nft.Status != types.NFT_STATUS_REDEEMING {
		return types.Nft{}, errorsmod.Wrapf(types.ErrInvalidStatus, "nft %d has no pending request", nftID)
	}

	return nft, nil
}

func (k msgServer) AcceptRedeem(ctx context.Context, req *types.MsgAcceptRedeem) (*types.MsgAcceptRedeemResponse, error) {
	nft, err := k.pendingRedeem(ctx, req.Creator, req.NftId)
	if err != nil {
		return nil, err
	}
	collection, err := k.getCollection(ctx, nft.CollectionId)
	if err != nil {
		return nil, err
	}

	if err := k.Redeeming.Remove(ctx, collections.Join(nft.ServerId, nft.Id)); err != nil {
		return nil, err
	}
	if err := k.NftByOwner.Remove(ctx, collections.Join(nft.Owner, nft.Id)); err != nil {
		return nil, err
	}
	// The item can become a new NFT later.
	if err := k.NftItemSerial.Remove(ctx, collections.Join(nft.ServerId, nft.ItemSerial)); err != nil {
		return nil, err
	}
	nft.Status = types.NFT_STATUS_REDEEMED
	if err := k.Nft.Set(ctx, nft.Id, nft); err != nil {
		return nil, err
	}
	collection.Redeemed++
	if err := k.Collection.Set(ctx, collection.Id, collection); err != nil {
		return nil, err
	}
	emit(ctx, "nft_redeemed",
		"nft_id", id(nft.Id), "server_id", id(nft.ServerId), "owner", nft.Owner,
		"character", nft.RedeemCharacter, "item_serial", nft.ItemSerial)

	return &types.MsgAcceptRedeemResponse{}, nil
}

func (k msgServer) RejectRedeem(ctx context.Context, req *types.MsgRejectRedeem) (*types.MsgRejectRedeemResponse, error) {
	nft, err := k.pendingRedeem(ctx, req.Creator, req.NftId)
	if err != nil {
		return nil, err
	}
	reason := strings.TrimSpace(req.Reason)
	if err := types.ValidateText("reason", reason, types.MaxReasonLength, true); err != nil {
		return nil, err
	}
	if err := k.releaseRedeem(ctx, nft); err != nil {
		return nil, err
	}
	emit(ctx, "nft_redeem_rejected", "nft_id", id(nft.Id), "server_id", id(nft.ServerId), "owner", nft.Owner, "reason", reason)

	return &types.MsgRejectRedeemResponse{}, nil
}
