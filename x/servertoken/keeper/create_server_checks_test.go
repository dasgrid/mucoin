package keeper

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"cosmossdk.io/collections"
	"cosmossdk.io/core/address"
	addresscodec "github.com/cosmos/cosmos-sdk/codec/address"
	"github.com/cosmos/cosmos-sdk/runtime"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	"github.com/cosmos/cosmos-sdk/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"
	moduletestutil "github.com/cosmos/cosmos-sdk/types/module/testutil"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"

	servertypes "mucoin/x/server/types"
	"mucoin/x/servertoken/types"
)

type mockServerKeeper struct {
	servers map[uint64]servertypes.Server
	err     error
}

func (m *mockServerKeeper) GetServer(
	_ context.Context,
	id uint64,
) (servertypes.Server, error) {
	if m.err != nil {
		return servertypes.Server{}, m.err
	}

	server, ok := m.servers[id]
	if !ok {
		return servertypes.Server{}, collections.ErrNotFound
	}

	return server, nil
}

type createServerChecksFixture struct {
	ctx          context.Context
	keeper       Keeper
	addressCodec address.Codec
	serverKeeper *mockServerKeeper
}

func initCreateServerChecksFixture(
	t *testing.T,
) *createServerChecksFixture {
	t.Helper()

	encCfg := moduletestutil.MakeTestEncodingConfig()

	addressCodec := addresscodec.NewBech32Codec(
		sdk.GetConfig().GetBech32AccountAddrPrefix(),
	)

	storeKey := storetypes.NewKVStoreKey(types.StoreKey)

	storeService := runtime.NewKVStoreService(storeKey)

	ctx := testutil.DefaultContextWithDB(
		t,
		storeKey,
		storetypes.NewTransientStoreKey("transient_test"),
	).Ctx

	serverKeeper := &mockServerKeeper{
		servers: make(map[uint64]servertypes.Server),
	}

	authority := authtypes.NewModuleAddress(
		types.GovModuleName,
	)

	k := NewKeeper(
		storeService,
		encCfg.Codec,
		addressCodec,
		nil,
		serverKeeper,
		authority,
	)

	if err := k.InitGenesis(
		ctx,
		*types.DefaultGenesis(),
	); err != nil {
		t.Fatalf(
			"failed to initialize genesis: %v",
			err,
		)
	}

	return &createServerChecksFixture{
		ctx:          ctx,
		keeper:       k,
		addressCodec: addressCodec,
		serverKeeper: serverKeeper,
	}
}

func serverTokenTestAddress(
	t *testing.T,
	f *createServerChecksFixture,
	value byte,
) string {
	t.Helper()

	addressBytes := bytes.Repeat(
		[]byte{value},
		20,
	)

	address, err := f.addressCodec.BytesToString(
		addressBytes,
	)
	if err != nil {
		t.Fatalf(
			"failed to encode test address: %v",
			err,
		)
	}

	return address
}

func addTestServer(
	f *createServerChecksFixture,
	id uint64,
	owner string,
	status servertypes.ServerStatus,
) {
	f.serverKeeper.servers[id] = servertypes.Server{
		Id:     id,
		Owner:  owner,
		Name:   "Test MU",
		Status: status,
	}
}

func TestValidateServerForTokenCreationSuccess(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	owner := serverTokenTestAddress(
		t,
		f,
		1,
	)

	addTestServer(
		f,
		1,
		owner,
		servertypes.ServerStatus_SERVER_STATUS_ACTIVE,
	)

	req := validCreateRequest()
	req.Creator = owner
	req.ServerId = 1

	server, err := f.keeper.validateServerForTokenCreation(
		f.ctx,
		req,
	)
	if err != nil {
		t.Fatalf(
			"unexpected error: %v",
			err,
		)
	}

	if server.Id != 1 {
		t.Fatalf(
			"expected server id 1, got %d",
			server.Id,
		)
	}

	if server.Owner != owner {
		t.Fatalf(
			"expected owner %q, got %q",
			owner,
			server.Owner,
		)
	}
}

