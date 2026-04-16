package main

import (
	"fmt"
	"sync"
)

// Basic Mutex (Exclusive Lock)

type Account struct {
	balance int
	mu      sync.Mutex
}

func (a *Account) Deposit(amount int) {
	a.mu.Lock()
	defer a.mu.Unlock()

	fmt.Printf("Depositing %d to account\n", amount)
	a.balance += amount
}

func (a *Account) Withdraw(amount int) bool {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.balance >= amount {
		fmt.Printf("Withdrawing %d from account\n", amount)
		a.balance -= amount
		return true
	}
	fmt.Printf("Insufficient funds for withdrawal of %d\n", amount)
	return false
}

func (a *Account) Balance() int {
	a.mu.Lock()
	defer a.mu.Unlock()

	return a.balance
}

func main() {
	account := &Account{balance: 100}
	var wg sync.WaitGroup

	// Concurrent deposits and withdrawals
	for i := 0; i < 5; i++ {
		wg.Add(2)

		go func(id int) {
			defer wg.Done()
			account.Deposit(id * 10)
		}(i)

		go func(id int) {
			defer wg.Done()
			account.Withdraw(id * 5)
		}(i)
	}

	wg.Wait()
	fmt.Printf("\nFinal balance: %d\n", account.Balance())
}
