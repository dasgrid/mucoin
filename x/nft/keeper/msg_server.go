package keeper

import (
	"bytes"
	"context"
	"errors"
	"strconv"
	"strings"

	"cosmossdk.io/collections"
	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"

	servertypes "mucoin/x/server/types"

	"mucoin/x/nft/types"
)

type msgServer struct {
	types.UnimplementedMsgServer

	Keeper
}

var _ types.MsgServer = (*msgServer)(nil)

func NewMsgServerImpl(keeper Keeper) types.MsgServer {
	return &msgServer{Keeper: keeper}
}

func id(value uint64) string { return strconv.FormatUint(value, 10) }

func emit(ctx context.Context, name string, keyValues ...string) {
	event := sdk.NewEvent(name)
	for i := 0; i+1 < len(keyValues); i += 2 {
		event = event.AppendAttributes(sdk.NewAttribute(keyValues[i], keyValues[i+1]))
	}
	sdk.UnwrapSDKContext(ctx).EventManager().EmitEvent(event)
}

// canonical returns the address bytes and their canonical text.
func (k Keeper) canonical(value string) ([]byte, string, error) {
	address, err := k.addressCodec.StringToBytes(strings.TrimSpace(value))
	if err != nil {
		return nil, "", err
	}
	text, err := k.addressCodec.BytesToString(address)

	return address, text, err
}

func (k Keeper) signer(value string) ([]byte, string, error) {
	address, text, err := k.canonical(value)
	if err != nil {
		return nil, "", errorsmod.Wrap(types.ErrInvalidSigner, err.Error())
	}

	return address, text, nil
}

func (k Keeper) recipient(value string) (string, error) {
	address, text, err := k.canonical(value)
	if err != nil {
		return "", errorsmod.Wrap(types.ErrInvalidRecipient, "invalid address")
	}
	if k.bankKeeper.BlockedAddr(address) {
		return "", errorsmod.Wrap(types.ErrInvalidRecipient, "this address cannot receive nfts")
	}

	return text, nil
}

func (k Keeper) getServer(ctx context.Context, serverID uint64) (servertypes.Server, error) {
	server, err := k.serverKeeper.GetServer(ctx, serverID)
	if errors.Is(err, collections.ErrNotFound) {
		return servertypes.Server{}, errorsmod.Wrapf(types.ErrServerNotFound, "server %d", serverID)
	}

	return server, err
}

// authorize requires the server owner or, when allowed, its issuer wallet.
func (k Keeper) authorize(ctx context.Context, creator string, serverID uint64, allowIssuer bool) (servertypes.Server, error) {
	signer, text, err := k.signer(creator)
	if err != nil {
		return servertypes.Server{}, err
	}
	server, err := k.getServer(ctx, serverID)
	if err != nil {
		return servertypes.Server{}, err
	}
	owner, _, err := k.canonical(server.Owner)
	if err != nil {
		return servertypes.Server{}, err
	}
	if bytes.Equal(signer, owner) {
		return server, nil
	}
	if allowIssuer {
		issuer, err := k.Issuer.Get(ctx, serverID)
		if err != nil && !errors.Is(err, collections.ErrNotFound) {
			return servertypes.Server{}, err
		}
		if err == nil && issuer == text {
			return server, nil
		}
	}

	return servertypes.Server{}, errorsmod.Wrapf(types.ErrUnauthorized, "signer does not manage server %d", serverID)
}

func requireActive(server servertypes.Server) error {
	if server.Status != servertypes.ServerStatus_SERVER_STATUS_ACTIVE {
		return errorsmod.Wrapf(types.ErrServerNotActive, "server %d", server.Id)
	}

	return nil
}

// owned loads an NFT that belongs to the signer and has the given status.
func (k Keeper) owned(ctx context.Context, creator string, nftID uint64, status types.NftStatus) (types.Nft, error) {
	_, signer, err := k.signer(creator)
	if err != nil {
		return types.Nft{}, err
	}
	nft, err := k.getNft(ctx, nftID)
	if err != nil {
		return types.Nft{}, err
	}
	if nft.Owner != signer || nft.Status == types.NFT_STATUS_REDEEMED {
		return types.Nft{}, errorsmod.Wrapf(types.ErrUnauthorized, "signer does not own nft %d", nftID)
	}
	if nft.Status != status {
		return types.Nft{}, errorsmod.Wrapf(types.ErrInvalidStatus, "nft %d is %s", nftID, nft.Status)
	}

	return nft, nil
}

