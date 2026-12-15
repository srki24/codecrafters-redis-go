package cmd

import (
	"errors"

	"github.com/codecrafters-io/redis-starter-go/app/db"
)

func WhoAmI(command Command, database *db.Database, cs *ConnStatus) string {
	return cs.user
}

func GetUser(command Command, database *db.Database) ([]string, error) {
	args := command.Args
	if len(args) <= 1 {
		return nil, errors.New("faile to get user, not enough args")
	}

	user := args[1]

	if user, ok := database.GetUser(user); ok {
		return user.GetFlags(), nil
	} else {
		return nil, errors.New("non existing user")
	}

}
