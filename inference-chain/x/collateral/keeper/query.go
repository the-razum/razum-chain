package keeper

import (
	"github.com/the-razum/razum-chain/x/collateral/types"
)

var _ types.QueryServer = Keeper{}
