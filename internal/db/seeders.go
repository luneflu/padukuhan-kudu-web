package db

// Seeder data lives here, hardcoded like Laravel's DatabaseSeeder.
// Passwords are plaintext and hashed by user.Repo.Create on insert.
type seedUser struct {
	Name     string
	Email    string
	Password string
	Role     string
}

var userSeeder = []seedUser{
	{Name: "Administrator", Email: "admin@kudu.test", Password: "admin12345", Role: "admin"},
	{Name: "Editor Kudu", Email: "editor@kudu.test", Password: "editor12345", Role: "editor"},
}

type seedRW struct {
	Kode  string
	Ketua string
}

type seedRT struct {
	Kode   string
	RwKode string
	Ketua  string
}

var rwSeeder = []seedRW{
	{Kode: "001", Ketua: ""},
}

// Single padukuhan-level dukuh.
var dukuhSeeder = ""

var rtSeeder = []seedRT{
	{Kode: "001", RwKode: "001", Ketua: ""},
	{Kode: "002", RwKode: "001", Ketua: ""},
	{Kode: "003", RwKode: "001", Ketua: ""},
	{Kode: "004", RwKode: "001", Ketua: ""},
}
