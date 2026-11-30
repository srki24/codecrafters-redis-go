package cmd

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/codecrafters-io/redis-starter-go/app/db"
)

func SetBit(command Command, database *db.Database) (int, error) {
	args := command.Args

	if len(args) < 3 {
		return 0, errors.New("failed to setbit, not enough args")
	}

	key := args[0]
	offset, err := strconv.Atoi(args[1])
	if err != nil {
		return 0, err
	}
	value, err := strconv.ParseInt(args[2], 2, 0)
	if err != nil {
		return 0, err
	}

	fn := func(curr db.Data, exists bool) (next db.Data, out int, err error) {
		var bytemap = []byte{}
		requiredLen := ((offset / 8) + 1) * 8
		if !exists {
			bytemap = make([]byte, requiredLen)
		} else {
			stringValue, ok := curr.Value.(db.StringType)
			if !ok {
				return next, 0, fmt.Errorf("expected db.Stringtype got %T", curr.Value)
			}
			bytemap = []byte(stringValue)
			if requiredLen > len(bytemap) {
				padding := make([]byte, requiredLen-len(bytemap))
				bytemap = append(bytemap, padding...)
			}
		}
		out = int(bytemap[offset])
		bytemap[offset] = byte(value)

		next.Value = db.StringType(bytemap)
		return next, out, nil
	}

	return db.Update(database, key, fn)
}

func GetBit(command Command, database *db.Database) (int, error) {
	args := command.Args

	if len(args) < 2 {
		return 0, errors.New("failed to setbit, not enough args")
	}

	key := args[0]

	offset, err := strconv.Atoi(args[1])
	if err != nil {
		return 0, err
	}

	data, ok := database.Get(key)

	if !ok { // no key, return 0
		return 0, nil
	}

	stringValue, ok := data.Value.(db.StringType)
	if !ok {
		return 0, fmt.Errorf("expected db.Stringtype got %T", data.Value)
	}

	bytemap := []byte(stringValue)

	if offset > len(bytemap) {
		return 0, nil
	}

	return int(bytemap[offset]), nil
}
