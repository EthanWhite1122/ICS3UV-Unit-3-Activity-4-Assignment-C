/**
 * @author Ethan White
 * @version 1.0.0
 * @date 2025-11-21
 * @fileoverview This program will decide if someone is a child teen or adult
 */

// Ask for user input
let nameInput = prompt("What is your name?") || "Anonymous";
let ageInput = prompt("What is your age?") || "0";
let age: number = Number(ageInput);
let studentInput = prompt("Are you a student? (true/false)") || "false";
let isStudent: boolean = (studentInput.toLowerCase() === "true");

// Logic and output
if (isStudent && age >= 13 && age <= 19) {
  console.log(`Student ${nameInput} is a teenager.`);
}
else if (isStudent && age >= 5 && age <= 12) {
  console.log(`Student ${nameInput} is a child.`);
}
else if (!isStudent && age >= 20 && age <= 30) {
  console.log(`${nameInput} is a young adult.`);
}
else {
  console.log(`${nameInput} is in a different life stage.`);
}

console.log("\nDone.")
