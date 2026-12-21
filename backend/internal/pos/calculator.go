package pos

import (
	"fmt"

	"github.com/shopspring/decimal"
)

var hundred = decimal.NewFromInt(100)

// ComputeItemSubtotal calculates ROUND_HALF_UP(qty * sellingPrice) - itemDiscount.
func ComputeItemSubtotal(qty decimal.Decimal, sellingPrice int64, itemDiscount int64) (int64, error) {
	if !qty.GreaterThan(decimal.Zero) {
		return 0, fmt.Errorf("quantity must be greater than zero")
	}
	if qty.Exponent() < -3 {
		return 0, fmt.Errorf("quantity supports at most 3 decimal places")
	}
	if sellingPrice < 0 {
		return 0, fmt.Errorf("selling price cannot be negative")
	}
	if itemDiscount < 0 {
		return 0, fmt.Errorf("item discount cannot be negative")
	}

	gross := qty.Mul(decimal.NewFromInt(sellingPrice)).Round(0).IntPart()
	if itemDiscount > gross {
		return 0, fmt.Errorf("item discount (%d) exceeds item gross (%d)", itemDiscount, gross)
	}
	return gross - itemDiscount, nil
}

// ComputeTransactionTotals calculates discount, taxable amount, tax (Half-Up), and grand total.
func ComputeTransactionTotals(
	subtotal int64,
	discountType string,
	discountValue decimal.Decimal,
	taxPercentage decimal.Decimal,
) (discountAmount int64, taxAmount int64, grandTotal int64, err error) {
	if subtotal < 0 {
		return 0, 0, 0, fmt.Errorf("subtotal cannot be negative")
	}
	if discountValue.IsNegative() {
		return 0, 0, 0, fmt.Errorf("discount value cannot be negative")
	}

	switch discountType {
	case "", "NONE":
		discountAmount = 0
	case "FIXED":
		discountAmount = discountValue.Round(0).IntPart()
	case "PERCENTAGE":
		if discountValue.GreaterThan(hundred) {
			return 0, 0, 0, fmt.Errorf("discount percentage cannot exceed 100")
		}
		discountAmount = decimal.NewFromInt(subtotal).Mul(discountValue).Div(hundred).Round(0).IntPart()
	default:
		return 0, 0, 0, fmt.Errorf("unsupported discount_type: %s", discountType)
	}

	if discountAmount > subtotal {
		return 0, 0, 0, fmt.Errorf("discount amount (%d) cannot exceed subtotal (%d)", discountAmount, subtotal)
	}

	taxable := subtotal - discountAmount
	taxAmount = decimal.NewFromInt(taxable).Mul(taxPercentage).Div(hundred).Round(0).IntPart()
	grandTotal = taxable + taxAmount
	return discountAmount, taxAmount, grandTotal, nil
}
