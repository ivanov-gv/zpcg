package timetable_parser

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestBuildUrl(t *testing.T) {
	date := time.Date(2026, time.December, 14, 0, 0, 0, 0, time.UTC)

	t.Run("non-ASCII station names are escaped", func(t *testing.T) {
		assert.Equal(t,
			BaseUrl+"/routes?date=2026-12-14&finish=Nik%C5%A1i%C4%87&start=Podgorica",
			buildUrl("Podgorica", "Nikšić", date))
	})

	t.Run("spaces are escaped", func(t *testing.T) {
		assert.Equal(t,
			BaseUrl+"/routes?date=2026-12-14&finish=Bijelo+Polje&start=Bar",
			buildUrl("Bar", "Bijelo Polje", date))
	})
}
