package main
import "fmt"
func main() {
	var nums []int
	var prev, curr int
	if _, err := fmt.Scan(&prev); err != nil {
		return
	}
	nums = append(nums, prev)
	for {
		if _, err := fmt.Scan(&curr); err != nil {
			break
		}
		if curr < prev {
			break
		}
		nums = append(nums, curr)
		prev = curr
	}
	maxLen := 0
	n := len(nums)
	for i := 0; i < n-1; i++ {
		j := i
		for j+1 < n && nums[j+1] == nums[i] {
			j++
		}
		k := j + 1
		for k < n && nums[k] > nums[i] {
			k++
		}
		if j > i && k > j+1 {
			length := k - i
			if length > maxLen {
				maxLen = length
			}
		}
	}
	fmt.Println(maxLen)
}