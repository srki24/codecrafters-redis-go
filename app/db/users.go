package db

type User struct {
	flags    []string
	password []string
}

func (u *User) GetFlags() []string {
	return u.flags
}

func (u *User) GetPasswords() []string {
	return u.password
}
