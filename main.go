package main

import "fmt"

type Account struct {
	accountName    string
	accountNumber  int
	accountPIN     int
	accountBalance int
}

func main() {

}

//DisplayMenu prints the options menu
func DisplayMenu() {
	bankMenu := `
	=== Welcome to Trust Bank ===
	Pick and option:
	1. Deposit
	2. Withdraw
	3. Transfer Funds
	4. Exit
	`
	fmt.Print(bankMenu)
}

//FetchAccount gets account details based on the account number
func FetchAccount(accNum int) {

}

//ValidateAccount confirms if the account exist in the system
func ValidateAccount() {

}

//WithdrawFunds deducts amount to tbe withdrawn
func WithdrawFunds() {

}

//DepositFunds adds anount deposited to the cuurent balance
func DepositFunds() {

}

//TansferFunds handles the transfer process to an existing account in sys
func TransferFunds() {

}
