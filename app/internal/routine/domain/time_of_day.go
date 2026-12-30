package domain

import (
	"fmt"
	"regexp"
	"strconv"
)

// TimeOfDay é o horário em minutos desde a meia-noite. 24:00 é válido e marca o fim do dia.
type TimeOfDay int

const EndOfDay TimeOfDay = 24 * 60

var timeOfDayPattern = regexp.MustCompile(`^\d{2}:\d{2}$`)

func ParseTimeOfDay(s string) (TimeOfDay, error) {
	if !timeOfDayPattern.MatchString(s) {
		return 0, invalid("horário %q: use HH:MM", s)
	}
	h, _ := strconv.Atoi(s[:2])
	m, _ := strconv.Atoi(s[3:])
	t := TimeOfDay(h*60 + m)
	if m > 59 || t > EndOfDay {
		return 0, invalid("horário %q fora do dia", s)
	}
	return t, nil
}

func (t TimeOfDay) String() string { return fmt.Sprintf("%02d:%02d", int(t)/60, int(t)%60) }
