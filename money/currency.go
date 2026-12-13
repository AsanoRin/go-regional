// Package money 处理固定 1/100 存储刻度与货币主单位之间的转换。
package money

import "github.com/shopspring/decimal"

// Currency 来自门店或订单配置。零位精度是有效值，例如 JPY。
type Currency struct {
	Code            string
	Symbol          string
	MinorUnitDigits int32
}

// Major 将内部金额转换为主单位，保留中间精度。何时舍入由调用方决定。
func Major(centi decimal.Decimal) decimal.Decimal {
	return centi.Shift(-2)
}

// Centi 将主单位转换为内部金额，不强制取整。
func Centi(major decimal.Decimal) decimal.Decimal {
	return major.Shift(2)
}

// SettlementStep 返回可用整数存储刻度表示的最小结算步长。
// 三位及以上精度的币种仍受 1/100 存储刻度限制。
func (c Currency) SettlementStep() int64 {
	switch c.MinorUnitDigits {
	case 0:
		return 100
	case 1:
		return 10
	default:
		return 1
	}
}

// ValidSettlementAmount 校验整数存储值，不对折扣或分摊中间值取整。
func (c Currency) ValidSettlementAmount(centi int64) bool {
	return c.Code != "" && centi%c.SettlementStep() == 0
}
