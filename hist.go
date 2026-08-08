package main

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
)

type Bin struct {
	Lo, Hi float64
	Count  int
}

type Hist struct {
	Bins  []Bin
	Total int
	Min   float64
	Max   float64
}

var ErrNoData = errors.New("没有数据")

// 把一堆数分到 n 个等宽的桶里
func Build(data []float64, n int) (*Hist, error) {
	if len(data) == 0 {
		return nil, ErrNoData
	}
	if n < 1 {
		return nil, errors.New("桶数至少是 1")
	}

	lo, hi := data[0], data[0]
	for _, v := range data {
		if math.IsNaN(v) {
			return nil, errors.New("数据里有 NaN")
		}
		if math.IsInf(v, 0) {
			return nil, errors.New("数据里有无穷大")
		}
		if v < lo {
			lo = v
		}
		if v > hi {
			hi = v
		}
	}

	h := &Hist{Total: len(data), Min: lo, Max: hi}

	// 所有值都一样时 width 会是 0，除下去得 Inf/NaN，单独处理
	if lo == hi {
		h.Bins = []Bin{{Lo: lo, Hi: hi, Count: len(data)}}
		return h, nil
	}

	width := (hi - lo) / float64(n)
	h.Bins = make([]Bin, n)
	for i := range h.Bins {
		h.Bins[i].Lo = lo + width*float64(i)
		h.Bins[i].Hi = lo + width*float64(i+1)
	}
	// 浮点误差可能让最后一个桶的上界差一点点，直接钉死
	h.Bins[n-1].Hi = hi

	for _, v := range data {
		idx := int((v - lo) / width)
		// 最大值算出来正好是 n，得归到最后一个桶
		if idx >= n {
			idx = n - 1
		}
		if idx < 0 {
			idx = 0
		}
		h.Bins[idx].Count++
	}
	return h, nil
}

// 按值出现次数统计，适合离散数据
type Item struct {
	Label string
	Count int
}

func Tally(labels []string) []Item {
	m := map[string]int{}
	for _, s := range labels {
		m[s]++
	}
	out := make([]Item, 0, len(m))
	for k, v := range m {
		out = append(out, Item{Label: k, Count: v})
	}
	// 次数一样时按名字排，保证输出稳定
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Label < out[j].Label
	})
	return out
}

type Stats struct {
	N                     int
	Min, Max, Sum, Mean   float64
	Median, P90, P95, P99 float64
	StdDev                float64
}

func Describe(data []float64) (Stats, error) {
	var s Stats
	if len(data) == 0 {
		return s, ErrNoData
	}

	sorted := make([]float64, len(data))
	copy(sorted, data)
	sort.Float64s(sorted)

	s.N = len(sorted)
	s.Min, s.Max = sorted[0], sorted[len(sorted)-1]
	for _, v := range sorted {
		s.Sum += v
	}
	s.Mean = s.Sum / float64(s.N)

	// 方差用 n-1 除（样本方差），只有一个点时没得算
	if s.N > 1 {
		var sq float64
		for _, v := range sorted {
			d := v - s.Mean
			sq += d * d
		}
		s.StdDev = math.Sqrt(sq / float64(s.N-1))
	}

	s.Median = percentile(sorted, 50)
	s.P90 = percentile(sorted, 90)
	s.P95 = percentile(sorted, 95)
	s.P99 = percentile(sorted, 99)
	return s, nil
}

// 线性插值法算分位数，输入必须已排序
func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	if len(sorted) == 1 {
		return sorted[0]
	}
	if p <= 0 {
		return sorted[0]
	}
	if p >= 100 {
		return sorted[len(sorted)-1]
	}

	pos := p / 100 * float64(len(sorted)-1)
	lo := int(pos)
	hi := lo + 1
	if hi >= len(sorted) {
		return sorted[len(sorted)-1]
	}
	frac := pos - float64(lo)
	return sorted[lo] + (sorted[hi]-sorted[lo])*frac
}

// 画横向条形图。width 是最长那条占多少字符
func Render(bins []Bin, width int, labelFmt string) string {
	if len(bins) == 0 {
		return "(空)\n"
	}
	if width < 1 {
		width = 1
	}

	maxCount := 0
	for _, b := range bins {
		if b.Count > maxCount {
			maxCount = b.Count
		}
	}

	// 标签先全生成一遍，算出最长的好对齐
	labels := make([]string, len(bins))
	labelW := 0
	for i, b := range bins {
		labels[i] = fmt.Sprintf(labelFmt+" ~ "+labelFmt, b.Lo, b.Hi)
		if len(labels[i]) > labelW {
			labelW = len(labels[i])
		}
	}

	var sb strings.Builder
	for i, b := range bins {
		n := 0
		if maxCount > 0 {
			n = b.Count * width / maxCount
			// 有数据但算出 0 格的话至少画一格，不然看着像没数据
			if n == 0 && b.Count > 0 {
				n = 1
			}
		}
		fmt.Fprintf(&sb, "%-*s │%s %d\n", labelW, labels[i], strings.Repeat("█", n), b.Count)
	}
	return sb.String()
}

func RenderItems(items []Item, width int) string {
	if len(items) == 0 {
		return "(空)\n"
	}
	if width < 1 {
		width = 1
	}

	maxCount, labelW, total := 0, 0, 0
	for _, it := range items {
		if it.Count > maxCount {
			maxCount = it.Count
		}
		if len(it.Label) > labelW {
			labelW = len(it.Label)
		}
		total += it.Count
	}
	// 标签太长会把图挤没，截一下
	if labelW > 40 {
		labelW = 40
	}

	var sb strings.Builder
	for _, it := range items {
		label := it.Label
		if len(label) > labelW {
			label = label[:labelW-3] + "..."
		}
		n := it.Count * width / maxCount
		if n == 0 && it.Count > 0 {
			n = 1
		}
		pct := float64(it.Count) / float64(total) * 100
		fmt.Fprintf(&sb, "%-*s │%s %d (%.1f%%)\n", labelW, label, strings.Repeat("█", n), it.Count, pct)
	}
	return sb.String()
}
