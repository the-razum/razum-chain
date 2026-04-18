package keeper

import (
	"github.com/the-razum/razum-chain/x/restrictions/types"
)

var _ types.QueryServer = Keeper{}
