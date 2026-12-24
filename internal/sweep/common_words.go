package sweep

import (
	"slices"
	"strings"

	"github.com/stefanoginella/wanonymizer/internal/cp1252"
	"github.com/stefanoginella/wanonymizer/internal/pseudo"
)

// The common words (Q-019 AC-05). A site has a user whose login or
// display name is info or marketing, and plugins store the same words as
// a type, a state, or a choice. Each such value got the new login of that
// user, so the settings in the copy broke. A common word says nothing of
// a person, so it is matched with a known user only in a field that names
// a user.

// commonWords are the logins and display names that a value is matched
// with only in a field that names a user (Q-019 D-04): roles,
// departments, mailboxes, and settings. docs/sweep.md prints the same
// list. No word is a given name or a surname of internal/pseudo, nor one
// known as common in Italian, German, Dutch, or Portuguese, as such a
// login would stay in the output: so no page, no post, a surname in
// Dutch, and no sales, one in Portuguese. A word with an accent is a
// second entry, for a display name.
//
//nolint:misspell // the words are of seven languages
var commonWords = [...]string{
	// Roles in English.
	"admin", "administrator", "superadmin", "sysadmin", "root",
	"webmaster", "hostmaster", "postmaster", "owner", "manager",
	"editor", "author", "contributor", "subscriber", "customer",
	"customers", "client", "clients", "member", "members", "user",
	"users", "guest", "guests", "visitor", "moderator", "operator",
	"developer", "designer", "photographer", "publisher", "assistant",
	"secretary", "treasurer", "president", "director", "teacher",
	"trainer", "student", "students", "staff", "team", "agent",
	"agency", "partner", "partners", "supplier", "suppliers", "vendor",
	"vendors", "affiliate", "volunteer",
	// Departments and mailboxes in English.
	"info", "information", "office", "support", "help", "helpdesk",
	"contact", "contacts", "hello", "mail", "mailbox", "mailer",
	"noreply", "no-reply", "newsletter", "news", "press", "media",
	"marketing", "social", "communication", "community", "service",
	"services", "reception", "booking", "bookings", "reservation",
	"reservations", "events", "orders", "billing", "invoice",
	"invoices", "accounting", "accounts", "finance", "legal", "privacy",
	"security", "jobs", "hr", "it", "seo", "administration",
	"management", "shop", "store", "webshop", "warehouse", "logistics",
	"shipping", "delivery", "production", "quality", "education",
	"school", "library", "company", "business", "studio", "workshop",
	"website", "web", "blog",
	// Types of content.
	"text", "link", "image", "video", "audio", "gallery", "file",
	"files", "document", "documents", "folder", "category",
	"categories", "tag", "tags", "menu", "widget", "form", "forms",
	"title", "content", "comment", "comments", "product", "products",
	"order", "coupon", "cart", "checkout", "payment", "payments",
	"refund", "subscription", "membership", "event", "course",
	"project", "slider", "popup", "header", "footer", "sidebar",
	"profile", "dashboard", "home", "homepage", "search", "email",
	"sms", "phone", "mobile",
	// States and choices.
	"default", "custom", "none", "all", "auto", "automatic", "manual",
	"general", "standard", "basic", "premium", "free", "trial",
	"public", "private", "active", "inactive", "enabled", "disabled",
	"pending", "draft", "published", "approved", "spam", "open",
	"closed", "new", "daily", "weekly", "monthly", "yearly", "external",
	"internal", "local", "global", "primary", "secondary", "anonymous",
	"unknown", "other",
	// Settings and technical words.
	"error", "warning", "notice", "success", "debug", "log", "logs",
	"login", "logout", "register", "registration", "account",
	"settings", "option", "options", "plugin", "theme", "template",
	"module", "system", "server", "database", "backup", "update",
	"cron", "cache", "cookie", "cookies", "session", "token", "api",
	"app", "cms", "crm", "ftp", "smtp", "wordpress", "woocommerce",
	"test", "tests", "demo", "example", "staging", "development", "dev",
	"sandbox", "temp", "import", "export", "download", "upload",
	// Italian.
	"amministrazione", "amministratore", "segreteria", "segretaria",
	"contabilita", "contabilità", "stampa", "ufficio", "ufficiostampa",
	"redazione", "direzione", "direttore", "vendite", "acquisti",
	"magazzino", "spedizioni", "logistica", "produzione", "qualita",
	"qualità", "sicurezza", "assistenza", "supporto", "tecnico",
	"commerciale", "clienti", "cliente", "fornitori", "fornitore",
	"utente", "utenti", "ospite", "formazione", "docente", "studenti",
	"scuola", "biblioteca", "eventi", "evento", "prenotazioni",
	"ordini", "ordine", "fatture", "fatturazione", "pagamenti",
	"negozio", "azienda", "notizie", "comunicazione", "contatti",
	"contatto", "informazioni", "collaboratore", "presidente",
	"gestione", "autore", "servizi",
	// Spanish.
	"administracion", "administración", "administrador",
	"administradora", "secretaria", "contabilidad", "facturacion",
	"facturación", "facturas", "ventas", "compras", "pedidos", "tienda",
	"almacen", "soporte", "ayuda", "clientes", "proveedor", "usuario",
	"usuarios", "invitado", "redaccion", "prensa", "comunicacion",
	"comunicación", "noticias", "contacto", "correo", "informacion",
	"información", "direccion", "gerente", "recepcion", "reservas",
	"eventos", "formacion", "formación", "cursos", "alumno", "profesor",
	"escuela", "calidad", "seguridad", "empresa", "sistemas", "prueba",
	"colaborador", "autor",
	// French.
	"administrateur", "administratrice", "accueil", "comptabilite",
	"comptabilité", "compta", "facturation", "factures", "ventes",
	"achats", "commande", "commandes", "boutique", "magasin",
	"livraison", "assistance", "aide", "fournisseur", "membre",
	"membres", "utilisateur", "redaction", "rédaction", "redacteur",
	"presse", "actualites", "actualités", "informations", "direction",
	"directeur", "directrice", "evenements", "formation", "etudiant",
	"professeur", "ecole", "qualite", "securite", "atelier",
	"association", "mairie", "informatique", "recrutement", "abonne",
	"contributeur", "auteur", "gestion", "gestionnaire",
	// German.
	"verwaltung", "sekretariat", "buchhaltung", "rechnung",
	"rechnungen", "vertrieb", "verkauf", "einkauf", "bestellungen",
	"versand", "kundendienst", "kundenservice", "kunden", "mitglied",
	"mitglieder", "benutzer", "redaktion", "nachrichten", "aktuelles",
	"kontakt", "leitung", "geschaeftsfuehrung", "geschäftsführung",
	"empfang", "reservierung", "buchungen", "veranstaltungen",
	"ausbildung", "schule", "sicherheit", "datenschutz", "produktion",
	"firma", "technik", "entwicklung", "personal", "vorstand", "verein",
	"hilfe", "werbung", "mitarbeiter", "gemeinde", "praxis", "kanzlei",
	// Dutch.
	"beheer", "beheerder", "administratie", "secretariaat",
	"boekhouding", "facturen", "factuur", "verkoop", "inkoop",
	"bestelling", "bestellingen", "webwinkel", "magazijn", "verzending",
	"klantenservice", "klanten", "leden", "gebruiker", "gebruikers",
	"redactie", "nieuws", "nieuwsbrief", "informatie", "directie",
	"receptie", "reserveringen", "bedrijf", "bestuur", "vereniging",
	"kantoor", "medewerker",
	// Portuguese.
	"administracao", "administração", "contabilidade", "faturamento",
	"vendas", "loja", "suporte", "ajuda", "atendimento", "fornecedor",
	"utilizador", "convidado", "redacao", "imprensa", "comunicacao",
	"comunicação", "contato", "direcao", "diretoria", "diretor",
	"recepcao", "formacao", "aluno", "professor", "escola", "qualidade",
	"seguranca", "teste", "pagamentos", "financeiro", "comercial",
	"cadastro",
}

