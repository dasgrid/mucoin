package keeper

import (
	"context"
	"errors"

	"cosmossdk.io/collections"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"github.com/cosmos/cosmos-sdk/types/query"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"mucoin/x/server/types"
)

func (q queryServer) Server(
	ctx context.Context,
	req *types.QueryServerRequest,
) (*types.QueryServerResponse, error) {
	if req == nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid request",
		)
	}

	server, err := q.k.Server.Get(ctx, req.Id)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return nil, sdkerrors.ErrKeyNotFound
		}

		return nil, status.Error(
			codes.Internal,
			"internal error",
		)
	}

	return &types.QueryServerResponse{
		Server: server,
	}, nil
}

func (q queryServer) Servers(
	ctx context.Context,
	req *types.QueryServersRequest,
) (*types.QueryServersResponse, error) {
	if req == nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid request",
		)
	}

	servers, pageRes, err := query.CollectionPaginate(
		ctx,
		q.k.Server,
		req.Pagination,
		func(
			_ uint64,
			server types.Server,
		) (types.Server, error) {
			return server, nil
		},
	)
	if err != nil {
		return nil, status.Error(
			codes.Internal,
			err.Error(),
		)
	}

	return &types.QueryServersResponse{
		Servers:    servers,
		Pagination: pageRes,
	}, nil
}
