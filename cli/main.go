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
	lifecycleFile  = "../lifecycle.csv"
	attendanceFile = "../attendance.csv"
	screentimeFile = "../screentime.json"
)

type CLI struct {
	TodayOnly bool `help:"今日のデータのみ入力する" default:"false" name:"today" short:"t"`
}

func (c *CLI) Run() error {
	s := State{
		fname: lifecycleFile,
	}
	err := s.readRows()
	if err != nil {
		return err
	}

	last, err := getLastDate(s.rows)
	if err != nil {
		return err
	}
	fmt.Println(last)

	today := time.Now().Local()

	if c.TodayOnly {
		err := s.runOnce(today)
		if errors.Is(err, huh.ErrUserAborted) {
			return s.handleAbort()
		} else if err != nil {
			return err
		}
	}

	return nil
}

type State struct {
	fname string
	rows  [][]string
}

func (s *State) runOnce(date time.Time) error {
	wokeupAt, err := runForm(WokeupAt, date)
	if err != nil {
		return err
	}

	bedtime, err := runForm(BedTime, date)
	if err != nil {
		return err
	}

	s.addData(date, wokeupAt, bedtime)

	return nil
}

// Adds new data to [State.rows].
func (s *State) addData(t time.Time, wokeupAt TimeOnly, bedTime TimeOnly) {
	s.rows = append(s.rows, []string{t.Format(csvTimeFormat), wokeupAt.Format(), bedTime.Format()})
}

func (s *State) flash() error {
	f, err := os.Create(s.fname)
	if err != nil {
		return err
	}
	defer f.Close()

	w := csv.NewWriter(f)
	err = w.WriteAll(s.rows)
	if err != nil {
		return err
	}

	return nil
}

// Reads rows from the file specified by [State.fname].
func (s *State) readRows() error {
	f, err := os.Open(s.fname)
	if err != nil {
		return err
	}
	defer f.Close()

	rd := csv.NewReader(f)
	rows, err := rd.ReadAll()
	if err != nil {
		return err
	}
	s.rows = rows

	return nil
}

func (s *State) handleAbort() error {
	shouldSave, err := askSaveChanges()
	if err != nil {
		return err
	}

	if shouldSave {
		return s.flash()
	}
	return nil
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
