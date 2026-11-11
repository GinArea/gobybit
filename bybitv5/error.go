package bybitv5

import (
	"fmt"

	"golang.org/x/exp/slices"
)

// Error (https://bybit-exchange.github.io/docs/v5/error)
type Error struct {
	Code int
	Text string
}

func (o *Error) Std() error {
	if o.Empty() {
		return nil
	} else {
		return o
	}
}

func (o *Error) Empty() bool {
	return o.Code == 0
}

func (o *Error) Error() string {
	return fmt.Sprintf("code[%d]: %s", o.Code, o.Text)
}

func (o *Error) RequestParameterError() bool {
	return o.Code == 10001
}

func (o *Error) ServiceTemporarilyUnavailable() bool {
	return o.Code == 50001 // with http 503
}

func (o *Error) ApiKeyInvalid() bool {
	codes := []int{
		10003, // API key is invalid
		10004, // Error sign, please check your signature generation algorithm.
		10005, // Permission denied, please check your API key permissions
	}
	return slices.Contains(codes, o.Code)
}

func (o *Error) ApiKeyExpired() bool {
	return o.Code == 33004
}

func (o *Error) TooManyVisits() bool {
	return o.Code == 10006
}

func (o *Error) UnmatchedIp() bool {
	return o.Code == 10010
}

func (o *Error) SymbolIsNotWhitelisted() bool {
	return o.Code == 10029
}

func (o *Error) KycNeeded() bool {
	codes := []int{
		10024,  // Compliance rules triggered
		131004, // KYC needed
	}
	return slices.Contains(codes, o.Code)
}

func (o *Error) Timeout() bool {
	codes := []int{
		10000,  // Server Timeout
		10016,  // Request timeout
		170007, // Timeout waiting for response from backend server.
		170146, // Order creation timeout
		170147, // Order cancellation timeout
		177002, // Timeout
	}
	return slices.Contains(codes, o.Code)
}

func (o *Error) InsufficientBalance() bool {
	codes := []int{
		110004, // Wallet balance is insufficient
		110007, // Available balance is insufficient
		110012, // Insufficient available balance
		110045, // Wallet balance is insufficient
		110051, // The user's available balance cannot cover the lowest price of the current market
		110052, // Your available balance is insufficient to set the price
		110053, // The user's available balance cannot cover the current market price and upper limit price
		170033, // margin Insufficient account balance
		170131, // Balance insufficient
		175003, // Insufficient available balance. Please make a deposit and try again.
		175006, // Insufficient available balance. Please make a deposit and try again.
		176015, // Insufficient available balance
	}
	return slices.Contains(codes, o.Code)
}

func (o *Error) OrderLinkedIdIsDuplicate() bool {
	codes := []int{
		110072, // UTA - OrderLinkedID is duplicate
		170141, // Spot Trade - Duplicate clientOrderId
	}
	return slices.Contains(codes, o.Code)
}

func (o *Error) ReduceOnlyRuleNotSatisfied() bool {
	return o.Code == 110017
}

func (o *Error) PositionModeNotModified() bool {
	return o.Code == 110025 // Position mode has not been modified
}

func (o *Error) PositionModeSwitchBlocked() bool {
	codes := []int{
		110024, // You have an existing position, so the position mode cannot be switched
		110028, // You have existing open orders, so the position mode cannot be switched
	}
	return slices.Contains(codes, o.Code)
}

func (o *Error) HedgeModeNotSupported() bool {
	return o.Code == 110029 // Hedge mode is not supported for this symbol
}

func (o *Error) LeverageNotModified() bool {
	return o.Code == 110043 // Set leverage has not been modified
}

func (o *Error) TransferBalanceNotEnough() bool {
	codes := []int{
		131212, // user insufficient balance
		131228, // your balance is not enough. Please check transfer safe amount
	}
	return slices.Contains(codes, o.Code)
}

func (o *Error) TransferIdExists() bool {
	return o.Code == 131214 // TransferId exist
}

func (o *Error) SubMemberTransferDenied() bool {
	return o.Code == 131227 // subaccount do not have universal transfer permission
}

func (o *Error) SubMemberHasAssets() bool {
	return o.Code == 141025 // This subaccount has assets and cannot be deleted
}

func (o *Error) SubMemberNotBelongs() bool {
	codes := []int{
		40021,  // SubMemberId is not match MainMemberId
		500010, // The subaccount specified does not belong to the parent account
	}
	return slices.Contains(codes, o.Code)
}
