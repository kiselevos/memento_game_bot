package i18n

import (
	"reflect"
	"strings"
	"testing"
)

// Во всех языках должны быть заполнены все тексты
func TestMessages_AllFieldsFilled(t *testing.T) {
	for _, l := range Supported {
		v := reflect.ValueOf(*T(l))
		for i := 0; i < v.NumField(); i++ {
			if v.Field(i).String() == "" {
				t.Errorf("lang %q: field %s is empty", l, v.Type().Field(i).Name)
			}
		}
	}
}

// Форматные строки должны совпадать по плейсхолдерам, иначе Sprintf сломает текст
func TestMessages_SamePlaceholders(t *testing.T) {
	base := reflect.ValueOf(*T(RU))
	for _, l := range Supported {
		v := reflect.ValueOf(*T(l))
		for i := 0; i < v.NumField(); i++ {
			name := v.Type().Field(i).Name
			for _, verb := range []string{"%s", "%d"} {
				want := strings.Count(base.Field(i).String(), verb)
				if got := strings.Count(v.Field(i).String(), verb); got != want {
					t.Errorf("lang %q: field %s has %d %s, want %d", l, name, got, verb, want)
				}
			}
		}
	}
}

func TestDetect(t *testing.T) {
	cases := map[string]Lang{
		"ru":    RU,
		"ru-RU": RU,
		"en":    EN,
		"de":    EN,
		"":      EN,
	}
	for code, want := range cases {
		if got := Detect(code); got != want {
			t.Errorf("Detect(%q)=%q, want %q", code, got, want)
		}
	}
}

func TestParse(t *testing.T) {
	if l, ok := Parse("en"); !ok || l != EN {
		t.Fatalf("Parse(en)=%q,%v", l, ok)
	}
	if _, ok := Parse("de"); ok {
		t.Fatalf("Parse(de) should fail")
	}
}
