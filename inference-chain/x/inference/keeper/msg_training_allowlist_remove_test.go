package keeper_test

import (
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"

	keepertest "github.com/the-razum/razum-chain/testutil/keeper"
	"github.com/the-razum/razum-chain/x/inference/keeper"
	"github.com/the-razum/razum-chain/x/inference/types"
)

func TestMsgRemoveUserFromTrainingAllowList(t *testing.T) {
	k, ctx := keepertest.InferenceKeeper(t)
	ms := keeper.NewMsgServerImpl(k)
	wctx := sdk.UnwrapSDKContext(ctx)

	// unauthorized authority should fail
	_, err := ms.RemoveUserFromTrainingAllowList(wctx, &types.MsgRemoveUserFromTrainingAllowList{
		Authority: "invalid",
		Address:   "razum1hgt9lxxxwpsnc3yn2nheqqy9a8vlcjwvgzpve2",
		Role:      types.TrainingRole_ROLE_EXEC,
	})
	require.Error(t, err)

	addr := "razum1hgt9lxxxwpsnc3yn2nheqqy9a8vlcjwvgzpve2"
	acc, e := sdk.AccAddressFromBech32(addr)
	require.NoError(t, e)

	// pre-add to allow list
	err = k.TrainingExecAllowListSet.Set(wctx, acc)
	require.NoError(t, err)

	// remove with proper authority
	_, err = ms.RemoveUserFromTrainingAllowList(wctx, &types.MsgRemoveUserFromTrainingAllowList{
		Authority: k.GetAuthority(),
		Address:   addr,
		Role:      types.TrainingRole_ROLE_EXEC,
	})
	require.NoError(t, err)

	ok, e := k.TrainingExecAllowListSet.Has(wctx, acc)
	require.NoError(t, e)
	require.False(t, ok)

	// idempotent: remove again should not error
	_, err = ms.RemoveUserFromTrainingAllowList(wctx, &types.MsgRemoveUserFromTrainingAllowList{
		Authority: k.GetAuthority(),
		Address:   addr,
		Role:      types.TrainingRole_ROLE_EXEC,
	})
	require.NoError(t, err)
}

func TestMsgRemoveUserFromTrainingStartAllowList(t *testing.T) {
	k, ctx := keepertest.InferenceKeeper(t)
	ms := keeper.NewMsgServerImpl(k)
	wctx := sdk.UnwrapSDKContext(ctx)

	// unauthorized authority should fail
	_, err := ms.RemoveUserFromTrainingAllowList(wctx, &types.MsgRemoveUserFromTrainingAllowList{
		Authority: "invalid",
		Address:   "razum1hgt9lxxxwpsnc3yn2nheqqy9a8vlcjwvgzpve2",
		Role:      types.TrainingRole_ROLE_START,
	})
	require.Error(t, err)

	addr := "razum1hgt9lxxxwpsnc3yn2nheqqy9a8vlcjwvgzpve2"
	acc, e := sdk.AccAddressFromBech32(addr)
	require.NoError(t, e)

	// pre-add to allow list
	err = k.TrainingStartAllowListSet.Set(wctx, acc)
	require.NoError(t, err)

	// remove with proper authority
	_, err = ms.RemoveUserFromTrainingAllowList(wctx, &types.MsgRemoveUserFromTrainingAllowList{
		Authority: k.GetAuthority(),
		Address:   addr,
		Role:      types.TrainingRole_ROLE_START,
	})
	require.NoError(t, err)

	ok, e := k.TrainingStartAllowListSet.Has(wctx, acc)
	require.NoError(t, e)
	require.False(t, ok)

	// idempotent: remove again should not error
	_, err = ms.RemoveUserFromTrainingAllowList(wctx, &types.MsgRemoveUserFromTrainingAllowList{
		Authority: k.GetAuthority(),
		Address:   addr,
		Role:      types.TrainingRole_ROLE_START,
	})
	require.NoError(t, err)
}
