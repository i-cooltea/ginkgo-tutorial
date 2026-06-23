package test4

// CalculateDiscount 根据原价和优惠券类型计算折后价
func CalculateDiscount(originalPrice float64, couponType string) float64 {
	switch couponType {
	case "MONEY_OFF":
		// 满减：满 100 减 10 元
		if originalPrice >= 100.0 {
			return originalPrice - 10.0
		}
		return originalPrice
	case "DISCOUNT_9折":
		// 打折：享受 9 折优惠
		return originalPrice * 0.9
	case "NONE":
		fallthrough
	default:
		// 无优惠
		return originalPrice
	}
}
