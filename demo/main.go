package main

import "fmt"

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
	// Variables
	accounts := accountGen(10)
	transactions := transactionGen(10, len(accounts))

	fileGen(transactions, "demo.json")

	fileRead("demo.json")
	conflicts := conflictDetection(transactions)
	for i := 0; i < len(conflicts); i += 2 {
		fmt.Println("Transaction id:", conflicts[i].Transaction_Id, "conflicts with transaction id:", conflicts[i+1].Transaction_Id)
	}
}
