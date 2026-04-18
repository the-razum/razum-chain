package types

import (
	errorsmod "cosmossdk.io/errors"
	"cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

const (
	// MinTransferRazum is the minimum transfer amount in razum to prevent dust/spam.
	MinTransferRazum int64 = 10

	// MinTransferNrazum is the equivalent minimum in nrazum (10 razum × 10^9).
	MinTransferNrazum int64 = 10_000_000_000

	// DefaultVestingEpochs is the default number of epochs for vesting (180 epochs)
	DefaultVestingEpochs = uint64(180)

	// MaxVestingEpochs is the maximum allowed vesting epochs to prevent DoS (~10 years)
	MaxVestingEpochs = uint64(3650)

	// MaxCoinsInAmount is the maximum number of coin denominations in a single transfer
	MaxCoinsInAmount = 10

	// MaxBatchRecipients is the maximum number of recipients in a single batch transfer
	MaxBatchRecipients = 500

	// MaxBatchCoinEntries is the maximum total number of coin entries across all outputs
	MaxBatchCoinEntries = 2000
)

var _ sdk.Msg = &MsgTransferWithVesting{}

func (m *MsgTransferWithVesting) ValidateBasic() error {
	if _, err := sdk.AccAddressFromBech32(m.Sender); err != nil {
		return errorsmod.Wrapf(sdkerrors.ErrInvalidAddress, "invalid sender address: %s", err)
	}

	if _, err := sdk.AccAddressFromBech32(m.Recipient); err != nil {
		return errorsmod.Wrapf(sdkerrors.ErrInvalidAddress, "invalid recipient address: %s", err)
	}

	if m.Amount.IsZero() {
		return errorsmod.Wrap(sdkerrors.ErrInvalidCoins, "amount cannot be zero")
	}

	if !m.Amount.IsValid() {
		return errorsmod.Wrap(sdkerrors.ErrInvalidCoins, "invalid coins")
	}

	if len(m.Amount) > MaxCoinsInAmount {
		return errorsmod.Wrapf(sdkerrors.ErrInvalidRequest, "too many coin denominations: %d, max allowed: %d", len(m.Amount), MaxCoinsInAmount)
	}

	if m.VestingEpochs > MaxVestingEpochs {
		return errorsmod.Wrapf(sdkerrors.ErrInvalidRequest, "vesting epochs %d exceeds maximum allowed: %d", m.VestingEpochs, MaxVestingEpochs)
	}

	return validateMinTransferAmounts(m.Amount)
}

// validateMinTransferAmounts rejects unknown denominations and dust amounts.
// Only razum and nrazum are accepted; each entry must represent at least 10 razum.
func validateMinTransferAmounts(coins sdk.Coins) error {
	for _, coin := range coins {
		switch coin.Denom {
		case "razum":
			if coin.Amount.LT(math.NewInt(MinTransferRazum)) {
				return errorsmod.Wrapf(sdkerrors.ErrInvalidCoins,
					"transfer amount %s is below minimum of %d razum", coin.String(), MinTransferRazum)
			}
		case "nrazum":
			if coin.Amount.LT(math.NewInt(MinTransferNrazum)) {
				return errorsmod.Wrapf(sdkerrors.ErrInvalidCoins,
					"transfer amount %s is below minimum of %d nrazum (equivalent to %d razum)",
					coin.String(), MinTransferNrazum, MinTransferRazum)
			}
		default:
			return errorsmod.Wrapf(sdkerrors.ErrInvalidCoins,
				"unsupported denomination %q: only razum and nrazum are allowed", coin.Denom)
		}
	}
	return nil
}
