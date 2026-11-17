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
	freshmanTwoogeState := 8
	freshman3GState := 9
	freshmanFOSOState := 10
	freshmanIcebergState := 11
	freshmanSigmaBetaState := 12
	freshman3rdBergState := 13
	freshman4thBergState := 14
	freshmanShilohState := 15
	freshmanAcaciaState := 16
	freshmanHomesteadState := 17
	freshmanFoundationState := 18
	freshmanSammyIIState := 19
	freshmanBroHoState := 20
	freshmanPenthouseState := 21
	freshman1stRobinState := 22
	freshman2ndRobinState := 23
	freshman3rdRobinState := 24
	freshman1stWestWengatzState := 25
	freshman1stEastWengatzState := 26
	freshman2ndWestWengatzState := 27
	freshman2ndCenterWengatzState := 28
	freshman2ndEastWengatzState := 29
	freshman3rdWestWengatzState := 30
	freshman3rdCenterWengatzState := 31
	freshman3rdEastWengatzState := 32
	freshman1stWestOlsonState := 33
	freshman1stEastOlsonState := 34
	freshman2ndWestOlsonState := 35
	freshman2ndCenterOlsonState := 36
	freshman2ndEastOlsonState := 37
	freshman3rdWestOlsonState := 38
	freshman3rdCenterOlsonState := 39
	freshman3rdEastOlsonState := 40
	freshmanCellarState := 41
	freshman1stNorthEnglishState := 42
	freshman1stSouthEnglishState := 43
	freshman2ndNorthEnglishState := 44
	freshman2ndCenterEnglishState := 45
	freshman2ndEastEnglishState := 46
	freshman3rdNorthEnglishState := 47
	freshman3rdCenterEnglishState := 48
	freshman3rdSouthEnglishState := 49
	freshmanApartmentState := 50
	middleYear1stBreuState := 51
	middleYear2Or3rdBreuState := 52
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
				state = freshmanTwoogeState
			case "3G":
				state = freshman3GState
			case "FOSO":
				state = freshmanFOSOState
			case "Iceberg":
				state = freshmanIcebergState
			case "Sigma Beta":
				state = freshmanSigmaBetaState
			case "3rd Berg":
				state = freshman3rdBergState
			case "4th Berg":
				state = freshman4thBergState
			case "Shiloh":
				state = freshmanShilohState
			case "Acacia":
				state = freshmanAcaciaState
			case "Homestead":
				state = freshmanHomesteadState
			case "Foundation":
				state = freshmanFoundationState
			case "Sammy II":
				state = freshmanSammyIIState
			case "BroHo":
				state = freshmanBroHoState
			case "Penthouse":
				state = freshmanPenthouseState
			case "1st Robin":
				state = freshman1stRobinState
			case "2nd Robin":
				state = freshman2ndRobinState
			case "3rd Robin":
				state = freshman3rdRobinState
			case "1st West Wengatz":
				state = freshman1stWestWengatzState
			case "1st East Wengatz":
				state = freshman1stEastWengatzState
			case "2nd West Wengatz":
				state = freshman2ndWestWengatzState
			case "2nd Center Wengatz":
				state = freshman2ndCenterWengatzState
			case "2nd East Wengatz":
				state = freshman2ndEastWengatzState
			case "3rd West Wengatz":
				state = freshman3rdWestWengatzState
			case "3rd Center Wengatz":
				state = freshman3rdCenterWengatzState
			case "3rd East Wengatz":
				state = freshman3rdEastWengatzState
			case "1st West Olson":
				state = freshman1stWestOlsonState
			case "1st East Olson":
				state = freshman1stEastOlsonState
			case "2nd West Olson":
				state = freshman2ndWestOlsonState
			case "2nd Center Olson":
				state = freshman2ndCenterOlsonState
			case "2nd East Olson":
				state = freshman2ndEastOlsonState
			case "3rd West Olson":
				state = freshman3rdWestOlsonState
			case "3rd Center Olson":
				state = freshman3rdCenterOlsonState
			case "3rd East Olson":
				state = freshman3rdEastOlsonState
			case "Cellar":
				state = freshmanCellarState
			case "1st North English":
				state = freshman1stNorthEnglishState
			case "1st South English":
				state = freshman1stSouthEnglishState
			case "2nd North English":
				state = freshman2ndNorthEnglishState
			case "2nd Center English":
				state = freshman2ndCenterEnglishState
			case "2nd East English":
				state = freshman2ndEastEnglishState
			case "3rd North English":
				state = freshman3rdNorthEnglishState
			case "3rd Center English":
				state = freshman3rdCenterEnglishState
			case "3rd South English":
				state = freshman3rdSouthEnglishState
			case "Apartment or townhouse":
				state = freshmanApartmentState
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
				state = middleYear1stBreuState
			case "2 Breu":
				state = middleYear2Or3rdBreuState
			case "3rd Breu":
				state = middleYear2Or3rdBreuState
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

		case freshman1stBreuState:
			switch studentInfo[symbol] {
			case "Art, Film, and Media":
				break
			case "Biblical Studies, Christian Ministries, Intercultural Studies & Philosophy":
				break
			case "Biology, Environmental Science, and Sustainability":
				break
			case "Cornwall School of Business and Leadership":
				break
			case "Chemistry and Biochemistry":
				break
			case "Communication":
				break
			case "Computer Science and Artificial Intelligence":
				break
			case "Education":
				break
			case "English and Modern Languages":
				break
			case "Higher Education":
				break
			case "History, Global, and Political Studies":
				break
			case "Kinesiology":
				break
			case "Mathematics":
				break
			case "Music, Theatre, and Dance":
				break
			case "Physician Assistant Studies":
				break
			case "Physics and Engineering":
				break
			case "Psychology":
				break
			case "School of Nursing":
				break
			case "Sociology and Social Work":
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
