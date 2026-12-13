package message_render

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"golang.org/x/text/language"

	model_render "github.com/ivanov-gv/zpcg/internal/model/message_render"
)

func TestGetUrlToTimetable(t *testing.T) {
	t.Run("every supported language has its own timetable page", func(t *testing.T) {
		for _, languageTag := range model_render.SupportedLanguages {
			_, ok := languageTagToTimetablePath[languageTag]
			assert.True(t, ok, "lang tag: %s", languageTag)
		}
	})

	t.Run("site language by user language", func(t *testing.T) {
		assert.Equal(t, "https://www.zpcg.me/cir/red-voznje?do=Podgorica&od=Bar",
			getUrlToTimetable(language.Serbian, "Bar", "Podgorica"))
		assert.Equal(t, "https://www.zpcg.me/me/red-voznje?do=Podgorica&od=Bar",
			getUrlToTimetable(language.Croatian, "Bar", "Podgorica"))
		for _, languageTag := range model_render.SupportedLanguages {
			if languageTag == language.Serbian || languageTag == language.Croatian {
				continue
			}
			assert.Equal(t, "https://www.zpcg.me/en/timetable?do=Podgorica&od=Bar",
				getUrlToTimetable(languageTag, "Bar", "Podgorica"), "lang tag: %s", languageTag)
		}
	})

	t.Run("unknown language falls back to English", func(t *testing.T) {
		assert.Equal(t, "https://www.zpcg.me/en/timetable?do=Podgorica&od=Bar",
			getUrlToTimetable(language.Japanese, "Bar", "Podgorica"))
	})

	t.Run("station names are escaped", func(t *testing.T) {
		assert.Equal(t, "https://www.zpcg.me/en/timetable?do=Beograd+Centar&od=Nik%C5%A1i%C4%87",
			getUrlToTimetable(language.English, "Nikšić", "Beograd Centar"))
	})
}
