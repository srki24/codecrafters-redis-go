package cmd

import (
	"errors"
	"fmt"
	"math"
	"strconv"

	"github.com/codecrafters-io/redis-starter-go/app/db"
)

const VALUDLAT float64 = 180
const VALIDLON float64 = 85.05112878

func GeoAdd(command Command, database *db.Database) (int, error) {
	args := command.Args

	if len(args) < 4 {
		return 0, errors.New("failed to geoadd, not enough args")
	}
	dbKey := args[0]
	lat, err := strconv.ParseFloat(args[1], 64)
	if err != nil {
		return 0, err
	}
	lon, err := strconv.ParseFloat(args[2], 64)
	if err != nil {
		return 0, err
	}

	if math.Abs(lat) > VALUDLAT || math.Abs(lon) > VALIDLON {
		return 0, fmt.Errorf("ERR invalid longitude,latitude pair %f:%f", lat, lon)
	}
	setKey := args[3]

	newVal := lat + lon
	newCmd := Command{"ZADD", []string{
		dbKey,
		strconv.FormatFloat(newVal, 'f', 5, 64),
		setKey,
	}}
	return Zadd(newCmd, database)

}
