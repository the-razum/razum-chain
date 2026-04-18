package keeper

import (
	"github.com/the-razum/razum-chain/x/bookkeeper/types"
)

var _ types.QueryServer = Keeper{}