// isCommonWord holds the entries of commonWords, and those with an accent
// also in cp1252 bytes, which a value of a latin1 dump holds: with the
// accent in lower and in upper case, as only the ASCII letters of such a
// value are compared without case (foldDigest).
var isCommonWord = func() map[string]bool {
	m := make(map[string]bool, len(commonWords))
	for _, w := range commonWords {
		m[w] = true
		for _, v := range []string{w, strings.ToUpper(w)} {
			if cp, ok := cp1252.Encode(v); ok {
				m[pseudo.LowerASCII(cp)] = true
			}
		}
	}
	return m
}()

// CommonWords returns the common words, which are matched with a known
// user only in a field that names a user (Q-019 AC-05). docs/sweep.md
// prints the same list.
func CommonWords() []string { return slices.Clone(commonWords[:]) }

// userWords are the words of a name that names a user (Q-019 D-08).
var userWords = map[string]bool{
	"user": true, "users": true, "username": true, "usernames": true,
	"login": true, "logins": true, "author": true, "authors": true,
}

// staysKnown reports whether value, which equals a value of a known user,
// is not matched with that user at path: a flag under a name hint, which
// stays there (Q-019 D-12), and a common word in a field that names no
// user. A name hint still covers the word (Q-019 D-10).
func staysKnown(value string, path []string, hinted bool) bool {
	if hinted && flags[value] {
		return true
	}
	return (isCommonWord[strings.ToLower(value)] || isCommonWord[pseudo.LowerASCII(value)]) && !namesUser(path)
}

// namesUser reports whether the field of a value at path names a user:
// the nearest name that is no whole number, as the index of a list is,
// holds a word of userWords (Q-019 D-08). A value with no such name, as
// one of a column that the dump does not name, may sit in a user field,
// so it counts as one: a miss would leak.
func namesUser(path []string) bool {
	for _, name := range slices.Backward(path) {
		if n := strings.TrimPrefix(name, "-"); n != "" && digitCount(n) == len(n) {
			continue
		}
		return name == "" || slices.ContainsFunc(words(name), func(w string) bool { return userWords[w] })
	}
	return true
}
