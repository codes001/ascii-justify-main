package main

// // "fmt"
// // "log"
// // "os"
// // "strings"

// // var bannerFile string = "shadow.txt"  || "shadow.txt" || "thinkertoy.txt"
// // var bannerFile string = "standard.txt"

// // func main() {
// // 	//Argument mustn't be less than 2
// // 	// if len(os.Args) < 2 {
// // 	// 	log.Fatal("argument must not be less than 2")
// // 	// }
// // 	// args := os.Args[1]
// // 	// input := strings.Split(args, "\n")
// // 	// fmt.Println(input)
// // 	GrantAccess("male", "female", 23, 13)
// // }

// func main() {
// 	RunTests()
// }

// func GrantAccess(personOneGender, personTwoGender string, maleAge, femaleAge int) bool {
// 	var isWithAFemale bool = false

// 	if (maleAge > 50) || (isWithAFemale && femaleAge > 25) {
// 		// fmt.Println("Access")
// 		return true
// 	} else if maleAge < 20 {
// 		// fmt.Println("No access")

// 		return false
// 	} else if femaleAge < 20 || (isWithAFemale && femaleAge > 30) {
// 		// fmt.Println("Access")

// 		return true
// 	} else if femaleAge > 50 {
// 		// fmt.Println("Access")

// 		return true
// 	} else {
// 		// fmt.Println("No access")

// 		return false
// 	}

// }

// // func getStartLine(r rune) int {

// // 	if r < 32 || r > 126 {
// // 		log.Fatal("Not a printable ASCII character")
// // 		return -1
// // 	}
// // 	return int(r-' ')*9 + 1
// // }

// // func printAscii(word string) {
// // 	// bannerFile =

// // 	data, err := os.ReadFile(bannerFile)
// // 	if err != nil {
// // 		log.Fatal("cannot read bannerfile")
// // 	}
// // 	printableLines := strings.Split(string(data), "\n")

// // 	for _, _ = range printableLines {
// // 		var _ [8]string
// // 	}
// // }
