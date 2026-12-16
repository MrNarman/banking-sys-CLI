package main

import (
	"fmt"
	"strconv"
)

type AccountDetails struct {
	accountName    string
	accountNumber  int
	accountPIN     int
	accountBalance int
}

func main() {
	// Create accounts
	bankAccounts := []AccountDetails{
		{accountName: "Godrick Narman", accountNumber: 987654, accountPIN: 2003, accountBalance: 100_000},
		{accountName: "Jane Doe", accountNumber: 123456, accountPIN: 2027, accountBalance: 56_000},
		{accountName: "Joshua Doe", accountNumber: 345678, accountPIN: 8989, accountBalance: 48_000},
	}

	var userAccount int
	var userPIN int

	fmt.Println("Login to access your account.")
	fmt.Print("Enter your account number: ")
	fmt.Scan(&userAccount)

	accountIndex := FindIndex(bankAccounts, userAccount)

	// Exit early if the account doesn't exist to prevent an index-out-of-range panic
	if accountIndex == -1 {
		fmt.Println("Error Fetching account. Account does not exist.")
		return
	}

	fmt.Print("\tSuccess! Account Found.\nEnter PIN: ")
	fmt.Scan(&userPIN)

	if ValidateAccountPIN(bankAccounts, accountIndex, userPIN) {
		systemActive := true
		var menuOption int

		for systemActive {
			FetchAccount(bankAccounts, accountIndex)
			fmt.Println()

			// Account Accessed; Offer options
			DisplayMenu()
			fmt.Print("OPTION: ")
			fmt.Scan(&menuOption)

			switch menuOption {
			case 1:
				// Deposit
				var deposit int
				fmt.Print("Enter amount to deposit: Ksh ")
				fmt.Scan(&deposit)

				if deposit <= 0 {
					fmt.Println("ERROR: Deposit amount must be greater than Ksh 0.")
				} else {
					DepositFunds(bankAccounts, accountIndex, deposit)
				}

			case 2:
				// Withdraw
				var withdrawingAmount int
				fmt.Print("Enter amount to withdraw: Ksh ")
				fmt.Scan(&withdrawingAmount)

				if withdrawingAmount <= 0 {
					fmt.Println("ERROR: Withdrawal amount must be greater than Ksh 0.")
				} else if bankAccounts[accountIndex].accountBalance < withdrawingAmount {
					fmt.Printf("You have insufficient balance to withdraw Ksh %v\nBalance: Ksh %v\n", withdrawingAmount, bankAccounts[accountIndex].accountBalance)
				} else {
					WithdrawFunds(bankAccounts, accountIndex, withdrawingAmount)
				}

			case 3:
				// Change PIN
				var currentPIN int
				fmt.Print("Enter your current PIN: ")
				fmt.Scan(&currentPIN)

				ChangePIN(bankAccounts, accountIndex, currentPIN)

			case 4:
				// Exit
				fmt.Println("Exiting System!")
				systemActive = false

			default:
				fmt.Println("Error! Choice does NOT exist")
			}
		}
	} else {
		fmt.Println("PIN Error: Wrong PIN entered.")
	}
}

// DisplayMenu prints the options menu
func DisplayMenu() {
	bankMenu := `
	=== Welcome to Trust Bank ===
	Pick an option:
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
	nameOfAccount := allAccounts[accIndex].accountName
	accountNumber := allAccounts[accIndex].accountNumber
	accountBalance := allAccounts[accIndex].accountBalance

	fmt.Printf("\nAccount Name: %v \nAccount Number: %v \nAccount Balance: Ksh %v \n", nameOfAccount, accountNumber, accountBalance)
}

// ValidateAccountPIN confirms if the entered PIN matches the account PIN
func ValidateAccountPIN(allAccounts []AccountDetails, idx int, accPIN int) bool {
	return allAccounts[idx].accountPIN == accPIN
}

// WithdrawFunds deducts amount to be withdrawn
func WithdrawFunds(allAccounts []AccountDetails, idx int, amountToWithdraw int) {
	allAccounts[idx].accountBalance -= amountToWithdraw
	fmt.Printf("SUCCESS! \nKsh %v withdrawn from account. \nCurrent balance: Ksh %v\n", amountToWithdraw, allAccounts[idx].accountBalance)
}

// DepositFunds adds amount deposited to the current balance
func DepositFunds(allAccounts []AccountDetails, idx int, amountToDeposit int) {
	allAccounts[idx].accountBalance += amountToDeposit
	fmt.Printf("SUCCESS! \nKsh %v deposited to account. \nCurrent balance: Ksh %v\n", amountToDeposit, allAccounts[idx].accountBalance)
}

// ChangePIN updates the customer's account PIN
func ChangePIN(allAccounts []AccountDetails, idx int, currentPIN int) bool {
	// Check if the current PIN is correct
	if allAccounts[idx].accountPIN != currentPIN {
		fmt.Println("ERROR: Incorrect PIN.\nFailed to proceed")
		return false
	}

	var newPIN string
	fmt.Print("Enter your new 4-digit PIN: ")
	fmt.Scan(&newPIN)

	// Check length of new PIN
	if len(newPIN) != 4 {
		fmt.Println("ERROR: PIN must be exactly 4 digits")
		return false
	}

	// Convert string to int and ensure it only contains valid numbers
	parsedPIN, err := strconv.Atoi(newPIN)
	if err != nil {
		fmt.Println("ERROR: PIN must contain only numbers")
		return false
	}

	// Prevent leading zeros from being silently dropped when saved as an int
	if newPIN[0] == '0' {
		fmt.Println("ERROR: PIN cannot start with 0")
		return false
	}

	// Prevent using the same PIN
	if currentPIN == parsedPIN {
		fmt.Println("ERROR: New PIN cannot be the same as the old PIN")
		return false
	}

	// Update the account PIN
	allAccounts[idx].accountPIN = parsedPIN
	fmt.Println("SUCCESS: Your PIN has been changed!")
	return true
}
