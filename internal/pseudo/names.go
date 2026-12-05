package pseudo

// The word lists of the realistic style (D-04): common given names and
// surnames, each one capital ASCII letter and then lowercase ASCII
// letters only, so a name is safe in a latin1 dump and its lowercase
// form fits a login.
//
// Sources, both works of the U.S. government and in the public domain:
//
//   - firstNames: selected from the U.S. Social Security
//     Administration's national baby-name data (given names of births
//     in the United States).
//   - lastNames: selected from the U.S. Census Bureau's list of
//     frequently occurring surnames of the 2010 census.
//
// The names were selected from those lists as the author knows them,
// without a download of the published files, so they are a selection,
// not the top entries in rank order. Names with a hyphen, an
// apostrophe, a space, an inner capital, or a letter outside ASCII are
// left out, and so are names that read as a slang word in a login.
// Each list is sorted and holds no name twice.
//
// Both are arrays, so their lengths are constants.

var firstNames = [...]string{
	"Aaron", "Abigail", "Adam", "Adrian", "Aiden", "Alan", "Albert",
	"Alexa", "Alexander", "Alexis", "Alice", "Allison", "Alyssa",
	"Amanda", "Amber", "Amelia", "Amy", "Andrea", "Andrew", "Angel",
	"Angela", "Anna", "Anne", "Anthony", "Antonio", "Aria", "Ariana",
	"Arthur", "Asher", "Ashley", "Aubrey", "Audrey", "Aurora", "Austin",
	"Ava", "Barbara", "Bella", "Benjamin", "Betty", "Beverly", "Billy",
	"Blake", "Bobby", "Brandon", "Brenda", "Brian", "Brittany",
	"Brooklyn", "Bruce", "Bryan", "Caleb", "Cameron", "Camila", "Carl",
	"Carlos", "Carol", "Caroline", "Carolyn", "Carter", "Catherine",
	"Charles", "Charlotte", "Cheryl", "Chloe", "Christian", "Christina",
	"Christine", "Christopher", "Claire", "Clara", "Cody", "Colton",
	"Connor", "Cora", "Cynthia", "Daniel", "Danielle", "David", "Deborah",
	"Debra", "Denise", "Dennis", "Diana", "Diane", "Diego", "Dominic",
	"Donald", "Donna", "Doris", "Dorothy", "Douglas", "Dylan", "Easton",
	"Edward", "Eleanor", "Elena", "Eli", "Elias", "Elijah", "Elizabeth",
	"Ella", "Ellie", "Emily", "Emma", "Eric", "Ethan", "Eugene", "Evan",
	"Evelyn", "Ezra", "Frances", "Frank", "Gabriel", "Gabriella", "Gary",
	"Genesis", "George", "Gerald", "Gianna", "Gloria", "Grace", "Grayson",
	"Gregory", "Hailey", "Hannah", "Harold", "Harper", "Hazel", "Heather",
	"Helen", "Henry", "Hudson", "Hunter", "Ian", "Isaac", "Isabella",
	"Isaiah", "Ivy", "Jack", "Jackson", "Jacob", "Jacqueline", "James",
	"Janet", "Janice", "Jasmine", "Jason", "Jasper", "Jayden", "Jean",
	"Jeffrey", "Jennifer", "Jeremiah", "Jeremy", "Jerry", "Jesse",
	"Jessica", "Joan", "Joe", "John", "Jonathan", "Jordan", "Jose",
	"Joseph", "Joshua", "Josiah", "Joyce", "Juan", "Judith", "Judy",
	"Julia", "Julian", "Julie", "Justin", "Kaitlyn", "Karen", "Katherine",
	"Kathleen", "Kathryn", "Kayla", "Keith", "Kelly", "Kenneth", "Kevin",
	"Kimberly", "Kyle", "Landon", "Larry", "Laura", "Lauren", "Lawrence",
	"Layla", "Leah", "Leo", "Levi", "Liam", "Lillian", "Lily", "Lincoln",
	"Linda", "Lisa", "Logan", "Lori", "Louis", "Lucas", "Lucy", "Luis",
	"Luke", "Luna", "Madelyn", "Madison", "Margaret", "Maria", "Marie",
	"Marilyn", "Mark", "Martha", "Mary", "Mason", "Mateo", "Matthew",
	"Maya", "Megan", "Melissa", "Mia", "Michael", "Michelle", "Miguel",
	"Mila", "Miles", "Nancy", "Naomi", "Natalie", "Nathan", "Nathaniel",
	"Nicholas", "Nicole", "Noah", "Nolan", "Nora", "Oliver", "Olivia",
	"Owen", "Paisley", "Pamela", "Patricia", "Patrick", "Paul",
	"Penelope", "Peter", "Philip", "Rachel", "Ralph", "Raymond",
	"Rebecca", "Richard", "Riley", "Robert", "Roger", "Ronald", "Rose",
	"Roy", "Ruby", "Russell", "Ruth", "Ryan", "Samantha", "Samuel",
	"Sandra", "Sara", "Sarah", "Savannah", "Scarlett", "Scott", "Sean",
	"Sebastian", "Sharon", "Shirley", "Silas", "Skylar", "Sophia",
	"Stella", "Stephanie", "Stephen", "Steven", "Susan", "Teresa",
	"Terry", "Theodore", "Theresa", "Thomas", "Timothy", "Tyler",
	"Victoria", "Vincent", "Violet", "Virginia", "Walter", "Wayne",
	"William", "Willow", "Wyatt", "Zachary", "Zoey",
}

