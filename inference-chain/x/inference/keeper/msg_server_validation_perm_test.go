package keeper_test

import (
	"testing"

	"github.com/the-razum/razum-chain/testutil"
	"github.com/the-razum/razum-chain/x/inference/keeper"
	"github.com/the-razum/razum-chain/x/inference/types"
	"github.com/stretchr/testify/require"
)

func TestMsgServer_Validation_Permissions(t *testing.T) {
	k, ms, ctx, _ := setupPermissionsHarness(t)
	signer := testutil.Creator
	msg := &types.MsgValidation{Creator: signer}

	// Not active -> fail
	err := keeper.CheckPermission(ms, ctx, msg, keeper.ActiveParticipantPermission, keeper.PreviousActiveParticipantPermission)
	require.Error(t, err)

	// Make active
	require.NoError(t, k.EffectiveEpochIndex.Set(ctx, 10))
	ap := types.ActiveParticipants{EpochId: 10, Participants: []*types.ActiveParticipant{{Index: signer}}}
	require.NoError(t, k.SetActiveParticipants(ctx, ap))

	// Success
	err = keeper.CheckPermission(ms, ctx, msg, keeper.ActiveParticipantPermission, keeper.PreviousActiveParticipantPermission)
	require.NoError(t, err)
}