func (k msgServer) UpdateParams(ctx context.Context, req *types.MsgUpdateParams) (*types.MsgUpdateParamsResponse, error) {
	signer, _, err := k.signer(req.Authority)
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(signer, k.authority) {
		return nil, types.ErrUnauthorized
	}
	if err := req.Params.Validate(); err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalidRequest, err.Error())
	}

	return &types.MsgUpdateParamsResponse{}, k.Params.Set(ctx, req.Params)
}

func (k msgServer) SetIssuer(ctx context.Context, req *types.MsgSetIssuer) (*types.MsgSetIssuerResponse, error) {
	if _, err := k.authorize(ctx, req.Creator, req.ServerId, false); err != nil {
		return nil, err
	}

	wallet := ""
	if strings.TrimSpace(req.Wallet) == "" {
		if err := k.Issuer.Remove(ctx, req.ServerId); err != nil {
			return nil, err
		}
	} else {
		var err error
		if wallet, err = k.recipient(req.Wallet); err != nil {
			return nil, err
		}
		if err := k.Issuer.Set(ctx, req.ServerId, wallet); err != nil {
			return nil, err
		}
	}
	emit(ctx, "nft_issuer_set", "server_id", id(req.ServerId), "wallet", wallet)

	return &types.MsgSetIssuerResponse{}, nil
}

func (k msgServer) CreateCollection(ctx context.Context, req *types.MsgCreateCollection) (*types.MsgCreateCollectionResponse, error) {
	server, err := k.authorize(ctx, req.Creator, req.ServerId, false)
	if err != nil {
		return nil, err
	}
	if err := requireActive(server); err != nil {
		return nil, err
	}
	params, err := k.Params.Get(ctx)
	if err != nil {
		return nil, err
	}
	if req.RoyaltyBps > params.MaxRoyaltyBps {
		return nil, errorsmod.Wrapf(types.ErrInvalidRequest, "royalty exceeds the maximum of %d basis points", params.MaxRoyaltyBps)
	}

	collection := types.Collection{
		ServerId:      req.ServerId,
		Name:          strings.TrimSpace(req.Name),
		Description:   strings.TrimSpace(req.Description),
		MaxSupply:     req.MaxSupply,
		RoyaltyBps:    req.RoyaltyBps,
		Redeemable:    req.Redeemable,
		CreatedHeight: uint64(sdk.UnwrapSDKContext(ctx).BlockHeight()),
	}
	if err := collection.Validate(); err != nil {
		return nil, err
	}

	last, err := k.CollectionSeq.Next(ctx)
	if err != nil {
		return nil, err
	}
	collection.Id = last + 1
	if err := k.Collection.Set(ctx, collection.Id, collection); err != nil {
		return nil, err
	}
	if err := k.CollectionByServer.Set(ctx, collections.Join(collection.ServerId, collection.Id)); err != nil {
		return nil, err
	}
	emit(ctx, "nft_collection_created", "collection_id", id(collection.Id), "server_id", id(collection.ServerId), "name", collection.Name)

	return &types.MsgCreateCollectionResponse{Id: collection.Id}, nil
}

func (k msgServer) SetCollectionPaused(ctx context.Context, req *types.MsgSetCollectionPaused) (*types.MsgSetCollectionPausedResponse, error) {
	collection, err := k.getCollection(ctx, req.CollectionId)
	if err != nil {
		return nil, err
	}
	if _, err := k.authorize(ctx, req.Creator, collection.ServerId, false); err != nil {
		return nil, err
	}
	collection.Paused = req.Paused
	if err := k.Collection.Set(ctx, collection.Id, collection); err != nil {
		return nil, err
	}
	emit(ctx, "nft_collection_paused", "collection_id", id(collection.Id), "paused", strconv.FormatBool(req.Paused))

	return &types.MsgSetCollectionPausedResponse{}, nil
}

