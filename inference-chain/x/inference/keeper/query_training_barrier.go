package keeper

import (
	"context"
	"github.com/the-razum/razum-chain/x/inference/training"
	"github.com/the-razum/razum-chain/x/inference/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (k Keeper) TrainingBarrier(goCtx context.Context, req *types.QueryTrainingBarrierRequest) (*types.QueryTrainingBarrierResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	ctx := sdk.UnwrapSDKContext(goCtx)

	store := NewKeeperTrainingRunStore(k)
	runManager := training.NewRunManager(req.Req.RunId, store, k)

	resp, err := runManager.GetBarrierStatus(ctx, req.Req)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &types.QueryTrainingBarrierResponse{
		Resp: resp,
	}, nil
}
