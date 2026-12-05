package cmd

import (
	"errors"
	"fmt"
	"math"
	"strconv"

	"github.com/codecrafters-io/redis-starter-go/app/db"
)

const MAX_LATITUDE float64 = 180
const MAX_LONGITUDE float64 = 85.05112878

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
	if math.Abs(lat) > MAX_LATITUDE || math.Abs(lon) > MAX_LONGITUDE {
		return 0, fmt.Errorf("ERR invalid longitude,latitude pair %f:%f", lat, lon)
	}
	setKey := args[3]

	score := calculateZScore(lat, lon)

	newCmd := Command{"ZADD", []string{
		dbKey,
		strconv.FormatUint(score, 10),
		setKey,
	}}
	return Zadd(newCmd, database)

}

func calculateZScore(latitude, longitude float64) uint64 {
	normalizedLat := math.Pow(2, 26) * (latitude + MAX_LATITUDE) / (2 * MAX_LATITUDE)
	normalizedLon := math.Pow(2, 26) * (longitude + MAX_LONGITUDE) / (2 * MAX_LONGITUDE)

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
		bit := (v >> (2*i + 1)) & 1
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
		fmt.Println(err)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				out = append(out, nil)
				continue
			}
			return nil, err
		}
		geo_code := uint64(score)

		y := geo_code >> 1
		x := geo_code

		latNumber := compactInt64ToInt32(y)
		lonNumber := compactInt64ToInt32(x)

		gridLatitudeMin := MAX_LATITUDE * float64(latNumber) / math.Pow(2, 26)
		gridLatitudeMax := MAX_LATITUDE * (float64(latNumber) + 1) / math.Pow(2, 26)

		latitue := (gridLatitudeMax + gridLatitudeMin) / 2

		gridLongitudeMin := MAX_LONGITUDE * float64(lonNumber) / math.Pow(2, 26)
		gridLongitudeMax := MAX_LONGITUDE * (float64(lonNumber) + 1) / math.Pow(2, 26)

		longitude := (gridLongitudeMax + gridLongitudeMin) / 2

		out = append(out, []float64{latitue, longitude})
	}

	return out, nil
}
