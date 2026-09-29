package keeper_test

import (
	"bytes"
	"context"
	"testing"

	"cosmossdk.io/collections"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"

	"mucoin/x/server/keeper"
	"mucoin/x/server/types"
)

func authorityAddress(t *testing.T, f *fixture) string {
	t.Helper()

	address, err := f.addressCodec.BytesToString(
		f.keeper.GetAuthority(),
	)
	require.NoError(t, err)

	return address
}

func adminAuthorityAddress(t *testing.T, f *fixture) string {
	t.Helper()

	admin := serverTestAddress(t, f, 70)

	params, err := f.keeper.Params.Get(f.ctx)
	require.NoError(t, err)

	params.AdminAuthority = admin

	require.NoError(
		t,
		f.keeper.Params.Set(f.ctx, params),
	)

	return admin
}

func registerPendingServer(
	t *testing.T,
	f *fixture,
	bankKeeper *mockBankKeeper,
	owner string,
) uint64 {
	t.Helper()

	ms := keeper.NewMsgServerImpl(f.keeper)

	ctx := sdk.WrapSDKContext(
		serverTestBlockContext(f),
	)

	res, err := ms.RegisterServer(
		ctx,
		validRegisterServerMsg(owner),
	)
	require.NoError(t, err)

	return res.Id
}

func requireServerStatusIndex(
	t *testing.T,
	f *fixture,
	ctx context.Context,
	status types.ServerStatus,
	id uint64,
	expected bool,
) {
	t.Helper()

	exists, err := f.keeper.ServerByStatus.Has(
		ctx,
		collections.Join(status.String(), id),
	)
	require.NoError(t, err)
	require.Equal(t, expected, exists)
}

func TestApproveServerSuccess(t *testing.T) {
	bankKeeper := &mockBankKeeper{}
	f := initFixtureWithBankKeeper(t, bankKeeper)

	owner := serverTestAddress(t, f, 30)
	id := registerPendingServer(t, f, bankKeeper, owner)

	ms := keeper.NewMsgServerImpl(f.keeper)

	ctx := sdk.WrapSDKContext(
		sdk.UnwrapSDKContext(f.ctx).WithBlockHeight(300),
	)

	_, err := ms.ApproveServer(
		ctx,
		&types.MsgApproveServer{
			Authority: adminAuthorityAddress(t, f),
			Id:        id,
		},
	)
	require.NoError(t, err)

	server, err := f.keeper.Server.Get(ctx, id)
	require.NoError(t, err)

	require.Equal(
		t,
		types.ServerStatus_SERVER_STATUS_ACTIVE,
		server.Status,
	)
	require.Equal(t, uint64(300), server.UpdatedHeight)

	requireServerStatusIndex(
		t,
		f,
		ctx,
		types.ServerStatus_SERVER_STATUS_PENDING,
		id,
		false,
	)
	requireServerStatusIndex(
		t,
		f,
		ctx,
		types.ServerStatus_SERVER_STATUS_ACTIVE,
		id,
		true,
	)
}

func TestRejectServerSuccess(t *testing.T) {
	bankKeeper := &mockBankKeeper{}
	f := initFixtureWithBankKeeper(t, bankKeeper)

	owner := serverTestAddress(t, f, 31)
	id := registerPendingServer(t, f, bankKeeper, owner)

	ms := keeper.NewMsgServerImpl(f.keeper)

	ctx := sdk.WrapSDKContext(
		sdk.UnwrapSDKContext(f.ctx).WithBlockHeight(301),
	)

	_, err := ms.RejectServer(
		ctx,
		&types.MsgRejectServer{
			Authority: adminAuthorityAddress(t, f),
			Id:        id,
		},
	)
	require.NoError(t, err)

	server, err := f.keeper.Server.Get(ctx, id)
	require.NoError(t, err)

	require.Equal(
		t,
		types.ServerStatus_SERVER_STATUS_REJECTED,
		server.Status,
	)

	requireServerStatusIndex(
		t,
		f,
		ctx,
		types.ServerStatus_SERVER_STATUS_PENDING,
		id,
		false,
	)
	requireServerStatusIndex(
		t,
		f,
		ctx,
		types.ServerStatus_SERVER_STATUS_REJECTED,
		id,
		true,
	)
}

