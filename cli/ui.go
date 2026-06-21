package main

import (
	"errors"
	"strconv"
	"time"

	"github.com/charmbracelet/huh"
)

type FormKind int

const (
	WokeupAt FormKind = iota
	BedTime
)

func runLifecycleForm(kind FormKind, date time.Time) (TimeOnly, error) {
	var hour string
	var minutes string
	titleBase := getTitleBaseFromKind(kind)

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().Title(titleBase+"(時間部分)").Value(&hour).Validate(func(input string) error {
				i, err := strconv.Atoi(input)
				if err != nil {
					return errors.New("パースに失敗しました; 数値を入力してください")
				}
				if i < 0 || 23 < i {
					return errors.New("時間は0から23までで入力してください")
				}
				return nil
			}),
			huh.NewInput().Title(titleBase+"(分部分)").Value(&minutes).Validate(func(input string) error {
				i, err := strconv.Atoi(input)
				if err != nil {
					return errors.New("パースに失敗しました; 数値を入力してください")
				}
				if i < 0 || 59 < i {
					return errors.New("分は0から59までで入力してください")
				}
				return nil
			}),
		).Title(date.Format(prettyTimeFormat)),
	)
	err := form.Run()
	if err != nil {
		return TimeOnly{}, err
	}
	hourInt, _ := strconv.ParseUint(hour, 10, 8)
	minutesInt, _ := strconv.ParseUint(minutes, 10, 8)

	ret, err := NewTimeOnly(uint8(hourInt), uint8(minutesInt))
	if err != nil {
		return TimeOnly{}, err
	}

	return ret, nil
}

func runAttendanceForm() error {
	return nil
}

// Asks if user wants to save changes before exit.
func askSaveChanges() (bool, error) {
	var shouldSave bool
	err := huh.NewConfirm().Title("中断する前に変更をファイルに保存しますか？").Value(&shouldSave).Run()
	if err != nil {
		return false, err
	}
	return shouldSave, nil
}

func getTitleBaseFromKind(kind FormKind) string {
	var ret string
	switch kind {
	case WokeupAt:
		ret = "起床時刻"
	case BedTime:
		ret = "就寝時刻"
	default:
		panic("unknown FormKind")
	}
	return ret
}
