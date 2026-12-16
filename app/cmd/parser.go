package cmd

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/codecrafters-io/redis-starter-go/app/db"
	"github.com/codecrafters-io/redis-starter-go/app/repl"
	"github.com/codecrafters-io/redis-starter-go/app/resp"
	"github.com/codecrafters-io/redis-starter-go/app/sub"
)

type Command struct {
	Name string
	Args []string
}

func parseStringCommand(input resp.RESPValue) (Command, error) {
	cmd := input.String()
	if len(cmd) == 0 {
		return Command{}, errors.New("missing input data")
	}

	return Command{Name: cmd}, nil
}

func parseArrayCommand(input resp.Array) (Command, error) {

	if len(input.Data) < 1 {
		return Command{}, errors.New("array with no data given")
	}

	var cmd string
	var args []string

	inputCmd := input.Data[0]
	switch inputCmd := inputCmd.(type) {
	case resp.SimpleString, resp.BulkString:
		cmd = inputCmd.String()
	default:
		return Command{}, fmt.Errorf("first element of a command must be either BulkString or SimpleString, got %T", inputCmd)
	}

	for _, v := range input.Data[1:] {
		args = append(args, v.String())
	}

	return Command{cmd, args}, nil

}

func ParseCommand(input resp.RESPValue) (Command, error) {
	switch input := input.(type) {
	case resp.SimpleString, resp.BulkString:
		return parseStringCommand(input)
	case resp.Array:
		return parseArrayCommand(input)
	default:
		return Command{}, errors.New("failed to parse, unknown input value")
	}
}

func GenerateSubResponse(
	command Command,
	connState *ConnStatus,
	sh *sub.Hub,
) (response resp.RESPValue) {
	if !connState.IsAuthenticated() && strings.ToUpper(command.Name) != "AUTH" {
		return resp.SimpleError{Data: "NOAUTH Authentication required."}
	}

	switch strings.ToUpper(command.Name) {
	case "SUBSCRIBE":
		if data, ch, err := Subscribe(command, connState, sh); err != nil {
			response = resp.SimpleError{Data: err.Error()}
		} else {
			response = resp.NewRespArray(
				[]resp.RESPValue{
					resp.BulkString{Data: []byte("subscribe")},
					resp.BulkString{Data: []byte(ch)},
					resp.Integer{Data: data}}...)
		}
	case "PING":
		response = resp.NewArray([]string{"pong", ""})
	case "PUBLISH":
		if data, err := Publish(command, connState, sh); err != nil {
			response = resp.SimpleError{Data: err.Error()}
		} else {
			response = resp.Integer{Data: data}
		}
	case "UNSUBSCRIBE":
		if data, ch, err := Unsusbscribe(command, connState, sh); err != nil {
			response = resp.SimpleError{Data: err.Error()}
		} else {
			response = resp.NewRespArray(
				[]resp.RESPValue{
					resp.BulkString{Data: []byte("unsubscribe")},
					resp.BulkString{Data: []byte(ch)},
					resp.Integer{Data: data}}...)
		}
	default:
		response = resp.SimpleError{Data: fmt.Sprintf("ERR Can't execute '%s': only (P|S)SUBSCRIBE / (P|S)UNSUBSCRIBE / PING / QUIT / RESET are allowed in this context", command.Name)}
	}

	if errResp, ok := response.(resp.SimpleError); ok {
		log.Println(errResp.String())
		return
	}
	return

}

