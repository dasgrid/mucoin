package keeper

import (
	"bytes"
	"context"
	"strconv"
	"strings"

	"cosmossdk.io/collections"
	errorsmod "cosmossdk.io/errors"
	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"mucoin/x/mucoin/types"
)

const (
	maxCharacterLength = 10
	maxReasonLength    = 64
	maxReferenceLength = 128
)

func (k msgServer) IssueReward(
	ctx context.Context,
	msg *types.MsgIssueReward,
) (*types.MsgIssueRewardResponse, error) {
	if msg == nil {
		return nil, errorsmod.Wrap(types.ErrInvalidSigner, "empty message")
	}

	creator := strings.TrimSpace(msg.Creator)
	wallet := strings.TrimSpace(msg.Wallet)
	character := strings.TrimSpace(msg.Character)
	reason := strings.TrimSpace(msg.Reason)
	reference := strings.TrimSpace(msg.Reference)

	creatorBytes, err := k.addressCodec.StringToBytes(creator)
	if err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalidSigner, err.Error())
	}

	params, err := k.Params.Get(ctx)
	if err != nil {
		return nil, errorsmod.Wrap(err, "failed to load module parameters")
	}

	issuer := strings.TrimSpace(params.RewardIssuer)
	if issuer == "" {
		return nil, types.ErrIssuerDisabled
	}

	issuerBytes, err := k.addressCodec.StringToBytes(issuer)
	if err != nil {
		return nil, errorsmod.Wrap(types.ErrUnauthorizedIssuer, "invalid configured issuer")
	}

	if !bytes.Equal(creatorBytes, issuerBytes) {
		return nil, types.ErrUnauthorizedIssuer
	}

	if wallet == "" {
		return nil, types.ErrInvalidWallet
	}

	if _, err := k.addressCodec.StringToBytes(wallet); err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalidWallet, err.Error())
	}

	if msg.Amount == 0 {
		return nil, types.ErrInvalidAmount
	}

	if character == "" || len(character) > maxCharacterLength {
		return nil, types.ErrInvalidCharacter
	}

	if reason == "" || len(reason) > maxReasonLength {
		return nil, types.ErrInvalidReason
	}

	if reference == "" || len(reference) > maxReferenceLength {
		return nil, types.ErrInvalidReference
	}

	exists, err := k.RewardReference.Has(ctx, reference)
	if err != nil {
		return nil, errorsmod.Wrap(err, "failed to check reward reference")
	}
	if exists {
		return nil, types.ErrDuplicateReference
	}

	rewardCoins := sdk.NewCoins(
		sdk.NewCoin("umuc", sdkmath.NewIntFromUint64(msg.Amount)),
	)

	recipientAddress, err := sdk.AccAddressFromBech32(wallet)
	if err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalidWallet, err.Error())
	}

	if err := k.bankKeeper.SendCoinsFromModuleToAccount(
		ctx,
		types.ModuleName,
		recipientAddress,
		rewardCoins,
	); err != nil {
		return nil, errorsmod.Wrap(types.ErrInsufficientFunds, err.Error())
	}

	id, err := k.RewardSeq.Next(ctx)
	if err != nil {
		return nil, errorsmod.Wrap(err, "failed to allocate reward id")
	}

	sdkCtx := sdk.UnwrapSDKContext(ctx)

	reward := types.Reward{
		Id:            id,
		Wallet:        wallet,
		Character:     character,
		Amount:        msg.Amount,
		Reason:        reason,
		Reference:     reference,
		CreatedHeight: uint64(sdkCtx.BlockHeight()),
		CreatedAt:     sdkCtx.BlockTime().Unix(),
		Issuer:        creator,
	}

	if err := k.Reward.Set(ctx, id, reward); err != nil {
		return nil, errorsmod.Wrap(err, "failed to store reward")
	}

	if err := k.RewardReference.Set(ctx, reference, id); err != nil {
		return nil, errorsmod.Wrap(err, "failed to store reward reference")
	}

	if err := k.RewardByWallet.Set(
		ctx,
		collections.Join(wallet, id),
	); err != nil {
		return nil, errorsmod.Wrap(err, "failed to store reward wallet index")
	}

	if err := k.RewardByCharacter.Set(
		ctx,
		collections.Join(character, id),
	); err != nil {
		return nil, errorsmod.Wrap(err, "failed to store reward character index")
	}

	sdkCtx.EventManager().EmitEvent(
		sdk.NewEvent(
			"reward_issued",
			sdk.NewAttribute("reward_id", strconv.FormatUint(id, 10)),
			sdk.NewAttribute("wallet", wallet),
			sdk.NewAttribute("character", character),
			sdk.NewAttribute("amount", strconv.FormatUint(msg.Amount, 10)),
			sdk.NewAttribute("reason", reason),
			sdk.NewAttribute("reference", reference),
			sdk.NewAttribute("issuer", creator),
		),
	)

	return &types.MsgIssueRewardResponse{Id: id}, nil
}