func TestValidateServerForTokenCreationServerNotFound(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	req := validCreateRequest()
	req.ServerId = 999

	_, err := f.keeper.validateServerForTokenCreation(
		f.ctx,
		req,
	)

	if err == nil {
		t.Fatal("expected error")
	}

	if !errors.Is(
		err,
		types.ErrServerNotFound,
	) {
		t.Fatalf(
			"expected ErrServerNotFound, got %v",
			err,
		)
	}
}

func TestValidateServerForTokenCreationInactiveStatuses(
	t *testing.T,
) {
	tests := []struct {
		name   string
		status servertypes.ServerStatus
	}{
		{
			name: "pending",
			status: servertypes.
				ServerStatus_SERVER_STATUS_PENDING,
		},
		{
			name: "rejected",
			status: servertypes.
				ServerStatus_SERVER_STATUS_REJECTED,
		},
		{
			name: "suspended",
			status: servertypes.
				ServerStatus_SERVER_STATUS_SUSPENDED,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := initCreateServerChecksFixture(t)

			owner := serverTokenTestAddress(
				t,
				f,
				2,
			)

			addTestServer(
				f,
				1,
				owner,
				tt.status,
			)

			req := validCreateRequest()
			req.Creator = owner
			req.ServerId = 1

			_, err := f.keeper.
				validateServerForTokenCreation(
					f.ctx,
					req,
				)

			if err == nil {
				t.Fatal("expected error")
			}

			if !errors.Is(
				err,
				types.ErrServerNotActive,
			) {
				t.Fatalf(
					"expected ErrServerNotActive, got %v",
					err,
				)
			}
		})
	}
}

func TestValidateServerForTokenCreationUnauthorized(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	owner := serverTokenTestAddress(
		t,
		f,
		3,
	)

	other := serverTokenTestAddress(
		t,
		f,
		4,
	)

	addTestServer(
		f,
		1,
		owner,
		servertypes.ServerStatus_SERVER_STATUS_ACTIVE,
	)

	req := validCreateRequest()
	req.Creator = other
	req.ServerId = 1

	_, err := f.keeper.validateServerForTokenCreation(
		f.ctx,
		req,
	)

	if err == nil {
		t.Fatal("expected error")
	}

	if !errors.Is(
		err,
		types.ErrUnauthorized,
	) {
		t.Fatalf(
			"expected ErrUnauthorized, got %v",
			err,
		)
	}
}

func TestValidateServerForTokenCreationDuplicateToken(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	owner := serverTokenTestAddress(
		t,
		f,
		5,
	)

	addTestServer(
		f,
		1,
		owner,
		servertypes.ServerStatus_SERVER_STATUS_ACTIVE,
	)

	err := f.keeper.ServerToken.Set(
		f.ctx,
		1,
		types.ServerToken{
			ServerId:  1,
			Denom:     "server/1/gold",
			Name:      "Existing Token",
			Symbol:    "EXT",
			Subdenom:  "gold",
			Decimals:  6,
			Admin:     owner,
			MaxSupply: "1000000",
		},
	)
	if err != nil {
		t.Fatalf(
			"failed to store existing token: %v",
			err,
		)
	}

	req := validCreateRequest()
	req.Creator = owner
	req.ServerId = 1

	_, err = f.keeper.validateServerForTokenCreation(
		f.ctx,
		req,
	)

	if err == nil {
		t.Fatal("expected error")
	}

	if !errors.Is(
		err,
		types.ErrTokenAlreadyExists,
	) {
		t.Fatalf(
			"expected ErrTokenAlreadyExists, got %v",
			err,
		)
	}
}

func TestValidateServerForTokenCreationServerKeeperError(
	t *testing.T,
) {
	f := initCreateServerChecksFixture(t)

	expectedErr := errors.New("server keeper failure")
	f.serverKeeper.err = expectedErr

	req := validCreateRequest()

	_, err := f.keeper.validateServerForTokenCreation(
		f.ctx,
		req,
	)

	if !errors.Is(err, expectedErr) {
		t.Fatalf(
			"expected server keeper error, got %v",
			err,
		)
	}
}
