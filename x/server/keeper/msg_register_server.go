package keeper

import (
	"context"
	"net/url"
	"strconv"
	"strings"

	"cosmossdk.io/collections"
	errorsmod "cosmossdk.io/errors"
	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"mucoin/x/server/types"
)

const (
	maxServerNameLength = 64
	maxWebsiteLength    = 256
	maxDiscordLength    = 128
)

func validateServerWebsite(website string) error {
	if website == "" || len(website) > maxWebsiteLength {
		return types.ErrInvalidWebsite
	}

	parsed, err := url.ParseRequestURI(website)
	if err != nil {
		return errorsmod.Wrap(types.ErrInvalidWebsite, err.Error())
	}

	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return types.ErrInvalidWebsite
	}

	if parsed.Host == "" {
		return types.ErrInvalidWebsite
	}

	return nil
}

func validateServerDiscord(discord string) error {
	// Discord is optional.
	if discord == "" {
		return nil
	}

	if len(discord) > maxDiscordLength {
		return types.ErrInvalidDiscord
	}

	parsed, err := url.ParseRequestURI(discord)
	if err != nil {
		return errorsmod.Wrap(types.ErrInvalidDiscord, err.Error())
	}

	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return types.ErrInvalidDiscord
	}

	if parsed.Host == "" {
		return types.ErrInvalidDiscord
	}

	return nil
}

func (k msgServer) RegisterServer(
	ctx context.Context,
	msg *types.MsgRegisterServer,
) (*types.MsgRegisterServerResponse, error) {
	if msg == nil {
		return nil, errorsmod.Wrap(types.ErrInvalidSigner, "empty message")
	}

	creator := strings.TrimSpace(msg.Creator)
	name := strings.TrimSpace(msg.Name)
	website := strings.TrimSpace(msg.Website)
	discord := strings.TrimSpace(msg.Discord)

	creatorBytes, err := k.addressCodec.StringToBytes(creator)
	if err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalidSigner, err.Error())
	}

	if name == "" || len(name) > maxServerNameLength {
		return nil, types.ErrInvalidName
	}

	if err := validateServerWebsite(website); err != nil {
		return nil, err
	}

	if err := validateServerDiscord(discord); err != nil {
		return nil, err
	}

	normalizedName := types.NormalizeServerName(name)

	exists, err := k.ServerByName.Has(ctx, normalizedName)
	if err != nil {
		return nil, errorsmod.Wrap(err, "failed to check server name")
	}

	if exists {
		return nil, types.ErrDuplicateServerName
	}

	params, err := k.Params.Get(ctx)
	if err != nil {
		return nil, errorsmod.Wrap(err, "failed to load module parameters")
	}

	if params.RegistrationFee > 0 {
		fee := sdk.NewCoins(
			sdk.NewCoin(
				types.BaseDenom,
				sdkmath.NewIntFromUint64(params.RegistrationFee),
			),
		)

		creatorAddress := sdk.AccAddress(creatorBytes)

		if err := k.bankKeeper.SendCoinsFromAccountToModule(
			ctx,
			creatorAddress,
			types.ModuleName,
			fee,
		); err != nil {
			return nil, errorsmod.Wrap(
				types.ErrInsufficientFunds,
				err.Error(),
			)
		}
	}

	id, err := k.ServerSeq.Next(ctx)
	if err != nil {
		return nil, errorsmod.Wrap(err, "failed to allocate server id")
	}

	sdkCtx := sdk.UnwrapSDKContext(ctx)

	server := types.Server{
		Id:            id,
		Owner:         creator,
		Name:          name,
		Website:       website,
		Discord:       discord,
		Status:        types.ServerStatus_SERVER_STATUS_PENDING,
		CreatedHeight: uint64(sdkCtx.BlockHeight()),
		UpdatedHeight: uint64(sdkCtx.BlockHeight()),
	}

	if err := k.Server.Set(ctx, id, server); err != nil {
		return nil, errorsmod.Wrap(err, "failed to store server")
	}

	if err := k.ServerByName.Set(ctx, normalizedName, id); err != nil {
		return nil, errorsmod.Wrap(err, "failed to store server name index")
	}

	if err := k.ServerByOwner.Set(
		ctx,
		collections.Join(creator, id),
	); err != nil {
		return nil, errorsmod.Wrap(err, "failed to store server owner index")
	}

	if err := k.ServerByStatus.Set(
		ctx,
		collections.Join(server.Status.String(), id),
	); err != nil {
		return nil, errorsmod.Wrap(err, "failed to store server status index")
	}

	sdkCtx.EventManager().EmitEvent(
		sdk.NewEvent(
			"server_registered",
			sdk.NewAttribute("server_id", strconv.FormatUint(id, 10)),
			sdk.NewAttribute("owner", creator),
			sdk.NewAttribute("name", name),
			sdk.NewAttribute("website", website),
			sdk.NewAttribute("discord", discord),
			sdk.NewAttribute("status", "pending"),
			sdk.NewAttribute(
				"registration_fee",
				strconv.FormatUint(params.RegistrationFee, 10),
			),
		),
	)

	return &types.MsgRegisterServerResponse{
		Id: id,
	}, nil
}
