package keeper

import (
	"bytes"
	"context"
	"errors"
	"strings"

	"cosmossdk.io/collections"
	errorsmod "cosmossdk.io/errors"

	servertypes "mucoin/x/server/types"
	"mucoin/x/servertoken/types"
)

func (k Keeper) validateServerForTokenCreation(
	ctx context.Context,
	req *types.MsgCreateServerToken,
) (servertypes.Server, error) {
	server, err := k.serverKeeper.GetServer(
		ctx,
		req.ServerId,
	)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return servertypes.Server{}, errorsmod.Wrapf(
				types.ErrServerNotFound,
				"server %d not found",
				req.ServerId,
			)
		}

		return servertypes.Server{}, err
	}

	if server.Status != servertypes.ServerStatus_SERVER_STATUS_ACTIVE {
		return servertypes.Server{}, errorsmod.Wrapf(
			types.ErrServerNotActive,
			"server %d is not active",
			req.ServerId,
		)
	}

	creator := strings.TrimSpace(req.Creator)
	owner := strings.TrimSpace(server.Owner)

	creatorBytes, err := k.addressCodec.StringToBytes(
		creator,
	)
	if err != nil {
		return servertypes.Server{}, errorsmod.Wrap(
			types.ErrInvalidSigner,
			"invalid creator address",
		)
	}

	ownerBytes, err := k.addressCodec.StringToBytes(
		owner,
	)
	if err != nil {
		return servertypes.Server{}, errorsmod.Wrap(
			types.ErrUnauthorized,
			"invalid server owner address",
		)
	}

	if !bytes.Equal(
		creatorBytes,
		ownerBytes,
	) {
		return servertypes.Server{}, errorsmod.Wrap(
			types.ErrUnauthorized,
			"creator is not the server owner",
		)
	}

	_, err = k.ServerToken.Get(
		ctx,
		req.ServerId,
	)
	if err == nil {
		return servertypes.Server{}, errorsmod.Wrapf(
			types.ErrTokenAlreadyExists,
			"server %d already has a token",
			req.ServerId,
		)
	}

	if !errors.Is(err, collections.ErrNotFound) {
		return servertypes.Server{}, err
	}

	return server, nil
}
