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

	middleYear1stBreuState := 6
	middleYear2BreuState := 7
	middleYear3rdBreuState := 8
	middleYearTwoogeState := 9
	middleYear3GState := 10
	middleYearFOSOState := 11
	middleYearIcebergState := 12
	middleYearSigmaBetaState := 13
	middleYear3rdBergState := 14
	middleYear4thBergState := 15
	middleYearShilohState := 16
	middleYearAcaciaState := 17
	middleYearHomesteadState := 18
	middleYearFoundationState := 19
	middleYearSammyIIState := 20
	middleYearBroHoState := 21
	middleYearPenthouseState := 22
	middleYear1stRobinState := 23
	middleYear2ndRobinState := 24
	middleYear3rdRobinState := 25
	middleYear1stWestWengatzState := 26
	middleYear1stEastWengatzState := 27
	middleYear2ndWestWengatzState := 28
	middleYear2ndCenterWengatzState := 29
	middleYear2ndEastWengatzState := 30
	middleYear3rdWestWengatzState := 31
	middleYear3rdCenterWengatzState := 32
	middleYear3rdEastWengatzState := 33
	middleYear1stWestOlsonState := 34
	middleYear1stEastOlsonState := 35
	middleYear2ndWestOlsonState := 36
	middleYear2ndCenterOlsonState := 37
	middleYear2ndEastOlsonState := 38
	middleYear3rdWestOlsonState := 39
	middleYear3rdCenterOlsonState := 40
	middleYear3rdEastOlsonState := 41
	middleYearCellarState := 42
	middleYear1stNorthEnglishState := 43
	middleYear1stSouthEnglishState := 44
	middleYear2ndNorthEnglishState := 45
	middleYear2ndCenterEnglishState := 46
	middleYear2ndSouthEnglishState := 47
	middleYear3rdNorthEnglishState := 48
	middleYear3rdCenterEnglishState := 49
	middleYear3rdSouthEnglishState := 50
	middleYearApartmentState := 51

	// spouse1stBreuState := 56
	spouse2BreuState := 57
	spouse3rdBreuState := 58
	// spouseTwoogeState := 59
	// spouse3GState := 60
	spouseFOSOState := 61
	// spouseIcebergState := 62
	// spouseSigmaBetaState := 63
	// spouse3rdBergState := 64
	// spouse4thBergState := 65
	// spouseShilohState := 66
	// spouseAcaciaState := 67
	// spouseHomesteadState := 68
	// spouseFoundationState := 69
	// spouseSammyIIState := 70
	// spouseBroHoState := 71
	// spousePenthouseState := 72
	// spouse1stRobinState := 73
	// spouse2ndRobinState := 74
	// spouse3rdRobinState := 75
	// spouse1stWestWengatzState := 76
	// spouse1stEastWengatzState := 77
	// spouse2ndWestWengatzState := 78
	// spouse2ndCenterWengatzState := 79
	// spouse2ndEastWengatzState := 80
	// spouse3rdWestWengatzState := 81
	// spouse3rdCenterWengatzState := 82
	// spouse3rdEastWengatzState := 83
	// spouse1stWestOlsonState := 84
	// spouse1stEastOlsonState := 85
	// spouse2ndWestOlsonState := 86
	// spouse2ndCenterOlsonState := 87
	// spouse2ndEastOlsonState := 88
	// spouse3rdWestOlsonState := 89
	spouse3rdCenterOlsonState := 90
	// spouse3rdEastOlsonState := 91
	// spouseCellarState := 92
	// spouse1stNorthEnglishState := 93
	// spouse1stSouthEnglishState := 94
	// spouse2ndNorthEnglishState := 95
	// spouse2ndCenterEnglishState := 96
	// spouse2ndSouthEnglishState := 97
	// spouse3rdNorthEnglishState := 98
	// spouse3rdCenterEnglishState := 99
	// spouse3rdSouthEnglishState := 100
	spouseApartmentState := 101

	failedState := 102
	unknownState := 103

	for symbol := range studentInfo {
		switch state {

		/**********************************************************
		START TO YEAR
		**********************************************************/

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

		/**********************************************************
		YEAR TO FLOOR
		**********************************************************/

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
				state = middleYear2ndSouthEnglishState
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

		/**********************************************************
		FLOOR TO DEPARTMENT + SPOUSE MATCHING
		**********************************************************/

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
				state = failedState
				break
			case "Education":
				state = spouseFOSOState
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
				state = spouseFOSOState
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

		case middleYearIcebergState:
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

		case middleYearSigmaBetaState:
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

		case middleYear4thBergState:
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

		case middleYearShilohState:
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

		case middleYearAcaciaState:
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

		case middleYearHomesteadState:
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

		case middleYearFoundationState:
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

		case middleYearSammyIIState:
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

		case middleYearBroHoState:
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

		case middleYearPenthouseState:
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

		case middleYear1stRobinState:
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

		case middleYear2ndRobinState:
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

		case middleYear3rdRobinState:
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

		case middleYear1stWestWengatzState:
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

		case middleYear1stEastWengatzState:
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

		case middleYear2ndWestWengatzState:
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

		case middleYear2ndCenterWengatzState:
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

		case middleYear2ndEastWengatzState:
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

		case middleYear3rdWestWengatzState:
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

		case middleYear3rdCenterWengatzState:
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

		case middleYear3rdEastWengatzState:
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

		case middleYear1stWestOlsonState:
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

		case middleYear1stEastOlsonState:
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

		case middleYear2ndWestOlsonState:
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

		case middleYear2ndCenterOlsonState:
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

		case middleYear2ndEastOlsonState:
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

		case middleYear3rdWestOlsonState:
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

		case middleYear3rdCenterOlsonState:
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

		case middleYear3rdEastOlsonState:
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

		case middleYearCellarState:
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

		case middleYear1stNorthEnglishState:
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

		case middleYear1stSouthEnglishState:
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

		case middleYear2ndNorthEnglishState:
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

		case middleYear2ndCenterEnglishState:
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

		case middleYear2ndSouthEnglishState:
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

		case middleYear3rdNorthEnglishState:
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

		case middleYear3rdCenterEnglishState:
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

		case middleYear3rdSouthEnglishState:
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
		}
	}

	return state
}

func ringBySpringMessage(outputState int) string {
	switch outputState {
	case 57: // 2 Breu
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
