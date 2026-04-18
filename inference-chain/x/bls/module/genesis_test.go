package bls_test

import (
	"testing"

	keepertest "github.com/the-razum/razum-chain/testutil/keeper"
	"github.com/the-razum/razum-chain/testutil/nullify"
	bls "github.com/the-razum/razum-chain/x/bls/module"
	"github.com/the-razum/razum-chain/x/bls/types"
	"github.com/stretchr/testify/require"
)

func TestGenesis(t *testing.T) {
	genesisState := types.GenesisState{
		Params: types.DefaultParams(),

		// this line is used by starport scaffolding # genesis/test/state
	}

	k, ctx := keepertest.BlsKeeper(t)
	bls.InitGenesis(ctx, k, genesisState)
	got := bls.ExportGenesis(ctx, k)
	require.NotNil(t, got)

	nullify.Fill(&genesisState)
	nullify.Fill(got)

	// this line is used by starport scaffolding # genesis/test/assert
}
