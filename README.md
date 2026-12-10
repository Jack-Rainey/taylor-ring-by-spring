# taylor-ring-by-spring

## Introduction
This script is designed to take the information of a Taylor student's school year, their general major's department, and their floor/wing that they live on to predict what floor/wing their spouse will be from.
Following the course requirements to implement Theory of Computation concepts in our idea, the code performs this via a DFA state machine.
Its goal is to bring light in a somewhat funny and lighthearted way to the often high-pressure environment Taylor can create surrounding dating and marriage.
We hope that this project allows for further discussions on how to improve Taylor's approach to singleness, dating, and ring drops.

## Accepted Inputs
### School Years
- "Freshman"
- "Sophomore"
- "Junior"
- "Senior"
- "Super Senior+"

### Departments
- "Art, Film, and Media"
- "Biblical Studies, Christian Ministries, Intercultural Studies & Philosophy"
- "Biology, Environmental Science, and Sustainability"
- "Cornwall School of Business and Leadership"
- "Chemistry and Biochemistry"
- "Communication"
- "Computer Science and Artificial Intelligence"
- "Education"
- "English and Modern Languages"
- "Higher Education"
- "History, Global, and Political Studies"
- "Kinesiology"
- "Mathematics"
- "Music, Theatre, and Dance"
- "Physician Assistant Studies"
- "Physics and Engineering"
- "Psychology"
- "School of Nursing"
- "Sociology and Social Work"

### Floor/Wings
- "1st Breu"
- "2 Breu"
- "3rd Breu"
- "Twooge"
- "3G"
- "FOSO"
- "Iceberg"
- "Sigma Beta"
- "3rd Berg"
- "4th Berg"
- "Shiloh"
- "Acacia"
- "Homestead"
- "Foundation"
- "Sammy II"
- "BroHo"
- "Penthouse"
- "1st Robin"
- "2nd Robin"
- "3rd Robin"
- "1st West Wengatz"
- "1st East Wengatz"
- "2nd West Wengatz"
- "2nd Center Wengatz"
- "2nd East Wengatz"
- "3rd West Wengatz"
- "3rd Center Wengatz"
- "3rd East Wengatz"
- "1st West Olson"
- "1st East Olson"
- "2nd West Olson"
- "2nd Center Olson"
- "2nd East Olson"
- "3rd West Olson"
- "3rd Center Olson"
- "3rd East Olson"
- "Cellar"
- "1st North English"
- "1st South English"
- "2nd North English"
- "2nd Center English"
- "2nd East English"
- "3rd North English"
- "3rd Center English"
- "3rd South English"
- "Apartment or townhouse"
- "Off campus"
- "Online"

## Implementation Details
### User Inputs vs Test Script
To get the input to be run by the DFA, there are two main methods.

The first, receives it as user input from standard in.
The script will continue asking for input until a valid input is received.
This version is called by our main() function as productionVersion().
Once the single user's input is given, it will respond and halt the program.

The other method tests every possible valid input and runs it on the DFA.
This version is called testVersion() and is commented out by default next to productionVersion().
It's purpose was to check to make sure our inputs were correct for every possible valid input.

### DFA
The DFA works by first having a state representing the start state.
It then consumes a symbol representing the school year of the individual in question.
Depending on the case, the DFA might either halt or continue with consuming the symbol representing the individual's floor/wing.
If it receives this symbol, it will continue with consuming the state representing the individual's major department.
With this, it transitions to its spouse prediction state.

### Messages
Once the DFA runs, we have a system that maps the output state of the DFA to a message sent back to the user.
Many of these messages are designed to be humorous, but more importantly they tell the user the output predicted from the DFA.
These make the system easy to use and easy to verify its correctness.