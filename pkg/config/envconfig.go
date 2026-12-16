// Package config — общая инфраструктурная конфигурация монорепо (Common)
// и минимальный парсер окружения по struct-тегам.
//
// Соглашения по окружению на весь монорепо:
//   - пустое значение переменной означает «не задана» — так работают и
//     .env-файлы, и пустые подстановки ${VAR:-} в docker-compose;
//   - дефолты живут только в коде (тег envDefault), compose и .env их
//     не дублируют;
//   - обязательные переменные помечены ,required; в compose их же
//     дополнительно проверяет ${VAR:?} — падаем как можно раньше.
package config

import (
	"bufio"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"
)

// Parse заполняет структуру из окружения.
//
// Теги полей:
//
//	env:"NAME"           — имя переменной окружения;
//	env:"NAME,required"  — переменная обязательна;
//	envDefault:"value"   — значение по умолчанию, если переменная пуста.
//
// Вложенные и встроенные структуры разбираются рекурсивно.
func Parse(v any) error {
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Pointer || rv.IsNil() || rv.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("config: Parse expects a pointer to struct")
	}
	return parseStruct(rv.Elem())
}

func parseStruct(rv reflect.Value) error {
	t := rv.Type()
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		// Вложенные (в т.ч. встроенные) структуры — рекурсивно, даже если
		// тип поля неэкспортируем: имена переменных ищем по тегам их полей.
		if f.Type.Kind() == reflect.Struct {
			if err := parseStruct(rv.Field(i)); err != nil {
				return err
			}
			continue
		}
		if !f.IsExported() {
			continue
		}
		tag, ok := f.Tag.Lookup("env")
		if !ok || tag == "-" {
			continue
		}
		name, opts, _ := strings.Cut(tag, ",")
		val := os.Getenv(name) // пустая строка = не задана
		if val == "" {
			val = f.Tag.Get("envDefault")
		}
		if val == "" && strings.Contains(opts, "required") {
			return fmt.Errorf("%s is required", name)
		}
		if err := setField(rv.Field(i), name, val); err != nil {
			return err
		}
	}
	return nil
}

func setField(fv reflect.Value, name, val string) error {
	switch fv.Kind() {
	case reflect.String:
		fv.SetString(val)
	case reflect.Bool:
		b, err := strconv.ParseBool(val)
		if err != nil {
			return fmt.Errorf("%s: expected bool, got %q", name, val)
		}
		fv.SetBool(b)
	case reflect.Int:
		n, err := strconv.Atoi(val)
		if err != nil {
			return fmt.Errorf("%s: expected integer, got %q", name, val)
		}
		fv.SetInt(int64(n))
	default:
		return fmt.Errorf("%s: unsupported field kind %s", name, fv.Kind())
	}
	return nil
}

// LoadDotEnv читает простой KEY=VALUE файл и заселяет окружение, не
// перезаписывая уже установленные переменные. Файл необязателен:
// в Docker окружение собирает compose, файл нужен только для локального
// запуска без него.
func LoadDotEnv(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return nil // .env необязателен
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if key != "" && os.Getenv(key) == "" {
			os.Setenv(key, value)
		}
	}
	return sc.Err()
}