func (k msgServer) Mint(ctx context.Context, req *types.MsgMint) (*types.MsgMintResponse, error) {
	collection, err := k.getCollection(ctx, req.CollectionId)
	if err != nil {
		return nil, err
	}
	server, err := k.authorize(ctx, req.Creator, collection.ServerId, true)
	if err != nil {
		return nil, err
	}
	if err := requireActive(server); err != nil {
		return nil, err
	}
	if collection.Paused {
		return nil, errorsmod.Wrapf(types.ErrCollectionPaused, "collection %d", collection.Id)
	}
	if collection.MaxSupply != 0 && collection.Minted >= collection.MaxSupply {
		return nil, errorsmod.Wrapf(types.ErrMaxSupply, "collection %d", collection.Id)
	}
	owner, err := k.recipient(req.Recipient)
	if err != nil {
		return nil, err
	}

	sdkCtx := sdk.UnwrapSDKContext(ctx)
	nft := types.Nft{
		CollectionId:  collection.Id,
		ServerId:      collection.ServerId,
		Edition:       collection.Minted + 1,
		Owner:         owner,
		Status:        types.NFT_STATUS_OWNED,
		Name:          strings.TrimSpace(req.Name),
		ImageUri:      strings.TrimSpace(req.ImageUri),
		ImageHash:     strings.TrimSpace(req.ImageHash),
		Attributes:    req.Attributes,
		ItemSerial:    strings.TrimSpace(req.ItemSerial),
		Reference:     strings.TrimSpace(req.Reference),
		CreatedHeight: uint64(sdkCtx.BlockHeight()),
		CreatedAt:     sdkCtx.BlockTime().Unix(),
	}
	if err := nft.Validate(); err != nil {
		return nil, err
	}
	// A redeemable NFT stands for one game item, so it must identify it.
	if collection.Redeemable != (nft.ItemSerial != "") {
		return nil, errorsmod.Wrap(types.ErrInvalidRequest, "item serial is required in redeemable collections and forbidden in the others")
	}

	if used, err := k.NftReference.Has(ctx, collections.Join(nft.ServerId, nft.Reference)); err != nil {
		return nil, err
	} else if used {
		return nil, errorsmod.Wrap(types.ErrDuplicateReference, nft.Reference)
	}
	if nft.ItemSerial != "" {
		if used, err := k.NftItemSerial.Has(ctx, collections.Join(nft.ServerId, nft.ItemSerial)); err != nil {
			return nil, err
		} else if used {
			return nil, errorsmod.Wrap(types.ErrDuplicateItemSerial, nft.ItemSerial)
		}
	}

	last, err := k.NftSeq.Next(ctx)
	if err != nil {
		return nil, err
	}
	nft.Id = last + 1
	collection.Minted++
	if err := k.Collection.Set(ctx, collection.Id, collection); err != nil {
		return nil, err
	}
	if err := k.Nft.Set(ctx, nft.Id, nft); err != nil {
		return nil, err
	}
	if err := k.indexNft(ctx, nft); err != nil {
		return nil, err
	}
	emit(ctx, "nft_minted",
		"nft_id", id(nft.Id), "collection_id", id(collection.Id), "server_id", id(nft.ServerId),
		"edition", id(nft.Edition), "owner", nft.Owner, "reference", nft.Reference, "item_serial", nft.ItemSerial)

	return &types.MsgMintResponse{Id: nft.Id, Edition: nft.Edition}, nil
}

func (k msgServer) Transfer(ctx context.Context, req *types.MsgTransfer) (*types.MsgTransferResponse, error) {
	nft, err := k.owned(ctx, req.Creator, req.NftId, types.NFT_STATUS_OWNED)
	if err != nil {
		return nil, err
	}
	recipient, err := k.recipient(req.Recipient)
	if err != nil {
		return nil, err
	}
	if recipient == nft.Owner {
		return nil, errorsmod.Wrap(types.ErrInvalidRecipient, "the recipient already owns the nft")
	}
	if err := k.changeOwner(ctx, nft, recipient); err != nil {
		return nil, err
	}
	emit(ctx, "nft_transferred", "nft_id", id(nft.Id), "from", nft.Owner, "to", recipient)

	return &types.MsgTransferResponse{}, nil
}
