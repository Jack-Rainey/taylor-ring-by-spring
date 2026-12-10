package main

func ringBySpringDFA(studentInfo []string) int {
	var state int

	startState := 0

	middleYearState := 2
	tooOldState := 3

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

	spouse1stBreuState := 56
	spouse2BreuState := 57
	spouse3rdBreuState := 58
	spouseTwoogeState := 59
	spouse3GState := 60
	spouseFOSOState := 61
	spouseIcebergState := 62
	spouseSigmaBetaState := 63
	spouse3rdBergState := 64
	spouse4thBergState := 65
	spouseShilohState := 66
	// spouseAcaciaState := 67
	// spouseHomesteadState := 68
	spouseFoundationState := 69
	spouseSammyIIState := 70
	spouseBroHoState := 71
	spousePenthouseState := 72
	spouse1stRobinState := 73
	spouse2ndRobinState := 74
	// spouse3rdRobinState := 75
	spouse1stWestWengatzState := 76
	spouse1stEastWengatzState := 77
	spouse2ndWestWengatzState := 78
	spouse2ndCenterWengatzState := 79
	spouse2ndEastWengatzState := 80
	spouse3rdWestWengatzState := 81
	spouse3rdCenterWengatzState := 82
	spouse3rdEastWengatzState := 83
	spouse1stWestOlsonState := 84
	spouse1stEastOlsonState := 85
	spouse2ndWestOlsonState := 86
	spouse2ndCenterOlsonState := 87
	spouse2ndEastOlsonState := 88
	spouse3rdWestOlsonState := 89
	spouse3rdCenterOlsonState := 90
	spouse3rdEastOlsonState := 91
	spouseCellarState := 92
	spouse1stNorthEnglishState := 93
	// spouse1stSouthEnglishState := 94
	spouse2ndNorthEnglishState := 95
	spouse2ndCenterEnglishState := 96
	spouse2ndSouthEnglishState := 97
	spouse3rdNorthEnglishState := 98
	spouse3rdCenterEnglishState := 99
	spouse3rdSouthEnglishState := 100
	spouseApartmentState := 101

	failedState := 102
	unknownState := 103
	spouseOffCampusState := 105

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
			case "Super Senior+":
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
				state = failedState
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
				state = spouse1stNorthEnglishState
				break
			case "Chemistry and Biochemistry":
				state = spouse2BreuState
				break
			case "Communication":
				state = spouseApartmentState
				break
			case "Computer Science and Artificial Intelligence":
				state = failedState
				break
			case "Education":
				state = spouse2BreuState
				break
			case "English and Modern Languages":
				state = spouse3rdBreuState
				break
			case "Higher Education":
				state = spouse3rdBreuState
				break
			case "History, Global, and Political Studies":
				state = spouseApartmentState
				break
			case "Kinesiology":
				state = spouse2BreuState
				break
			case "Mathematics":
				state = spouse2BreuState
				break
			case "Music, Theatre, and Dance":
				state = spouse3rdCenterOlsonState
				break
			case "Physician Assistant Studies":
				state = failedState
				break
			case "Physics and Engineering":
				state = failedState
				break
			case "Psychology":
				state = failedState
				break
			case "School of Nursing":
				state = spouse3rdBreuState
				break
			case "Sociology and Social Work":
				state = failedState
				break
			}

		case middleYear2BreuState:
			switch studentInfo[symbol] {
			case "Art, Film, and Media":
				state = spouse1stBreuState
				break
			case "Biblical Studies, Christian Ministries, Intercultural Studies & Philosophy":
				state = unknownState
				break
			case "Biology, Environmental Science, and Sustainability":
				state = spouseSammyIIState
				break
			case "Cornwall School of Business and Leadership":
				state = spousePenthouseState
				break
			case "Chemistry and Biochemistry":
				state = unknownState
				break
			case "Communication":
				state = unknownState
				break
			case "Computer Science and Artificial Intelligence":
				state = spouse1stBreuState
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
				state = spouse1stBreuState
				break
			case "Music, Theatre, and Dance":
				state = unknownState
				break
			case "Physician Assistant Studies":
				state = unknownState
				break
			case "Physics and Engineering":
				state = failedState
				break
			case "Psychology":
				state = spousePenthouseState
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
				state = spouse1stBreuState
				break
			case "Biblical Studies, Christian Ministries, Intercultural Studies & Philosophy":
				state = spouse1stBreuState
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
				state = spouse1stBreuState
				break
			case "Music, Theatre, and Dance":
				state = unknownState
				break
			case "Physician Assistant Studies":
				state = unknownState
				break
			case "Physics and Engineering":
				state = failedState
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
				state = spouse1stBreuState
				break
			case "Biblical Studies, Christian Ministries, Intercultural Studies & Philosophy":
				state = spouseFOSOState
				break
			case "Biology, Environmental Science, and Sustainability":
				state = spouseFOSOState
				break
			case "Cornwall School of Business and Leadership":
				state = spouseFOSOState
				break
			case "Chemistry and Biochemistry":
				state = spouseFOSOState
				break
			case "Communication":
				state = spouseFOSOState
				break
			case "Computer Science and Artificial Intelligence":
				state = failedState
				break
			case "Education":
				state = spouseFOSOState
				break
			case "English and Modern Languages":
				state = spouseFOSOState
				break
			case "Higher Education":
				state = spouseFOSOState
				break
			case "History, Global, and Political Studies":
				state = spouseFOSOState
				break
			case "Kinesiology":
				state = spouseSammyIIState
				break
			case "Mathematics":
				state = spouseFOSOState
				break
			case "Music, Theatre, and Dance":
				state = spouseFOSOState
				break
			case "Physician Assistant Studies":
				state = spouseFOSOState
				break
			case "Physics and Engineering":
				state = spouseOffCampusState
				break
			case "Psychology":
				state = spouseFOSOState
				break
			case "School of Nursing":
				state = spouseFOSOState
				break
			case "Sociology and Social Work":
				state = spouseFOSOState
				break
			}

		case middleYear3GState:
			switch studentInfo[symbol] {
			case "Art, Film, and Media":
				state = spouseFOSOState
				break
			case "Biblical Studies, Christian Ministries, Intercultural Studies & Philosophy":
				state = spouseFOSOState
				break
			case "Biology, Environmental Science, and Sustainability":
				state = spouseFOSOState
				break
			case "Cornwall School of Business and Leadership":
				state = spouseFOSOState
				break
			case "Chemistry and Biochemistry":
				state = spouseFOSOState
				break
			case "Communication":
				state = spouseFOSOState
				break
			case "Computer Science and Artificial Intelligence":
				state = failedState
				break
			case "Education":
				state = spouseFOSOState
				break
			case "English and Modern Languages":
				state = spouseFOSOState
				break
			case "Higher Education":
				state = spouseFOSOState
				break
			case "History, Global, and Political Studies":
				state = spouseFOSOState
				break
			case "Kinesiology":
				state = spouseFOSOState
				break
			case "Mathematics":
				state = spouseFOSOState
				break
			case "Music, Theatre, and Dance":
				state = spouseOffCampusState
				break
			case "Physician Assistant Studies":
				state = spouseFOSOState
				break
			case "Physics and Engineering":
				state = failedState
				break
			case "Psychology":
				state = spouseFOSOState
				break
			case "School of Nursing":
				state = spouseFOSOState
				break
			case "Sociology and Social Work":
				state = spouseFOSOState
				break
			}

		case middleYearFOSOState:
			switch studentInfo[symbol] {
			case "Art, Film, and Media":
				state = spouseTwoogeState
				break
			case "Biblical Studies, Christian Ministries, Intercultural Studies & Philosophy":
				state = spouse3GState
				break
			case "Biology, Environmental Science, and Sustainability":
				state = spouse3GState
				break
			case "Cornwall School of Business and Leadership":
				state = spouseTwoogeState
				break
			case "Chemistry and Biochemistry":
				state = spouse3GState
				break
			case "Communication":
				state = spouseTwoogeState
				break
			case "Computer Science and Artificial Intelligence":
				state = spouse3GState
				break
			case "Education":
				state = spouse3GState
				break
			case "English and Modern Languages":
				state = spouse3GState
				break
			case "Higher Education":
				state = spouseTwoogeState
				break
			case "History, Global, and Political Studies":
				state = spouse3GState
				break
			case "Kinesiology":
				state = spouseTwoogeState
				break
			case "Mathematics":
				state = spouseOffCampusState
				break
			case "Music, Theatre, and Dance":
				state = spouseTwoogeState
				break
			case "Physician Assistant Studies":
				state = spouseTwoogeState
				break
			case "Physics and Engineering":
				state = spouse3GState
				break
			case "Psychology":
				state = spouseTwoogeState
				break
			case "School of Nursing":
				state = spouse3GState
				break
			case "Sociology and Social Work":
				state = spouseTwoogeState
				break
			}

		case middleYearIcebergState:
			switch studentInfo[symbol] {
			case "Art, Film, and Media":
				state = spouse3rdBergState
				break
			case "Biblical Studies, Christian Ministries, Intercultural Studies & Philosophy":
				state = spouse3rdBergState
				break
			case "Biology, Environmental Science, and Sustainability":
				state = spouse3rdBergState
				break
			case "Cornwall School of Business and Leadership":
				state = spouse3rdBergState
				break
			case "Chemistry and Biochemistry":
				state = spouse3rdBergState
				break
			case "Communication":
				state = spouse3rdBergState
				break
			case "Computer Science and Artificial Intelligence":
				state = failedState
				break
			case "Education":
				state = spouse3rdBergState
				break
			case "English and Modern Languages":
				state = spouse3rdBergState
				break
			case "Higher Education":
				state = spouse3rdBergState
				break
			case "History, Global, and Political Studies":
				state = spouse3rdBergState
				break
			case "Kinesiology":
				state = spouse3rdBergState
				break
			case "Mathematics":
				state = spouse3rdBergState
				break
			case "Music, Theatre, and Dance":
				state = spouse3rdBergState
				break
			case "Physician Assistant Studies":
				state = spouse3rdBergState
				break
			case "Physics and Engineering":
				state = failedState
				break
			case "Psychology":
				state = spouse3rdBergState
				break
			case "School of Nursing":
				state = spouse3rdBergState
				break
			case "Sociology and Social Work":
				state = spouse3rdBergState
				break
			}

		case middleYearSigmaBetaState:
			switch studentInfo[symbol] {
			case "Art, Film, and Media":
				state = spouse4thBergState
				break
			case "Biblical Studies, Christian Ministries, Intercultural Studies & Philosophy":
				state = spouse4thBergState
				break
			case "Biology, Environmental Science, and Sustainability":
				state = spouse4thBergState
				break
			case "Cornwall School of Business and Leadership":
				state = spouse4thBergState
				break
			case "Chemistry and Biochemistry":
				state = spouse4thBergState
				break
			case "Communication":
				state = spouse4thBergState
				break
			case "Computer Science and Artificial Intelligence":
				state = failedState
				break
			case "Education":
				state = spouse4thBergState
				break
			case "English and Modern Languages":
				state = spouse4thBergState
				break
			case "Higher Education":
				state = spouse4thBergState
				break
			case "History, Global, and Political Studies":
				state = spouse4thBergState
				break
			case "Kinesiology":
				state = spouse4thBergState
				break
			case "Mathematics":
				state = spouse4thBergState
				break
			case "Music, Theatre, and Dance":
				state = spouse4thBergState
				break
			case "Physician Assistant Studies":
				state = spouse4thBergState
				break
			case "Physics and Engineering":
				state = failedState
				break
			case "Psychology":
				state = spouse4thBergState
				break
			case "School of Nursing":
				state = spouse4thBergState
				break
			case "Sociology and Social Work":
				state = spouse4thBergState
				break
			}

		case middleYear3rdBergState:
			switch studentInfo[symbol] {
			case "Art, Film, and Media":
				state = spouseIcebergState
				break
			case "Biblical Studies, Christian Ministries, Intercultural Studies & Philosophy":
				state = spouseIcebergState
				break
			case "Biology, Environmental Science, and Sustainability":
				state = spouseIcebergState
				break
			case "Cornwall School of Business and Leadership":
				state = spouseIcebergState
				break
			case "Chemistry and Biochemistry":
				state = spouseIcebergState
				break
			case "Communication":
				state = spouseIcebergState
				break
			case "Computer Science and Artificial Intelligence":
				state = spouseFoundationState
				break
			case "Education":
				state = spouseIcebergState
				break
			case "English and Modern Languages":
				state = spouseIcebergState
				break
			case "Higher Education":
				state = spouseIcebergState
				break
			case "History, Global, and Political Studies":
				state = spouseIcebergState
				break
			case "Kinesiology":
				state = spouseIcebergState
				break
			case "Mathematics":
				state = spouseIcebergState
				break
			case "Music, Theatre, and Dance":
				state = spouseIcebergState
				break
			case "Physician Assistant Studies":
				state = spouseIcebergState
				break
			case "Physics and Engineering":
				state = failedState
				break
			case "Psychology":
				state = spouseIcebergState
				break
			case "School of Nursing":
				state = spouseIcebergState
				break
			case "Sociology and Social Work":
				state = spouseIcebergState
				break
			}

		case middleYear4thBergState:
			switch studentInfo[symbol] {
			case "Art, Film, and Media":
				state = spouseSigmaBetaState
				break
			case "Biblical Studies, Christian Ministries, Intercultural Studies & Philosophy":
				state = spouseSigmaBetaState
				break
			case "Biology, Environmental Science, and Sustainability":
				state = spouseSigmaBetaState
				break
			case "Cornwall School of Business and Leadership":
				state = spouseSigmaBetaState
				break
			case "Chemistry and Biochemistry":
				state = spouseSigmaBetaState
				break
			case "Communication":
				state = spouseSigmaBetaState
				break
			case "Computer Science and Artificial Intelligence":
				state = spouseFoundationState
				break
			case "Education":
				state = spouseSigmaBetaState
				break
			case "English and Modern Languages":
				state = spouseSigmaBetaState
				break
			case "Higher Education":
				state = spouseSigmaBetaState
				break
			case "History, Global, and Political Studies":
				state = spouseSigmaBetaState
				break
			case "Kinesiology":
				state = spouseSigmaBetaState
				break
			case "Mathematics":
				state = spouseSigmaBetaState
				break
			case "Music, Theatre, and Dance":
				state = spouseSigmaBetaState
				break
			case "Physician Assistant Studies":
				state = spouseSigmaBetaState
				break
			case "Physics and Engineering":
				state = failedState
				break
			case "Psychology":
				state = spouseSigmaBetaState
				break
			case "School of Nursing":
				state = spouseSigmaBetaState
				break
			case "Sociology and Social Work":
				state = spouseSigmaBetaState
				break
			}

		case middleYearShilohState:
			switch studentInfo[symbol] {
			case "Art, Film, and Media":
				state = spouse1stBreuState
				break
			case "Biblical Studies, Christian Ministries, Intercultural Studies & Philosophy":
				state = spouseFoundationState
				break
			case "Biology, Environmental Science, and Sustainability":
				state = spouseFoundationState
				break
			case "Cornwall School of Business and Leadership":
				state = spouseFoundationState
				break
			case "Chemistry and Biochemistry":
				state = spouseFoundationState
				break
			case "Communication":
				state = spouseFoundationState
				break
			case "Computer Science and Artificial Intelligence":
				state = failedState
				break
			case "Education":
				state = spouseFoundationState
				break
			case "English and Modern Languages":
				state = spouseFoundationState
				break
			case "Higher Education":
				state = spouseFoundationState
				break
			case "History, Global, and Political Studies":
				state = spouseFoundationState
				break
			case "Kinesiology":
				state = spouseFoundationState
				break
			case "Mathematics":
				state = failedState
				break
			case "Music, Theatre, and Dance":
				state = spouseFoundationState
				break
			case "Physician Assistant Studies":
				state = spouseFoundationState
				break
			case "Physics and Engineering":
				state = failedState
				break
			case "Psychology":
				state = spouseFoundationState
				break
			case "School of Nursing":
				state = spouseFoundationState
				break
			case "Sociology and Social Work":
				state = spouseFoundationState
				break
			}

		case middleYearAcaciaState:
			switch studentInfo[symbol] {
			case "Art, Film, and Media":
				state = spouse1stBreuState
				break
			case "Biblical Studies, Christian Ministries, Intercultural Studies & Philosophy":
				state = spouseFoundationState
				break
			case "Biology, Environmental Science, and Sustainability":
				state = spouseFoundationState
				break
			case "Cornwall School of Business and Leadership":
				state = spouseIcebergState
				break
			case "Chemistry and Biochemistry":
				state = spouseFoundationState
				break
			case "Communication":
				state = spouseFoundationState
				break
			case "Computer Science and Artificial Intelligence":
				state = failedState
				break
			case "Education":
				state = spouseFoundationState
				break
			case "English and Modern Languages":
				state = spouseFoundationState
				break
			case "Higher Education":
				state = spouseFoundationState
				break
			case "History, Global, and Political Studies":
				state = failedState
				break
			case "Kinesiology":
				state = spouseFoundationState
				break
			case "Mathematics":
				state = failedState
				break
			case "Music, Theatre, and Dance":
				state = spouseFoundationState
				break
			case "Physician Assistant Studies":
				state = spouseFoundationState
				break
			case "Physics and Engineering":
				state = failedState
				break
			case "Psychology":
				state = spouseFoundationState
				break
			case "School of Nursing":
				state = spouseFoundationState
				break
			case "Sociology and Social Work":
				state = spouseFoundationState
				break
			}

		case middleYearHomesteadState:
			switch studentInfo[symbol] {
			case "Art, Film, and Media":
				state = spouse2BreuState
				break
			case "Biblical Studies, Christian Ministries, Intercultural Studies & Philosophy":
				state = spouse4thBergState
				break
			case "Biology, Environmental Science, and Sustainability":
				state = spouse4thBergState
				break
			case "Cornwall School of Business and Leadership":
				state = spouse4thBergState
				break
			case "Chemistry and Biochemistry":
				state = spouse4thBergState
				break
			case "Communication":
				state = spouse4thBergState
				break
			case "Computer Science and Artificial Intelligence":
				state = failedState
				break
			case "Education":
				state = spouse4thBergState
				break
			case "English and Modern Languages":
				state = spouse4thBergState
				break
			case "Higher Education":
				state = spouse4thBergState
				break
			case "History, Global, and Political Studies":
				state = spouse4thBergState
				break
			case "Kinesiology":
				state = spouse4thBergState
				break
			case "Mathematics":
				state = failedState
				break
			case "Music, Theatre, and Dance":
				state = spouse4thBergState
				break
			case "Physician Assistant Studies":
				state = spouse4thBergState
				break
			case "Physics and Engineering":
				state = failedState
				break
			case "Psychology":
				state = spouse4thBergState
				break
			case "School of Nursing":
				state = spouse3rdBergState
				break
			case "Sociology and Social Work":
				state = spouse4thBergState
				break
			}

		case middleYearFoundationState:
			switch studentInfo[symbol] {
			case "Art, Film, and Media":
				state = spouseShilohState
				break
			case "Biblical Studies, Christian Ministries, Intercultural Studies & Philosophy":
				state = spouseShilohState
				break
			case "Biology, Environmental Science, and Sustainability":
				state = spouseShilohState
				break
			case "Cornwall School of Business and Leadership":
				state = spouseShilohState
				break
			case "Chemistry and Biochemistry":
				state = spouseShilohState
				break
			case "Communication":
				state = spouseShilohState
				break
			case "Computer Science and Artificial Intelligence":
				state = spouse3rdBergState
				break
			case "Education":
				state = spouseShilohState
				break
			case "English and Modern Languages":
				state = spouseShilohState
				break
			case "Higher Education":
				state = spouseShilohState
				break
			case "History, Global, and Political Studies":
				state = spouseShilohState
				break
			case "Kinesiology":
				state = spouse1stWestOlsonState
				break
			case "Mathematics":
				state = spouseShilohState
				break
			case "Music, Theatre, and Dance":
				state = spouseShilohState
				break
			case "Physician Assistant Studies":
				state = spouseShilohState
				break
			case "Physics and Engineering":
				state = failedState
				break
			case "Psychology":
				state = spouseShilohState
				break
			case "School of Nursing":
				state = spouseShilohState
				break
			case "Sociology and Social Work":
				state = spouseShilohState
				break
			}

		case middleYearSammyIIState:
			switch studentInfo[symbol] {
			case "Art, Film, and Media":
				state = spouse3rdCenterEnglishState
				break
			case "Biblical Studies, Christian Ministries, Intercultural Studies & Philosophy":
				state = spouse3rdNorthEnglishState
				break
			case "Biology, Environmental Science, and Sustainability":
				state = spouse3rdSouthEnglishState
				break
			case "Cornwall School of Business and Leadership":
				state = spouse3rdNorthEnglishState
				break
			case "Chemistry and Biochemistry":
				state = spouseApartmentState
				break
			case "Communication":
				state = failedState
				break
			case "Computer Science and Artificial Intelligence":
				state = spouse3rdCenterEnglishState
				break
			case "Education":
				state = spouse3rdCenterEnglishState
				break
			case "English and Modern Languages":
				state = spouse3rdSouthEnglishState
				break
			case "Higher Education":
				state = spouse3rdNorthEnglishState
				break
			case "History, Global, and Political Studies":
				state = spouse3rdSouthEnglishState
				break
			case "Kinesiology":
				state = spouse3rdCenterEnglishState
				break
			case "Mathematics":
				state = spouse3rdCenterEnglishState
				break
			case "Music, Theatre, and Dance":
				state = spouseCellarState
				break
			case "Physician Assistant Studies":
				state = spouse3rdSouthEnglishState
				break
			case "Physics and Engineering":
				state = failedState
				break
			case "Psychology":
				state = spouse3rdCenterEnglishState
				break
			case "School of Nursing":
				state = spouse3rdNorthEnglishState
				break
			case "Sociology and Social Work":
				state = spouse3rdNorthEnglishState
				break
			}

		case middleYearBroHoState:
			switch studentInfo[symbol] {
			case "Art, Film, and Media":
				state = spouse2ndRobinState
				break
			case "Biblical Studies, Christian Ministries, Intercultural Studies & Philosophy":
				state = spouse2ndNorthEnglishState
				break
			case "Biology, Environmental Science, and Sustainability":
				state = spouse2ndSouthEnglishState
				break
			case "Cornwall School of Business and Leadership":
				state = spouse2ndSouthEnglishState
				break
			case "Chemistry and Biochemistry":
				state = spouse3rdCenterOlsonState
				break
			case "Communication":
				state = spouse2ndNorthEnglishState
				break
			case "Computer Science and Artificial Intelligence":
				state = failedState
				break
			case "Education":
				state = spouse2ndNorthEnglishState
				break
			case "English and Modern Languages":
				state = spouse2ndCenterEnglishState
				break
			case "Higher Education":
				state = spouse2ndSouthEnglishState
				break
			case "History, Global, and Political Studies":
				state = spouse2ndCenterEnglishState
				break
			case "Kinesiology":
				state = spouse2ndCenterEnglishState
				break
			case "Mathematics":
				state = spouse2ndNorthEnglishState
				break
			case "Music, Theatre, and Dance":
				state = spouse2ndCenterEnglishState
				break
			case "Physician Assistant Studies":
				state = spouse2ndSouthEnglishState
				break
			case "Physics and Engineering":
				state = spouse1stRobinState
				break
			case "Psychology":
				state = spouse2ndNorthEnglishState
				break
			case "School of Nursing":
				state = spouse2ndCenterEnglishState
				break
			case "Sociology and Social Work":
				state = spouse2ndSouthEnglishState
				break
			}

		case middleYearPenthouseState:
			switch studentInfo[symbol] {
			case "Art, Film, and Media":
				state = unknownState
				break
			case "Biblical Studies, Christian Ministries, Intercultural Studies & Philosophy":
				state = spouseOffCampusState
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
				state = unknownState
				break
			case "English and Modern Languages":
				state = unknownState
				break
			case "Higher Education":
				state = unknownState
				break
			case "History, Global, and Political Studies":
				state = spouse2ndCenterEnglishState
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
				state = failedState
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
				state = failedState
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
				state = failedState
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
				state = failedState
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
			state = spouse3rdWestOlsonState

		case middleYear1stEastWengatzState:
			state = spouse2ndWestOlsonState
			break

		case middleYear2ndWestWengatzState:
			state = spouse1stWestOlsonState
			break

		case middleYear2ndCenterWengatzState:
			state = spouse1stEastOlsonState
			break

		case middleYear2ndEastWengatzState:
			state = spouse2ndCenterOlsonState
			break

		case middleYear3rdWestWengatzState:
			state = spouse2ndEastOlsonState
			break

		case middleYear3rdCenterWengatzState:
			state = spouse3rdEastOlsonState
			break

		case middleYear3rdEastWengatzState:
			state = spouse3rdCenterOlsonState
			break

		case middleYear1stWestOlsonState:
			state = spouse2ndWestWengatzState
			break

		case middleYear1stEastOlsonState:
			state = spouse2ndCenterWengatzState
			break

		case middleYear2ndWestOlsonState:
			state = spouse1stEastWengatzState
			break

		case middleYear2ndCenterOlsonState:
			state = spouse2ndEastWengatzState
			break

		case middleYear2ndEastOlsonState:
			state = spouse3rdWestWengatzState
			break

		case middleYear3rdWestOlsonState:
			state = spouse1stWestWengatzState
			break

		case middleYear3rdCenterOlsonState:
			state = spouse3rdEastWengatzState
			break

		case middleYear3rdEastOlsonState:
			state = spouse3rdCenterWengatzState
			break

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
				state = failedState
				break
			case "Psychology":
				state = unknownState
				break
			case "School of Nursing":
				state = unknownState
				break
			case "Sociology and Social Work":
				state = spouseSammyIIState
				break
			}

		case middleYear1stNorthEnglishState:
			switch studentInfo[symbol] {
			case "Art, Film, and Media":
				state = spouseOffCampusState
				break
			case "Biblical Studies, Christian Ministries, Intercultural Studies & Philosophy":
				state = failedState
				break
			case "Biology, Environmental Science, and Sustainability":
				state = failedState
				break
			case "Cornwall School of Business and Leadership":
				state = failedState
				break
			case "Chemistry and Biochemistry":
				state = failedState
				break
			case "Communication":
				state = failedState
				break
			case "Computer Science and Artificial Intelligence":
				state = failedState
				break
			case "Education":
				state = failedState
				break
			case "English and Modern Languages":
				state = failedState
				break
			case "Higher Education":
				state = failedState
				break
			case "History, Global, and Political Studies":
				state = failedState
				break
			case "Kinesiology":
				state = failedState
				break
			case "Mathematics":
				state = failedState
				break
			case "Music, Theatre, and Dance":
				state = spouseOffCampusState
				break
			case "Physician Assistant Studies":
				state = failedState
				break
			case "Physics and Engineering":
				state = failedState
				break
			case "Psychology":
				state = failedState
				break
			case "School of Nursing":
				state = failedState
				break
			case "Sociology and Social Work":
				state = failedState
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
				state = failedState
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
				state = spouseBroHoState
				break
			case "Biblical Studies, Christian Ministries, Intercultural Studies & Philosophy":
				state = spouseBroHoState
				break
			case "Biology, Environmental Science, and Sustainability":
				state = spouseBroHoState
				break
			case "Cornwall School of Business and Leadership":
				state = spouseBroHoState
				break
			case "Chemistry and Biochemistry":
				state = spouseBroHoState
				break
			case "Communication":
				state = spouseBroHoState
				break
			case "Computer Science and Artificial Intelligence":
				state = failedState
				break
			case "Education":
				state = spouseBroHoState
				break
			case "English and Modern Languages":
				state = spouseBroHoState
				break
			case "Higher Education":
				state = spouseBroHoState
				break
			case "History, Global, and Political Studies":
				state = spouseBroHoState
				break
			case "Kinesiology":
				state = spouseBroHoState
				break
			case "Mathematics":
				state = failedState
				break
			case "Music, Theatre, and Dance":
				state = spouseBroHoState
				break
			case "Physician Assistant Studies":
				state = spouseBroHoState
				break
			case "Physics and Engineering":
				state = failedState
				break
			case "Psychology":
				state = spouseBroHoState
				break
			case "School of Nursing":
				state = spouseBroHoState
				break
			case "Sociology and Social Work":
				state = spouseBroHoState
				break
			}

		case middleYear2ndCenterEnglishState:
			switch studentInfo[symbol] {
			case "Art, Film, and Media":
				state = spouseBroHoState
				break
			case "Biblical Studies, Christian Ministries, Intercultural Studies & Philosophy":
				state = spouseBroHoState
				break
			case "Biology, Environmental Science, and Sustainability":
				state = spouseBroHoState
				break
			case "Cornwall School of Business and Leadership":
				state = spouseBroHoState
				break
			case "Chemistry and Biochemistry":
				state = spouseBroHoState
				break
			case "Communication":
				state = spouseBroHoState
				break
			case "Computer Science and Artificial Intelligence":
				state = failedState
				break
			case "Education":
				state = spouseBroHoState
				break
			case "English and Modern Languages":
				state = spouseBroHoState
				break
			case "Higher Education":
				state = spouseBroHoState
				break
			case "History, Global, and Political Studies":
				state = spouseBroHoState
				break
			case "Kinesiology":
				state = spouseBroHoState
				break
			case "Mathematics":
				state = failedState
				break
			case "Music, Theatre, and Dance":
				state = spouseBroHoState
				break
			case "Physician Assistant Studies":
				state = spouseBroHoState
				break
			case "Physics and Engineering":
				state = failedState
				break
			case "Psychology":
				state = spouseBroHoState
				break
			case "School of Nursing":
				state = spouseBroHoState
				break
			case "Sociology and Social Work":
				state = spouseBroHoState
				break
			}

		case middleYear2ndSouthEnglishState:
			switch studentInfo[symbol] {
			case "Art, Film, and Media":
				state = spouseBroHoState
				break
			case "Biblical Studies, Christian Ministries, Intercultural Studies & Philosophy":
				state = spouseBroHoState
				break
			case "Biology, Environmental Science, and Sustainability":
				state = spouseBroHoState
				break
			case "Cornwall School of Business and Leadership":
				state = spouseBroHoState
				break
			case "Chemistry and Biochemistry":
				state = spouseBroHoState
				break
			case "Communication":
				state = spouseBroHoState
				break
			case "Computer Science and Artificial Intelligence":
				state = failedState
				break
			case "Education":
				state = spouseBroHoState
				break
			case "English and Modern Languages":
				state = spouseBroHoState
				break
			case "Higher Education":
				state = spouseBroHoState
				break
			case "History, Global, and Political Studies":
				state = spouseBroHoState
				break
			case "Kinesiology":
				state = spouseBroHoState
				break
			case "Mathematics":
				state = failedState
				break
			case "Music, Theatre, and Dance":
				state = spouseBroHoState
				break
			case "Physician Assistant Studies":
				state = spouseBroHoState
				break
			case "Physics and Engineering":
				state = failedState
				break
			case "Psychology":
				state = spouseBroHoState
				break
			case "School of Nursing":
				state = spouseBroHoState
				break
			case "Sociology and Social Work":
				state = spouseBroHoState
				break
			}

		case middleYear3rdNorthEnglishState:
			switch studentInfo[symbol] {
			case "Art, Film, and Media":
				state = spouseSammyIIState
				break
			case "Biblical Studies, Christian Ministries, Intercultural Studies & Philosophy":
				state = spouseSammyIIState
				break
			case "Biology, Environmental Science, and Sustainability":
				state = spouseSammyIIState
				break
			case "Cornwall School of Business and Leadership":
				state = spouseSammyIIState
				break
			case "Chemistry and Biochemistry":
				state = spouseSammyIIState
				break
			case "Communication":
				state = spouseSammyIIState
				break
			case "Computer Science and Artificial Intelligence":
				state = failedState
				break
			case "Education":
				state = spouseSammyIIState
				break
			case "English and Modern Languages":
				state = spouseSammyIIState
				break
			case "Higher Education":
				state = spouseSammyIIState
				break
			case "History, Global, and Political Studies":
				state = spouseSammyIIState
				break
			case "Kinesiology":
				state = spouseSammyIIState
				break
			case "Mathematics":
				state = failedState
				break
			case "Music, Theatre, and Dance":
				state = spouseSammyIIState
				break
			case "Physician Assistant Studies":
				state = spouseSammyIIState
				break
			case "Physics and Engineering":
				state = failedState
				break
			case "Psychology":
				state = spouseSammyIIState
				break
			case "School of Nursing":
				state = spouseSammyIIState
				break
			case "Sociology and Social Work":
				state = spouseSammyIIState
				break
			}

		case middleYear3rdCenterEnglishState:
			switch studentInfo[symbol] {
			case "Art, Film, and Media":
				state = spouseSammyIIState
				break
			case "Biblical Studies, Christian Ministries, Intercultural Studies & Philosophy":
				state = spouseSammyIIState
				break
			case "Biology, Environmental Science, and Sustainability":
				state = spouseSammyIIState
				break
			case "Cornwall School of Business and Leadership":
				state = spouseSammyIIState
				break
			case "Chemistry and Biochemistry":
				state = spouseSammyIIState
				break
			case "Communication":
				state = spouseSammyIIState
				break
			case "Computer Science and Artificial Intelligence":
				state = failedState
				break
			case "Education":
				state = spouseSammyIIState
				break
			case "English and Modern Languages":
				state = spouseSammyIIState
				break
			case "Higher Education":
				state = spouseSammyIIState
				break
			case "History, Global, and Political Studies":
				state = spouseSammyIIState
				break
			case "Kinesiology":
				state = spouseSammyIIState
				break
			case "Mathematics":
				state = failedState
				break
			case "Music, Theatre, and Dance":
				state = spouseSammyIIState
				break
			case "Physician Assistant Studies":
				state = spouseSammyIIState
				break
			case "Physics and Engineering":
				state = failedState
				break
			case "Psychology":
				state = spouseSammyIIState
				break
			case "School of Nursing":
				state = spouseSammyIIState
				break
			case "Sociology and Social Work":
				state = spouseSammyIIState
				break
			}

		case middleYear3rdSouthEnglishState:
			switch studentInfo[symbol] {
			case "Art, Film, and Media":
				state = spouseSammyIIState
				break
			case "Biblical Studies, Christian Ministries, Intercultural Studies & Philosophy":
				state = spouseSammyIIState
				break
			case "Biology, Environmental Science, and Sustainability":
				state = spouseSammyIIState
				break
			case "Cornwall School of Business and Leadership":
				state = spouseSammyIIState
				break
			case "Chemistry and Biochemistry":
				state = spouseSammyIIState
				break
			case "Communication":
				state = spouseSammyIIState
				break
			case "Computer Science and Artificial Intelligence":
				state = failedState
				break
			case "Education":
				state = spouseSammyIIState
				break
			case "English and Modern Languages":
				state = spouseSammyIIState
				break
			case "Higher Education":
				state = spouseSammyIIState
				break
			case "History, Global, and Political Studies":
				state = spouseSammyIIState
				break
			case "Kinesiology":
				state = spouseSammyIIState
				break
			case "Mathematics":
				state = failedState
				break
			case "Music, Theatre, and Dance":
				state = spouseSammyIIState
				break
			case "Physician Assistant Studies":
				state = spouseSammyIIState
				break
			case "Physics and Engineering":
				state = failedState
				break
			case "Psychology":
				state = spouseSammyIIState
				break
			case "School of Nursing":
				state = spouseSammyIIState
				break
			case "Sociology and Social Work":
				state = spouseSammyIIState
				break
			}

		case middleYearApartmentState:
			switch studentInfo[symbol] {
			case "Art, Film, and Media":
				state = failedState
				break
			case "Biblical Studies, Christian Ministries, Intercultural Studies & Philosophy":
				state = spouse2ndCenterEnglishState
				break
			case "Biology, Environmental Science, and Sustainability":
				state = spouse1stBreuState
				break
			case "Cornwall School of Business and Leadership":
				state = spouseOffCampusState
				break
			case "Chemistry and Biochemistry":
				state = spouseOffCampusState
				break
			case "Communication":
				state = spouseOffCampusState
				break
			case "Computer Science and Artificial Intelligence":
				state = failedState
				break
			case "Education":
				state = failedState
				break
			case "English and Modern Languages":
				state = failedState
				break
			case "Higher Education":
				state = spouseOffCampusState
				break
			case "History, Global, and Political Studies":
				state = failedState
				break
			case "Kinesiology":
				state = spouse3rdBergState
				break
			case "Mathematics":
				state = failedState
				break
			case "Music, Theatre, and Dance":
				state = spouse2ndRobinState
				break
			case "Physician Assistant Studies":
				state = spouse3rdBergState
				break
			case "Physics and Engineering":
				state = spouseOffCampusState
				break
			case "Psychology":
				state = spouse2ndNorthEnglishState
				break
			case "School of Nursing":
				state = spouse1stRobinState
				break
			case "Sociology and Social Work":
				state = failedState
				break
			}
		}
	}

	return state
}
