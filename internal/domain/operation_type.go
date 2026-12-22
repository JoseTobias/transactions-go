package domain

type OperationType int16

const (
	NormalPurchase           OperationType = 1
	PurchaseWithInstallments OperationType = 2
	Withdrawal               OperationType = 3
	CreditVoucher            OperationType = 4
)

func (op OperationType) ApplySign(amount Money) (Money, error) {
	if amount <= 0 {
		return 0, ErrInvalidAmount
	}

	switch op {
	case NormalPurchase, PurchaseWithInstallments, Withdrawal:
		return -amount, nil

	case CreditVoucher:
		return amount, nil

	default:
		return 0, ErrInvalidOperationType
	}
}
