package cmd

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/codecrafters-io/redis-starter-go/app/db"
)

const MAX_LONGITUDE float64 = 180
const MAX_LATITUDE float64 = 85.05112878
const EARTH_RADIUS_IN_METERS float64 = 6372797.560856
const dagRad = math.Pi / 180

func GeoAdd(command Command, database *db.Database) (int, error) {
	args := command.Args

	if len(args) < 4 {
		return 0, errors.New("failed to geoadd, not enough args")
	}
	dbKey := args[0]
	longitude, err := strconv.ParseFloat(args[1], 64)
	if err != nil {
		return 0, err
	}
	latitude, err := strconv.ParseFloat(args[2], 64)
	if err != nil {
		return 0, err
	}
	if math.Abs(longitude) > MAX_LONGITUDE || math.Abs(latitude) > MAX_LATITUDE {
		return 0, fmt.Errorf("ERR invalid longitude,latitude pair %f:%f", longitude, latitude)
	}
	setKey := args[3]

	score := calculateZScore(longitude, latitude)

	newCmd := Command{"ZADD", []string{
		dbKey,
		strconv.FormatUint(score, 10),
		setKey,
	}}
	return Zadd(newCmd, database)

}

func calculateZScore(longitude, latitude float64) uint64 {
	normalizedLon := math.Pow(2, 26) * (longitude + MAX_LONGITUDE) / (2 * MAX_LONGITUDE)
	normalizedLat := math.Pow(2, 26) * (latitude + MAX_LATITUDE) / (2 * MAX_LATITUDE)

	x := spreadInt32ToInt64(uint32(normalizedLon))
	y := spreadInt32ToInt64(uint32(normalizedLat))
	return y | (x << 1)
}

func spreadInt32ToInt64(v uint32) uint64 {
	var result uint64
	for i := range 32 {
		bit := (v >> i) & 1
		result |= uint64(bit) << (2 * i)
	}
	return result
}

func compactInt64ToInt32(v uint64) uint32 {
	var result uint32
	for i := range 32 {
		bit := (v >> (2 * i)) & 1
		result |= uint32(bit) << i
	}
	return result
}

func calculateLonLatFromZscore(score float64) (longitude, latitude float64) {
	geo_code := uint64(score)
	lonNumber := compactInt64ToInt32(geo_code >> 1)
	latNumber := compactInt64ToInt32(geo_code)
	latitude = -MAX_LATITUDE + (float64(latNumber)+0.5)*(2*MAX_LATITUDE)/math.Pow(2, 26)
	longitude = -MAX_LONGITUDE + (float64(lonNumber)+0.5)*(2*MAX_LONGITUDE)/math.Pow(2, 26)
	return

}
func GeoPos(command Command, database *db.Database) ([][]float64, error) {
	args := command.Args
	var out [][]float64

	if len(args) < 2 {
		return nil, errors.New("failed to geopos, not enough args")
	}

	dbKey := args[0]
	for _, key := range args[1:] {
		newCmd := Command{Name: "ZSCORE", Args: []string{
			dbKey,
			key,
		}}
		score, err := Zscore(newCmd, database)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				out = append(out, nil)
				continue
			}
			return nil, err
		}
		longitude, latitude := calculateLonLatFromZscore(score)
		out = append(out, []float64{longitude, latitude})
	}

	return out, nil
}

func GeoDist(command Command, database *db.Database) (float64, error) {
	args := command.Args

	if len(args) < 3 {
		return 0, errors.New("failed to geodist, not enough args")
	}

	pos, err := GeoPos(
		Command{Name: "GEOPOS", Args: args},
		database,
	)
	if err != nil {
		return 0, err
	}

	if len(pos) != 2 {
		return 0, errors.New("invalid number of arguments received")
	}
	if pos[0] == nil || pos[1] == nil {
		return 0, errors.New("data missing for on of the requeted place")
	}
	return calculatDist(
			pos[0][0],
			pos[0][1],
			pos[1][0],
			pos[1][1],
		),
		nil
}
func calculatDist(lon1d, lat1d, lon2d, lat2d float64) float64 {
	lat1r := lat1d * dagRad
	lat2r := lat2d * dagRad
	lon1r := lon1d * dagRad
	lon2r := lon2d * dagRad

	u := math.Sin((lat2r - lat1r) / 2)
	v := math.Sin((lon2r - lon1r) / 2)
	a := u*u + math.Cos(lat1r)*math.Cos(lat2r)*v*v
	return 2 * EARTH_RADIUS_IN_METERS * math.Asin(math.Sqrt(a))
}

func GeoSearch(command Command, database *db.Database) ([]string, error) {
	args := command.Args

	if len(args) < 7 {
		return nil, errors.New("failed to geosearch, not enough args")
	}
	dbKey := args[0]
	fromCmd := args[1]
	if fromCmd != "FROMLONLAT" {
		return nil, errors.New("unknown fromCmd")
	}
	tarLon, err := strconv.ParseFloat(args[2], 64)
	if err != nil {
		return nil, err
	}
	tarLat, err := strconv.ParseFloat(args[3], 64)
	if err != nil {
		return nil, err
	}
	byCmd := args[4]
	if byCmd != "BYRADIUS" {
		return nil, errors.New("expceted BYRADIUS")
	}
	radius, err := strconv.ParseFloat(args[5], 64)
	if err != nil {
		return nil, err
	}
	unit := args[6]

	var targetDist float64
	switch strings.ToUpper(unit) {
	case "M":
		targetDist = radius
	case "KM":
		targetDist = radius * 1_000
	default:
		return nil, fmt.Errorf("unknown unit %s", unit)
	}

	out := []string{}
	if ss, err := confirmZset(database, dbKey); err != nil {
		return nil, err
	} else {
		members, err := ss.Range(0, -1)
		if err != nil {
			return nil, err
		}

		for _, member := range members {
			score, ok := ss.Score(member)
			if !ok {
				continue
			}
			curLon, curLat := calculateLonLatFromZscore(score)
			dist := calculatDist(curLon, curLat, tarLon, tarLat)
			if dist <= targetDist {
				out = append(out, member)
			}
		}
	}
	return out, nil
}
