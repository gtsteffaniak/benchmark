package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
)

const program = "05-nbody"
const version = 1
const dt = 0.01
const gConst = 6.67430e-11

const fnvOffset uint64 = 0xcbf29ce484222325
const fnvPrime uint64 = 0x100000001b3

func fnv1a64Float(h uint64, x float64) uint64 {
	bits := math.Float64bits(x)
	h ^= bits
	for shift := 0; shift < 64; shift += 8 {
		b := byte((bits >> shift) & 0xff)
		h ^= uint64(b)
		h *= fnvPrime
	}
	return h
}

func parseConfig(args []string) (string, int, int) {
	mode := "verify"
	for _, a := range args {
		if len(a) > 7 && a[:7] == "--mode=" {
			mode = a[7:]
		}
	}
	if mode != "verify" && mode != "bench" {
		mode = "verify"
	}
	bodies, steps := 5, 100000
	if mode == "bench" {
		steps = 10000000
	}
	if raw := os.Getenv("BENCH_WORKLOAD"); raw != "" {
		var ov map[string]any
		if json.Unmarshal([]byte(raw), &ov) == nil {
			if v, ok := ov["bodies"]; ok {
				switch t := v.(type) {
				case float64:
					bodies = int(t)
				}
			}
			if v, ok := ov["steps"]; ok {
				switch t := v.(type) {
				case float64:
					steps = int(t)
				}
			}
		}
	}
	return mode, bodies, steps
}

func energy(pos, vel [][]float64, mass []float64) float64 {
	n := len(mass)
	e := 0.0
	for i := 0; i < n; i++ {
		e += 0.5 * mass[i] * (vel[i][0]*vel[i][0] + vel[i][1]*vel[i][1] + vel[i][2]*vel[i][2])
	}
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			dx := pos[j][0] - pos[i][0]
			dy := pos[j][1] - pos[i][1]
			dz := pos[j][2] - pos[i][2]
			dist := math.Sqrt(dx*dx + dy*dy + dz*dz + 1e-9)
			e -= gConst * mass[i] * mass[j] / dist
		}
	}
	return e
}

func stepBodies(pos, vel [][]float64, mass []float64) {
	n := len(mass)
	ax := make([]float64, n)
	ay := make([]float64, n)
	az := make([]float64, n)
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			if i == j {
				continue
			}
			dx := pos[j][0] - pos[i][0]
			dy := pos[j][1] - pos[i][1]
			dz := pos[j][2] - pos[i][2]
			dist2 := dx*dx + dy*dy + dz*dz + 1e-9
			dist := math.Sqrt(dist2)
			f := gConst * mass[j] / (dist2 * dist)
			ax[i] += f * dx
			ay[i] += f * dy
			az[i] += f * dz
		}
	}
	for i := 0; i < n; i++ {
		vel[i][0] += ax[i] * dt
		vel[i][1] += ay[i] * dt
		vel[i][2] += az[i] * dt
		pos[i][0] += vel[i][0] * dt
		pos[i][1] += vel[i][1] * dt
		pos[i][2] += vel[i][2] * dt
	}
}

func main() {
	mode, nb, steps := parseConfig(os.Args[1:])
	pos := make([][]float64, nb)
	vel := make([][]float64, nb)
	mass := make([]float64, nb)
	for i := 0; i < nb; i++ {
		mass[i] = 1.0 + float64(i)*0.3
		pos[i] = []float64{float64(i) * 1.5, float64(i) * 0.7, float64(i) * -0.2}
		vel[i] = []float64{0.1 * float64(i), -0.05 * float64(i), 0.02}
	}
	h := fnvOffset
	for s := 0; s < steps; s++ {
		if s%1000 == 0 {
			h = fnv1a64Float(h, energy(pos, vel, mass))
		}
		stepBodies(pos, vel, mass)
	}
	h = fnv1a64Float(h, energy(pos, vel, mass))
	fmt.Printf("RESULT version=%d program=%s mode=%s bodies=%d steps=%d energy_checksum=%016x\n",
		version, program, mode, nb, steps, h)
}