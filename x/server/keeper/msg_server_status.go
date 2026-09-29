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

// validateRootAuthority validates the immutable/root module authority.
// This is normally the x/gov module account and is used for UpdateParams.
func (k msgServer) validateRootAuthority(authority string) error {
	authority = strings.TrimSpace(authority)

	authorityBytes, err := k.addressCodec.StringToBytes(authority)
	if err != nil {
		return errorsmod.Wrap(types.ErrInvalidSigner, err.Error())
	}

	if !bytes.Equal(authorityBytes, k.authority) {
		return types.ErrUnauthorized
	}

	return nil
}

// validateAdminAuthority validates the operational server administrator
// stored in the module params.
//
// If AdminAuthority is empty, administrative server status operations are
// intentionally disabled until governance configures an administrator.
func (k msgServer) validateAdminAuthority(
	ctx context.Context,
	authority string,
) error {
	params, err := k.Params.Get(ctx)
	if err != nil {
		return errorsmod.Wrap(err, "failed to load server params")
	}

	expected := strings.TrimSpace(params.AdminAuthority)
	if expected == "" {
		return errorsmod.Wrap(
			types.ErrUnauthorized,
			"server administrative authority is disabled",
		)
	}

	expectedBytes, err := k.addressCodec.StringToBytes(expected)
	if err != nil {
		return errorsmod.Wrap(
			types.ErrUnauthorized,
			"invalid configured server administrative authority",
		)
	}

	authority = strings.TrimSpace(authority)

	authorityBytes, err := k.addressCodec.StringToBytes(authority)
	if err != nil {
		return errorsmod.Wrap(types.ErrInvalidSigner, err.Error())
	}

	if !bytes.Equal(authorityBytes, expectedBytes) {
		return types.ErrUnauthorized
	}

	return nil
}

func (k msgServer) loadServer(
	ctx context.Context,
	id uint64,
) (types.Server, error) {
	server, err := k.Server.Get(ctx, id)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return types.Server{}, types.ErrServerNotFound
		}

		return types.Server{}, errorsmod.Wrap(
			err,
			"failed to load server",
		)
	}

	return server, nil
}

func (k msgServer) setServerStatus(
	ctx context.Context,
	server types.Server,
	status types.ServerStatus,
	eventType string,
) error {
	sdkCtx := sdk.UnwrapSDKContext(ctx)

	oldStatus := server.Status

	if err := k.ServerByStatus.Remove(
		ctx,
		collections.Join(oldStatus.String(), server.Id),
	); err != nil {
		return errorsmod.Wrap(
			err,
			"failed to remove previous server status index",
		)
	}

	server.Status = status
	server.UpdatedHeight = uint64(sdkCtx.BlockHeight())

	if err := k.Server.Set(ctx, server.Id, server); err != nil {
		return errorsmod.Wrap(
			err,
			"failed to update server status",
		)
	}

	if err := k.ServerByStatus.Set(
		ctx,
		collections.Join(status.String(), server.Id),
	); err != nil {
		return errorsmod.Wrap(
			err,
			"failed to store server status index",
		)
	}

	sdkCtx.EventManager().EmitEvent(
		sdk.NewEvent(
			eventType,
			sdk.NewAttribute(
				"server_id",
				strconv.FormatUint(server.Id, 10),
			),
			sdk.NewAttribute("owner", server.Owner),
			sdk.NewAttribute("name", server.Name),
			sdk.NewAttribute(
				"status",
				status.String(),
			),
		),
	)

	return nil
}

func (k msgServer) ApproveServer(
	ctx context.Context,
	msg *types.MsgApproveServer,
) (*types.MsgApproveServerResponse, error) {
	if msg == nil {
		return nil, errorsmod.Wrap(
			types.ErrInvalidSigner,
			"empty message",
		)
	}

	if err := k.validateAdminAuthority(ctx, msg.Authority); err != nil {
		return nil, err
	}

	server, err := k.loadServer(ctx, msg.Id)
	if err != nil {
		return nil, err
	}

	if server.Status != types.ServerStatus_SERVER_STATUS_PENDING {
		return nil, errorsmod.Wrap(
			types.ErrInvalidStatusChange,
			"server must be pending before approval",
		)
	}

	if err := k.setServerStatus(
		ctx,
		server,
		types.ServerStatus_SERVER_STATUS_ACTIVE,
		"server_approved",
	); err != nil {
		return nil, err
	}

	return &types.MsgApproveServerResponse{}, nil
}

func (k msgServer) RejectServer(
	ctx context.Context,
	msg *types.MsgRejectServer,
) (*types.MsgRejectServerResponse, error) {
	if msg == nil {
		return nil, errorsmod.Wrap(
			types.ErrInvalidSigner,
			"empty message",
		)
	}

	if err := k.validateAdminAuthority(ctx, msg.Authority); err != nil {
		return nil, err
	}

	server, err := k.loadServer(ctx, msg.Id)
	if err != nil {
		return nil, err
	}

	if server.Status != types.ServerStatus_SERVER_STATUS_PENDING {
		return nil, errorsmod.Wrap(
			types.ErrInvalidStatusChange,
			"server must be pending before rejection",
		)
	}

	if err := k.setServerStatus(
		ctx,
		server,
		types.ServerStatus_SERVER_STATUS_REJECTED,
		"server_rejected",
	); err != nil {
		return nil, err
	}

	return &types.MsgRejectServerResponse{}, nil
}

func (k msgServer) SuspendServer(
	ctx context.Context,
	msg *types.MsgSuspendServer,
) (*types.MsgSuspendServerResponse, error) {
	if msg == nil {
		return nil, errorsmod.Wrap(
			types.ErrInvalidSigner,
			"empty message",
		)
	}

	if err := k.validateAdminAuthority(ctx, msg.Authority); err != nil {
		return nil, err
	}

	server, err := k.loadServer(ctx, msg.Id)
	if err != nil {
		return nil, err
	}

	if server.Status != types.ServerStatus_SERVER_STATUS_ACTIVE {
		return nil, errorsmod.Wrap(
			types.ErrInvalidStatusChange,
			"server must be active before suspension",
		)
	}

	if err := k.setServerStatus(
		ctx,
		server,
		types.ServerStatus_SERVER_STATUS_SUSPENDED,
		"server_suspended",
	); err != nil {
		return nil, err
	}

	return &types.MsgSuspendServerResponse{}, nil
}

func (k msgServer) ResumeServer(
	ctx context.Context,
	msg *types.MsgResumeServer,
) (*types.MsgResumeServerResponse, error) {
	if msg == nil {
		return nil, errorsmod.Wrap(
			types.ErrInvalidSigner,
			"empty message",
		)
	}

	if err := k.validateAdminAuthority(ctx, msg.Authority); err != nil {
		return nil, err
	}

	server, err := k.loadServer(ctx, msg.Id)
	if err != nil {
		return nil, err
	}

	if server.Status != types.ServerStatus_SERVER_STATUS_SUSPENDED {
		return nil, errorsmod.Wrap(
			types.ErrInvalidStatusChange,
			"server must be suspended before resume",
		)
	}

	if err := k.setServerStatus(
		ctx,
		server,
		types.ServerStatus_SERVER_STATUS_ACTIVE,
		"server_resumed",
	); err != nil {
		return nil, err
	}

	return &types.MsgResumeServerResponse{}, nil
}
