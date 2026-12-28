package kernels

import (
	"sort"

	"github.com/gtsteffaniak/benchmark/programs/20-full-finale/internal/fnv"
	"github.com/gtsteffaniak/benchmark/programs/20-full-finale/internal/kernelsrc/k01"
	"github.com/gtsteffaniak/benchmark/programs/20-full-finale/internal/kernelsrc/k02"
	"github.com/gtsteffaniak/benchmark/programs/20-full-finale/internal/kernelsrc/k03"
	"github.com/gtsteffaniak/benchmark/programs/20-full-finale/internal/kernelsrc/k04"
	"github.com/gtsteffaniak/benchmark/programs/20-full-finale/internal/kernelsrc/k05"
	"github.com/gtsteffaniak/benchmark/programs/20-full-finale/internal/kernelsrc/k06"
	"github.com/gtsteffaniak/benchmark/programs/20-full-finale/internal/kernelsrc/k07"
	"github.com/gtsteffaniak/benchmark/programs/20-full-finale/internal/kernelsrc/k08"
	"github.com/gtsteffaniak/benchmark/programs/20-full-finale/internal/kernelsrc/k09"
	"github.com/gtsteffaniak/benchmark/programs/20-full-finale/internal/kernelsrc/k10"
	"github.com/gtsteffaniak/benchmark/programs/20-full-finale/internal/kernelsrc/k11"
	"github.com/gtsteffaniak/benchmark/programs/20-full-finale/internal/kernelsrc/k12"
	"github.com/gtsteffaniak/benchmark/programs/20-full-finale/internal/kernelsrc/k13"
	"github.com/gtsteffaniak/benchmark/programs/20-full-finale/internal/kernelsrc/k14"
	"github.com/gtsteffaniak/benchmark/programs/20-full-finale/internal/kernelsrc/k15"
	"github.com/gtsteffaniak/benchmark/programs/20-full-finale/internal/kernelsrc/k16"
	"github.com/gtsteffaniak/benchmark/programs/20-full-finale/internal/kernelsrc/k17"
	"github.com/gtsteffaniak/benchmark/programs/20-full-finale/internal/kernelsrc/k18"
	"github.com/gtsteffaniak/benchmark/programs/20-full-finale/internal/kernelsrc/k19"
	"github.com/gtsteffaniak/benchmark/programs/20-full-finale/internal/workerpool"
)

type Spec struct {
	ID  int
	Run func() uint64
}

func Catalog() []Spec {
	return []Spec{
		{1, k01.Checksum},
		{2, k02.Checksum},
		{3, k03.Checksum},
		{4, k04.Checksum},
		{5, k05.Checksum},
		{6, k06.Checksum},
		{7, k07.Checksum},
		{8, k08.Checksum},
		{9, k09.Checksum},
		{10, k10.Checksum},
		{11, k11.Checksum},
		{12, k12.Checksum},
		{13, k13.Checksum},
		{14, k14.Checksum},
		{15, k15.Checksum},
		{16, k16.Checksum},
		{17, k17.Checksum},
		{18, k18.Checksum},
		{19, k19.Checksum},
	}
}

func Fold(results []workerpool.Result) uint64 {
	sort.Slice(results, func(i, j int) bool { return results[i].ID < results[j].ID })
	h := fnv.Offset
	for _, r := range results {
		h = fnv.U64(h, uint64(r.ID))
		h = fnv.U64(h, r.Hash)
	}
	return h
}