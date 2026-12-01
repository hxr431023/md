package engine

// 标签 XML：Markdown ↔ §name@参数 内容§/name 的包含标签格式。
//
// 行内标签语法（v1）：
//   §font@12 正文§/font
//   §bold@1 粗体§/bold
// 规则：
//   - 标签名用英文（font/bold/italic/code/strike/link/color/bg/underline）；
//   - @ 后是参数，遇到空格、制表符、分号或 § 结束；
//   - 参数后必须有一个空格/制表符（或分号）与正文分隔，该分隔符不属于正文；
//   - 结束标签为 §/同名；允许嵌套；§§ 表示字面量 §。
//
// 文档结构：<?xml ...?><document> 下的 h1/h2/h3、p、ul/ol/li、blockquote、pre、hr。
// 行内标签保存在文本节点里，正文按 XML 规则转义。

import (
	"encoding/xml"
	"io"
	"strconv"
	"strings"
)

func mdToTagXML(md string) string {
	var b strings.Builder
	b.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<document>\n")
	inCode := false
	list := ""
	closeList := func() {
		if list != "" {
			b.WriteString("</" + list + ">\n")
			list = ""
		}
	}

	for _, raw := range strings.Split(md, "\n") {
		line := strings.TrimRight(raw, "\r")
		if strings.HasPrefix(line, "```") {
			closeList()
			if inCode {
				b.WriteString("</pre>\n")
				inCode = false
			} else {
				b.WriteString("<pre>")
				inCode = true
			}
			continue
		}
		if inCode {
			writeEscXML(&b, line)
			b.WriteByte('\n')
			continue
		}

		trim := strings.TrimSpace(line)
		switch {
		case trim == "":
			closeList()
		case strings.HasPrefix(line, "### "):
			closeList()
			b.WriteString("<h3>" + inlineToTags(line[4:]) + "</h3>\n")
		case strings.HasPrefix(line, "## "):
			closeList()
			b.WriteString("<h2>" + inlineToTags(line[3:]) + "</h2>\n")
		case strings.HasPrefix(line, "# "):
			closeList()
			b.WriteString("<h1>" + inlineToTags(line[2:]) + "</h1>\n")
		case strings.HasPrefix(line, "> "):
			closeList()
			b.WriteString("<blockquote>" + inlineToTags(line[2:]) + "</blockquote>\n")
		case strings.HasPrefix(trim, "- ") || strings.HasPrefix(trim, "* "):
			if list != "ul" {
				closeList()
				b.WriteString("<ul>\n")
				list = "ul"
			}
			b.WriteString("<li>" + inlineToTags(strings.TrimSpace(trim[2:])) + "</li>\n")
		case isOrderedStart(trim):
			if list != "ol" {
				closeList()
				b.WriteString("<ol>\n")
				list = "ol"
			}
			body := trim
			if i := strings.Index(body, ". "); i >= 0 {
				body = strings.TrimSpace(body[i+2:])
			}
			b.WriteString("<li>" + inlineToTags(body) + "</li>\n")
		case trim == "---" || trim == "***":
			closeList()
			b.WriteString("<hr/>\n")
		default:
			closeList()
			b.WriteString("<p>" + inlineToTags(line) + "</p>\n")
		}
	}
	if inCode {
		b.WriteString("</pre>\n")
	}
	closeList()
	b.WriteString("</document>\n")
	return b.String()
}

func writeEscXML(b *strings.Builder, s string) {
	for _, r := range s {
		switch r {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		default:
			b.WriteRune(r)
		}
	}
}

