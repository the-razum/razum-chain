package keeper

import (
	"github.com/the-razum/razum-chain/x/genesistransfer/types"
)

var _ types.QueryServer = Keeper{}
