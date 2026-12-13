package message_render

import (
	"net/url"

	"golang.org/x/text/language"

	model_render "github.com/ivanov-gv/zpcg/internal/model/message_render"
)

// zpcg.me timetable search page. The site moved it from /red-voznje?start=&finish= to a per-language page
// with od/do params, the old url answers 404. The date param (datum) is optional, without it the site shows today
const (
	timetableUrlBase = "https://www.zpcg.me"
	originParam      = "od"
	destinationParam = "do"
	timetablePathEn  = "/en/timetable"
	timetablePathCyr = "/cir/red-voznje"
	timetablePathLat = "/me/red-voznje"
	defaultTimetable = timetablePathEn
)

// languageTagToTimetablePath picks the site language: Cyrillic for Serbian, Latin Montenegrin for Croatian,
// English for everyone else
var languageTagToTimetablePath = map[language.Tag]string{
	language.Serbian:        timetablePathCyr,
	language.Croatian:       timetablePathLat,
	language.Russian:        timetablePathEn,
	language.Ukrainian:      timetablePathEn,
	model_render.Belarusian: timetablePathEn,
	language.English:        timetablePathEn,
	language.German:         timetablePathEn,
	language.Slovak:         timetablePathEn,
	language.Turkish:        timetablePathEn,
}

func getUrlToTimetable(languageTag language.Tag, origin, destination string) string {
	path, ok := languageTagToTimetablePath[languageTag]
	if !ok {
		path = defaultTimetable
	}
	query := url.Values{}
	if len(origin) > 0 {
		query.Set(originParam, origin)
	}
	if len(destination) > 0 {
		query.Set(destinationParam, destination)
	}
	return timetableUrlBase + path + "?" + query.Encode()
}
