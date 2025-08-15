package main
import "fmt"
func main() {
	var n int
	maxSum := -1
	var maxNum int
	for {
		fmt.Scan(&n)
		if n == 999 {
			break
		}
		if n < 0 {
			continue
		}
		sum := 0
		tmp := n
		for tmp > 0 {
			sum += tmp % 10
			tmp /= 10
		}
		if sum > maxSum {
			maxSum = sum
			maxNum = n
		}
	}
	if maxSum >= 0 {
		fmt.Println(maxNum)
	}
}