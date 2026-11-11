package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
)

func getStudentInfoHelper(inputMessage string, retryInputMessage string, validInputs []string) string {
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Print(inputMessage)
	for {
		scanner.Scan()
		input := scanner.Text()
		if slices.Contains(validInputs, input) {
			return input
		}

		fmt.Print(retryInputMessage)
	}
}

func getStudentInfo() []string {
	SCHOOL_YEARS := []string{"Freshman", "Sophomore", "Junior", "Senior", "Super Senior+"}
	DEPARTMENTS := []string{
		"Art, Film, and Media",
		"Biblical Studies, Christian Ministries, Intercultural Studies & Philosophy",
		"Biology, Environmental Science, and Sustainability",
		"Cornwall School of Business and Leadership",
		"Chemistry and Biochemistry",
		"Communication",
		"Computer Science and Artificial Intelligence",
		"Education",
		"English and Modern Languages",
		"Higher Education",
		"History, Global, and Political Studies",
		"Kinesiology",
		"Mathematics",
		"Music, Theatre, and Dance",
		"Physician Assistant Studies",
		"Physics and Engineering",
		"Psychology",
		"School of Nursing",
		"Sociology and Social Work",
	}
	WINGS := []string{
		"1st Breu",
		"2 Breu",
		"3rd Breu",
		"Twooge",
		"3G",
		"FOSO",
		"Iceberg",
		"Sigma Beta",
		"3rd Berg",
		"4th Berg",
		"Shiloh",
		"Acacia",
		"Homestead",
		"Foundation",
		"Sammy II",
		"BroHo",
		"Penthouse",
		"1st Robin",
		"2nd Robin",
		"3rd Robin",
		"1st West Wengatz",
		"1st East Wengatz",
		"2nd West Wengatz",
		"2nd Center Wengatz",
		"2nd East Wengatz",
		"3rd West Wengatz",
		"3rd Center Wengatz",
		"3rd East Wengatz",
		"1st West Olson",
		"1st East Olson",
		"2nd West Olson",
		"2nd Center Olson",
		"2nd East Olson",
		"3rd West Olson",
		"3rd Center Olson",
		"3rd East Olson",
		"Cellar",
		"1st North English",
		"1st South English",
		"2nd North English",
		"2nd Center English",
		"2nd East English",
		"3rd North English",
		"3rd Center English",
		"3rd South English",
		"Apartment or townhouse",
		"Off campus",
		"Online",
	}

	var year string
	var majorDepartment string
	var wing string

	year = getStudentInfoHelper(
		"Enter your school year: ",
		"Please enter a valid school year: ",
		SCHOOL_YEARS)
	majorDepartment = getStudentInfoHelper(
		"Enter your major's department: ",
		"Please enter a valid major department: ",
		DEPARTMENTS)
	wing = getStudentInfoHelper(
		"Enter your floor and wing if applicable: ",
		"Please enter a valid floor/wing: ",
		WINGS)

	return []string{year, majorDepartment, wing}
}

func ringBySpringNFA(studentInfo []string) int {

	return -1
}

func ringBySpringMessage(outputState int) string {
	return ""
}

func main() {
	studentInfo := getStudentInfo()
	outputState := ringBySpringNFA(studentInfo)
	message := ringBySpringMessage(outputState)

	fmt.Println(message)
}
