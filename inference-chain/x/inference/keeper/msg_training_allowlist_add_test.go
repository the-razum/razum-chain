package keeper_test

import (
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"

	keepertest "github.com/the-razum/razum-chain/testutil/keeper"
	"github.com/the-razum/razum-chain/x/inference/keeper"
	"github.com/the-razum/razum-chain/x/inference/types"
)

func TestMsgAddUserToTrainingAllowList(t *testing.T) {
	k, ctx := keepertest.InferenceKeeper(t)
	ms := keeper.NewMsgServerImpl(k)
	wctx := sdk.UnwrapSDKContext(ctx)

	// unauthorized authority should fail
	_, err := ms.AddUserToTrainingAllowList(wctx, &types.MsgAddUserToTrainingAllowList{
		Authority: "invalid",
		Address:   "razum1hgt9lxxxwpsnc3yn2nheqqy9a8vlcjwvgzpve2", // any bech32
		Role:      types.TrainingRole_ROLE_EXEC,
	})
	require.Error(t, err)

	// valid authority should add address for EXEC
	addr := "razum1hgt9lxxxwpsnc3yn2nheqqy9a8vlcjwvgzpve2"
	_, err = ms.AddUserToTrainingAllowList(wctx, &types.MsgAddUserToTrainingAllowList{
		Authority: k.GetAuthority(),
		Address:   addr,
		Role:      types.TrainingRole_ROLE_EXEC,
	})
	require.NoError(t, err)
	acc, e := sdk.AccAddressFromBech32(addr)
	require.NoError(t, e)
	ok, e := k.TrainingExecAllowListSet.Has(wctx, acc)
	require.NoError(t, e)
	require.True(t, ok)

	// Now for START
	_, err = ms.AddUserToTrainingAllowList(wctx, &types.MsgAddUserToTrainingAllowList{
		Authority: k.GetAuthority(),
		Address:   addr,
		Role:      types.TrainingRole_ROLE_START,
	})
	require.NoError(t, err)
	ok, e = k.TrainingStartAllowListSet.Has(wctx, acc)
	require.NoError(t, e)
	require.True(t, ok)
}
