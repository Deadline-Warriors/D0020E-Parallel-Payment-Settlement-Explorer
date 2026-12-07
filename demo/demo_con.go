package main

import (
	"encoding/json"
	"os"
)

func fileRead(filename string) []Transactions {
	data, err := os.ReadFile(filename)
	if err != nil {
		panic(err)
	}
	transactions := make([]Transactions, 0)
	err = json.Unmarshal(data, &transactions)

	return transactions
}

func conflictDetection(transactions []Transactions) []Transactions {
	/* 	conflicts := make(map[int][]Transactions)

	 	for _, account := range accounts {
			conflicts[account.Account_Id] = nil
		}

		for _, transaction := range transactions {
			conflicts[transaction.Sender] = append(conflicts[transaction.Sender], transaction)
			conflicts[transaction.Reciever] = append(conflicts[transaction.Reciever], transaction)
		}


		for i := range conflicts {
			fmt.Println("Account id:", i, "Amount of transactions:", len(conflicts[i]))
		}
		fmt.Println(conflicts)
	*/
	conflicts := make([]Transactions, 0)
	for i := range transactions {
		for j := i + 1; j < len(transactions); j++ {
			if shareAccount(transactions[i], transactions[j]) {
				conflicts = append(conflicts, transactions[i], transactions[j])
			}
		}
	}
	return conflicts
}

func shareAccount(a, b Transactions) bool {
	return a.Sender == b.Sender || a.Sender == b.Reciever || a.Reciever == b.Sender || a.Reciever == b.Reciever
}