func GenerateResponse(
	command Command,
	database *db.Database,
	connState *ConnStatus,
	rh *repl.Hub) (response resp.RESPValue) {
	if !connState.IsAuthenticated() && strings.ToUpper(command.Name) != "AUTH" {
		return resp.SimpleError{Data: "NOAUTH Authentication required."}
	}

	if connState != nil {
		if ok := connState.QueueCommand(command); ok {
			response = resp.SimpleString{Data: []byte("QUEUED")}
			return
		}
	}
	switch strings.ToUpper(command.Name) {
	case "ECHO":
		if len(command.Args) < 1 {
			response = resp.SimpleError{Data: "No args provided"}
		} else {
			response = resp.BulkString{Data: []byte(command.Args[0])}
		}
	case "PING":
		response = resp.SimpleString{Data: []byte("PONG")}
	case "SET":
		err := Set(command, database)
		if err != nil {
			response = resp.SimpleError{Data: err.Error()}
		} else {
			response = resp.SimpleString{Data: []byte("OK")}
		}
	case "GET":
		if v, err := Get(command, database); err == nil {
			response = resp.BulkString{Data: []byte(v)}
		} else {
			response = resp.BulkString{}
		}
	case "RPUSH":
		n, err := ListPush(command, database, true)
		if err != nil {
			response = resp.SimpleError{Data: err.Error()}
		} else {
			response = resp.Integer{Data: n}
		}
	case "LPUSH":
		n, err := ListPush(command, database, false)
		if err != nil {
			response = resp.SimpleError{Data: err.Error()}
		} else {
			response = resp.Integer{Data: n}
		}
	case "LRANGE":
		data, err := LRange(command, database)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				response = resp.NewArray([]string{})
			} else {
				response = resp.SimpleError{Data: err.Error()}
			}
		} else {
			response = resp.NewArray(data)
		}
	case "LLEN":
		response = resp.Integer{Data: GetNumberOfElments(command, database)}
	case "LPOP":
		var data []string
		data, err := ListPop(command, database)
		if err != nil {
			response = resp.SimpleError{Data: err.Error()}
		} else {
			if len(data) == 1 {
				response = resp.BulkString{Data: []byte(data[0])}
			} else {
				response = resp.NewArray(data)
			}
		}
	case "BLPOP":
		data, err := ListBLPop(command, database)
		if err != nil {
			response = resp.NewNullArray()
		} else {
			response = resp.NewArray(data)
		}
	case "TYPE":
		data, err := Type(command, database)
		if err != nil {
			response = resp.SimpleError{Data: err.Error()}
		} else {
			response = resp.SimpleString{Data: []byte(data)}
		}
	case "XADD":
		data, err := Xadd(command, database)
		if err != nil {
			response = resp.SimpleError{Data: err.Error()}
		} else {
			response = resp.BulkString{Data: []byte(data)}
		}
	case "XRANGE":
		data, err := Xrange(command, database)
		if err != nil {
			response = resp.SimpleError{Data: err.Error()}
		} else {
			response = resp.NewArrayFromStream(data)
		}
	case "XREAD":
		keys, streams, err := Xread(command, database)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				response = resp.NewArray([]string{})
			} else {
				response = resp.SimpleError{Data: err.Error()}
			}
		} else {
			streamResponses := []resp.RESPValue{}
			for i := 0; i < len(keys); i++ {
				key := keys[i]
				stream := streams[i]
				streamKey := resp.BulkString{Data: []byte(key)}
				streamValue := resp.NewArrayFromStream(stream)
				streamResponses = append(
					streamResponses,
					resp.Array{Data: []resp.RESPValue{streamKey, streamValue}})
			}
			if len(streamResponses) == 0 {
				response = resp.NewNullArray()
			} else {
				response = resp.Array{Data: streamResponses}
			}
		}
	case "INCR":
		val, err := Incr(command, database)
		if err != nil {
			response = resp.SimpleError{Data: err.Error()}
		} else {
			response = resp.Integer{Data: val}
		}
	case "MULTI":
		connState.BeginTransaction()
		response = resp.SimpleString{Data: []byte("OK")}
	case "EXEC":
		if connState.ShouldAbort(database) {
			response = resp.NewNullArray()
			connState.EndTransaction()
		} else {

			err, queue := connState.Exec(database)
			if err != nil {
				response = resp.SimpleError{Data: err.Error()}
			} else {

				var responses []resp.RESPValue
				for _, cmd := range queue {
					r := GenerateResponse(cmd, database, connState, rh)
					responses = append(responses, r)
				}
				response = resp.Array{Data: responses}
			}
		}
	case "DISCARD":
		if err := connState.Discard(); err != nil {
			response = resp.SimpleError{Data: err.Error()}
		} else {
			response = resp.SimpleString{Data: []byte("OK")}
		}
	case "WATCH":
		if err := connState.Watch(command, database); err != nil {
			response = resp.SimpleError{Data: err.Error()}
		} else {
			response = resp.SimpleString{Data: []byte("OK")}
		}
	case "UNWATCH":
		connState.Unwatch()
		response = resp.SimpleString{Data: []byte("OK")}
	case "INFO":
		data := Info(command, database)
		response = resp.BulkString{Data: []byte(data)}
	case "REPLCONF":
		data, err := replconf(command, database, connState, rh)
		if err != nil {
			response = resp.SimpleError{Data: err.Error()}
		} else if data == nil {
			response = nil
		} else if len(data) == 1 {
			response = resp.SimpleString{Data: []byte(data[0])}
		} else {
			response = resp.NewArray(data)
		}
	case "PSYNC":
		data := fmt.Sprintf("FULLRESYNC %s 0", database.GetReplica().Id())
		response = resp.SimpleString{Data: []byte(data)}
		connState.MarkAsReplica()
	case "WAIT":
		if data, err := wait(command, database, rh); err != nil {
			response = resp.SimpleError{Data: err.Error()}
		} else {
			response = resp.Integer{Data: data}
		}
	case "CONFIG":
		if data, err := ConfigGet(command, database); err != nil {
			response = resp.SimpleError{Data: err.Error()}
		} else {
			response = resp.NewArray(data)
		}

	case "KEYS":
		if data, err := GetKeys(command, database); err != nil {
			response = resp.SimpleError{Data: err.Error()}
		} else {
			response = resp.NewArray(data)
		}
	case "ZADD":
		if data, err := Zadd(command, database); err != nil {
			response = resp.SimpleError{Data: err.Error()}
		} else {
			response = resp.Integer{Data: data}
		}
	case "ZRANK":
		if data, err := Zrank(command, database); err != nil {
			if errors.Is(err, ErrNotFound) {
				response = resp.BulkString{Data: nil}
			} else {
				response = resp.SimpleError{Data: err.Error()}
			}
		} else {
			response = resp.Integer{Data: data}
		}
	case "ZRANGE":
		if data, err := Zrange(command, database); err != nil {
			if errors.Is(err, ErrNotFound) {
				response = resp.Array{Data: nil}
			} else {
				response = resp.SimpleError{Data: err.Error()}
			}
		} else {
			response = resp.NewArray(data)
		}
	case "ZCARD":
		if data, err := Zcard(command, database); err != nil {
			if errors.Is(err, ErrNotFound) {
				response = resp.Integer{Data: 0}
			} else {
				response = resp.SimpleError{Data: err.Error()}
			}
		} else {
			response = resp.Integer{Data: data}
		}
	case "ZSCORE":
		if data, err := Zscore(command, database); err != nil {
			if errors.Is(err, ErrNotFound) {
				response = resp.Integer{Data: 0}
			} else {
				response = resp.SimpleError{Data: err.Error()}
			}
		} else {
			response = resp.BulkString{Data: []byte(
				strconv.FormatFloat(data, 'f', 12, 64)),
			}
		}
	case "ZREM":
		if data, err := Zrem(command, database); err != nil {
			if errors.Is(err, ErrNotFound) {
				response = resp.Integer{Data: 0}
			} else {
				response = resp.SimpleError{Data: err.Error()}
			}
		} else {
			response = resp.Integer{Data: data}
		}
	case "SETBIT":
		if data, err := SetBit(command, database); err != nil {
			response = resp.SimpleError{Data: err.Error()}
		} else {
			response = resp.Integer{Data: data}
		}
	case "GETBIT":
		if data, err := GetBit(command, database); err != nil {
			response = resp.SimpleError{Data: err.Error()}
		} else {
			response = resp.Integer{Data: data}
		}
	case "STRLEN":
		if data, err := Strlen(command, database); err != nil {
			response = resp.SimpleError{Data: err.Error()}
		} else {
			response = resp.Integer{Data: data}
		}
	case "BITCOUNT":
		if data, err := BitCount(command, database); err != nil {
			response = resp.SimpleError{Data: err.Error()}
		} else {
			response = resp.Integer{Data: data}
		}
	case "BITOP":
		if data, err := BitOp(command, database); err != nil {
			response = resp.SimpleError{Data: err.Error()}
		} else {
			response = resp.Integer{Data: data}
		}
	case "GEOADD":
		if data, err := GeoAdd(command, database); err != nil {
			response = resp.SimpleError{Data: err.Error()}
		} else {
			response = resp.Integer{Data: data}
		}
	case "GEOPOS":
		if data, err := GeoPos(command, database); err != nil {
			response = resp.SimpleError{Data: err.Error()}

		} else {
			var responses []resp.RESPValue
			for _, pair := range data {
				var r resp.RESPValue
				if len(pair) < 2 {
					r = resp.NewNullArray()
				} else {
					lat := pair[0]
					lon := pair[1]
					r = resp.NewArray([]string{
						strconv.FormatFloat(lat, 'f', 12, 64),
						strconv.FormatFloat(lon, 'f', 12, 64),
					})
				}
				responses = append(responses, r)
			}
			response = resp.Array{Data: responses}
		}
	case "GEODIST":
		if data, err := GeoDist(command, database); err != nil {
			response = resp.SimpleError{Data: err.Error()}
		} else {
			response = resp.BulkString{Data: []byte(strconv.FormatFloat(data, 'f', 12, 64))}
		}
	case "GEOSEARCH":
		if data, err := GeoSearch(command, database); err != nil {
			response = resp.SimpleError{Data: err.Error()}
		} else {
			response = resp.NewArray(data)

		}

	case "ACL":
		if len(command.Args) < 1 {
			response = resp.SimpleError{Data: "acl command got no args"}
			return
		}
		switch command.Args[0] {
		case "WHOAMI":
			data := WhoAmI(command, database, connState)
			response = resp.BulkString{Data: []byte(data)}
		case "GETUSER":
			if flags, passwords, err := GetUser(command, database); err != nil {
				response = resp.SimpleError{Data: err.Error()}
			} else {
				response = resp.NewRespArray([]resp.RESPValue{
					resp.BulkString{Data: []byte("flags")},
					resp.NewArray(flags),
					resp.BulkString{Data: []byte("passwords")},
					resp.NewArray(passwords),
				}...)
			}
		case "SETUSER":
			if err := SetUser(command, database, connState); err != nil {
				response = resp.SimpleError{Data: err.Error()}
			} else {
				response = resp.SimpleString{Data: []byte("OK")}
			}
		default:
			response = resp.SimpleError{Data: "unknown acl command"}
		}
	case "AUTH":
		if err := AuthUser(command, database, connState); err != nil {
			response = resp.SimpleError{Data: err.Error()}
		} else {
			response = resp.SimpleString{Data: []byte("OK")}
		}
	default:
		err := fmt.Sprintf("unknown ACL: %s", command.Args[0])
		response = resp.SimpleError{Data: err}
	}

	if errResp, ok := response.(resp.SimpleError); ok {
		log.Println(errResp.String())
	}
	return
}
