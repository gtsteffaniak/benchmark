package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const program = "19-complex-json"
const version = 1

const fnvOffset uint64 = 0xcbf29ce484222325
const fnvPrime uint64 = 0x100000001b3

func fnv1a64Bytes(data []byte) uint64 {
	h := fnvOffset
	for _, b := range data {
		h ^= uint64(b)
		h *= fnvPrime
	}
	return h
}

type Record struct {
	ID       string
	Category string
	Active   bool
	Value    int64
	Tags     []string
	Meta     map[string]any
	Score    float64
}

func parseConfig(args []string) string {
	mode := "verify"
	for _, a := range args {
		if len(a) > 7 && a[:7] == "--mode=" {
			mode = a[7:]
		}
	}
	if mode != "verify" && mode != "bench" {
		mode = "verify"
	}
	return mode
}

func fixtureDir(mode string) string {
	if mode == "bench" {
		return filepath.Join("..", "fixtures")
	}
	return filepath.Join("..", "fixtures")
}

func docName(mode string) string {
	if mode == "bench" {
		return "doc-bench.json"
	}
	return "doc-verify.json"
}

func streamName(mode string) string {
	if mode == "bench" {
		return "stream-bench.jsonl"
	}
	return "stream-verify.jsonl"
}

func reverseRunes(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

func scoreMilli(score float64) int64 {
	if score >= 0 {
		return int64(score*10000 + 0.5)
	}
	return int64(score*10000 - 0.5)
}

func parseRecord(m map[string]any) (Record, bool) {
	r := Record{Meta: map[string]any{}}
	id, ok := m["id"].(string)
	if !ok {
		return r, false
	}
	r.ID = id
	cat, ok := m["category"].(string)
	if !ok {
		return r, false
	}
	r.Category = cat
	act, ok := m["active"].(bool)
	if !ok {
		return r, false
	}
	r.Active = act
	switch v := m["value"].(type) {
	case float64:
		r.Value = int64(v)
	case int:
		r.Value = int64(v)
	default:
		return r, false
	}
	if tags, ok := m["tags"].([]any); ok {
		for _, t := range tags {
			if s, ok := t.(string); ok {
				r.Tags = append(r.Tags, s)
			}
		}
		sort.Strings(r.Tags)
	}
	if meta, ok := m["meta"].(map[string]any); ok {
		r.Meta = meta
	}
	switch v := m["score"].(type) {
	case float64:
		r.Score = v
	default:
		return r, false
	}
	return r, true
}

func loadDoc(path string) ([]Record, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var root map[string]any
	if err := json.Unmarshal(raw, &root); err != nil {
		return nil, err
	}
	recsAny, ok := root["records"].([]any)
	if !ok {
		return nil, fmt.Errorf("missing records")
	}
	var out []Record
	for _, item := range recsAny {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		r, ok := parseRecord(m)
		if ok {
			out = append(out, r)
		}
	}
	return out, nil
}

func loadJSONL(path string) ([]Record, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []Record
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			return nil, err
		}
		r, ok := parseRecord(m)
		if ok {
			out = append(out, r)
		}
	}
	return out, sc.Err()
}

type GroupAgg struct {
	Category string
	Count    int
	SumValue int64
	SumMilli int64
	Tags     []string
}

func escapeStr(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, c := range s {
		switch c {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if c < 0x20 {
				b.WriteString(fmt.Sprintf(`\u%04x`, c))
			} else {
				b.WriteRune(c)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

func canonValue(v any) string {
	switch t := v.(type) {
	case nil:
		return "null"
	case bool:
		if t {
			return "true"
		}
		return "false"
	case int:
		return fmt.Sprintf("%d", t)
	case int64:
		return fmt.Sprintf("%d", t)
	case string:
		return escapeStr(t)
	case []any:
		parts := make([]string, len(t))
		for i, x := range t {
			parts[i] = canonValue(x)
		}
		return "[" + strings.Join(parts, ",") + "]"
	case map[string]any:
		keys := make([]string, 0, len(t))
		for k := range t {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := make([]string, 0, len(keys))
		for _, k := range keys {
			parts = append(parts, escapeStr(k)+":"+canonValue(t[k]))
		}
		return "{" + strings.Join(parts, ",") + "}"
	default:
		return "null"
	}
}

func buildOutput(records []Record) (string, int) {
	sort.Slice(records, func(i, j int) bool { return records[i].ID < records[j].ID })
	active := make([]Record, 0, len(records))
	for _, r := range records {
		if r.Active {
			active = append(active, r)
		}
	}
	groups := map[string]*GroupAgg{}
	for _, r := range active {
		g := groups[r.Category]
		if g == nil {
			g = &GroupAgg{Category: r.Category}
			groups[r.Category] = g
		}
		g.Count++
		g.SumValue += r.Value + 1
		g.SumMilli += scoreMilli(r.Score)
		tagSet := map[string]struct{}{}
		for _, t := range g.Tags {
			tagSet[t] = struct{}{}
		}
		for _, t := range r.Tags {
			tagSet[t] = struct{}{}
		}
		g.Tags = g.Tags[:0]
		for t := range tagSet {
			g.Tags = append(g.Tags, t)
		}
		sort.Strings(g.Tags)
	}
	cats := make([]string, 0, len(groups))
	for c := range groups {
		cats = append(cats, c)
	}
	sort.Strings(cats)
	groupArr := make([]any, 0, len(cats))
	for _, c := range cats {
		g := groups[c]
		groupArr = append(groupArr, map[string]any{
			"category":    g.Category,
			"count":       g.Count,
			"sum_milli":   g.SumMilli,
			"sum_value":   g.SumValue,
			"tags":        toAnySlice(g.Tags),
		})
	}
	root := map[string]any{
		"docs":   len(records),
		"groups": groupArr,
		"active": len(active),
	}
	for _, r := range active {
		_ = reverseRunes(r.ID)
	}
	return canonValue(root), len(cats)
}

func toAnySlice(ss []string) []any {
	out := make([]any, len(ss))
	for i, s := range ss {
		out[i] = s
	}
	return out
}

func main() {
	mode := parseConfig(os.Args[1:])
	base := fixtureDir(mode)
	docPath := filepath.Join(base, docName(mode))
	streamPath := filepath.Join(base, streamName(mode))
	recs, err := loadDoc(docPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "doc: %v\n", err)
		os.Exit(1)
	}
	extra, err := loadJSONL(streamPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "jsonl: %v\n", err)
		os.Exit(1)
	}
	recs = append(recs, extra...)
	encoded, groupCount := buildOutput(recs)
	outPath := filepath.Join(os.TempDir(), "complex-json-out.json")
	if err := os.WriteFile(outPath, []byte(encoded), 0o644); err != nil {
		os.Exit(1)
	}
	round, err := os.ReadFile(outPath)
	if err != nil {
		os.Exit(1)
	}
	rt := 0
	if string(round) == encoded {
		rt = 1
	}
	h := fnv1a64Bytes([]byte(encoded))
	fmt.Printf("RESULT version=%d program=%s mode=%s docs=%d groups=%d roundtrip=%d checksum=%016x\n",
		version, program, mode, len(recs), groupCount, rt, h)
}