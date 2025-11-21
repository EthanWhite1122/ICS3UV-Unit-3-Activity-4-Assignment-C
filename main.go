/*
Author: Ethan White
Version: 1.0.0
Date: 2025-11-21
Fileoverview: This program will tell the user if they are a child,teen, young adult o other along with thier name and if they are a stundet
*/

package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"strconv"
)

func main() {

	reader := bufio.NewReader(os.Stdin)

	// Get name
	fmt.Print("What is your name? ")
	nameInput, _ := reader.ReadString('\n')
	nameInput = strings.TrimSpace(nameInput)

	// Get age
	fmt.Print("What is your age? ")
	ageStr, _ := reader.ReadString('\n')
	ageStr = strings.TrimSpace(ageStr)
	age, _ := strconv.Atoi(ageStr)

	// Get student status
	fmt.Print("Are you a student? (true/false) ")
	studentStr, _ := reader.ReadString('\n')
	studentStr = strings.TrimSpace(strings.ToLower(studentStr))

	isStudent := (studentStr == "true")

	// Logic
	if isStudent && age >= 13 && age <= 19 {
		fmt.Printf("Student %s is a teenager.\n", nameInput)
	} else if isStudent && age >= 5 && age <= 12 {
		fmt.Printf("Student %s is a child.\n", nameInput)
	} else if !isStudent && age >= 20 && age <= 30 {
		fmt.Printf("%s is a young adult.\n", nameInput)
	} else {
		fmt.Printf("%s is in a different life stage.\n", nameInput)
	}
	fmt.Println("Done.")
}
