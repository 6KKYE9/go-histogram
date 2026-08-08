package main

import (
	"math"
	"strings"
	"testing"
)

func TestBuildBasic(t *testing.T) {
	data := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	h, err := Build(data, 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(h.Bins) != 5 {
		t.Fatalf("该有 5 个桶，得到 %d", len(h.Bins))
	}
	if h.Total != 10 {
		t.Errorf("总数该是 10，得到 %d", h.Total)
	}
	// 所有数据都得落进某个桶，一个都不能丢
	sum := 0
	for _, b := range h.Bins {
		sum += b.Count
	}
	if sum != len(data) {
		t.Errorf("桶里总共 %d 个，原数据 %d 个，丢了", sum, len(data))
	}
}

// 最大值算桶号会正好等于 n，不处理会越界 panic
func TestMaxValueGoesInLastBin(t *testing.T) {
	data := []float64{0, 5, 10}
	h, err := Build(data, 2)
	if err != nil {
		t.Fatal(err)
	}
	if h.Bins[len(h.Bins)-1].Count == 0 {
		t.Error("最大值该落在最后一个桶里")
	}
	sum := 0
	for _, b := range h.Bins {
		sum += b.Count
	}
	if sum != 3 {
		t.Errorf("丢数据了，只统计到 %d 个", sum)
	}
}

// 所有值一样时桶宽是 0，除下去会得 Inf 然后 panic
func TestAllSameValue(t *testing.T) {
	data := []float64{7, 7, 7, 7}
	h, err := Build(data, 10)
	if err != nil {
		t.Fatal(err)
	}
	if h.Total != 4 {
		t.Errorf("总数该是 4，得到 %d", h.Total)
	}
	sum := 0
	for _, b := range h.Bins {
		sum += b.Count
	}
	if sum != 4 {
		t.Errorf("都一样的值也不能丢，统计到 %d 个", sum)
	}
}

func TestSingleValue(t *testing.T) {
	h, err := Build([]float64{42}, 5)
	if err != nil {
		t.Fatal(err)
	}
	if h.Min != 42 || h.Max != 42 {
		t.Errorf("最值不对: %v %v", h.Min, h.Max)
	}
}

func TestNegativeValues(t *testing.T) {
	data := []float64{-10, -5, 0, 5, 10}
	h, err := Build(data, 5)
	if err != nil {
		t.Fatal(err)
	}
	if h.Min != -10 || h.Max != 10 {
		t.Errorf("最值不对: %v %v", h.Min, h.Max)
	}
	sum := 0
	for _, b := range h.Bins {
		sum += b.Count
	}
	if sum != 5 {
		t.Errorf("负数也不能丢，统计到 %d 个", sum)
	}
}

func TestBuildBad(t *testing.T) {
	if _, err := Build(nil, 5); err == nil {
		t.Error("空数据该报错")
	}
	if _, err := Build([]float64{1, 2}, 0); err == nil {
		t.Error("桶数 0 该报错")
	}
	if _, err := Build([]float64{1, math.NaN()}, 5); err == nil {
		t.Error("NaN 该报错")
	}
	if _, err := Build([]float64{1, math.Inf(1)}, 5); err == nil {
		t.Error("无穷大该报错")
	}
}

func TestTally(t *testing.T) {
	in := []string{"a", "b", "a", "c", "a", "b"}
	got := Tally(in)
	if len(got) != 3 {
		t.Fatalf("该有 3 种，得到 %d", len(got))
	}
	if got[0].Label != "a" || got[0].Count != 3 {
		t.Errorf("第一名该是 a×3，得到 %+v", got[0])
	}
	// 次数一样时按名字排，输出得稳定
	if got[1].Label != "b" || got[2].Label != "c" {
		t.Errorf("同次数该按名字排: %+v", got)
	}
}

func TestTallyEmpty(t *testing.T) {
	if got := Tally(nil); len(got) != 0 {
		t.Errorf("空输入该得空结果，得到 %v", got)
	}
}

func TestDescribe(t *testing.T) {
	data := []float64{1, 2, 3, 4, 5}
	s, err := Describe(data)
	if err != nil {
		t.Fatal(err)
	}
	if s.N != 5 || s.Min != 1 || s.Max != 5 {
		t.Errorf("基础统计不对: %+v", s)
	}
	if s.Mean != 3 {
		t.Errorf("平均数该是 3，得到 %v", s.Mean)
	}
	if s.Median != 3 {
		t.Errorf("中位数该是 3，得到 %v", s.Median)
	}
	// 1..5 的样本标准差是 sqrt(2.5) ≈ 1.5811
	if math.Abs(s.StdDev-1.5811) > 0.001 {
		t.Errorf("标准差不对: %v", s.StdDev)
	}
}

// Describe 不能把传进来的切片顺序改掉
func TestDescribeDoesNotMutate(t *testing.T) {
	data := []float64{5, 1, 3, 2, 4}
	orig := make([]float64, len(data))
	copy(orig, data)
	Describe(data)
	for i := range data {
		if data[i] != orig[i] {
			t.Fatalf("原切片被排序了: %v", data)
		}
	}
}

// 只有一个点时算不了样本方差，不该出 NaN
func TestStdDevSinglePoint(t *testing.T) {
	s, err := Describe([]float64{42})
	if err != nil {
		t.Fatal(err)
	}
	if math.IsNaN(s.StdDev) {
		t.Error("一个点的标准差不该是 NaN")
	}
	if s.StdDev != 0 {
		t.Errorf("该是 0，得到 %v", s.StdDev)
	}
}

func TestPercentile(t *testing.T) {
	sorted := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	cases := []struct {
		p, want float64
	}{
		{0, 1},
		{50, 5.5},
		{100, 10},
	}
	for _, c := range cases {
		if got := percentile(sorted, c.p); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("P%v 该是 %v，得到 %v", c.p, c.want, got)
		}
	}
}

