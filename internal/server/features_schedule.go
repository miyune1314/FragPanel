package server

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/zakonet/FragPanel/internal/process"
	"github.com/zakonet/FragPanel/internal/store"
)

type scheduleInput struct {
	InstanceID string `json:"instanceId"`
	Name       string `json:"name"`
	Cron       string `json:"cron"`
	Action     string `json:"action"`
	Command    string `json:"command"`
	Enabled    bool   `json:"enabled"`
}

func validateScheduleFields(name, cronExpr, action, command string) error {
	if strings.TrimSpace(name) == "" {
		return errors.New("name is required")
	}
	switch action {
	case "restart", "start", "stop", "update", "rcon":
	default:
		return errors.New("action must be one of restart, start, stop, update, rcon")
	}
	if action == "rcon" {
		if strings.TrimSpace(command) == "" {
			return errors.New("command is required for rcon action")
		}
		if strings.ContainsAny(command, "\n\r;") {
			return errors.New("command must not contain newlines or semicolons")
		}
	}
	if _, err := parseCron(cronExpr); err != nil {
		return err
	}
	return nil
}

func (s *Server) validateScheduleInput(input scheduleInput) error {
	if err := validateScheduleFields(input.Name, input.Cron, input.Action, input.Command); err != nil {
		return err
	}
	if _, err := s.manager.Get(input.InstanceID); err != nil {
		if errors.Is(err, process.ErrNotFound) {
			return errors.New("instance not found")
		}
		return err
	}
	return nil
}

// scheduleResponse fills in nextRunAt for API output.
func scheduleResponse(schedule store.Schedule, now time.Time) store.Schedule {
	schedule.NextRunAt = nil
	if schedule.Enabled {
		if spec, err := parseCron(schedule.Cron); err == nil {
			if next := spec.next(now); !next.IsZero() {
				schedule.NextRunAt = &next
			}
		}
	}
	return schedule
}

func (s *Server) listSchedules(w http.ResponseWriter, r *http.Request) {
	s.featuresMu.Lock()
	schedules, err := s.store.LoadSchedules()
	s.featuresMu.Unlock()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	now := time.Now()
	out := make([]store.Schedule, 0, len(schedules))
	for _, schedule := range schedules {
		out = append(out, scheduleResponse(schedule, now))
	}
	writeJSON(w, http.StatusOK, map[string]any{"schedules": out})
}

func newScheduleID() (string, error) {
	var buf [6]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf[:]), nil
}

func (s *Server) createSchedule(w http.ResponseWriter, r *http.Request) {
	var input scheduleInput
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if err := s.validateScheduleInput(input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	id, err := newScheduleID()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	schedule := store.Schedule{
		ID: id, InstanceID: input.InstanceID, Name: strings.TrimSpace(input.Name),
		Cron: strings.TrimSpace(input.Cron), Action: input.Action,
		Command: input.Command, Enabled: input.Enabled,
	}
	s.featuresMu.Lock()
	schedules, err := s.store.LoadSchedules()
	if err == nil {
		schedules = append(schedules, schedule)
		err = s.store.SaveSchedules(schedules)
	}
	s.featuresMu.Unlock()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, scheduleResponse(schedule, time.Now()))
}

