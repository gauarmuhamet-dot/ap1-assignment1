package main

import (
	"fmt"
	"strconv"
)

type Money int

func (m Money) String() string {
	s := strconv.Itoa(int(m))
	sign := ""

	if s[0] == '-' {
		sign = "-"
		s = s[1:]
	}

	result := ""

	for i, digit := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			result += " "
		}
		result += string(digit)
	}

	return sign + result + " KZT"
}

const MaxBooks = 3
const FinePerDay Money = 100

type Account struct {
	Name     string
	Borrowed []int
	Fines    Money
}

// Borrow uses a pointer receiver because it changes
// the original account and its borrowed books.
func (a *Account) Borrow(id int) error {
	if a.Fines > 0 {
		return fmt.Errorf("%s has unpaid fines of %s",
			a.Name, a.Fines)
	}

	for _, book := range a.Borrowed {
		if book == id {
			return fmt.Errorf("book %d is already borrowed by %s",
				id, a.Name)
		}
	}

	if len(a.Borrowed) >= MaxBooks {
		return fmt.Errorf("%s has reached the limit of %d books",
			a.Name, MaxBooks)
	}

	a.Borrowed = append(a.Borrowed, id)
	return nil
}

func (a *Account) Return(id, daysLate int) error {
	if daysLate < 0 {
		return fmt.Errorf("days late cannot be negative")
	}

	for i, book := range a.Borrowed {
		if book == id {
			a.Borrowed = append(a.Borrowed[:i], a.Borrowed[i+1:]...)
			a.Fines += Money(daysLate) * FinePerDay
			return nil
		}
	}

	return fmt.Errorf("%s has not borrowed book %d",
		a.Name, id)
}

func (a *Account) Pay(amount Money) (change Money, err error) {
	if amount <= 0 {
		return 0, fmt.Errorf("payment must be positive")
	}

	if amount >= a.Fines {
		change = amount - a.Fines
		a.Fines = 0
		return change, nil
	}

	a.Fines -= amount
	return 0, nil
}

// String uses a value receiver because it only reads
// the account information without changing it.
func (a Account) String() string {
	return fmt.Sprintf("%s: %d book(s) %v, fines %s",
		a.Name, len(a.Borrowed), a.Borrowed, a.Fines)
}

func main() {
	fmt.Printf("%s | %s | %s | %s\n",
		Money(1250000), Money(-500), Money(0), Money(999))

	a := Account{Name: "Aruzhan"}

	for _, id := range []int{101, 205, 101, 310, 412} {
		if err := a.Borrow(id); err != nil {
			fmt.Println("error:", err)
		}
	}

	fmt.Println(a)

	if err := a.Return(205, 4); err != nil {
		fmt.Println("error:", err)
	}

	if err := a.Return(999, 0); err != nil {
		fmt.Println("error:", err)
	}

	fmt.Println(a)

	if err := a.Borrow(500); err != nil {
		fmt.Println("error:", err)
	}

	change, err := a.Pay(300)
	fmt.Printf("paid %s, change: %s %v\n",
		Money(300), change, err)

	change, err = a.Pay(1000)
	fmt.Printf("paid %s, change: %s %v\n",
		Money(1000), change, err)

	if err := a.Borrow(500); err != nil {
		fmt.Println("error:", err)
	}

	fmt.Println(a)
}
