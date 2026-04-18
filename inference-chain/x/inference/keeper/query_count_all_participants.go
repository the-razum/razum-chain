package keeper

import (
	"context"
	"github.com/the-razum/razum-chain/x/inference/types"
)

func (k Keeper) CountParticipants(ctx context.Context, _ *types.QueryCountAllParticipantsRequest) (*types.QueryCountAllParticipantsResponse, error) {
	total := k.CountAllParticipants(ctx)
	return &types.QueryCountAllParticipantsResponse{Total: total}, nil
}
