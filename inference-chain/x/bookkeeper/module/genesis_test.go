package bookkeeper_test

import (
	"testing"

	keepertest "github.com/the-razum/razum-chain/testutil/keeper"
	"github.com/the-razum/razum-chain/testutil/nullify"
	bookkeeper "github.com/the-razum/razum-chain/x/bookkeeper/module"
	"github.com/the-razum/razum-chain/x/bookkeeper/types"
	"github.com/stretchr/testify/require"
)

func TestGenesis(t *testing.T) {
	genesisState := types.GenesisState{
		Params: types.DefaultParams(),

		// this line is used by starport scaffolding # genesis/test/state
	}

	k, ctx := keepertest.BookkeeperKeeper(t)
	bookkeeper.InitGenesis(ctx, k, genesisState)
	got := bookkeeper.ExportGenesis(ctx, k)
	require.NotNil(t, got)

	nullify.Fill(&genesisState)
	nullify.Fill(got)

	// this line is used by starport scaffolding # genesis/test/assert
}
