package simulation

import (
	"math/rand"

	"github.com/cosmos/cosmos-sdk/baseapp"
	sdk "github.com/cosmos/cosmos-sdk/types"
	simtypes "github.com/cosmos/cosmos-sdk/types/simulation"
	"github.com/the-razum/razum-chain/x/inference/keeper"
	"github.com/the-razum/razum-chain/x/inference/types"
)

func SimulateMsgAddUserToTrainingAllowList(
	ak types.AccountKeeper,
	bk types.BankKeeper,
	k keeper.Keeper,
) simtypes.Operation {
	return func(r *rand.Rand, app *baseapp.BaseApp, ctx sdk.Context, accs []simtypes.Account, chainID string,
	) (simtypes.OperationMsg, []simtypes.FutureOperation, error) {
		msg := &types.MsgAddUserToTrainingAllowList{}

		// TODO: Handling the AddUserToTrainingAllowList simulation

		return simtypes.NoOpMsg(types.ModuleName, sdk.MsgTypeURL(msg), "AddUserToTrainingAllowList simulation not implemented"), nil, nil
	}
}
