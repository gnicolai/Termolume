package main

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestSpeciesCrop(t *testing.T) {
	f := &frame{2, 2, 8, []byte{1, 2, 3, 4, 5, 6, 0, 0, 7, 8, 9, 10, 11, 12, 0, 0}, time.Now()}
	b := detection{0, .8, .5, 0, 1, 1}
	raw := packCrop(cropJob{1, f, b, false})
	if !bytes.Equal(raw[8:], []byte{4, 5, 6, 10, 11, 12}) || raw[0] != 1 || raw[4] != 2 {
		t.Fatal(raw)
	}
	if packCrop(cropJob{1, f, b, true})[8] != 251 {
		t.Fatal("inverse")
	}
}
func TestSpeciesIDs(t *testing.T) {
	defer func() { marks.Store(nil); liveNet = nil }()
	now := time.Now()
	original := &overlay{now, []track{{detection: detection{C: 0, S: .90}, id: 8, text: "Animal #8 90%"}, {detection: detection{C: 1}, id: 7, text: "Person"}}}
	marks.Store(original)
	c := &classifier{cache: map[int]guess{}, results: make(chan guess, 1)}
	liveNet = c
	c.ready.Store(true)
	for idx, id := range []int{9, 7, 8, 8} {
		c.results <- guess{"red deer", .8, id, now}
		updateSpecies(nil, false, false)
		if (idx == 3) != strings.Contains(marks.Load().tracks[0].text, "Cervo nobile? 80%") || marks.Load().tracks[1].text != "Person" {
			t.Fatal(marks.Load())
		}
	}
	if strings.Contains(original.tracks[0].text, "?") {
		t.Fatal("modified original")
	}
	c.cache[8] = guess{"red deer", .8, 8, now.Add(-6 * time.Second)}
	updateSpecies(nil, false, true)
	if marks.Load().tracks[0].text != "Animal #8 90%" {
		t.Fatal("stale")
	}
	if (guess{Name: "red deer", Score: .25}).label(true) != "" {
		t.Fatal("low")
	}
}
func TestSpeciesMissing(t *testing.T) {
	folder = t.TempDir()
	if installed(folder) {
		t.Fatal("missing model")
	}
	startSpeciesLive("missing-python-for-test", folder)
	workers.Wait()
	defer stopSpecies()
	if !liveNet.failed.Load() {
		t.Fatal("silent failure")
	}
}
func TestConsensusRegions(t *testing.T) {
	old := prefs.Region
	defer func() { prefs.Region = old }()
	if allowed("american badger", 1) || !allowed("american badger", 2) || !allowed("eurasian badger", 1) || allowed("european roe deer", 2) || !allowed("giraffe", 0) {
		t.Fatal("range")
	}
	prefs.Region = 1
	c := classifier{cache: map[int]guess{}}
	now := time.Now()
	for i, name := range []string{"american badger", "american badger", "red deer", "red deer", "american badger", "american badger"} {
		c.consider(guess{name, .8, 1, now.Add(time.Duration(i) * time.Second)})
		if (c.cache[1].Name == "red deer") != (i == 3 || i == 4) || c.cache[1].Name == "american badger" {
			t.Fatal(i, c.cache)
		}
	}
	c.consider(guess{"red deer", .99, 1, now.Add(time.Minute)})
	if c.cache[1].Name != "" {
		t.Fatal("expired votes")
	}
}
