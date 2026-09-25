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

	"mucoin/x/server/types"
)

func (k msgServer) UpdateServer(
	ctx context.Context,
	msg *types.MsgUpdateServer,
) (*types.MsgUpdateServerResponse, error) {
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

	server, err := k.Server.Get(ctx, msg.Id)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return nil, types.ErrServerNotFound
		}

		return nil, errorsmod.Wrap(err, "failed to load server")
	}

	ownerBytes, err := k.addressCodec.StringToBytes(server.Owner)
	if err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalidOwner, err.Error())
	}

	if !bytes.Equal(creatorBytes, ownerBytes) {
		return nil, types.ErrUnauthorized
	}

	if server.Status == types.ServerStatus_SERVER_STATUS_REJECTED {
		return nil, errorsmod.Wrap(
			types.ErrInvalidStatus,
			"rejected servers cannot be updated",
		)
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

	oldNormalizedName := types.NormalizeServerName(server.Name)
	newNormalizedName := types.NormalizeServerName(name)

	if oldNormalizedName != newNormalizedName {
		existingID, err := k.ServerByName.Get(ctx, newNormalizedName)

		if err == nil && existingID != server.Id {
			return nil, types.ErrDuplicateServerName
		}

		if err != nil && !errors.Is(err, collections.ErrNotFound) {
			return nil, errorsmod.Wrap(
				err,
				"failed to check server name",
			)
		}
	}

	sdkCtx := sdk.UnwrapSDKContext(ctx)

	server.Name = name
	server.Website = website
	server.Discord = discord
	server.UpdatedHeight = uint64(sdkCtx.BlockHeight())

	if oldNormalizedName != newNormalizedName {
		if err := k.ServerByName.Remove(
			ctx,
			oldNormalizedName,
		); err != nil {
			return nil, errorsmod.Wrap(
				err,
				"failed to remove old server name index",
			)
		}

		if err := k.ServerByName.Set(
			ctx,
			newNormalizedName,
			server.Id,
		); err != nil {
			return nil, errorsmod.Wrap(
				err,
				"failed to store new server name index",
			)
		}
	}

	if err := k.Server.Set(ctx, server.Id, server); err != nil {
		return nil, errorsmod.Wrap(err, "failed to update server")
	}

	sdkCtx.EventManager().EmitEvent(
		sdk.NewEvent(
			"server_updated",
			sdk.NewAttribute(
				"server_id",
				strconv.FormatUint(server.Id, 10),
			),
			sdk.NewAttribute("owner", server.Owner),
			sdk.NewAttribute("name", server.Name),
			sdk.NewAttribute("website", server.Website),
			sdk.NewAttribute("discord", server.Discord),
		),
	)

	return &types.MsgUpdateServerResponse{}, nil
}
