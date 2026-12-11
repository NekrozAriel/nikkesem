package nikke

import (
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/go-ego/gse"
)

var (
	segOnce sync.Once
	segMu   sync.Mutex
	segInst *gse.Segmenter
	segErr  error
)

func getSegmenter() (*gse.Segmenter, error) {
	segOnce.Do(func() {
		s, err := gse.NewEmbed("zh_s")
		if err != nil {
			segErr = err
			return
		}
		segInst = &s
	})
	return segInst, segErr
}

type wordGate struct {
	standalone []bool
	fromGSE    bool
}

func buildWordGate(text string) wordGate {
	runes := []rune(text)
	gate := wordGate{standalone: make([]bool, len(runes))}
	if len(runes) == 0 {
		gate.fromGSE = true
		return gate
	}
	seg, err := getSegmenter()
	if err != nil || seg == nil {
		for i := range runes {
			leftOK := i == 0 || !isWordRune(runes[i-1])
			rightOK := i+1 >= len(runes) || !isWordRune(runes[i+1])
			gate.standalone[i] = leftOK && rightOK
		}
		return gate
	}
	gate.fromGSE = true
	byteToRune := make(map[int]int, len(runes)+1)
	pos := 0
	for i, r := range runes {
		byteToRune[pos] = i
		pos += utf8.RuneLen(r)
	}
	byteToRune[pos] = len(runes)
	segMu.Lock()
	segments := seg.ModeSegment([]byte(text), false)
	segMu.Unlock()
	for _, s := range segments {
		start, ok1 := byteToRune[s.Start()]
		end, ok2 := byteToRune[s.End()]
		if ok1 && ok2 && end == start+1 {
			gate.standalone[start] = true
		}
	}
	return gate
}

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

func isLatinDigitRune(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
}
