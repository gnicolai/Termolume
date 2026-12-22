// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	_ "embed"
	"strings"
	"time"
)

//go:embed ranges.tsv
var regionTable string
var regions = func() map[string]int {
	m := make(map[string]int)
	for _, line := range strings.Split(regionTable, "\n") {
		if k, s, ok := strings.Cut(line, "\t"); ok && len(s) == 1 {
			m[k] = int(s[0] - '0')
		}
	}
	return m
}()

func allowed(name string, region int) bool { return region == 0 || regions[name]&region != 0 }

// Keep at most three recent top predictions. Scores are never renormalized by region.
func (c *classifier) consider(g guess) {
	if c.history == nil {
		c.history = make(map[int][]guess)
	}
	h := append(c.history[g.id], g)
	for len(h) > 3 || g.when.Sub(h[0].when) > 5*time.Second {
		h = h[1:]
	}
	c.history[g.id] = h
	result := guess{id: g.id, when: g.when}
	for _, candidate := range h {
		if candidate.label(true) == "" || !allowed(candidate.Name, prefs.Region) {
			continue
		}
		n, total := 0, 0.
		for _, q := range h {
			if q.Name == candidate.Name && q.Score >= .35 {
				n++
				total += q.Score
			}
		}
		if n >= 2 {
			result.Name = candidate.Name
			result.Score = total / float64(n)
			break
		}
	}
	c.cache[g.id] = result
}
