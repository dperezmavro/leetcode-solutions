package contiguous_array

func findMaxLength(nums []int) int {

	if len(nums) <= 1 {
		return 0
	}

	earliest_sum_map := map[int]int{
		0: -1,
	}
	curr_sum := 0
	longest_sum := 0

	for i, n := range nums {
		if n == 0 {
			curr_sum--
		} else {
			curr_sum++
		}

		if v, ok := earliest_sum_map[curr_sum]; ok {

			longest_sum = max(longest_sum, i-v)
		} else {
			earliest_sum_map[curr_sum] = i
		}
	}

	return longest_sum
}
