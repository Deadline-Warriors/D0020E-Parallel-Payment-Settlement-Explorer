package main

import (
	"encoding/json"
	"math/rand"
	"os"
)

func accountGen(amount int) []Accounts {
	accounts := make([]Accounts, 0)
	for i := range amount {
		balance := rand.Intn(500) + 500
		accounts = append(accounts, Accounts{i, balance})
	}
	return accounts
}

func transactionGen(amount int, accountNumbers int) []Transactions {
	transactions := make([]Transactions, 0)
	for i := range amount {
		sender := rand.Intn(accountNumbers)
		reciever := rand.Intn(accountNumbers)
		if sender == reciever {
			if reciever != 0 {
				reciever--
			} else {
				reciever++
			}
		}
		paymentSize := rand.Intn(1000)
		transactions = append(transactions, Transactions{i, sender, reciever, paymentSize})
	}
	return transactions
}

func fileGen(transactions []Transactions, filename string) {
	data, err := json.MarshalIndent(transactions, "", "  ")
	if err != nil {
		panic(err)
	}
	os.WriteFile(filename, data, 0644)
}
