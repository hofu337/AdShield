package main

import (
	"adshield/update"
	"context"
	"encoding/json"
	"sync"
	"time"
)

type softwareState struct {
	sync.Mutex
	info                 update.Info
	checking, installing bool
	failure, message     string
	request              func(string) error
}

func (s *softwareState) result(text string) {
	s.Lock()
	defer s.Unlock()
	s.installing = false
	s.failure = text
	s.message = ""
}
func (a *app) checkRelease(ctx context.Context) {
	s := &a.software
	s.Lock()
	if s.checking || s.installing {
		s.Unlock()
		return
	}
	s.checking = true
	s.failure = ""
	s.message = "正在检查 GitHub 正式版"
	s.Unlock()
	info, err := update.Check(ctx, version)
	s.Lock()
	defer s.Unlock()
	s.info = info
	s.checking = false
	s.message = ""
	if err != nil {
		s.failure = err.Error()
	}
}
func (a *app) schedule(ctx context.Context) {
	tick := time.NewTicker(24 * time.Hour)
	defer tick.Stop()
	for {
		a.mu.Lock()
		auto := !a.cfg.DisableUpdateChecks
		a.mu.Unlock()
		if auto {
			a.checkRelease(ctx)
		}
		select {
		case <-tick.C:
		case <-ctx.Done():
			return
		}
	}
}
func (a *app) softwareAction(b []byte) (any, error) {
	var r struct {
		Action, Version string
		Auto            *bool
		Confirm         bool
	}
	if json.Unmarshal(b, &r) != nil {
		return nil, bad
	}
	switch r.Action {
	case "status", "install":
	case "check":
		a.checkRelease(context.Background())
	case "auto":
		if r.Auto == nil {
			return nil, bad
		}
		a.mu.Lock()
		c := a.cfg
		c.DisableUpdateChecks = !*r.Auto
		err := a.save(c)
		a.mu.Unlock()
		if err != nil {
			return nil, err
		}
	default:
		return nil, bad
	}
	a.mu.Lock()
	auto := !a.cfg.DisableUpdateChecks
	a.mu.Unlock()
	s := &a.software
	s.Lock()
	defer s.Unlock()
	if r.Action == "install" {
		if !r.Confirm || r.Version == "" || r.Version != s.info.Latest || !s.info.Available {
			return nil, bad
		}
		if s.installing || s.checking || s.failure != "" || s.request == nil {
			return nil, conflict
		}
		if err := s.request(r.Version); err != nil {
			return nil, err
		}
		s.installing = true
		s.message = "已确认升级，正在校验并备份。服务重启后请刷新控制台。"
	}
	return object{"current": version, "latest": s.info.Latest, "available": s.info.Available, "auto": auto, "busy": s.installing || s.checking, "message": s.message, "error": s.failure}, nil
}
