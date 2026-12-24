package translator

import (
	"fmt"
	"maps"
	"math/rand"
	"strconv"
	"strings"
)

type Message interface {
	format(args map[string]string, count int) string
}

type SimpleMessage string

type PluralMessage struct {
	one  string
	few  string
	many string
}

func (msg SimpleMessage) format(args map[string]string, count int) string {
	str := string(msg)
	for key, value := range args {
		str = strings.ReplaceAll(str, key, value)
	}
	return str
}

func (msg PluralMessage) format(args map[string]string, count int) string {
	var text string
	if count%100 >= 11 && count%100 <= 14 {
		text = msg.many
	} else {
		switch count % 10 {
		case 1:
			text = msg.one
		case 2, 3, 4:
			text = msg.few
		default:
			text = msg.many
		}
	}

	args["%count"] = strconv.Itoa(count)
	for key, value := range args {
		text = strings.ReplaceAll(text, key, value)
	}
	return text
}

type translation struct {
	message Message
	oneOf   []oneOf
}

func (trans translation) isOneOf() bool {
	return len(trans.oneOf) > 0
}

func (trans translation) oneOfLen() int {
	return len(trans.oneOf)
}

func (one oneOf) isAllOf() bool {
	return len(one.allOf) > 0
}

func (one oneOf) allOfLen() int {
	return len(one.allOf)
}

type translations map[string]map[string]translation

type oneOf struct {
	message Message
	allOf   []oneOf
}

type Translator struct {
	defaultLocale string
	translations  translations
}

type Config struct {
	Locale    string
	Args      map[string]string
	OneOfMany int
	OneOfAll  int
	Count     int
}

func NewTranslator(
	defaultLocale string,
	storage ...translations,
) *Translator {
	trans := &Translator{
		defaultLocale: defaultLocale,
		translations:  make(translations),
	}

	for _, source := range storage {
		for locale, messages := range source {
			if trans.translations[locale] == nil {
				trans.translations[locale] = make(map[string]translation)
			}
			maps.Copy(trans.translations[locale], messages)
		}
	}

	return trans
}

func (trans Translator) getTranslation(str string, locale string) (translation, error) {
	if len(locale) == 0 {
		locale = trans.defaultLocale
	}

	translated, found := trans.translations[locale][str]
	if found {
		return translated, nil
	}

	if locale != trans.defaultLocale {
		return trans.getTranslation(str, trans.defaultLocale)
	}

	return translation{}, fmt.Errorf("translation not found")
}

func (trans Translator) getOneOfIndex(translated translation, cfg Config) (int, error) {
	index := cfg.OneOfMany - 1
	if cfg.OneOfMany == 0 {
		index = rand.Intn(translated.oneOfLen())
	}

	if index < 0 || index >= translated.oneOfLen() {
		return 0, fmt.Errorf("OneOf with index %d not found", index)
	}

	return index, nil
}

func (trans Translator) getOneOf(translated translation, cfg Config) (oneOf, error) {
	index, err := trans.getOneOfIndex(translated, cfg)
	if err != nil {
		return oneOf{}, err
	}

	return translated.oneOf[index], nil
}

func (trans Translator) Get(str string, cfg Config) string {
	translated, err := trans.getTranslation(str, cfg.Locale)
	if err != nil {
		return str
	}

	msg := translated.message
	if translated.isOneOf() {
		oneOfTranslated, err := trans.getOneOf(translated, cfg)
		if err != nil {
			return str
		}

		if oneOfTranslated.isAllOf() {
			oneOfAll := cfg.OneOfAll - 1
			if oneOfAll < 0 {
				oneOfAll = 0
			}

			if oneOfAll < oneOfTranslated.allOfLen() {
				msg = oneOfTranslated.allOf[oneOfAll].message
			}
		} else {
			msg = oneOfTranslated.message
		}
	}

	if msg == nil {
		return str
	}

	if cfg.Args == nil {
		cfg.Args = make(map[string]string)
	}

	if _, exists := cfg.Args["%i"]; !exists {
		cfg.Args["%i"] = strconv.Itoa(cfg.Count)
	}

	return msg.format(cfg.Args, cfg.Count)
}

func (trans Translator) GetMany(str string, cfg Config) []string {
	translated, err := trans.getTranslation(str, cfg.Locale)
	if err != nil || !translated.isOneOf() {
		return []string{str}
	}

	oneOfIndex, err := trans.getOneOfIndex(translated, cfg)
	if err != nil {
		return []string{str}
	}
	cfg.OneOfMany = oneOfIndex + 1

	oneOfTranslation := translated.oneOf[oneOfIndex]

	var s []string
	for oneOfAll := 1; oneOfAll <= oneOfTranslation.allOfLen(); oneOfAll++ {
		cfg.OneOfAll = oneOfAll
		s = append(s, trans.Get(str, cfg))
	}

	return s
}
