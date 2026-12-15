package db

import "fmt"

type User struct {
	flags    []string
	password [][32]byte
}

func (u *User) GetFlags() []string {
	return u.flags
}

func (u *User) GetPasswords() []string {
	var out []string
	for _, p := range u.password {
		out = append(out, fmt.Sprintf("%x", p))
	}
	return out
}
