package cmd

import "github.com/codecrafters-io/redis-starter-go/app/db"

func WhoAmI(command Command, database *db.Database, cs *ConnStatus) string {
	return cs.user
}
