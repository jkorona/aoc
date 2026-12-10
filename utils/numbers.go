package utils

func Sum(nums []int) int {
	sum := 0
	for _, num := range nums {
		sum += num
	}
	return sum
}

func Mul(nums []int) int {
	sum := 1
	for _, num := range nums {
		sum *= num
	}
	return sum
}

func Min(nums []int) int {
	if len(nums) == 0 {
		return 0
	}

	min := nums[0]
	for _, num := range nums {
		if num < min {
			min = num
		}
	}
	return min
}
