package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"nikkesem/internal/nikke"
)

func main() {
	jsonOut := flag.Bool("json", false, "输出 JSON")
	file := flag.String("file", "", "从 UTF-8 文本文件读取")
	namesOnly := flag.Bool("names", false, "纯角色名/简称模式，要求完整切分")
	searchMode := flag.Bool("search", false, "搜索模式：列出输入中所有可能命中的角色，未识别内容直接跳过")
	verbose := flag.Bool("v", false, "显示警告")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "用法：nikkesem [选项] <文本...>")
		fmt.Fprintln(os.Stderr, "示例：nikkesem 这期用诺诺饼打")
		fmt.Fprintln(os.Stderr, "      echo 诺饼 | nikkesem -json")
		fmt.Fprintln(os.Stderr, "      nikkesem -names 诺诺饼丽塔")
		fmt.Fprintln(os.Stderr, "      nikkesem -search 红莲d")
		flag.PrintDefaults()
	}
	flag.Parse()

	p := nikke.NewParser()
	if *verbose {
		for _, w := range p.Warnings() {
			fmt.Fprintln(os.Stderr, "警告：", w)
		}
	}

	text, err := readInput(*file, flag.Args())
	if err != nil {
		fmt.Fprintln(os.Stderr, "错误：", err)
		os.Exit(1)
	}
	if strings.TrimSpace(text) == "" {
		flag.Usage()
		os.Exit(2)
	}

	var res nikke.Result
	if *searchMode {
		sr := p.Search(text)
		if *jsonOut {
			b, err := json.MarshalIndent(sr, "", "  ")
			if err != nil {
				fmt.Fprintln(os.Stderr, "错误：", err)
				os.Exit(1)
			}
			fmt.Println(string(b))
			return
		}
		printSearchHuman(sr)
		return
	}
	if *namesOnly {
		res, err = p.ParseNames(text)
		if err != nil {
			fmt.Fprintln(os.Stderr, "错误：", err)
			os.Exit(1)
		}
	} else {
		res = p.ParseNatural(text)
	}
	if *jsonOut {
		b, err := json.MarshalIndent(res, "", "  ")
		if err != nil {
			fmt.Fprintln(os.Stderr, "错误：", err)
			os.Exit(1)
		}
		fmt.Println(string(b))
		return
	}
	printHuman(res)
}

func readInput(file string, args []string) (string, error) {
	if file != "" {
		b, err := os.ReadFile(file)
		if err != nil {
			return "", fmt.Errorf("读取 %s 失败：%w", file, err)
		}
		return strings.TrimPrefix(string(b), "\ufeff"), nil
	}
	if len(args) > 0 {
		return strings.Join(args, " "), nil
	}
	st, err := os.Stdin.Stat()
	if err == nil && st.Mode()&os.ModeCharDevice == 0 {
		b, err := io.ReadAll(os.Stdin)
		if err != nil {
			return "", err
		}
		return strings.TrimPrefix(string(b), "\ufeff"), nil
	}
	return "", nil
}

func printHuman(res nikke.Result) {
	fmt.Println("文本：", res.Text)
	if len(res.Mentions) == 0 {
		fmt.Println("未识别到角色")
		return
	}
	for _, m := range res.Mentions {
		name := strings.Join(m.Names, "+")
		rule := ""
		if len(m.Rules) > 0 {
			rule = "〔" + strings.Join(m.Rules, "/") + "〕"
		}
		conf := ""
		if m.Confidence > 0 {
			conf = fmt.Sprintf(" 置信度 %.0f%%（%s）", m.Confidence*100, m.Certainty)
		}
		alt := ""
		if len(m.Alternatives) > 0 {
			alt = "（也可能指：" + strings.Join(m.Alternatives, "、") + "）"
		}
		fmt.Printf("[%d,%d) %s → %s%s%s%s\n", m.Start, m.End, m.Surface, name, rule, conf, alt)
	}
}

func printSearchHuman(res nikke.SearchResult) {
	fmt.Println("文本：", res.Text)
	if len(res.Chars) == 0 {
		fmt.Println("未识别到角色")
		return
	}
	fmt.Printf("角色（%d）：\n", len(res.Chars))
	for i, c := range res.Chars {
		fmt.Printf("%d. %s 置信度 %.0f%% 命中 %d 次：%s\n", i+1, c.Name, c.Confidence*100, c.Count, strings.Join(c.Surfaces, "、"))
	}
}
