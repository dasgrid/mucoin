package keeper

import (
	"context"
	"errors"
	"strings"

	"cosmossdk.io/collections"
	errorsmod "cosmossdk.io/errors"
	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"

	mucointypes "mucoin/x/mucoin/types"

	"mucoin/x/nft/types"
)

func (k msgServer) List(ctx context.Context, req *types.MsgList) (*types.MsgListResponse, error) {
	nft, err := k.owned(ctx, req.Creator, req.NftId, types.NFT_STATUS_OWNED)
	if err != nil {
		return nil, err
	}
	price, err := types.ParsePrice(strings.TrimSpace(req.Price))
	if err != nil {
		return nil, err
	}

	denom := strings.TrimSpace(req.Denom)
	if denom != types.BaseDenom {
		token, err := k.serverTokenKeeper.GetServerToken(ctx, nft.ServerId)
		if err != nil && !errors.Is(err, collections.ErrNotFound) {
			return nil, err
		}
		if err != nil || denom == "" || token.Denom != denom {
			return nil, errorsmod.Wrap(types.ErrInvalidPrice, "price must be in umuc or in the token of the issuing server")
		}
	}

	listing := types.Listing{
		NftId:         nft.Id,
		ServerId:      nft.ServerId,
		Seller:        nft.Owner,
		Price:         price.String(),
		Denom:         denom,
		CreatedHeight: uint64(sdk.UnwrapSDKContext(ctx).BlockHeight()),
	}
	nft.Status = types.NFT_STATUS_LISTED
	if err := k.Nft.Set(ctx, nft.Id, nft); err != nil {
		return nil, err
	}
	if err := k.Listing.Set(ctx, nft.Id, listing); err != nil {
		return nil, err
	}
	if err := k.ListingByServer.Set(ctx, collections.Join(nft.ServerId, nft.Id)); err != nil {
		return nil, err
	}
	emit(ctx, "nft_listed", "nft_id", id(nft.Id), "seller", nft.Owner, "price", listing.Price, "denom", denom)

	return &types.MsgListResponse{}, nil
}

func (k msgServer) CancelListing(ctx context.Context, req *types.MsgCancelListing) (*types.MsgCancelListingResponse, error) {
	nft, err := k.owned(ctx, req.Creator, req.NftId, types.NFT_STATUS_LISTED)
	if err != nil {
		return nil, err
	}
	listing, err := k.Listing.Get(ctx, nft.Id)
	if err != nil {
		return nil, err
	}
	if err := k.removeListing(ctx, listing); err != nil {
		return nil, err
	}
	nft.Status = types.NFT_STATUS_OWNED
	if err := k.Nft.Set(ctx, nft.Id, nft); err != nil {
		return nil, err
	}
	emit(ctx, "nft_listing_canceled", "nft_id", id(nft.Id), "seller", nft.Owner)

	return &types.MsgCancelListingResponse{}, nil
}

// Buy pays the network fee, the royalty and the seller, and hands over the NFT
// in one operation. The buyer signs the exact price, so a seller who changes it
// cannot charge more.
func (k msgServer) Buy(ctx context.Context, req *types.MsgBuy) (*types.MsgBuyResponse, error) {
	buyer, buyerText, err := k.signer(req.Creator)
	if err != nil {
		return nil, err
	}
	nft, err := k.getNft(ctx, req.NftId)
	if err != nil {
		return nil, err
	}
	if nft.Status != types.NFT_STATUS_LISTED {
		return nil, errorsmod.Wrapf(types.ErrInvalidStatus, "nft %d is not for sale", nft.Id)
	}
	listing, err := k.Listing.Get(ctx, nft.Id)
	if err != nil {
		return nil, err
	}
	if buyerText == listing.Seller {
		return nil, errorsmod.Wrap(types.ErrInvalidRecipient, "the buyer already owns the nft")
	}
	if listing.Price != strings.TrimSpace(req.Price) || listing.Denom != strings.TrimSpace(req.Denom) {
		return nil, errorsmod.Wrapf(types.ErrPriceMismatch, "current price is %s%s", listing.Price, listing.Denom)
	}
	price, err := types.ParsePrice(listing.Price)
	if err != nil {
		return nil, err
	}
	collection, err := k.getCollection(ctx, nft.CollectionId)
	if err != nil {
		return nil, err
	}
	server, err := k.getServer(ctx, nft.ServerId)
	if err != nil {
		return nil, err
	}
	params, err := k.Params.Get(ctx)
	if err != nil {
		return nil, err
	}

	share := func(bps uint32) sdkmath.Int { return price.MulRaw(int64(bps)).QuoRaw(types.BasisPoints) }
	fee := sdkmath.ZeroInt()
	if listing.Denom == types.BaseDenom {
		fee = share(params.MarketFeeBps)
	}
	royalty := share(collection.RoyaltyBps)
	sellerAmount := price.Sub(fee).Sub(royalty)

	seller, _, err := k.canonical(listing.Seller)
	if err != nil {
		return nil, err
	}
	owner, _, err := k.canonical(server.Owner)
	if err != nil {
		return nil, err
	}
	coins := func(amount sdkmath.Int) sdk.Coins { return sdk.NewCoins(sdk.NewCoin(listing.Denom, amount)) }
	if fee.IsPositive() {
		// The reward pool was funded before it was registered as a module
		// account, so mucoin-1 holds it as a base account and the bank methods
		// that look up a module account panic. Send to its address instead.
		pool := authtypes.NewModuleAddress(mucointypes.ModuleName)
		if err := k.bankKeeper.SendCoins(ctx, buyer, pool, coins(fee)); err != nil {
			return nil, errorsmod.Wrap(types.ErrInsufficientFunds, err.Error())
		}
	}
	if royalty.IsPositive() {
		if err := k.bankKeeper.SendCoins(ctx, buyer, owner, coins(royalty)); err != nil {
			return nil, errorsmod.Wrap(types.ErrInsufficientFunds, err.Error())
		}
	}
	if err := k.bankKeeper.SendCoins(ctx, buyer, seller, coins(sellerAmount)); err != nil {
		return nil, errorsmod.Wrap(types.ErrInsufficientFunds, err.Error())
	}

	if err := k.removeListing(ctx, listing); err != nil {
		return nil, err
	}
	if err := k.changeOwner(ctx, nft, buyerText); err != nil {
		return nil, err
	}
	emit(ctx, "nft_sold",
		"nft_id", id(nft.Id), "seller", listing.Seller, "buyer", buyerText,
		"price", listing.Price, "denom", listing.Denom,
		"network_fee", fee.String(), "royalty", royalty.String())

	return &types.MsgBuyResponse{
		NetworkFee:   fee.String(),
		Royalty:      royalty.String(),
		SellerAmount: sellerAmount.String(),
	}, nil
}
