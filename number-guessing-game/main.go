package main

import (
	"fmt"
	"math/rand"
)

func main() {
    
	
	var guess int
	attempts := 0
    maxAttempts := 10

	fmt.Println("🎯 Welcome to the Number Guessing Game!")
    var name string
    fmt.Print("Enter your name: ")
    fmt.Scan(&name)
    fmt.Println("Welcome,", name)
    var difficulty int
    fmt.Println("Choose Difficulty")
    fmt.Println("1. Easy")
    fmt.Println("2. Medium")
    fmt.Println("3. Hard")
    fmt.Scan(&difficulty)
    var maxNumber int
    switch difficulty {
        case 1:
            maxNumber = 50
        case 2:
            maxNumber = 100
        case 3:
            maxNumber = 500
        default:
            maxNumber = 100
        }

	
    secretNumber := rand.Intn(maxNumber) + 1

	for attempts < maxAttempts {
        if attempts == maxAttempts {
	fmt.Println("Game Over!")
	fmt.Println("The correct number was:", secretNumber)
}
		fmt.Print("Enter your guess: ")
		fmt.Scan(&guess)

		attempts++

		if guess < secretNumber {
			fmt.Println("Too low!")
		} else if guess > secretNumber {
			fmt.Println("Too high!")
		} else {
			fmt.Printf("🎉 Correct! You guessed it in %d attempts.\n", attempts)
			break
		}}
        var playAgain string
        fmt.Print("Play Again? (y/n): ")
        fmt.Scan(&playAgain)
        for {
	// entire game
    if playAgain != "y" {
		break
	}
}

	}