var lastNames = [...]string{
	"Acosta", "Adams", "Aguilar", "Alexander", "Allen", "Alvarado",
	"Alvarez", "Anderson", "Andrews", "Armstrong", "Arnold", "Austin",
	"Avila", "Ayala", "Bailey", "Baker", "Banks", "Barker", "Barnes",
	"Barnett", "Barrett", "Bates", "Beck", "Becker", "Bell", "Bennett",
	"Berry", "Bishop", "Black", "Bowman", "Boyd", "Bradley", "Brewer",
	"Brooks", "Brown", "Bryant", "Burke", "Burns", "Burton", "Butler",
	"Byrd", "Caldwell", "Campbell", "Campos", "Carlson", "Carpenter",
	"Carr", "Carrillo", "Carroll", "Carter", "Castillo", "Castro",
	"Chambers", "Chapman", "Chavez", "Chen", "Clark", "Cole", "Coleman",
	"Collins", "Contreras", "Cook", "Cooper", "Cortez", "Craig",
	"Crawford", "Cruz", "Cunningham", "Curtis", "Daniels", "Davidson",
	"Davis", "Day", "Dean", "Delgado", "Diaz", "Dixon", "Dominguez",
	"Douglas", "Duncan", "Dunn", "Edwards", "Elliott", "Ellis",
	"Espinoza", "Estrada", "Evans", "Ferguson", "Fernandez", "Fields",
	"Figueroa", "Fisher", "Fleming", "Flores", "Ford", "Foster", "Fowler",
	"Fox", "Franklin", "Frazier", "Freeman", "Fuller", "Garcia",
	"Gardner", "Garrett", "Garza", "George", "Gibson", "Gilbert", "Gomez",
	"Gonzales", "Gonzalez", "Gordon", "Graham", "Grant", "Gray", "Green",
	"Greene", "Gregory", "Griffin", "Guerrero", "Gutierrez", "Guzman",
	"Hale", "Hall", "Hamilton", "Hansen", "Hanson", "Harper", "Harris",
	"Harrison", "Hart", "Harvey", "Hawkins", "Hayes", "Henderson",
	"Henry", "Hernandez", "Herrera", "Hicks", "Hill", "Hoffman",
	"Holland", "Holmes", "Holt", "Hopkins", "Howard", "Howell", "Hudson",
	"Hughes", "Hunt", "Hunter", "Jackson", "Jacobs", "James", "Jenkins",
	"Jennings", "Jensen", "Jimenez", "Johnson", "Johnston", "Jones",
	"Jordan", "Joseph", "Juarez", "Keller", "Kelley", "Kelly", "Kennedy",
	"Kim", "King", "Knight", "Lambert", "Lane", "Larson", "Lawrence",
	"Lawson", "Lee", "Leonard", "Lewis", "Little", "Long", "Lopez",
	"Lowe", "Lucas", "Luna", "Lynch", "Maldonado", "Marquez", "Marshall",
	"Martin", "Martinez", "Mason", "Matthews", "Medina", "Mejia",
	"Mendez", "Mendoza", "Meyer", "Miller", "Mills", "Miranda",
	"Mitchell", "Molina", "Montgomery", "Moore", "Morales", "Moran",
	"Moreno", "Morgan", "Morris", "Morrison", "Munoz", "Murphy", "Murray",
	"Myers", "Navarro", "Neal", "Nelson", "Newman", "Nguyen", "Nichols",
	"Norris", "Nunez", "Oliver", "Olson", "Ortega", "Ortiz", "Owens",
	"Padilla", "Palmer", "Park", "Parker", "Parks", "Patel", "Patterson",
	"Payne", "Pearson", "Pena", "Perez", "Perkins", "Perry", "Peters",
	"Peterson", "Phillips", "Pierce", "Porter", "Powell", "Powers",
	"Price", "Ramirez", "Ramos", "Reed", "Reid", "Reyes", "Reynolds",
	"Rhodes", "Rice", "Richards", "Richardson", "Riley", "Rios", "Rivera",
	"Roberts", "Robertson", "Robinson", "Rodriguez", "Rogers", "Rojas",
	"Romero", "Rose", "Ross", "Ruiz", "Russell", "Ryan", "Salazar",
	"Sanchez", "Sanders", "Sandoval", "Santiago", "Santos", "Schmidt",
	"Schneider", "Schultz", "Schwartz", "Scott", "Shaw", "Shelton",
	"Silva", "Simmons", "Simpson", "Sims", "Singh", "Smith", "Snyder",
	"Soto", "Spencer", "Stanley", "Steele", "Stephens", "Stevens",
	"Stewart", "Stone", "Sullivan", "Sutton", "Taylor", "Terry", "Thomas",
	"Thompson", "Torres", "Tran", "Tucker", "Turner", "Valdez", "Vargas",
	"Vasquez", "Vaughn", "Vazquez", "Vega", "Wade", "Wagner", "Walker",
	"Wallace", "Walsh", "Walters", "Ward", "Warren", "Washington",
	"Watkins", "Watson", "Watts", "Weaver", "Webb", "Weber", "Welch",
	"Wells", "West", "Wheeler", "White", "Williams", "Williamson",
	"Willis", "Wilson", "Wong", "Wood", "Woods", "Wright", "Yang",
	"Young",
}