func TestSuspendResumeServerSuccess(t *testing.T) {
	bankKeeper := &mockBankKeeper{}
	f := initFixtureWithBankKeeper(t, bankKeeper)

	owner := serverTestAddress(t, f, 32)
	id := registerPendingServer(t, f, bankKeeper, owner)

	ms := keeper.NewMsgServerImpl(f.keeper)

	authority := adminAuthorityAddress(t, f)

	ctxApprove := sdk.WrapSDKContext(
		sdk.UnwrapSDKContext(f.ctx).WithBlockHeight(310),
	)

	_, err := ms.ApproveServer(
		ctxApprove,
		&types.MsgApproveServer{
			Authority: authority,
			Id:        id,
		},
	)
	require.NoError(t, err)

	ctxSuspend := sdk.WrapSDKContext(
		sdk.UnwrapSDKContext(f.ctx).WithBlockHeight(311),
	)

	_, err = ms.SuspendServer(
		ctxSuspend,
		&types.MsgSuspendServer{
			Authority: authority,
			Id:        id,
		},
	)
	require.NoError(t, err)

	server, err := f.keeper.Server.Get(ctxSuspend, id)
	require.NoError(t, err)

	require.Equal(
		t,
		types.ServerStatus_SERVER_STATUS_SUSPENDED,
		server.Status,
	)

	requireServerStatusIndex(
		t,
		f,
		ctxSuspend,
		types.ServerStatus_SERVER_STATUS_ACTIVE,
		id,
		false,
	)
	requireServerStatusIndex(
		t,
		f,
		ctxSuspend,
		types.ServerStatus_SERVER_STATUS_SUSPENDED,
		id,
		true,
	)

	ctxResume := sdk.WrapSDKContext(
		sdk.UnwrapSDKContext(f.ctx).WithBlockHeight(312),
	)

	_, err = ms.ResumeServer(
		ctxResume,
		&types.MsgResumeServer{
			Authority: authority,
			Id:        id,
		},
	)
	require.NoError(t, err)

	server, err = f.keeper.Server.Get(ctxResume, id)
	require.NoError(t, err)

	require.Equal(
		t,
		types.ServerStatus_SERVER_STATUS_ACTIVE,
		server.Status,
	)

	require.Equal(t, uint64(312), server.UpdatedHeight)

	requireServerStatusIndex(
		t,
		f,
		ctxResume,
		types.ServerStatus_SERVER_STATUS_SUSPENDED,
		id,
		false,
	)
	requireServerStatusIndex(
		t,
		f,
		ctxResume,
		types.ServerStatus_SERVER_STATUS_ACTIVE,
		id,
		true,
	)
}

func TestServerStatusUnauthorized(t *testing.T) {
	bankKeeper := &mockBankKeeper{}
	f := initFixtureWithBankKeeper(t, bankKeeper)

	owner := serverTestAddress(t, f, 33)
	id := registerPendingServer(t, f, bankKeeper, owner)

	ms := keeper.NewMsgServerImpl(f.keeper)

	unauthorizedBytes := bytes.Repeat([]byte{99}, 20)

	unauthorized, err := f.addressCodec.BytesToString(
		unauthorizedBytes,
	)
	require.NoError(t, err)

	ctx := sdk.WrapSDKContext(
		serverTestBlockContext(f),
	)

	_, err = ms.ApproveServer(
		ctx,
		&types.MsgApproveServer{
			Authority: unauthorized,
			Id:        id,
		},
	)

	require.ErrorIs(t, err, types.ErrUnauthorized)

	server, err := f.keeper.Server.Get(ctx, id)
	require.NoError(t, err)

	require.Equal(
		t,
		types.ServerStatus_SERVER_STATUS_PENDING,
		server.Status,
	)
}

