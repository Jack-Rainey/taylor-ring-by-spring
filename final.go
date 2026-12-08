package main

import (
	"bufio"
	"fmt"
	"io"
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

func getStudentInfo(schoolYears []string, departments []string, wings []string) []string {
	var year string
	var majorDepartment string
	var wing string

	year = getStudentInfoHelper(
		"Enter your school year: ",
		"Please enter a valid school year: ",
		schoolYears)
	wing = getStudentInfoHelper(
		"Enter your floor and wing if applicable: ",
		"Please enter a valid floor/wing: ",
		wings)
	majorDepartment = getStudentInfoHelper(
		"Enter your major's department: ",
		"Please enter a valid major department: ",
		departments)

	return []string{year, wing, majorDepartment}
}

func ringBySpringMessage(outputState int) string {
	switch outputState {
	case 3:
		return "Senior scramble scrambled your hopes for love."
	case 5:
		return "The ability to touch grass is an unspoken requirement to finding a spouse. Since you're allergic to grass, I hate to break it to you but you're also allergic to romance."
	case 56:
		return "You will steal the heart of a Breuther the way Willy the Wildebeast was stolen from their midst."
	case 57:
		return "During Christmas escape room, you will find your wife on 2 Breu."
	case 58:
		return "Storm's a Breuing! A cumulonimbus of love is coming your way from 3rd Breu!"
	case 59:
		return "The changing season wasn't the only one you fell for at Twooge's autumn open house. You'll find your wife there!"
	case 60:
		return "You will find your wife on 3G!"
	case 61:
		return "Know that your husband would fight his way through an army of Nerf guns for you because he's coming from FOSO!"
	case 62:
		return "Ice ice baby. Your husband is on Iceberg!"
	case 63:
		return "Let's hope your husband is an alpha because he's coming from Sigma Beta!"
	case 64:
		return "Your wife is on 3rd Berg!"
	case 65:
		return "Your wife is on 4th Berg!"
	case 66:
		return "Your wife is on Shiloh!"
	case 67:
		return "The museum is coming alive tonight because your wife is on Acacia!"
	case 68:
		return "Every wife wants a steady home. Good thing your husband is coming from Homestead!"
	case 69:
		return "You want a husband with a strong foundation? Lucky for you your husband is coming from Foundation!"
	case 70:
		return "Kaboo would be very proud because your husband is coming from Sammy II!"
	case 71:
		return "You're marrying into a cult. What are you thinking marrying into the Brotherhood? Wait. What's that sou–\n\nClap. Clap. Clap. Clap. Clap. Clap. Clap. Clap. Clap. Clap. Clap. THE SNAKE!\nClap. Clap. Clap. Clap. Clap. Clap. Clap. Clap. Clap. Clap. Clap. THE SNAKE!\nClap. Clap. Clap. Clap. Clap. Clap. Clap. Clap. Clap. Clap. Clap. THE SNAKE!\nHEY, EVERYBODY LOVES THE SNAKE!\nHEY, SPEEEEEEEEEEECH!"
	case 72:
		return "Your husband is rich and makes great pancakes in Penthouse!"
	case 73:
		return "Tweet tweet. Your wife is building a nest in her heart for you in 1st Robin!"
	case 74:
		return "Tweet tweet. Your wife is on 2nd Robin!"
	case 75:
		return "Don't forget your shoe in the door because your wife has the moon room on 3rd Robin!"
	case 76:
		return "Dating at Taylor can feel like a zoo at times. Good thing you'll find your husband at the zoo on 1st West Wengatz!"
	case 77:
		return "Your husband is on 1st East Wengatz."
	case 78:
		return "Tech-yes! Your husband is on 2nd West Wengatz."
	case 79:
		return "Your husband is on 2nd Center Wengatz."
	case 80:
		return "Your husband is on 2nd East Wengatz."
	case 81:
		return "Your husband is on 3rd West Wengatz. Just make sure you're not accidentally eating any old watermelons or gourds he might have lying around the house..."
	case 82:
		return "Your husband is currently auctioning art on 3rd Center Wengatz hoping you'll walk in."
	case 83:
		return "Your husband is actively preparing to be a future great dad of America on 3rd East Wengatz!"
	case 84:
		return "Your husband is on 1st West Olson."
	case 85:
		return "Your husband is on 1st East Olson."
	case 86:
		return "Your husband is on 2nd West Olson."
	case 87:
		return "Your husband is on 2nd Center Olson."
	case 88:
		return "Your husband is on 2nd East Olson."
	case 89:
		return "Your husband is on 3rd West Olson."
	case 90:
		return "Your husband is on 3rd Center Olson."
	case 91:
		return "Your husband is on 3rd East Olson."
	case 92:
		return "Your wife is braving the mold in Cellar to meet you."
	case 93:
		return "Your wife will be your north star on 1st North English!"
	case 94:
		return "Your wife is on 1st South English!"
	case 95:
		return "Your wife is on 2nd North English!"
	case 96:
		return "Your wife is on 2nd Center English!"
	case 97:
		return "Your wife is on 2nd South English!"
	case 98:
		return "Your wife is on 3rd North English!"
	case 99:
		return "Your wife is on 3rd Center English!"
	case 100:
		return "Your wife is on 3rd South English!"
	case 101:
		return "Your spouse doesn't really like PADs because it doesn't put enough date in the name pick-a-date. You'll find your spouse in an apartment or the residential village!"
	case 102:
		return "You will look far and wide, but you will fail to find your mate at Taylor University. Since everyone knows that singles are second class citizens and waiting for their other half to make them complete and that all hopes for finding love disappear after college, you are hereby doomed to a life of feeling worthless and incomplete, unworthy of love, and unable to be used by God."
	case 103:
		return "The developers didn't have enough information to make an educated guess for this state. Please contact the developers if you have useful information to provide."
	case 104:
		return "Ahhhhh you have time. Or do you? You get nervous looking around as everyone is getting rings. You keep saying to yourself, 'I have more time no need to worry', as you are very much worrying."
	case 105:
		return "Your spouse doesn't go to Taylor. Fortunately or unfortunately for you this means that no one will believe you're dating."
	default:
		return fmt.Sprintf("A bug occurred. Please contact the developers with the inputs you provided and the following number: %d to get this fixed.", outputState)
	}
}

func testVersion(schoolYears []string, departments []string, wings []string) {
	file, err := os.Create("case_outputs.txt")

	if err != nil {
		fmt.Println(err)
		return
	}

	output := io.MultiWriter(os.Stdout, file)

	for _, year := range schoolYears {
		fmt.Fprintln(output, year)
		for _, department := range departments {
			fmt.Fprintln(output, "   ", department)
			for _, wing := range wings {
				fmt.Fprintln(output, "      ", wing)

				studentInfo := []string{year, wing, department}
				outputState := ringBySpringDFA(studentInfo)
				message := ringBySpringMessage(outputState)
				fmt.Fprintln(output, "         ", message)
			}
		}
	}

	file.Close()
}

func producitonVersion(schoolYears []string, departments []string, wings []string) {
	studentInfo := getStudentInfo(schoolYears, departments, wings)
	outputState := ringBySpringDFA(studentInfo)
	message := ringBySpringMessage(outputState)

	fmt.Println(message)
}

func main() {
	schoolYears := []string{"Freshman", "Sophomore", "Junior", "Senior", "Super Senior+"}
	departments := []string{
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
	wings := []string{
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

	// producitonVersion(schoolYears, departments, wings)
	testVersion(schoolYears, departments, wings)
}