// 越界的分位数不能 panic 也不能返回垃圾
func TestPercentileEdge(t *testing.T) {
	sorted := []float64{1, 2, 3}
	if got := percentile(sorted, -10); got != 1 {
		t.Errorf("负分位该取最小值，得到 %v", got)
	}
	if got := percentile(sorted, 200); got != 3 {
		t.Errorf("超 100 该取最大值，得到 %v", got)
	}
	if got := percentile(nil, 50); got != 0 {
		t.Errorf("空数据该返回 0，得到 %v", got)
	}
	if got := percentile([]float64{7}, 90); got != 7 {
		t.Errorf("单点该返回自己，得到 %v", got)
	}
}

func TestDescribeEmpty(t *testing.T) {
	if _, err := Describe(nil); err == nil {
		t.Error("空数据该报错")
	}
}

func TestRender(t *testing.T) {
	bins := []Bin{
		{Lo: 0, Hi: 5, Count: 10},
		{Lo: 5, Hi: 10, Count: 5},
	}
	out := Render(bins, 20, "%.1f")
	if !strings.Contains(out, "10") || !strings.Contains(out, "█") {
		t.Errorf("输出看着不对:\n%s", out)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 2 {
		t.Errorf("该有 2 行，得到 %d", len(lines))
	}
}

// 有数据但比例太小算出 0 格，得至少画一格
func TestRenderTinyBarStillVisible(t *testing.T) {
	bins := []Bin{
		{Lo: 0, Hi: 1, Count: 10000},
		{Lo: 1, Hi: 2, Count: 1},
	}
	out := Render(bins, 20, "%.0f")
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if !strings.Contains(lines[1], "█") {
		t.Errorf("有数据的桶该至少画一格:\n%s", out)
	}
}

func TestRenderEmpty(t *testing.T) {
	if out := Render(nil, 20, "%.1f"); !strings.Contains(out, "空") {
		t.Errorf("空数据该有提示，得到 %q", out)
	}
	if out := RenderItems(nil, 20); !strings.Contains(out, "空") {
		t.Errorf("空数据该有提示，得到 %q", out)
	}
}

// 宽度给个非法值不该 panic
func TestRenderBadWidth(t *testing.T) {
	bins := []Bin{{Lo: 0, Hi: 1, Count: 5}}
	if out := Render(bins, 0, "%.1f"); out == "" {
		t.Error("宽度 0 不该输出空")
	}
	if out := Render(bins, -10, "%.1f"); out == "" {
		t.Error("负宽度不该输出空")
	}
}

// 全零计数时别除以 0
func TestRenderAllZero(t *testing.T) {
	bins := []Bin{{Lo: 0, Hi: 1, Count: 0}, {Lo: 1, Hi: 2, Count: 0}}
	out := Render(bins, 20, "%.1f")
	if strings.Contains(out, "NaN") {
		t.Errorf("全零算出 NaN 了:\n%s", out)
	}
}

func TestRenderItemsPercent(t *testing.T) {
	items := []Item{{Label: "200", Count: 75}, {Label: "404", Count: 25}}
	out := RenderItems(items, 20)
	if !strings.Contains(out, "75.0%") {
		t.Errorf("百分比不对:\n%s", out)
	}
}

// 超长标签得截掉，不然图全被挤没了
func TestRenderItemsLongLabel(t *testing.T) {
	long := strings.Repeat("x", 200)
	out := RenderItems([]Item{{Label: long, Count: 1}}, 20)
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if len(line) > 120 {
			t.Errorf("行太长了 (%d)，标签没截: %s", len(line), line[:60])
		}
	}
}
