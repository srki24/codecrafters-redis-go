package cmd

import (
	"errors"

	"github.com/codecrafters-io/redis-starter-go/app/db"
)

func WhoAmI(command Command, database *db.Database, cs *ConnStatus) string {
	return cs.user
}

func GetUser(command Command, database *db.Database) (flags, password []string, err error) {
	args := command.Args
	if len(args) < 2 {
		return nil, nil, errors.New("faile to get user, not enough args")
	}

	user := args[1]

	if user, ok := database.GetUser(user); ok {
		return user.GetFlags(), user.GetPasswords(), nil
	} else {
		return nil, nil, errors.New("non existing user")
	}

}

func SetUser(command Command, database *db.Database, cs *ConnStatus) error {
	args := command.Args
	if len(args) < 3 {
		return errors.New("faile to setuser, not enough args")
	}
	user := args[1]
	pw := args[2]
	if user != cs.user {
		return errors.New("cannot set password for another user")
	}
	if pw[0] == '>' {
		pw = pw[1:]
	}
	return database.SetUserPass(user, pw)
}

func AuthUser(command Command, database *db.Database, cs *ConnStatus) error {
	args := command.Args
	if len(args) < 2 {
		return errors.New("faile to auth user, not enough args")
	}
	user := args[0]
	password := args[1]

	err := database.AuthUser(user, password)
	if err != nil {
		return err
	}
	cs.AuthenicateUser(user)
	return nil
}