func TestServerInvalidStatusTransitions(t *testing.T) {
	bankKeeper := &mockBankKeeper{}
	f := initFixtureWithBankKeeper(t, bankKeeper)

	owner := serverTestAddress(t, f, 34)
	id := registerPendingServer(t, f, bankKeeper, owner)

	ms := keeper.NewMsgServerImpl(f.keeper)
	authority := adminAuthorityAddress(t, f)

	ctx := sdk.WrapSDKContext(
		serverTestBlockContext(f),
	)

	_, err := ms.SuspendServer(
		ctx,
		&types.MsgSuspendServer{
			Authority: authority,
			Id:        id,
		},
	)

	require.ErrorIs(
		t,
		err,
		types.ErrInvalidStatusChange,
	)

	_, err = ms.ResumeServer(
		ctx,
		&types.MsgResumeServer{
			Authority: authority,
			Id:        id,
		},
	)

	require.ErrorIs(
		t,
		err,
		types.ErrInvalidStatusChange,
	)

	_, err = ms.ApproveServer(
		ctx,
		&types.MsgApproveServer{
			Authority: authority,
			Id:        id,
		},
	)
	require.NoError(t, err)

	_, err = ms.RejectServer(
		ctx,
		&types.MsgRejectServer{
			Authority: authority,
			Id:        id,
		},
	)

	require.ErrorIs(
		t,
		err,
		types.ErrInvalidStatusChange,
	)
}

func TestServerStatusNotFound(t *testing.T) {
	f := initFixture(t)

	ms := keeper.NewMsgServerImpl(f.keeper)

	ctx := sdk.WrapSDKContext(
		serverTestBlockContext(f),
	)

	_, err := ms.ApproveServer(
		ctx,
		&types.MsgApproveServer{
			Authority: adminAuthorityAddress(t, f),
			Id:        999,
		},
	)

	require.ErrorIs(t, err, types.ErrServerNotFound)
}

func TestServerAdminAuthorityRotation(t *testing.T) {
	bankKeeper := &mockBankKeeper{}
	f := initFixtureWithBankKeeper(t, bankKeeper)

	owner := serverTestAddress(t, f, 90)
	id := registerPendingServer(t, f, bankKeeper, owner)

	oldAdmin := serverTestAddress(t, f, 91)
	newAdmin := serverTestAddress(t, f, 92)

	params, err := f.keeper.Params.Get(f.ctx)
	require.NoError(t, err)

	params.AdminAuthority = oldAdmin
	require.NoError(t, f.keeper.Params.Set(f.ctx, params))

	// Simulate governance changing the operational administrator.
	params.AdminAuthority = newAdmin
	require.NoError(t, f.keeper.Params.Set(f.ctx, params))

	ms := keeper.NewMsgServerImpl(f.keeper)

	ctx := sdk.WrapSDKContext(
		sdk.UnwrapSDKContext(f.ctx).WithBlockHeight(500),
	)

	// Old administrator must immediately lose authorization.
	_, err = ms.ApproveServer(
		ctx,
		&types.MsgApproveServer{
			Authority: oldAdmin,
			Id:        id,
		},
	)
	require.ErrorIs(t, err, types.ErrUnauthorized)

	// New administrator can execute the operation.
	_, err = ms.ApproveServer(
		ctx,
		&types.MsgApproveServer{
			Authority: newAdmin,
			Id:        id,
		},
	)
	require.NoError(t, err)

	server, err := f.keeper.Server.Get(ctx, id)
	require.NoError(t, err)

	require.Equal(
		t,
		types.ServerStatus_SERVER_STATUS_ACTIVE,
		server.Status,
	)
}

func TestServerAdminAuthorityDisabledByDefault(t *testing.T) {
	bankKeeper := &mockBankKeeper{}
	f := initFixtureWithBankKeeper(t, bankKeeper)

	owner := serverTestAddress(t, f, 93)
	id := registerPendingServer(t, f, bankKeeper, owner)

	ms := keeper.NewMsgServerImpl(f.keeper)

	_, err := ms.ApproveServer(
		f.ctx,
		&types.MsgApproveServer{
			Authority: serverTestAddress(t, f, 94),
			Id:        id,
		},
	)

	require.ErrorIs(t, err, types.ErrUnauthorized)

	server, err := f.keeper.Server.Get(f.ctx, id)
	require.NoError(t, err)

	require.Equal(
		t,
		types.ServerStatus_SERVER_STATUS_PENDING,
		server.Status,
	)
}
