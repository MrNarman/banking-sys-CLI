package main

import "fmt"

type AccountDetails struct {
	accountName    string
	accountNumber  int
	accountPIN     int
	accountBalance int
}

var userAccount int
var userPIN int
var menuOption int

var deposit int
var withdrawingAmount int

var systemActive bool

var currentPIN int
var newPIN int

func main() {
	//Create accounts
	bankAccounts := []AccountDetails{
		{accountName: "Godrick Narman", accountNumber: 987654, accountPIN: 2003, accountBalance: 100_000},
		{accountName: "Jane Doe", accountNumber: 123456, accountPIN: 2027, accountBalance: 56_000},
		{accountName: "Joshua Doe", accountNumber: 345678, accountPIN: 8989, accountBalance: 48_000},
	}

	fmt.Print("Login to access your account. \n")
	fmt.Print("Enter your account number: ")
	fmt.Scan(&userAccount) //Get user entered Account

	accountIndex := FindIndex(bankAccounts, userAccount)

	if accountIndex == -1 {
		fmt.Print("Error Fetching account. Account does not exist")
	} else {
		fmt.Print("\tSuccess! Account Found. \nEnter PIN:")
	}

	fmt.Scan(&userPIN) //Get user entered PIN

	systemActive = true

	if ValidateAccountPIN(bankAccounts, accountIndex, userPIN) {

		for systemActive {
			FetchAccount(bankAccounts, accountIndex)
			fmt.Println()

			//Account Accessed; Offer options
			DisplayMenu()
			fmt.Print("OPTION: ")
			fmt.Scan(&menuOption)

			switch menuOption {
			case 1:
				//Deposit
				fmt.Print("Enter amount to deposit: Ksh ")
				fmt.Scan(&deposit)
				DepositFunds(bankAccounts, accountIndex, deposit)

			case 2:
				//Withdraw
				fmt.Print("Enter amount to withdraw: Ksh ")
				fmt.Scan(&withdrawingAmount)

				if bankAccounts[accountIndex].accountBalance < withdrawingAmount {
					fmt.Printf("You have insufficient balance to withdraw Ksh %v \n Balance: Ksh %v", withdrawingAmount, bankAccounts[accountIndex].accountBalance)

				} else {
					WithdrawFunds(bankAccounts, accountIndex, withdrawingAmount)
				}
			case 3:
				fmt.Print("Enter your current PIN: ")
				fmt.Scan(&currentPIN)

				fmt.Print("Enter your new PIN: ")
				fmt.Scan(&newPIN)

				ChangePIN(bankAccounts, accountIndex, currentPIN, newPIN)
			case 4:
				//Exit
				fmt.Print("Exiting System!")
				systemActive = false
			default:
				fmt.Println("Error! Choice does NOT exist")
			}
		}

	} else {
		fmt.Print("PIN Error: Wrong pin entered")
	}

}

// DisplayMenu prints the options menu
func DisplayMenu() {
	bankMenu := `
	=== Welcome to Trust Bank ===
	Pick and option:
	1. Deposit
	2. Withdraw
	3. Change PIN
	4. Exit 
	`
	fmt.Print(bankMenu)
}

// FindIndex gets the index of the account to fetch details from
func FindIndex(acc []AccountDetails, accNum int) int {
	for i, accountFetched := range acc {
		if accountFetched.accountNumber == accNum {
			return i
		}
	}
	return -1

}

// FetchAccount gets account details based on the account number
func FetchAccount(allAccounts []AccountDetails, accIndex int) {
	name_of_account := allAccounts[accIndex].accountName
	account_number := allAccounts[accIndex].accountNumber
	account_balance := allAccounts[accIndex].accountBalance

	fmt.Printf("\nAccount Name: %v \nAccount Number: %v \nAccount Balance: %v \n", name_of_account, account_number, account_balance)
}

// ValidateAccount confirms if the account exist in the system
func ValidateAccountPIN(allAccounts []AccountDetails, idx int, accPIN int) bool {
	if allAccounts[idx].accountPIN == accPIN {
		return true
	}

	return false
}

// WithdrawFunds deducts amount to tbe withdrawn
func WithdrawFunds(allAccounts []AccountDetails, idx int, amountToWithdraw int) {
	allAccounts[idx].accountBalance -= amountToWithdraw

	fmt.Printf("SUCCESS! \nKsh %v withdrawn from account. \nCurrent balance: Ksh %v\n", amountToWithdraw, allAccounts[idx].accountBalance)
}

// DepositFunds adds anount deposited to the cuurent balance
func DepositFunds(allAccounts []AccountDetails, idx int, amountToDeposit int) {
	allAccounts[idx].accountBalance += amountToDeposit

	fmt.Printf("SUCCESS! \nKsh %v deposited to account. \nCurrent balance: Ksh %v\n", amountToDeposit, allAccounts[idx].accountBalance)

}

// ChangePIN updates the customer's account PIN
func ChangePIN(allAccounts []AccountDetails, idx int, currentPIN int, newPIN int) bool {

	// Check if the current PIN is correct
	if allAccounts[idx].accountPIN != currentPIN {
		fmt.Println("ERROR: Incorrect current PIN")
		return false
	}

	// Validate the new PIN
	if newPIN < 1000 || newPIN > 9999 {
		fmt.Println("ERROR: PIN must be exactly 4 digits")
		return false
	}

	// Prevent using the same PIN
	if newPIN == currentPIN {
		fmt.Println("ERROR: New PIN cannot be the same as the old PIN")
		return false
	}

	// Update the account PIN
	allAccounts[idx].accountPIN = newPIN

	fmt.Println("SUCCESS: Your PIN has been changed!")
	return true
}
