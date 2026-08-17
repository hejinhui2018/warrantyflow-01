package sla

import (
	"github.com/hejinhui2018/warrantyflow-01/domain"
	"sort"
	"time"
)

func normalized(pauses []domain.Pause, start, end time.Time) []domain.Pause {
	clipped := make([]domain.Pause, 0, len(pauses))
	for _, p := range pauses {
		s, e := p.Start, p.End
		if s.Before(start) {
			s = start
		}
		if e.After(end) {
			e = end
		}
		if e.After(s) {
			clipped = append(clipped, domain.Pause{Reason: p.Reason, Start: s, End: e})
		}
	}
	sort.Slice(clipped, func(i, j int) bool { return clipped[i].Start.Before(clipped[j].Start) })
	return clipped
}

func merge(pauses []domain.Pause) []domain.Pause {
	if len(pauses) == 0 {
		return nil
	}
	out := []domain.Pause{pauses[0]}
	for _, p := range pauses[1:] {
		last := &out[len(out)-1]
		if !p.Start.After(last.End) {
			if p.End.After(last.End) {
				last.End = p.End
			}
			continue
		}
		out = append(out, p)
	}
	return out
}
