package final

import "fmt"

func ringBySpringCFG(input string) int {
	var state int
	startState := 0
	tooLateState := 1
	unsuccessfulState := 2
	giveUpState := 3

	logStates := []int{y1D1W1State, tooLateState, unsuccessfulState, giveUpState}
	state = startState

	start := "S"
	grammar := map[string][]string{
		start: {""},

		"S": {"Y", ",", "D", ",", "W"},
		"Y": {"Freshman", "Sophomore", "Junior", "Senior", "5th+ Year"},
		"D": {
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
		},
		"W": {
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
		},
	}

	return state
}

func ringBySpringNFA(inputState int) int {
	return -1
}

func ringBySpringMessage(outputState int) string {
	return ""
}

func main() {
	// TODO: Find a way to get input from the user or show a bunch of different cases
	input := "5th+ Year, 1st Breu, Computer Science and Artificial Intelligence"

	inputState := ringBySpringCFG(input)
	outputState := ringBySpringNFA(inputState)
	message := ringBySpringMessage(outputState)

	fmt.Println(message)
}
