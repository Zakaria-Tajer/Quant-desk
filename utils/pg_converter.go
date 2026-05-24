package utils

import (
	"strconv"

	"github.com/jackc/pgx/v5/pgtype"
)

func FloatToNumeric(val float64) pgtype.Numeric {
	n := pgtype.Numeric{}
	n.Scan(strconv.FormatFloat(val, 'f', -1, 64))
	return n
}

func StringToText(val string) pgtype.Text {
	if val == "" {
		return pgtype.Text{Valid: false}
	}
	return pgtype.Text{String: val, Valid: true}
}
