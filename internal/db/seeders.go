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
