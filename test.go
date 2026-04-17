package main

// import "fmt"

// type Person struct {
// 	gender string
// 	age    int
// }

// func CheckAccess(person1, person2 Person) bool {
// 	return GrantAccess(person1.gender, person2.gender, person1.age, person2.age)
// }

// func RunTest(c int, p1, p2 Person, expected bool) int {
// 	result := CheckAccess(p1, p2)
// 	if result != expected {
// 		fmt.Printf("Failed Test Case %d:  GrantAccess(%v, %v, %v, %v)\n", c, p1.gender, p2.gender, p1.age, p2.age)
// 		fmt.Printf("Your Result: %v	|	Expected: %v\n", result, expected)
// 	} else {
// 		return 1
// 	}
// 	return 0
// }

// func RunTests() {

// 	var p1, p2 Person
// 	var totalPassed int
// 	var expected bool

// 	p1 = Person{"Male", 25}
// 	p2 = Person{"Male", 25}
// 	expected = false
// 	totalPassed += RunTest(1, p1, p2, expected)

// 	p1 = Person{"Male", 25}
// 	p2 = Person{"Female", 25}
// 	expected = false
// 	totalPassed += RunTest(2, p1, p2, expected)

// 	// Test Case 3: Man above 50 alone → allowed
// 	p1 = Person{"Male", 55}
// 	p2 = Person{"Male", 60}
// 	expected = true
// 	totalPassed += RunTest(3, p1, p2, expected)

// 	// Test Case 4: Man above 50 with female below 25 → denied
// 	p1 = Person{"Male", 55}
// 	p2 = Person{"Female", 24}
// 	expected = true
// 	totalPassed += RunTest(4, p1, p2, expected)

// 	// Test Case 5: Man below 20 with eligible female → denied (override rule)
// 	p1 = Person{"Male", 19}
// 	p2 = Person{"Female", 30}
// 	expected = false
// 	totalPassed += RunTest(5, p1, p2, expected)

// 	// Test Case 6: Woman below 20 with woman above 30 → allowed
// 	p1 = Person{"Female", 18}
// 	p2 = Person{"Female", 35}
// 	expected = true
// 	totalPassed += RunTest(6, p1, p2, expected)

// 	// Test Case 7: Woman below 20 with man → denied
// 	p1 = Person{"Female", 18}
// 	p2 = Person{"Male", 40}
// 	expected = false
// 	totalPassed += RunTest(7, p1, p2, expected)

// 	// Test Case 8: Woman above 50 with anyone → denied (must be alone)
// 	p1 = Person{"Female", 55}
// 	p2 = Person{"Male", 60}
// 	expected = false
// 	totalPassed += RunTest(8, p1, p2, expected)

// 	// Test Case 9: Woman above 50 alone scenario (simulate with neutral partner)
// 	p1 = Person{"Female", 55}
// 	p2 = Person{"Female", 55}
// 	expected = false // still not alone
// 	totalPassed += RunTest(9, p1, p2, expected)

// 	// Test Case 10: Both women above 30 → allowed
// 	p1 = Person{"Female", 35}
// 	p2 = Person{"Female", 40}
// 	expected = true
// 	totalPassed += RunTest(10, p1, p2, expected)

// 	// Test Case 11: Man above 50 with eligible female → allowed
// 	p1 = Person{"Male", 60}
// 	p2 = Person{"Female", 30}
// 	expected = true
// 	totalPassed += RunTest(11, p1, p2, expected)

// 	// Test Case 12: Both men above 50 → allowed
// 	p1 = Person{"Male", 60}
// 	p2 = Person{"Male", 70}
// 	expected = true
// 	totalPassed += RunTest(12, p1, p2, expected)

// 	// Test Case 13: Woman below 20 with woman below 30 → denied
// 	p1 = Person{"Female", 18}
// 	p2 = Person{"Female", 25}
// 	expected = false
// 	totalPassed += RunTest(13, p1, p2, expected)

// 	// Test Case 14: Man exactly 20 → allowed (edge case)
// 	p1 = Person{"Male", 20}
// 	p2 = Person{"Female", 30}
// 	expected = true
// 	totalPassed += RunTest(14, p1, p2, expected)

// 	// Test Case 15: Woman exactly 20 → allowed (edge case)
// 	p1 = Person{"Female", 20}
// 	p2 = Person{"Male", 40}
// 	expected = false
// 	totalPassed += RunTest(15, p1, p2, expected)

// 	fmt.Printf("\n---\nSUMMARY: Passed %d tests | Failed %d tests\n\n", totalPassed, 15-totalPassed)

// }
