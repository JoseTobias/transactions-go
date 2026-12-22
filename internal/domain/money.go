package domain

import (
	"fmt"
	"strconv"
	"strings"
)

type Money int64

func ParseMoney(value string) (Money, error) {
	integer, fraction, found := strings.Cut(value, ".")

	if integer == "" || (found && fraction == "") {
		return 0, ErrInvalidAmount
	}

	if len(fraction) > 2 {
		return 0, ErrInvalidAmount
	}

	for _, digit := range integer + fraction {
		if digit < '0' || digit > '9' {
			return 0, ErrInvalidAmount
		}
	}

	fraction += strings.Repeat("0", 2-len(fraction))

	cents, err := strconv.ParseInt(integer+fraction, 10, 64)
	if err != nil || cents <= 0 {
		return 0, ErrInvalidAmount
	}

	return Money(cents), nil
}

func (m Money) MarshalJSON() ([]byte, error) {
	integer := m / 100
	fraction := m % 100
	sign := ""

	if m < 0 {
		sign = "-"
		integer = -integer
		fraction = -fraction
	}

	return []byte(fmt.Sprintf(
		"%s%d.%02d",
		sign,
		integer,
		fraction,
	)), nil
}
