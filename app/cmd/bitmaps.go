package cmd

import (
	"errors"
	"fmt"
	"math"
	"math/bits"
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
		requiredLen := (offset / 8) + 1
		if exists {
			stringValue, ok := curr.Value.(db.StringType)
			if !ok {
				return next, 0, fmt.Errorf("expected db.Stringtype got %T", curr.Value)
			}
			bytemap = []byte(stringValue)
		}
		if requiredLen > len(bytemap) {
			padding := make([]byte, requiredLen-len(bytemap))
			bytemap = append(bytemap, padding...)
		}

		byteIndex := offset / 8
		bitIndex := uint(7 - offset%8)

		mask := byte(1 << bitIndex)

		b := bytemap[byteIndex] & mask
		out = int(b >> byte(bitIndex))

		switch value {
		case 1:
			bytemap[byteIndex] |= mask
		case 0:
			bytemap[byteIndex] &^= mask
		default:
			return next, out, fmt.Errorf("value can be either 0 or 1, got %d", value)
		}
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

	byteIndex := offset / 8
	bitIndex := uint(7 - offset%8)
	if err != nil {
		return 0, err
	}

	data, ok := database.Get(key)
	if !ok { // no key, return 0
		fmt.Println("NO KEY")
		return 0, nil
	}
	stringValue, ok := data.Value.(db.StringType)
	if !ok {
		return 0, fmt.Errorf("expected db.Stringtype got %T", data.Value)
	}
	bytemap := []byte(stringValue)
	if byteIndex >= len(bytemap) {
		return 0, nil
	}
	mask := byte(1 << bitIndex)

	b := bytemap[byteIndex] & mask
	return int(b >> byte(bitIndex)), nil
}

func BitCount(command Command, database *db.Database) (out int, err error) {
	args := command.Args

	if len(args) < 1 {
		return 0, errors.New("failed to bitcount, not enough args")
	}
	key := args[0]
	fromByte := 0
	toByte := math.MaxInt
	if len(args) == 3 {
		fromByte, err = strconv.Atoi(args[1])
		if err != nil {
			return 0, err
		}
		toByte, err = strconv.Atoi(args[2])
		if err != nil {
			return 0, err
		}
	}

	data, ok := database.Get(key)
	if !ok { // no key, return 0
		return out, nil
	}
	stringValue, ok := data.Value.(db.StringType)
	if !ok {
		return out, fmt.Errorf("expected db.Stringtype got %T", data.Value)
	}
	bytemap := []byte(stringValue)
	if fromByte >= len(bytemap) {
		return out, nil
	}

	toByte = min(len(bytemap)-1, toByte) // toByte in bitcount is inclusive
	if fromByte > toByte {
		return 0, nil
	}

	for _, b := range bytemap[fromByte : toByte+1] {
		out += bits.OnesCount(uint(b))
	}
	return out, nil
}

func Strlen(command Command, database *db.Database) (int, error) {
	args := command.Args

	if len(args) < 1 {
		return 0, errors.New("failed to strlen, not enough args")
	}
	key := args[0]
	data, ok := database.Get(key)
	if !ok { // no key, return 0
		return 0, nil
	}
	stringValue, ok := data.Value.(db.StringType)
	if !ok {
		return 0, fmt.Errorf("expected db.Stringtype got %T", data.Value)
	}
	return len(stringValue), nil

}

func BitOp(command Command, database *db.Database) (int, error) {
	args := command.Args

	if len(args) < 4 {
		return 0, errors.New("failed to bitop, not enough args")
	}
	op := args[0]
	dest := args[1]
	key1 := args[2]
	key2 := args[03]

	getkey := func(key string) (db.StringType, error) {
		data, ok := database.GetNoLock(key)
		if !ok {
			return "", fmt.Errorf("key doesn't exist: %s", key1)
		}
		stringType, ok := data.Value.(db.StringType)
		if !ok {
			return "", fmt.Errorf("expected string type, got %T", data.Value)

		}
		return stringType, nil

	}
	fn := func(curr db.Data, _ bool) (next db.Data, out int, err error) {
		s1, err := getkey(key1)
		if err != nil {
			return
		}
		s2, err := getkey((key2))
		if err != nil {
			return
		}
		bytes1 := []byte(s1)
		bytes2 := []byte(s2)

		var dstByte []byte = make([]byte, max(len(bytes1), len(bytes2)))

		for i := range len(dstByte) {
			b1 := byte(0)
			b2 := byte(0)

			if i < len(bytes1) {
				b1 = bytes1[i]
			}
			if i < len(bytes2) {
				b2 = bytes2[i]
			}
			switch op {
			case "AND":
				dstByte[i] = b1 & b2
			case "OR":
				dstByte[i] = b1 | b2
			default:
				err = fmt.Errorf("unknown op %s", op)
				return
			}
		}

		next.Value = db.StringType(dstByte)
		out = len(dstByte)
		return
	}

	return db.Update(database, dest, fn)
}
