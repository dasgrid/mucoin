package keeper

import (
	"bytes"
	"context"
	"errors"
	"strconv"
	"strings"

	"cosmossdk.io/collections"
	errorsmod "cosmossdk.io/errors"
	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"

	servertypes "mucoin/x/server/types"
	"mucoin/x/servertoken/types"
)

func (k Keeper) rewardServer(ctx context.Context, serverID uint64) (servertypes.Server, error) {
	server, err := k.serverKeeper.GetServer(ctx, serverID)
	if errors.Is(err, collections.ErrNotFound) {
		return servertypes.Server{}, errorsmod.Wrapf(types.ErrServerNotFound, "server %d not found", serverID)
	}

	return server, err
}

// SetRewardWallet lets the server owner choose the wallet that pays token
// rewards. An empty wallet revokes the authorization.
func (k msgServer) SetRewardWallet(
	ctx context.Context,
	req *types.MsgSetRewardWallet,
) (*types.MsgSetRewardWalletResponse, error) {
	if req == nil {
		return nil, errorsmod.Wrap(types.ErrInvalidSigner, "nil request")
	}

	creator, err := k.addressCodec.StringToBytes(strings.TrimSpace(req.Creator))
	if err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalidSigner, err.Error())
	}

	server, err := k.rewardServer(ctx, req.ServerId)
	if err != nil {
		return nil, err
	}

	owner, err := k.addressCodec.StringToBytes(strings.TrimSpace(server.Owner))
	if err != nil || !bytes.Equal(creator, owner) {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "creator is not the server owner")
	}

	wallet := strings.TrimSpace(req.Wallet)
	if wallet == "" {
		if err := k.RewardWallet.Remove(ctx, req.ServerId); err != nil {
			return nil, err
		}
	} else {
		walletBytes, err := k.addressCodec.StringToBytes(wallet)
		if err != nil {
			return nil, errorsmod.Wrap(types.ErrInvalidRecipient, "invalid reward wallet address")
		}

		// Store the canonical encoding.
		wallet, err = k.addressCodec.BytesToString(walletBytes)
		if err != nil {
			return nil, err
		}

		if err := k.RewardWallet.Set(ctx, req.ServerId, wallet); err != nil {
			return nil, err
		}
	}

	sdk.UnwrapSDKContext(ctx).EventManager().EmitEvent(sdk.NewEvent(
		"server_reward_wallet_set",
		sdk.NewAttribute("server_id", strconv.FormatUint(req.ServerId, 10)),
		sdk.NewAttribute("wallet", wallet),
	))

	return &types.MsgSetRewardWalletResponse{}, nil
}

// IssueTokenReward pays a reward from the server's authorized reward wallet.
// The reference can be used only once per server, so a retry never pays twice.
func (k msgServer) IssueTokenReward(
	ctx context.Context,
	req *types.MsgIssueTokenReward,
) (*types.MsgIssueTokenRewardResponse, error) {
	if req == nil {
		return nil, errorsmod.Wrap(types.ErrInvalidSigner, "nil request")
	}

	creator, err := k.addressCodec.StringToBytes(strings.TrimSpace(req.Creator))
	if err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalidSigner, err.Error())
	}

	server, err := k.rewardServer(ctx, req.ServerId)
	if err != nil {
		return nil, err
	}

	if server.Status != servertypes.ServerStatus_SERVER_STATUS_ACTIVE {
		return nil, errorsmod.Wrapf(types.ErrServerNotActive, "server %d is not active", req.ServerId)
	}

	payer, err := k.RewardWallet.Get(ctx, req.ServerId)
	if errors.Is(err, collections.ErrNotFound) {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "server has no reward wallet")
	}
	if err != nil {
		return nil, err
	}

	payerBytes, err := k.addressCodec.StringToBytes(payer)
	if err != nil || !bytes.Equal(creator, payerBytes) {
		return nil, errorsmod.Wrap(types.ErrUnauthorized, "creator is not the server reward wallet")
	}

	recipient, err := k.addressCodec.StringToBytes(strings.TrimSpace(req.Wallet))
	if err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalidRecipient, "invalid recipient address")
	}
	if k.bankKeeper.BlockedAddr(recipient) {
		return nil, errorsmod.Wrap(types.ErrInvalidRecipient, "recipient cannot receive funds")
	}

	wallet, err := k.addressCodec.BytesToString(recipient)
	if err != nil {
		return nil, err
	}

	character := strings.TrimSpace(req.Character)
	reason := strings.TrimSpace(req.Reason)
	reference := strings.TrimSpace(req.Reference)
	if err := types.ValidateRewardMetadata(character, reason, reference); err != nil {
		return nil, err
	}

	amount, ok := sdkmath.NewIntFromString(strings.TrimSpace(req.Amount))
	if !ok || !amount.IsPositive() {
		return nil, errorsmod.Wrap(types.ErrInvalidReward, "amount must be a positive integer")
	}

	referenceKey := collections.Join(req.ServerId, reference)
	exists, err := k.TokenRewardReference.Has(ctx, referenceKey)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, types.ErrDuplicateReference
	}

	coin, err := k.serverTokenCoin(ctx, req.ServerId, amount)
	if err != nil {
		return nil, err
	}

	if err := k.bankKeeper.SendCoins(ctx, payerBytes, recipient, sdk.NewCoins(coin)); err != nil {
		return nil, errorsmod.Wrap(types.ErrInsufficientFunds, err.Error())
	}

	id, err := k.TokenRewardSeq.Next(ctx)
	if err != nil {
		return nil, err
	}

	sdkCtx := sdk.UnwrapSDKContext(ctx)
	reward := types.TokenReward{
		Id:            id,
		ServerId:      req.ServerId,
		Wallet:        wallet,
		Character:     character,
		Denom:         coin.Denom,
		Amount:        coin.Amount.String(),
		Reason:        reason,
		Reference:     reference,
		Payer:         payer,
		CreatedHeight: uint64(sdkCtx.BlockHeight()),
		CreatedAt:     sdkCtx.BlockTime().Unix(),
	}

	if err := k.storeTokenReward(ctx, reward); err != nil {
		return nil, err
	}

	sdkCtx.EventManager().EmitEvent(sdk.NewEvent(
		"token_reward_issued",
		sdk.NewAttribute("reward_id", strconv.FormatUint(id, 10)),
		sdk.NewAttribute("server_id", strconv.FormatUint(req.ServerId, 10)),
		sdk.NewAttribute("wallet", wallet),
		sdk.NewAttribute("character", character),
		sdk.NewAttribute("denom", reward.Denom),
		sdk.NewAttribute("amount", reward.Amount),
		sdk.NewAttribute("reason", reason),
		sdk.NewAttribute("reference", reference),
		sdk.NewAttribute("payer", payer),
	))

	return &types.MsgIssueTokenRewardResponse{Id: id}, nil
}

// storeTokenReward writes a reward and all its indexes.
func (k Keeper) storeTokenReward(ctx context.Context, reward types.TokenReward) error {
	if err := k.TokenReward.Set(ctx, reward.Id, reward); err != nil {
		return err
	}

	if err := k.TokenRewardReference.Set(
		ctx,
		collections.Join(reward.ServerId, reward.Reference),
		reward.Id,
	); err != nil {
		return err
	}

	if err := k.TokenRewardByServer.Set(ctx, collections.Join(reward.ServerId, reward.Id)); err != nil {
		return err
	}

	return k.TokenRewardByWallet.Set(ctx, collections.Join(reward.Wallet, reward.Id))
}
