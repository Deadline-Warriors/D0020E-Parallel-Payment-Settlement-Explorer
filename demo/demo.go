package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
)

type Accounts struct {
	Account_Id int
	Balance    int
}

type Transactions struct {
	Transaction_Id int
	Sender         int
	Reciever       int
	PaymentSize    int
}

func main() {
	accounts := accountGen(5)
	fmt.Println(accounts)
	transactions := transactionGen(10, len(accounts))
	fmt.Println(transactions)

	fileGen(transactions, "demo.json")
	fmt.Println(fileRead("demo.json"))
}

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

func fileRead(filename string) []Transactions {
	data, err := os.ReadFile(filename)
	if err != nil {
		panic(err)
	}
	transactions := make([]Transactions, 0)
	err = json.Unmarshal(data, &transactions)

	return transactions
}
