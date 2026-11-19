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
	wing = getStudentInfoHelper(
		"Enter your floor and wing if applicable: ",
		"Please enter a valid floor/wing: ",
		WINGS)
	majorDepartment = getStudentInfoHelper(
		"Enter your major's department: ",
		"Please enter a valid major department: ",
		DEPARTMENTS)

	return []string{year, wing, majorDepartment}
}

func ringBySpringDFA(studentInfo []string) int {
	var state int

	startState := 0

	middleYearState := 2
	tooOldState := 3

	offCampusState := 4
	onlineState := 5

	middleYear1stBreuState := 51
	middleYear2BreuState := 52
	middleYear3rdBreuState := 100000000
	middleYearTwoogeState := 53
	middleYear3GState := 54
	middleYearFOSOState := 55
	middleYearIcebergState := 56
	middleYearSigmaBetaState := 57
	middleYear3rdBergState := 58
	middleYear4thBergState := 59
	middleYearShilohState := 60
	middleYearAcaciaState := 61
	middleYearHomesteadState := 62
	middleYearFoundationState := 63
	middleYearSammyIIState := 64
	middleYearBroHoState := 65
	middleYearPenthouseState := 66
	middleYear1stRobinState := 67
	middleYear2ndRobinState := 68
	middleYear3rdRobinState := 69
	middleYear1stWestWengatzState := 70
	middleYear1stEastWengatzState := 71
	middleYear2ndWestWengatzState := 72
	middleYear2ndCenterWengatzState := 73
	middleYear2ndEastWengatzState := 74
	middleYear3rdWestWengatzState := 75
	middleYear3rdCenterWengatzState := 76
	middleYear3rdEastWengatzState := 77
	middleYear1stWestOlsonState := 78
	middleYear1stEastOlsonState := 79
	middleYear2ndWestOlsonState := 80
	middleYear2ndCenterOlsonState := 81
	middleYear2ndEastOlsonState := 82
	middleYear3rdWestOlsonState := 83
	middleYear3rdCenterOlsonState := 84
	middleYear3rdEastOlsonState := 85
	middleYearCellarState := 86
	middleYear1stNorthEnglishState := 87
	middleYear1stSouthEnglishState := 88
	middleYear2ndNorthEnglishState := 87
	middleYear2ndCenterEnglishState := 90
	middleYear2ndEastEnglishState := 91
	middleYear3rdNorthEnglishState := 92
	middleYear3rdCenterEnglishState := 93
	middleYear3rdSouthEnglishState := 94
	middleYearApartmentState := 95

	// spouse1stBreuState := 96
	spouse2BreuState := 97
	spouse3rdBreuState := 98
	/*
		spouseTwoogeState := 99
		spouse3GState := 100
		spouseFOSOState := 101
		spouseIcebergState := 102
		spouseSigmaBetaState := 103
		spouse3rdBergState := 104
		spouse4thBergState := 105
		spouseShilohState := 106
		spouseAcaciaState := 107
		spouseHomesteadState := 108
		spouseFoundationState := 109
		spouseSammyIIState := 110
		spouseBroHoState := 111
		spousePenthouseState := 112
		spouse1stRobinState := 113
		spouse2ndRobinState := 114
		spouse3rdRobinState := 115
		spouse1stWestWengatzState := 116
		spouse1stEastWengatzState := 117
		spouse2ndWestWengatzState := 118
		spouse2ndCenterWengatzState := 119
		spouse2ndEastWengatzState := 120
		spouse3rdWestWengatzState := 121
		spouse3rdCenterWengatzState := 122
		spouse3rdEastWengatzState := 123
		spouse1stWestOlsonState := 124
		spouse1stEastOlsonState := 125
		spouse2ndWestOlsonState := 126
		spouse2ndCenterOlsonState := 127
		spouse2ndEastOlsonState := 128
		spouse3rdWestOlsonState := 129
	*/
	spouse3rdCenterOlsonState := 130
	/*
		spouse3rdEastOlsonState := 131
		spouseCellarState := 132
		spouse1stNorthEnglishState := 133
		spouse1stSouthEnglishState := 134
		spouse2ndNorthEnglishState := 135
		spouse2ndCenterEnglishState := 136
		spouse2ndEastEnglishState := 137
		spouse3rdNorthEnglishState := 138
		spouse3rdCenterEnglishState := 139
		spouse3rdSouthEnglishState := 140

	*/
	spouseApartmentState := 141

	failedState := 142
	unknownState := 143

	for symbol := range studentInfo {
		switch state {

		case startState:
			switch studentInfo[symbol] {
			case "Freshman":
				state = middleYearState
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

		case middleYearState:
			switch studentInfo[symbol] {
			case "1st Breu":
				state = middleYear1stBreuState
			case "2 Breu":
				state = middleYear2BreuState
			case "3rd Breu":
				state = middleYear3rdBreuState
			case "Twooge":
				state = middleYearTwoogeState
			case "3G":
				state = middleYear3GState
			case "FOSO":
				state = middleYearFOSOState
			case "Iceberg":
				state = middleYearIcebergState
			case "Sigma Beta":
				state = middleYearSigmaBetaState
			case "3rd Berg":
				state = middleYear3rdBergState
			case "4th Berg":
				state = middleYear4thBergState
			case "Shiloh":
				state = middleYearShilohState
			case "Acacia":
				state = middleYearAcaciaState
			case "Homestead":
				state = middleYearHomesteadState
			case "Foundation":
				state = middleYearFoundationState
			case "Sammy II":
				state = middleYearSammyIIState
			case "BroHo":
				state = middleYearBroHoState
			case "Penthouse":
				state = middleYearPenthouseState
			case "1st Robin":
				state = middleYear1stRobinState
			case "2nd Robin":
				state = middleYear2ndRobinState
			case "3rd Robin":
				state = middleYear3rdRobinState
			case "1st West Wengatz":
				state = middleYear1stWestWengatzState
			case "1st East Wengatz":
				state = middleYear1stEastWengatzState
			case "2nd West Wengatz":
				state = middleYear2ndWestWengatzState
			case "2nd Center Wengatz":
				state = middleYear2ndCenterWengatzState
			case "2nd East Wengatz":
				state = middleYear2ndEastWengatzState
			case "3rd West Wengatz":
				state = middleYear3rdWestWengatzState
			case "3rd Center Wengatz":
				state = middleYear3rdCenterWengatzState
			case "3rd East Wengatz":
				state = middleYear3rdEastWengatzState
			case "1st West Olson":
				state = middleYear1stWestOlsonState
			case "1st East Olson":
				state = middleYear1stEastOlsonState
			case "2nd West Olson":
				state = middleYear2ndWestOlsonState
			case "2nd Center Olson":
				state = middleYear2ndCenterOlsonState
			case "2nd East Olson":
				state = middleYear2ndEastOlsonState
			case "3rd West Olson":
				state = middleYear3rdWestOlsonState
			case "3rd Center Olson":
				state = middleYear3rdCenterOlsonState
			case "3rd East Olson":
				state = middleYear3rdEastOlsonState
			case "Cellar":
				state = middleYearCellarState
			case "1st North English":
				state = middleYear1stNorthEnglishState
			case "1st South English":
				state = middleYear1stSouthEnglishState
			case "2nd North English":
				state = middleYear2ndNorthEnglishState
			case "2nd Center English":
				state = middleYear2ndCenterEnglishState
			case "2nd East English":
				state = middleYear2ndEastEnglishState
			case "3rd North English":
				state = middleYear3rdNorthEnglishState
			case "3rd Center English":
				state = middleYear3rdCenterEnglishState
			case "3rd South English":
				state = middleYear3rdSouthEnglishState
			case "Apartment or townhouse":
				state = middleYearApartmentState
			case "Off campus":
				state = offCampusState
				break
			case "Online":
				state = onlineState
				break
			}

		case middleYear1stBreuState:
			switch studentInfo[symbol] {
			case "Art, Film, and Media":
				state = spouse2BreuState
				break
			case "Biblical Studies, Christian Ministries, Intercultural Studies & Philosophy":
				state = spouse3rdBreuState
				break
			case "Biology, Environmental Science, and Sustainability":
				state = spouse3rdCenterOlsonState
				break
			case "Cornwall School of Business and Leadership":
				state = failedState
				break
			case "Chemistry and Biochemistry":
				state = unknownState
				break
			case "Communication":
				state = failedState
				break
			case "Computer Science and Artificial Intelligence":
				state = failedState
				break
			case "Education":
				state = unknownState
				break
			case "English and Modern Languages":
				state = unknownState
				break
			case "Higher Education":
				state = unknownState
				break
			case "History, Global, and Political Studies":
				state = spouseApartmentState
				break
			case "Kinesiology":
				state = unknownState
				break
			case "Mathematics":
				state = failedState
				break
			case "Music, Theatre, and Dance":
				state = unknownState
				break
			case "Physician Assistant Studies":
				state = unknownState
				break
			case "Physics and Engineering":
				state = unknownState
				break
			case "Psychology":
				state = unknownState
				break
			case "School of Nursing":
				state = unknownState
				break
			case "Sociology and Social Work":
				state = unknownState
				break
			}

		case middleYear2BreuState:
			switch studentInfo[symbol] {
			case "Art, Film, and Media":
				state = unknownState
				break
			case "Biblical Studies, Christian Ministries, Intercultural Studies & Philosophy":
				state = unknownState
				break
			case "Biology, Environmental Science, and Sustainability":
				state = unknownState
				break
			case "Cornwall School of Business and Leadership":
				state = unknownState
				break
			case "Chemistry and Biochemistry":
				state = unknownState
				break
			case "Communication":
				state = unknownState
				break
			case "Computer Science and Artificial Intelligence":
				state = unknownState
				break
			case "Education":
				state = unknownState
				break
			case "English and Modern Languages":
				state = unknownState
				break
			case "Higher Education":
				state = unknownState
				break
			case "History, Global, and Political Studies":
				state = unknownState
				break
			case "Kinesiology":
				state = unknownState
				break
			case "Mathematics":
				state = unknownState
				break
			case "Music, Theatre, and Dance":
				state = unknownState
				break
			case "Physician Assistant Studies":
				state = unknownState
				break
			case "Physics and Engineering":
				state = unknownState
				break
			case "Psychology":
				state = unknownState
				break
			case "School of Nursing":
				state = unknownState
				break
			case "Sociology and Social Work":
				state = unknownState
				break
			}

		case middleYear3rdBreuState:
			switch studentInfo[symbol] {
			case "Art, Film, and Media":
				state = unknownState
				break
			case "Biblical Studies, Christian Ministries, Intercultural Studies & Philosophy":
				state = unknownState
				break
			case "Biology, Environmental Science, and Sustainability":
				state = unknownState
				break
			case "Cornwall School of Business and Leadership":
				state = unknownState
				break
			case "Chemistry and Biochemistry":
				state = unknownState
				break
			case "Communication":
				state = unknownState
				break
			case "Computer Science and Artificial Intelligence":
				state = unknownState
				break
			case "Education":
				state = unknownState
				break
			case "English and Modern Languages":
				state = unknownState
				break
			case "Higher Education":
				state = unknownState
				break
			case "History, Global, and Political Studies":
				state = unknownState
				break
			case "Kinesiology":
				state = unknownState
				break
			case "Mathematics":
				state = unknownState
				break
			case "Music, Theatre, and Dance":
				state = unknownState
				break
			case "Physician Assistant Studies":
				state = unknownState
				break
			case "Physics and Engineering":
				state = unknownState
				break
			case "Psychology":
				state = unknownState
				break
			case "School of Nursing":
				state = unknownState
				break
			case "Sociology and Social Work":
				state = unknownState
				break
			}

		case middleYearTwoogeState:
			switch studentInfo[symbol] {
			case "Art, Film, and Media":
				state = unknownState
				break
			case "Biblical Studies, Christian Ministries, Intercultural Studies & Philosophy":
				state = unknownState
				break
			case "Biology, Environmental Science, and Sustainability":
				state = unknownState
				break
			case "Cornwall School of Business and Leadership":
				state = unknownState
				break
			case "Chemistry and Biochemistry":
				state = unknownState
				break
			case "Communication":
				state = unknownState
				break
			case "Computer Science and Artificial Intelligence":
				state = unknownState
				break
			case "Education":
				state = unknownState
				break
			case "English and Modern Languages":
				state = unknownState
				break
			case "Higher Education":
				state = unknownState
				break
			case "History, Global, and Political Studies":
				state = unknownState
				break
			case "Kinesiology":
				state = unknownState
				break
			case "Mathematics":
				state = unknownState
				break
			case "Music, Theatre, and Dance":
				state = unknownState
				break
			case "Physician Assistant Studies":
				state = unknownState
				break
			case "Physics and Engineering":
				state = unknownState
				break
			case "Psychology":
				state = unknownState
				break
			case "School of Nursing":
				state = unknownState
				break
			case "Sociology and Social Work":
				state = unknownState
				break
			}

		case middleYear3GState:
			switch studentInfo[symbol] {
			case "Art, Film, and Media":
				state = unknownState
				break
			case "Biblical Studies, Christian Ministries, Intercultural Studies & Philosophy":
				state = unknownState
				break
			case "Biology, Environmental Science, and Sustainability":
				state = unknownState
				break
			case "Cornwall School of Business and Leadership":
				state = unknownState
				break
			case "Chemistry and Biochemistry":
				state = unknownState
				break
			case "Communication":
				state = unknownState
				break
			case "Computer Science and Artificial Intelligence":
				state = unknownState
				break
			case "Education":
				state = unknownState
				break
			case "English and Modern Languages":
				state = unknownState
				break
			case "Higher Education":
				state = unknownState
				break
			case "History, Global, and Political Studies":
				state = unknownState
				break
			case "Kinesiology":
				state = unknownState
				break
			case "Mathematics":
				state = unknownState
				break
			case "Music, Theatre, and Dance":
				state = unknownState
				break
			case "Physician Assistant Studies":
				state = unknownState
				break
			case "Physics and Engineering":
				state = unknownState
				break
			case "Psychology":
				state = unknownState
				break
			case "School of Nursing":
				state = unknownState
				break
			case "Sociology and Social Work":
				state = unknownState
				break
			}

		case middleYearFOSOState:
			switch studentInfo[symbol] {
			case "Art, Film, and Media":
				state = unknownState
				break
			case "Biblical Studies, Christian Ministries, Intercultural Studies & Philosophy":
				state = unknownState
				break
			case "Biology, Environmental Science, and Sustainability":
				state = unknownState
				break
			case "Cornwall School of Business and Leadership":
				state = unknownState
				break
			case "Chemistry and Biochemistry":
				state = unknownState
				break
			case "Communication":
				state = unknownState
				break
			case "Computer Science and Artificial Intelligence":
				state = unknownState
				break
			case "Education":
				state = unknownState
				break
			case "English and Modern Languages":
				state = unknownState
				break
			case "Higher Education":
				state = unknownState
				break
			case "History, Global, and Political Studies":
				state = unknownState
				break
			case "Kinesiology":
				state = unknownState
				break
			case "Mathematics":
				state = unknownState
				break
			case "Music, Theatre, and Dance":
				state = unknownState
				break
			case "Physician Assistant Studies":
				state = unknownState
				break
			case "Physics and Engineering":
				state = unknownState
				break
			case "Psychology":
				state = unknownState
				break
			case "School of Nursing":
				state = unknownState
				break
			case "Sociology and Social Work":
				state = unknownState
				break
			}

			// TODO: Add the rest of the cases
		}
	}

	return state
}

func ringBySpringMessage(outputState int) string {
	switch outputState {
	case 97: // 2 Breu
		return "During Christmas escape room, you will find your wife on 2 Breu."
	}
	return ""
}

func main() {
	studentInfo := getStudentInfo()
	outputState := ringBySpringDFA(studentInfo)
	message := ringBySpringMessage(outputState)

	fmt.Println(message)
}
