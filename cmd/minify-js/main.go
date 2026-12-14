// Command minify-js 用 esbuild 把 js/nikke-search-data.js 与 js/nikke-search.js
// 合并压缩成 js/nikke-search.min.js。
//
// 两个源文件都是经典脚本（顶层 var 挂全局），所以按顺序拼接后交给 esbuild 做
// 压缩与标识符混淆，不走打包器，避免顶层公开名被当成模块内符号改掉。
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/evanw/esbuild/pkg/api"
)

const banner = "/* nikkesem 搜索模式 · 由 cmd/minify-js 生成，请勿手改 */\n"

func main() {
	root := flag.String("root", ".", "仓库根目录")
	out := flag.String("out", "", "输出路径（默认 <root>/js/nikke-search.min.js）")
	check := flag.Bool("check", false, "只比对磁盘产物，不写盘")
	flag.Parse()

	dataPath := filepath.Join(*root, "js", "nikke-search-data.js")
	libPath := filepath.Join(*root, "js", "nikke-search.js")
	outPath := *out
	if outPath == "" {
		outPath = filepath.Join(*root, "js", "nikke-search.min.js")
	}

	dataSrc, err := os.ReadFile(dataPath)
	must(err)
	libSrc, err := os.ReadFile(libPath)
	must(err)

	var src bytes.Buffer
	src.Write(dataSrc)
	src.WriteByte('\n')
	src.Write(libSrc)

	result := api.Transform(src.String(), api.TransformOptions{
		Loader:            api.LoaderJS,
		Target:            api.ES2015,
		Charset:           api.CharsetUTF8,
		MinifyWhitespace:  true,
		MinifyIdentifiers: true,
		MinifySyntax:      true,
		LegalComments:     api.LegalCommentsNone,
	})
	for _, w := range result.Warnings {
		fmt.Fprintln(os.Stderr, "警告：", w.Text)
	}
	if len(result.Errors) > 0 {
		for _, e := range result.Errors {
			fmt.Fprintln(os.Stderr, "压缩失败：", e.Text)
		}
		os.Exit(1)
	}

	body := make([]byte, 0, len(banner)+len(result.Code)+1)
	body = append(body, banner...)
	body = append(body, result.Code...)
	body = append(body, '\n')

	if *check {
		disk, err := os.ReadFile(outPath)
		must(err)
		normalized := bytes.ReplaceAll(disk, []byte("\r\n"), []byte("\n"))
		if !bytes.Equal(normalized, body) {
			fmt.Fprintf(os.Stderr, "产物已过期：%s 与内存生成不一致，请运行 go run ./cmd/minify-js\n", outPath)
			os.Exit(1)
		}
		fmt.Println("产物是最新的：", outPath)
		return
	}

	must(os.MkdirAll(filepath.Dir(outPath), 0o755))
	must(os.WriteFile(outPath, body, 0o644))
	raw := len(dataSrc) + len(libSrc)
	fmt.Printf("已生成 %s：%d 字节（源文件 %d 字节，压缩到 %.1f%%）\n",
		outPath, len(body), raw, 100*float64(len(body))/float64(raw))
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "压缩失败：", err)
		os.Exit(1)
	}
}
