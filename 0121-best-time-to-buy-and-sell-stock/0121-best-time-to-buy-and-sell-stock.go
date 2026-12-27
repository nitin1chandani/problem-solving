func maxProfit(prices []int) int {
	maxProfit := 0
	minPrice := prices[0]

	for i := 1; i < len(prices); i++ {
        if maxProfit<prices[i]-minPrice{
            maxProfit = prices[i]-minPrice
        }
        if prices[i]<minPrice{
            minPrice = prices[i]
        }
	}

    return maxProfit
}