package keeper_test

import (
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/the-razum/razum-chain/testutil"
	"github.com/the-razum/razum-chain/x/inference/keeper"
	"github.com/the-razum/razum-chain/x/inference/types"
	"github.com/stretchr/testify/require"
)

func TestMsgServer_RegisterBridgeAddresses_Permissions(t *testing.T) {
	k, ms, ctx := setupMsgServer(t)
	wctx := sdk.UnwrapSDKContext(ctx)

	// Non-authority should fail
	msg := &types.MsgRegisterBridgeAddresses{Authority: testutil.Creator}
	err := keeper.CheckPermission(ms, wctx, msg, keeper.GovernancePermission)
	require.Error(t, err)

	// Authority should pass
	ok := &types.MsgRegisterBridgeAddresses{Authority: k.GetAuthority()}
	err = keeper.CheckPermission(ms, wctx, ok, keeper.GovernancePermission)
	require.NoError(t, err)
}
