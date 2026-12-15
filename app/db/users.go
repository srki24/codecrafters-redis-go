package db

type User struct {
	flags    []string
	password []string
}

func (u *User) GetFlags() []string {
	return u.flags
}
