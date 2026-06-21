package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/alecthomas/kong"
	"github.com/charmbracelet/huh"
)

const (
	LifecycleFile  = "../lifecycle.csv"
	AttendanceFile = "../attendance.csv"
	ScreentimeFile = "../screentime.json"
)

type Feature int

const (
	FeatureLifeCycle Feature = iota
	FeatureAttendance
	FeatureScreenTime
)

func AllFeatures() []Feature {
	return []Feature{
		FeatureLifeCycle,
		FeatureAttendance,
		FeatureScreenTime,
	}
}

type CLI struct {
	TodayOnly  bool `help:"今日のデータのみ入力する" default:"false" name:"today" short:"t"`
	LifeCycle  bool `help:"起床・就寝時刻の入力を有効にする" short:"l"`
	Attendance bool `help:"出席の入力を有効にする" short:"a"`
	ScreenTime bool `help:"スクリーンタイムの入力を有効にする" short:"s"`
}

func (c *CLI) Run() error {
	s := State{
		lifecycle: LifeCycleState{
			fname: LifecycleFile,
		},
	}
	err := s.lifecycle.readRows()
	if err != nil {
		return err
	}

	last, err := getLastDate(s.lifecycle.rows)
	if err != nil {
		return err
	}
	fmt.Println(last)

	today := time.Now().Local()

	if c.TodayOnly {
		err := s.lifecycle.runOnce(today)
		if errors.Is(err, huh.ErrUserAborted) {
			return s.lifecycle.handleAbort()
		} else if err != nil {
			return err
		}
		if err := s.lifecycle.flash(); err != nil {
			return err
		}
	}

	return nil
}

func (c *CLI) selectFeatures() []Feature {
	if !c.LifeCycle && !c.Attendance && !c.ScreenTime {
		return AllFeatures()
	}
	var fs []Feature
	if c.LifeCycle {
		fs = append(fs, FeatureLifeCycle)
	}
	if c.Attendance {
		fs = append(fs, FeatureAttendance)
	}
	if c.ScreenTime {
		fs = append(fs, FeatureScreenTime)
	}
	return fs
}

type State struct {
	features   []Feature
	lifecycle  LifeCycleState
	attendance AttendanceState
	screentime ScreenTimeState
}

func (s *State) runOnce(date time.Time) error {
	for _, f := range s.features {
		switch f {
		case FeatureLifeCycle:
			err := s.lifecycle.runOnce(date)
			if err != nil {
				return err
			}
		case FeatureAttendance:
			//s.attendance.runOnce(date)
		case FeatureScreenTime:
			//todo
		default:
			panic(fmt.Sprintf("unknown feature: %v", f))
		}
	}
	return nil
}

type LifeCycleState struct {
	fname string
	rows  [][]string
}

func (ls *LifeCycleState) runOnce(date time.Time) error {
	wokeupAt, err := runLifecycleForm(WokeupAt, date)
	if err != nil {
		return err
	}

	bedtime, err := runLifecycleForm(BedTime, date)
	if err != nil {
		return err
	}

	ls.addData(date, wokeupAt, bedtime)

	return nil
}

// Adds new data to [LifeCycleState.rows].
func (ls *LifeCycleState) addData(t time.Time, wokeupAt TimeOnly, bedTime TimeOnly) {
	ls.rows = append(ls.rows, []string{t.Format(csvTimeFormat), wokeupAt.Format(), bedTime.Format()})
}

// Writes all contents to the file.
func (ls *LifeCycleState) flash() error {
	f, err := os.Create(ls.fname)
	if err != nil {
		return err
	}
	defer f.Close()

	w := csv.NewWriter(f)
	fmt.Println(ls.rows)
	err = w.WriteAll(ls.rows)
	if err != nil {
		return err
	}

	return nil
}

// Reads rows from the file specified by [State.fname].
func (ls *LifeCycleState) readRows() error {
	f, err := os.Open(ls.fname)
	if err != nil {
		return err
	}
	defer f.Close()

	rd := csv.NewReader(f)
	rows, err := rd.ReadAll()
	if err != nil {
		return err
	}
	ls.rows = rows

	return nil
}

func (ls *LifeCycleState) handleAbort() error {
	shouldSave, err := askSaveChanges()
	if err != nil {
		return err
	}

	if shouldSave {
		return ls.flash()
	}
	return nil
}

type AttendanceState struct {
	fname   string
	classes [][]string
	rows    [][]string
}

type ScreenTimeState struct {
	fname string
}

type ScreenTime struct {
	Data []struct {
		Date    string              `json:"date"`
		Amount  TimeOnly            `json:"amount"`
		Details map[string]TimeOnly `json:"details"`
	} `json:"data"`
}

func getLastDate(rows [][]string) (date *time.Time, err error) {
	v := rows[len(rows)-1][0]
	y, err := strconv.Atoi(v[0:2])
	if err != nil {
		return nil, err
	}
	// HACK: 2100年以降使えない
	y = 2000 + y

	m, err := strconv.Atoi(v[2:4])
	if err != nil {
		return nil, err
	}

	d, err := strconv.Atoi(v[4:6])
	if err != nil {
		return nil, err
	}

	ret := time.Date(
		y,
		time.Month(m),
		d, 0, 0, 0, 0, time.Local,
	)

	return &ret, nil
}

func main() {
	var cli CLI
	ctx := kong.Parse(&cli)

	err := ctx.Run()
	if errors.Is(err, huh.ErrUserAborted) {
		fmt.Println("Boom!")
		return
	}

	ctx.FatalIfErrorf(err)
}
