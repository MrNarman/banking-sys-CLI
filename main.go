package main

import "fmt"

type AccountDetails struct {
	accountName    string
	accountNumber  int
	accountPIN     int
	accountBalance int
}

func main() {
	//Create accounts
	bankAccounts := []AccountDetails{
		{accountName: "Godrick Narman", accountNumber: 987654, accountPIN: 2003, accountBalance: 100_000},
		{accountName: "Jane Doe", accountNumber: 123456, accountPIN: 2027, accountBalance: 56_000},
	}

	var userAccount int
	var userPIN int

	fmt.Print("Enter your account number: ")
	fmt.Scan(&userAccount)

	accountIndex := FindIndex(bankAccounts, userAccount)

	if accountIndex == -1 {
		fmt.Print("Error Fetching account. Account does not exist")
	} else {
		fmt.Print("\tSuccess! Account Found. \nEnter PIN:")
	}
	fmt.Scan(&userPIN)
	if ValidateAccountPIN(bankAccounts, accountIndex, userPIN) {
		FetchAccount(bankAccounts, accountIndex)
	} else {
		fmt.Print("PIN Error: Wrong pin entered")
	}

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

//FindIndex gets the index of the account to fetch details from
func FindIndex(acc []AccountDetails, accNum int) int {
	for i, accountFetched := range acc {
		if accountFetched.accountNumber == accNum {
			return i
		}
	}
	return -1

}

//FetchAccount gets account details based on the account number
func FetchAccount(allAccounts []AccountDetails, accIndex int) {
	name_of_account := allAccounts[accIndex].accountName
	account_number := allAccounts[accIndex].accountNumber
	account_balance := allAccounts[accIndex].accountBalance

	fmt.Printf("\nAccount Name: %v \nAccount Number: %v \nAccount Balance: %v \n", name_of_account, account_number, account_balance)
}

//ValidateAccount confirms if the account exist in the system
func ValidateAccountPIN(allAccounts []AccountDetails, idx int, accPIN int) bool {
	if allAccounts[idx].accountPIN == accPIN {
		return true
	}
	return false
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
