package main

import (
	"fmt"
	"strings"
)

func Factorize(n int) string {
	if n < 2 {
		return fmt.Sprintf("%d has no prime factors", n)
	}

	original := n
	var factors []string

	for p := 2; p*p <= n; p++ {
		count := 0

		for n%p == 0 {
			n /= p
			count++
		}

		if count == 0 {
			continue
		}

		if count == 1 {
			factors = append(factors, fmt.Sprint(p))
		} else {
			factors = append(factors, fmt.Sprintf("%d^%d", p, count))
		}
	}

	if n > 1 {
		factors = append(factors, fmt.Sprint(n))
	}

	return fmt.Sprintf("%d = %s", original, strings.Join(factors, " * "))
}

func IsPerfect(n int) bool {
	if n <= 1 {
		return false
	}

	sum := 1

	for d := 2; d*d <= n; d++ {
		if n%d != 0 {
			continue
		}

		sum += d

		if d != n/d {
			sum += n / d
		}
	}

	return sum == n
}

func IsArmstrong(n int) bool {
	if n < 0 {
		return false
	}

	digits := 0

	for temp := n; temp > 0; temp /= 10 {
		digits++
	}

	sum := 0

	for temp := n; temp > 0; temp /= 10 {
		digit := temp % 10
		power := 1

		for i := 0; i < digits; i++ {
			power *= digit
		}

		sum += power
	}

	return sum == n
}

func main() {
	numbers := []int{360, 97, 1001, 1024, 1}

	for _, n := range numbers {
		fmt.Println(Factorize(n))
	}

	fmt.Print("Perfect numbers up to 10000:")
	for n := 1; n <= 10000; n++ {
		if IsPerfect(n) {
			fmt.Print(" ", n)
		}
	}
	fmt.Println()

	fmt.Print("Armstrong numbers up to 10000:")
	for n := 1; n <= 10000; n++ {
		if IsArmstrong(n) {
			fmt.Print(" ", n)
		}
	}
	fmt.Println()
}
