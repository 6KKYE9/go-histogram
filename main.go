package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	bins := flag.Int("bins", 10, "分几个桶")
	width := flag.Int("w", 50, "最长那条占多少字符")
	tally := flag.Bool("tally", false, "按文本出现次数统计，而不是当数值分桶")
	top := flag.Int("top", 0, "只显示前几项，0 表示全部（配合 -tally）")
	stats := flag.Bool("s", true, "同时打印统计信息")
	field := flag.Int("f", 0, "取每行第几列（从 1 开始），0 表示整行")

	flag.Usage = func() {
		fmt.Fprint(os.Stderr, `go-histogram - 命令行直方图

从标准输入按行读数字，画分布图:
  type nums.txt | go-histogram -bins 20

统计文本出现次数（比如日志里的状态码）:
  type log.txt | go-histogram -tally -f 9 -top 10

参数:
`)
		flag.PrintDefaults()
	}
	flag.Parse()

	lines, err := readLines()
	if err != nil {
		fmt.Fprintln(os.Stderr, "读输入出错:", err)
		os.Exit(1)
	}
	if len(lines) == 0 {
		fmt.Fprintln(os.Stderr, "没读到数据")
		os.Exit(1)
	}

	vals := make([]string, 0, len(lines))
	for _, l := range lines {
		if *field > 0 {
			f := strings.Fields(l)
			if *field > len(f) {
				continue
			}
			vals = append(vals, f[*field-1])
		} else {
			vals = append(vals, l)
		}
	}

	if *tally {
		items := Tally(vals)
		if *top > 0 && *top < len(items) {
			items = items[:*top]
		}
		fmt.Print(RenderItems(items, *width))
		return
	}

	nums, bad := toFloats(vals)
	if len(nums) == 0 {
		fmt.Fprintln(os.Stderr, "一个数字都没解析出来，是不是该加 -tally？")
		os.Exit(1)
	}
	if bad > 0 {
		fmt.Fprintf(os.Stderr, "跳过了 %d 行解析不了的\n", bad)
	}

	h, err := Build(nums, *bins)
	if err != nil {
		fmt.Fprintln(os.Stderr, "出错:", err)
		os.Exit(1)
	}
	fmt.Print(Render(h.Bins, *width, "%.2f"))

	if *stats {
		s, err := Describe(nums)
		if err != nil {
			return
		}
		fmt.Printf("\n条数 %d  最小 %.2f  最大 %.2f  平均 %.2f  标准差 %.2f\n",
			s.N, s.Min, s.Max, s.Mean, s.StdDev)
		fmt.Printf("中位数 %.2f  P90 %.2f  P95 %.2f  P99 %.2f\n",
			s.Median, s.P90, s.P95, s.P99)
	}
}

func readLines() ([]string, error) {
	var out []string
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line != "" {
			out = append(out, line)
		}
	}
	return out, sc.Err()
}

func toFloats(ss []string) ([]float64, int) {
	out := make([]float64, 0, len(ss))
	bad := 0
	for _, s := range ss {
		// 数字里可能带千分位逗号
		f, err := strconv.ParseFloat(strings.ReplaceAll(s, ",", ""), 64)
		if err != nil {
			bad++
			continue
		}
		out = append(out, f)
	}
	return out, bad
}