func (s *Server) updateSchedule(w http.ResponseWriter, r *http.Request) {
	var input scheduleInput
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if err := s.validateScheduleInput(input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	id := r.PathValue("id")
	s.featuresMu.Lock()
	schedules, err := s.store.LoadSchedules()
	var updated *store.Schedule
	if err == nil {
		for i := range schedules {
			if schedules[i].ID == id {
				schedules[i].InstanceID = input.InstanceID
				schedules[i].Name = strings.TrimSpace(input.Name)
				schedules[i].Cron = strings.TrimSpace(input.Cron)
				schedules[i].Action = input.Action
				schedules[i].Command = input.Command
				schedules[i].Enabled = input.Enabled
				updated = &schedules[i]
				break
			}
		}
		if updated != nil {
			err = s.store.SaveSchedules(schedules)
		}
	}
	s.featuresMu.Unlock()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if updated == nil {
		writeError(w, http.StatusNotFound, "schedule not found")
		return
	}
	writeJSON(w, http.StatusOK, scheduleResponse(*updated, time.Now()))
}

func (s *Server) deleteSchedule(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	s.featuresMu.Lock()
	schedules, err := s.store.LoadSchedules()
	found := false
	if err == nil {
		kept := schedules[:0]
		for _, schedule := range schedules {
			if schedule.ID == id {
				found = true
				continue
			}
			kept = append(kept, schedule)
		}
		if found {
			err = s.store.SaveSchedules(kept)
		}
	}
	s.featuresMu.Unlock()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if !found {
		writeError(w, http.StatusNotFound, "schedule not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) executeSchedule(schedule store.Schedule) error {
	switch schedule.Action {
	case "restart":
		s.markInstanceStopExpected(schedule.InstanceID)
		_, err := s.manager.Restart(schedule.InstanceID)
		if err == nil {
			s.startCrashWatcher(schedule.InstanceID)
			s.notifyEvent("restart", schedule.InstanceID, "instance restarted by schedule")
		}
		return err
	case "start":
		_, err := s.manager.Start(schedule.InstanceID)
		if err == nil {
			s.startCrashWatcher(schedule.InstanceID)
			s.notifyEvent("start", schedule.InstanceID, "instance started by schedule")
		}
		return err
	case "stop":
		s.markInstanceStopExpected(schedule.InstanceID)
		_, err := s.manager.Stop(schedule.InstanceID)
		if err == nil {
			s.notifyEvent("stop", schedule.InstanceID, "instance stopped by schedule")
		}
		return err
	case "update":
		_, err := s.manager.UpdateFiles(schedule.InstanceID)
		return err
	case "rcon":
		_, _, err := s.manager.RCON(schedule.InstanceID, schedule.Command)
		return err
	default:
		return fmt.Errorf("unknown action %q", schedule.Action)
	}
}

// runDueSchedules fires every enabled schedule matching now's minute that
// has not already fired in that minute, then records lastRunAt/lastResult.
func (s *Server) runDueSchedules(now time.Time) {
	minuteKey := now.Format("2006-01-02 15:04")
	s.featuresMu.Lock()
	if s.schedFired == nil {
		s.schedFired = make(map[string]string)
	}
	schedules, err := s.store.LoadSchedules()
	if err != nil {
		s.featuresMu.Unlock()
		return
	}
	var due []store.Schedule
	for i := range schedules {
		schedule := &schedules[i]
		if !schedule.Enabled {
			continue
		}
		spec, err := parseCron(schedule.Cron)
		if err != nil || !spec.matches(now) {
			continue
		}
		if s.schedFired[schedule.ID] == minuteKey {
			continue
		}
		if schedule.LastRunAt != nil && schedule.LastRunAt.Format("2006-01-02 15:04") == minuteKey {
			continue
		}
		s.schedFired[schedule.ID] = minuteKey
		runAt := now
		schedule.LastRunAt = &runAt
		due = append(due, *schedule)
	}
	if len(due) > 0 {
		_ = s.store.SaveSchedules(schedules)
	}
	s.featuresMu.Unlock()

	for _, schedule := range due {
		result := "ok"
		if err := s.executeSchedule(schedule); err != nil {
			result = err.Error()
		}
		s.featuresMu.Lock()
		current, err := s.store.LoadSchedules()
		if err == nil {
			for i := range current {
				if current[i].ID == schedule.ID {
					current[i].LastResult = result
					current[i].LastRunAt = schedule.LastRunAt
					break
				}
			}
			_ = s.store.SaveSchedules(current)
		}
		s.featuresMu.Unlock()
	}
}

func (s *Server) startScheduler() {
	go func() {
		ticker := time.NewTicker(20 * time.Second)
		defer ticker.Stop()
		for now := range ticker.C {
			go s.runDueSchedules(now)
		}
	}()
}
