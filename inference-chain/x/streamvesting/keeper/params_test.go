package keeper_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	keepertest "github.com/the-razum/razum-chain/testutil/keeper"
	"github.com/the-razum/razum-chain/x/streamvesting/types"
)

func TestGetParams(t *testing.T) {
	k, ctx := keepertest.StreamvestingKeeper(t)
	params := types.DefaultParams()

	require.NoError(t, k.SetParams(ctx, params))
	require.EqualValues(t, params, k.GetParams(ctx))
}
