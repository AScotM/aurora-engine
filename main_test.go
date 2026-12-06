package main

import (
	"math"
	"reflect"
	"testing"
)

func testConfig() Config {
	return Config{Width: 100, Height: 48, FPS: 15, Fireflies: 100, Seed: 42, Wind: .7, Trails: .83, Bloom: 1.2, Speed: 1, Scene: "grove", Palette: "forest"}
}
func TestDeterministic(t *testing.T) {
	a, b := New(testConfig()), New(testConfig())
	for i := 0; i < 60; i++ {
		a.step(1. / 30)
		b.step(1. / 30)
	}
	if !reflect.DeepEqual(a.P, b.P) || !reflect.DeepEqual(a.After, b.After) {
		t.Fatal("not deterministic")
	}
	for _, p := range a.P {
		if p.X < 0 || p.X >= 100 || p.Y < 0 || p.Y >= 48 || math.IsNaN(p.X) {
			t.Fatal("invalid position")
		}
	}
}
func TestValidation(t *testing.T) {
	c := testConfig()
	c.Trails = math.NaN()
	if validateConfig(c) == nil {
		t.Fatal("accepted NaN")
	}
}
func TestWrap(t *testing.T) {
	if wrapCoordinate(-205, 100) != 95 || wrapCoordinate(305, 100) != 5 {
		t.Fatal("wrap failed")
	}
}
func TestRender(t *testing.T) {
	e := New(testConfig())
	e.step(1. / 30)
	if len(e.render()) == 0 {
		t.Fatal("empty frame")
	}
}
