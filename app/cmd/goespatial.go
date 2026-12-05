package cmd

import (
	"errors"
	"fmt"
	"math"
	"strconv"

	"github.com/codecrafters-io/redis-starter-go/app/db"
)

const MAX_LONGITUDE float64 = 180
const MAX_LATITUDE float64 = 85.05112878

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
	return x | (y << 1)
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
		geo_code := uint64(score)

		lonNumber := compactInt64ToInt32(geo_code)
		latNumber := compactInt64ToInt32(geo_code >> 1)

		gridLatitudeMin := MAX_LATITUDE * float64(latNumber) / math.Pow(2, 26)
		gridLatitudeMax := MAX_LATITUDE * (float64(latNumber) + 1) / math.Pow(2, 26)

		latitue := (gridLatitudeMax + gridLatitudeMin) / 2

		gridLongitudeMin := MAX_LONGITUDE * float64(lonNumber) / math.Pow(2, 26)
		gridLongitudeMax := MAX_LONGITUDE * (float64(lonNumber) + 1) / math.Pow(2, 26)

		longitude := (gridLongitudeMax + gridLongitudeMin) / 2

		out = append(out, []float64{longitude, latitue})
	}

	return out, nil
}
