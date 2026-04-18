package keeper

import (
	"github.com/the-razum/razum-chain/x/bls/types"
)

var _ types.QueryServer = Keeper{}
