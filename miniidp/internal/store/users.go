package store

// User simple para demo. En prod → DB.
type User struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
	Role  string `json:"role"`
}

// mock de usuarios
var users = []struct {
	User
	Password string
}{
	{User: User{ID: "u1", Email: "demo@miniidp.local", Name: "Demo User", Role: "admin"}, Password: "demo123"},
	{User: User{ID: "u2", Email: "henry@example.com", Name: "Henry", Role: "user"}, Password: "henry123"},
}

func FindUser(email, password string) (User, bool) {
	for _, u := range users {
		if u.Email == email && u.Password == password {
			return u.User, true
		}
	}
	return User{}, false
}

func FindUserByID(id string) (User, bool) {
	for _, u := range users {
		if u.User.ID == id {
			return u.User, true
		}
	}
	return User{}, false
}
