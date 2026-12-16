package main

// The word lists of the generator: synthetic names and shop words, none
// of them a real person's data.

var firstNames = [...]string{
	"Ada", "Alan", "Alice", "Amir", "Ana", "Bea", "Ben", "Bruno", "Carla", "Chen",
	"Clara", "Dan", "Dara", "Elena", "Eli", "Emma", "Ezra", "Fay", "Felix", "Gina",
	"Gus", "Hana", "Hugo", "Ida", "Ian", "Iris", "Jack", "Jade", "Joel", "Kai",
	"Kara", "Leo", "Lena", "Lila", "Luca", "Maya", "Max", "Mia", "Nadia", "Nico",
	"Nora", "Omar", "Olga", "Otto", "Pia", "Paul", "Quinn", "Rosa", "Ravi", "Rita",
	"Sam", "Sara", "Theo", "Tina", "Uma", "Vera", "Vik", "Wren", "Yara", "Zoe",
}

var lastNames = [...]string{
	"Abbott", "Baker", "Banks", "Bishop", "Brooks", "Carter", "Castro", "Dalton", "Diaz", "Ellis",
	"Evans", "Fischer", "Ford", "Garcia", "Gray", "Hale", "Hayes", "Holt", "Ingram", "Jansen",
	"Keller", "Klein", "Lambert", "Lopez", "Lund", "Marsh", "Meyer", "Moreau", "Nash", "Novak",
	"Olsen", "Ortiz", "Park", "Perez", "Price", "Quinn", "Ramos", "Reed", "Rossi", "Sato",
	"Schmidt", "Shaw", "Silva", "Stone", "Tanaka", "Torres", "Turner", "Vance", "Varga", "Walsh",
	"Weber", "Wells", "West", "Young", "Zhang", "Ziegler", "Moss", "Hart", "Fox", "Lane",
}

var words = [...]string{
	"the", "a", "our", "new", "order", "store", "shop", "item", "items", "cart",
	"price", "sale", "summer", "winter", "season", "collection", "shipping", "delivery", "free", "fast",
	"customer", "customers", "review", "reviews", "great", "quality", "product", "products", "size", "color",
	"blue", "green", "red", "black", "white", "cotton", "leather", "wool", "linen", "bag",
	"shoes", "shirt", "jacket", "dress", "hat", "scarf", "gift", "card", "voucher", "discount",
	"code", "week", "weekend", "today", "tomorrow", "update", "news", "event", "launch", "restock",
	"limited", "edition", "classic", "modern", "simple", "handmade", "local", "team", "warehouse", "return",
	"returns", "policy", "easy", "secure", "payment", "checkout", "account", "member", "members", "points",
	"reward", "rewards", "offer", "offers", "best", "seller", "sellers", "favorite", "picks", "guide",
	"how", "to", "choose", "care", "for", "and", "with", "from", "in", "on",
	"at", "by", "is", "are", "was", "will", "be", "now", "back", "more",
	"than", "every", "all", "some", "this", "that", "here", "there", "soon", "again",
}

var postTypes = [...]string{"post", "post", "post", "post", "post", "post", "post", "page", "product", "product"}

// areaCodes are North American area codes; the generator puts every
// number in their exchange 555.
var areaCodes = [...]string{
	"201", "202", "203", "205", "206", "207", "212", "213", "214", "215",
	"216", "217", "224", "225", "228", "231", "239", "240", "248", "251",
	"253", "256", "262", "267", "269", "301", "302", "303", "304", "305",
	"310", "312", "313", "314", "315", "316", "317", "318", "319", "320",
	"321", "323", "330", "334", "336", "347", "352", "360", "401", "402",
	"403", "404", "405", "406", "407", "408", "410", "412", "413", "414",
	"415", "416", "425", "434", "440", "443", "469", "480", "501", "502",
	"503", "504", "505", "512", "513", "514", "515", "516", "517", "518",
	"520", "530", "540", "541", "559", "561", "562", "570", "571", "585",
	"602", "603", "604", "608", "609", "610", "612", "613", "614", "615",
	"616", "617", "619", "626", "630", "646", "650", "651", "678", "702",
	"703", "704", "706", "707", "708", "713", "714", "716", "717", "718",
	"720", "727", "732", "734", "757", "760", "770", "773", "774", "780",
	"781", "786", "801", "802", "803", "804", "805", "808", "810", "813",
	"816", "818", "832", "845", "847", "856", "857", "858", "860", "901",
	"904", "908", "909", "912", "914", "916", "917", "919", "925", "949",
}

var userAgents = [...]string{
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 14_6) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.1 Safari/605.1.15",
	"Mozilla/5.0 (X11; Linux x86_64; rv:133.0) Gecko/20100101 Firefox/133.0",
	"Mozilla/5.0 (iPhone; CPU iPhone OS 18_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.1 Mobile/15E148 Safari/604.1",
}