// inlineToTags 把一行 Markdown 内联语法转成 § 标签，同时做 XML 文本转义。
func inlineToTags(s string) string {
	var b strings.Builder
	i := 0
	for i < len(s) {
		// HTML span（用于与 XML→MD 的 font/color 往返）
		if s[i] == '<' {
			if tag, content, next, ok := parseSpanTag(s, i); ok {
				b.WriteString(tag)
				b.WriteString(inlineToTags(content))
				b.WriteString("§/" + spanTagName(tag))
				i = next
				continue
			}
		}
		// 代码：``...`` 优先，再 `...`
		if strings.HasPrefix(s[i:], "``") {
			if j := strings.Index(s[i+2:], "``"); j >= 0 {
				b.WriteString("§code@1 ")
				writeEscXML(&b, s[i+2:i+2+j])
				b.WriteString("§/code")
				i = i + 2 + j + 2
				continue
			}
		}
		if s[i] == '`' {
			if j := strings.IndexByte(s[i+1:], '`'); j >= 0 {
				b.WriteString("§code@1 ")
				writeEscXML(&b, s[i+1:i+1+j])
				b.WriteString("§/code")
				i = i + 1 + j + 1
				continue
			}
		}
		// 粗斜 ***...***
		if strings.HasPrefix(s[i:], "***") {
			if j := strings.Index(s[i+3:], "***"); j >= 0 {
				b.WriteString("§bold@1 §italic@1 ")
				b.WriteString(inlineToTags(s[i+3 : i+3+j]))
				b.WriteString("§/italic§/bold")
				i = i + 3 + j + 3
				continue
			}
		}
		// 粗体 **...**
		if strings.HasPrefix(s[i:], "**") {
			if j := strings.Index(s[i+2:], "**"); j >= 0 {
				b.WriteString("§bold@1 ")
				b.WriteString(inlineToTags(s[i+2 : i+2+j]))
				b.WriteString("§/bold")
				i = i + 2 + j + 2
				continue
			}
		}
		// 删除线 ~~...~~
		if strings.HasPrefix(s[i:], "~~") {
			if j := strings.Index(s[i+2:], "~~"); j >= 0 {
				b.WriteString("§strike@1 ")
				b.WriteString(inlineToTags(s[i+2 : i+2+j]))
				b.WriteString("§/strike")
				i = i + 2 + j + 2
				continue
			}
		}
		// 链接 [text](url)
		if s[i] == '[' {
			if rb := strings.IndexByte(s[i+1:], ']'); rb >= 0 {
				rb += i + 1
				if rb+1 < len(s) && s[rb+1] == '(' {
					if rp := strings.IndexByte(s[rb+2:], ')'); rp >= 0 {
						rp += rb + 2
						b.WriteString("§link@" + s[rb+2:rp] + " ")
						b.WriteString(inlineToTags(s[i+1 : rb]))
						b.WriteString("§/link")
						i = rp + 1
						continue
					}
				}
			}
		}
		// 斜体 *...*（单星号）
		if s[i] == '*' {
			e := strings.IndexByte(s[i+1:], '*')
			if e >= 0 {
				e += i + 1
				if e+1 >= len(s) || s[e+1] != '*' {
					b.WriteString("§italic@1 ")
					b.WriteString(inlineToTags(s[i+1 : e]))
					b.WriteString("§/italic")
					i = e + 1
					continue
				}
			}
		}
		// 普通文本：按整段转义写出一个 rune
		if s[i] < 0x80 {
			writeEscXML(&b, s[i:i+1])
			i++
		} else {
			r := []rune(s[i:])
			writeEscXML(&b, string(r[0]))
			i += len(string(r[0]))
		}
	}
	return b.String()
}

func spanTagName(tag string) string {
	if strings.HasPrefix(tag, "§font@") {
		return "font"
	}
	if strings.HasPrefix(tag, "§color@") {
		return "color"
	}
	if strings.HasPrefix(tag, "§bg@") {
		return "bg"
	}
	return ""
}

// parseSpanTag 识别 <span style="font-size:12px"> 一类片段。
func parseSpanTag(s string, i int) (tag, content string, next int, ok bool) {
	rest := s[i:]
	prefixes := []struct {
		prefix string
		name   string
	}{
		{`<span style="font-size:`, "font"},
		{`<span style="color:`, "color"},
		{`<span style="background-color:`, "bg"},
	}
	for _, p := range prefixes {
		if !strings.HasPrefix(rest, p.prefix) {
			continue
		}
		valStart := i + len(p.prefix)
		q := strings.IndexByte(s[valStart:], '"')
		if q < 0 {
			return "", "", 0, false
		}
		val := s[valStart : valStart+q]
		if p.name == "font" {
			val = strings.TrimSuffix(val, "px")
		}
		gt := strings.IndexByte(s[valStart+q:], '>')
		if gt < 0 {
			return "", "", 0, false
		}
		bodyStart := valStart + q + gt + 1
		end := strings.Index(s[bodyStart:], "</span>")
		if end < 0 {
			return "", "", 0, false
		}
		end += bodyStart
		return "§" + p.name + "@" + val + " ", s[bodyStart:end], end + len("</span>"), true
	}
	return "", "", 0, false
}

// ---------------- XML → Markdown ----------------

type xmlNode struct {
	name     string
	text     string
	children []*xmlNode
}

func tagXMLToMD(src string) string {
	trim := strings.TrimSpace(src)
	if !strings.HasPrefix(trim, "<") {
		return tagsToMD(trim)
	}

	dec := xml.NewDecoder(strings.NewReader(src))
	root := &xmlNode{name: "#root"}
	stack := []*xmlNode{root}
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			// 不是合法 XML 时按纯标签文本处理，避免丢内容。
			return tagsToMD(src)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			n := &xmlNode{name: t.Name.Local}
			parent := stack[len(stack)-1]
			parent.children = append(parent.children, n)
			stack = append(stack, n)
		case xml.EndElement:
			if len(stack) > 1 {
				stack = stack[:len(stack)-1]
			}
		case xml.CharData:
			stack[len(stack)-1].text += string(t)
		}
	}

	var b strings.Builder
	for _, n := range root.children {
		renderXMLBlock(n, &b)
	}
	out := strings.TrimRight(b.String(), "\n")
	if out != "" {
		out += "\n"
	}
	return out
}

