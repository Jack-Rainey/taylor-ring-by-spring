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
	var state int

	startState := 0

	freshmanState := 1
	middleYearState := 2
	tooOldState := 3

	offCampusState := 4
	onlineState := 5

	freshman1stBreuState := 6
	freshman2Or3rdBreuState := 7

	for symbol := range studentInfo {
		switch state {

		case startState:
			switch studentInfo[symbol] {
			case "Freshman":
				state = freshmanState
			case "Sophomore":
				state = middleYearState
			case "Junior":
				state = middleYearState
			case "Senior":
				state = tooOldState
				break
			case "Super Senior +":
				state = tooOldState
				break
			}

		case freshmanState:
			switch studentInfo[symbol] {
			case "1st Breu":
				state = freshman1stBreuState
			case "2 Breu":
				state = freshman2Or3rdBreuState
			case "3rd Breu":
				state = freshman2Or3rdBreuState
			case "Twooge":
				return -1
			case "3G":
				return -1
			case "FOSO":
				return -1
			case "Iceberg":
				return -1
			case "Sigma Beta":
				return -1
			case "3rd Berg":
				return -1
			case "4th Berg":
				return -1
			case "Shiloh":
				return -1
			case "Acacia":
				return -1
			case "Homestead":
				return -1
			case "Foundation":
				return -1
			case "Sammy II":
				return -1
			case "BroHo":
				return -1
			case "Penthouse":
				return -1
			case "1st Robin":
				return -1
			case "2nd Robin":
				return -1
			case "3rd Robin":
				return -1
			case "1st West Wengatz":
				return -1
			case "1st East Wengatz":
				return -1
			case "2nd West Wengatz":
				return -1
			case "2nd Center Wengatz":
				return -1
			case "2nd East Wengatz":
				return -1
			case "3rd West Wengatz":
				return -1
			case "3rd Center Wengatz":
				return -1
			case "3rd East Wengatz":
				return -1
			case "1st West Olson":
				return -1
			case "1st East Olson":
				return -1
			case "2nd West Olson":
				return -1
			case "2nd Center Olson":
				return -1
			case "2nd East Olson":
				return -1
			case "3rd West Olson":
				return -1
			case "3rd Center Olson":
				return -1
			case "3rd East Olson":
				return -1
			case "Cellar":
				return -1
			case "1st North English":
				return -1
			case "1st South English":
				return -1
			case "2nd North English":
				return -1
			case "2nd Center English":
				return -1
			case "2nd East English":
				return -1
			case "3rd North English":
				return -1
			case "3rd Center English":
				return -1
			case "3rd South English":
				return -1
			case "Apartment or townhouse":
				return -1
			case "Off campus":
				state = offCampusState
				break
			case "Online":
				state = onlineState
				break
			}

		case middleYearState:
			switch studentInfo[symbol] {
			case "1st Breu":
				return -1
			case "2 Breu":
				return -1
			case "3rd Breu":
				return -1
			case "Twooge":
				return -1
			case "3G":
				return -1
			case "FOSO":
				return -1
			case "Iceberg":
				return -1
			case "Sigma Beta":
				return -1
			case "3rd Berg":
				return -1
			case "4th Berg":
				return -1
			case "Shiloh":
				return -1
			case "Acacia":
				return -1
			case "Homestead":
				return -1
			case "Foundation":
				return -1
			case "Sammy II":
				return -1
			case "BroHo":
				return -1
			case "Penthouse":
				return -1
			case "1st Robin":
				return -1
			case "2nd Robin":
				return -1
			case "3rd Robin":
				return -1
			case "1st West Wengatz":
				return -1
			case "1st East Wengatz":
				return -1
			case "2nd West Wengatz":
				return -1
			case "2nd Center Wengatz":
				return -1
			case "2nd East Wengatz":
				return -1
			case "3rd West Wengatz":
				return -1
			case "3rd Center Wengatz":
				return -1
			case "3rd East Wengatz":
				return -1
			case "1st West Olson":
				return -1
			case "1st East Olson":
				return -1
			case "2nd West Olson":
				return -1
			case "2nd Center Olson":
				return -1
			case "2nd East Olson":
				return -1
			case "3rd West Olson":
				return -1
			case "3rd Center Olson":
				return -1
			case "3rd East Olson":
				return -1
			case "Cellar":
				return -1
			case "1st North English":
				return -1
			case "1st South English":
				return -1
			case "2nd North English":
				return -1
			case "2nd Center English":
				return -1
			case "2nd East English":
				return -1
			case "3rd North English":
				return -1
			case "3rd Center English":
				return -1
			case "3rd South English":
				return -1
			case "Apartment or townhouse":
				return -1
			case "Off campus":
				state = offCampusState
				break
			case "Online":
				state = onlineState
				break
			}
		}
	}

	return state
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
