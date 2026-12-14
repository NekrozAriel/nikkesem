package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"

	"nikkesem/internal/nikke"
)

const (
	modeNatural = 1
	modeNames   = 2
	modeSearch  = 3
)

func main() {
	p := nikke.NewParser()
	in := bufio.NewReader(os.Stdin)

	mode := chooseMode(in)
	if mode == 0 {
		return
	}

	for {
		fmt.Printf("\n[%s] 输入文本回车解析（:m 切换模式，:q 退出）\n> ", modeLabel(mode))
		line, ok := readLine(in)
		if !ok {
			fmt.Println("\n再见")
			return
		}
		text := strings.TrimSpace(line)
		switch text {
		case "":
			continue
		case ":q", ":quit", ":exit":
			fmt.Println("再见")
			return
		case ":m":
			mode = chooseMode(in)
			if mode == 0 {
				return
			}
			continue
		}
		if !utf8.ValidString(text) {
			fmt.Println("输入不是有效 UTF-8（Windows 命令行常见）：请先执行 chcp 65001，或改用 Windows Terminal 后重试。")
			continue
		}
		fmt.Println()
		if mode == modeSearch {
			printSearchHuman(p.Search(text))
			continue
		}
		if mode == modeNames {
			res, err := p.ParseNames(text)
			if err != nil {
				fmt.Println("错误：", err)
				continue
			}
			printHuman(res)
			continue
		}
		printHuman(p.ParseNatural(text))
	}
}

func chooseMode(in *bufio.Reader) int {
	fmt.Println("=== NIKKE 简称解析 · 交互测试工具 ===")
	fmt.Println("请选择模式：")
	fmt.Println("  1) 自然语言模式：标注简称位置、官方名、置信度与备选")
	fmt.Println("  2) 纯名称模式：要求完整切分，不能有未收录字符")
	fmt.Println("  3) 搜索模式：列出所有可能命中的角色，未识别内容直接跳过")
	for {
		fmt.Print("输入 1、2 或 3 回车（:q 退出）：")
		line, ok := readLine(in)
		if !ok {
			fmt.Println()
			return 0
		}
		switch strings.TrimSpace(line) {
		case "1":
			return modeNatural
		case "2":
			return modeNames
		case "3":
			return modeSearch
		case ":q", ":quit", "q", "Q":
			return 0
		case "":
			continue
		default:
			fmt.Println("无效选择，请输入 1、2 或 3。")
		}
	}
}

func modeLabel(mode int) string {
	switch mode {
	case modeNames:
		return "纯名称"
	case modeSearch:
		return "搜索"
	}
	return "自然语言"
}

func readLine(in *bufio.Reader) (string, bool) {
	s, err := in.ReadString('\n')
	if err != nil {
		if err == io.EOF && s != "" {
			return strings.TrimRight(s, "\r\n"), true
		}
		return "", false
	}
	return strings.TrimRight(s, "\r\n"), true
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