func renderXMLBlock(n *xmlNode, b *strings.Builder) {
	switch n.name {
	case "document":
		for _, c := range n.children {
			renderXMLBlock(c, b)
		}
	case "h1":
		b.WriteString("# " + tagsToMD(n.text) + "\n\n")
	case "h2":
		b.WriteString("## " + tagsToMD(n.text) + "\n\n")
	case "h3":
		b.WriteString("### " + tagsToMD(n.text) + "\n\n")
	case "p":
		b.WriteString(tagsToMD(n.text) + "\n\n")
	case "blockquote":
		b.WriteString("> " + tagsToMD(n.text) + "\n\n")
	case "ul", "ol":
		idx := 1
		for _, c := range n.children {
			if c.name != "li" {
				continue
			}
			if n.name == "ol" {
				b.WriteString(strconv.Itoa(idx) + ". " + tagsToMD(c.text) + "\n")
				idx++
			} else {
				b.WriteString("- " + tagsToMD(c.text) + "\n")
			}
		}
		b.WriteByte('\n')
	case "pre":
		b.WriteString("```\n")
		b.WriteString(n.text)
		if !strings.HasSuffix(n.text, "\n") {
			b.WriteByte('\n')
		}
		b.WriteString("```\n\n")
	case "hr":
		b.WriteString("---\n\n")
	default:
		if n.text != "" {
			b.WriteString(tagsToMD(n.text) + "\n")
		}
		for _, c := range n.children {
			renderXMLBlock(c, b)
		}
	}
}

func isTagNameByte(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-'
}

func isSectionAt(s string, i int) bool {
	return i+1 < len(s) && s[i] == 0xC2 && s[i+1] == 0xA7
}

// tagsToMD 把 § 标签还原为 Markdown。
func tagsToMD(s string) string {
	var b strings.Builder
	i := 0
	for i < len(s) {
		if !isSectionAt(s, i) {
			if s[i] < 0x80 {
				b.WriteByte(s[i])
				i++
			} else {
				r := []rune(s[i:])
				b.WriteRune(r[0])
				i += len(string(r[0]))
			}
			continue
		}
		if strings.HasPrefix(s[i:], "§§") {
			b.WriteString("§")
			i += len("§§")
			continue
		}
		if strings.HasPrefix(s[i:], "§/") {
			// 孤立的结束标签：原样保留。
			b.WriteString("§/")
			i += len("§/")
			continue
		}
		j := i + len("§")
		for j < len(s) && isTagNameByte(s[j]) {
			j++
		}
		if j == i+len("§") || j >= len(s) || s[j] != '@' {
			b.WriteString("§")
			i += len("§")
			continue
		}
		name := s[i+len("§") : j]
		k := j + 1
		for k < len(s) && s[k] != ' ' && s[k] != '\t' && s[k] != '\n' && s[k] != '§' && s[k] != ';' {
			k++
		}
		param := s[j+1 : k]
		if k < len(s) && (s[k] == ' ' || s[k] == '\t' || s[k] == ';') {
			k++
		}
		content, next, ok := findTagClose(s, k, name)
		if !ok {
			b.WriteString("§")
			i += len("§")
			continue
		}
		inner := tagsToMD(content)
		switch name {
		case "bold", "strong":
			b.WriteString("**" + inner + "**")
		case "italic", "em":
			b.WriteString("*" + inner + "*")
		case "code":
			if strings.Contains(inner, "`") {
				b.WriteString("``" + inner + "``")
			} else {
				b.WriteString("`" + inner + "`")
			}
		case "strike", "del":
			b.WriteString("~~" + inner + "~~")
		case "link":
			b.WriteString("[" + inner + "](" + param + ")")
		case "font", "size":
			b.WriteString(`<span style="font-size:` + cssSize(param) + `">` + inner + `</span>`)
		case "color":
			b.WriteString(`<span style="color:` + param + `">` + inner + `</span>`)
		case "bg", "background":
			b.WriteString(`<span style="background-color:` + param + `">` + inner + `</span>`)
		case "underline", "u":
			b.WriteString("<u>" + inner + "</u>")
		default:
			b.WriteString("§" + name + "@" + param + " " + inner + "§/" + name)
		}
		i = next
	}
	return b.String()
}

func cssSize(v string) string {
	if v == "" {
		return v
	}
	for _, r := range v {
		if r < '0' || r > '9' {
			return v
		}
	}
	return v + "px"
}

func findTagClose(s string, start int, name string) (string, int, bool) {
	depth := 1
	i := start
	for i < len(s) {
		if !isSectionAt(s, i) {
			i++
			continue
		}
		if strings.HasPrefix(s[i:], "§§") {
			i += len("§§")
			continue
		}
		if strings.HasPrefix(s[i:], "§/") {
			j := i + len("§/")
			for j < len(s) && isTagNameByte(s[j]) {
				j++
			}
			if s[i+len("§/"):j] == name {
				depth--
				if depth == 0 {
					return s[start:i], j, true
				}
			}
			i = j
			continue
		}
		j := i + len("§")
		for j < len(s) && isTagNameByte(s[j]) {
			j++
		}
		if j < len(s) && s[j] == '@' && s[i+len("§"):j] == name {
			depth++
		}
		i = j
	}
	return "", 0, false
}
