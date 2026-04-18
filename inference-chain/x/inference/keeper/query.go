package keeper

import (
	"github.com/the-razum/razum-chain/x/inference/types"
)

var _ types.QueryServer = Keeper{}
