package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

func toJSON(v any) string {
	buf := &bytes.Buffer{}
	enc := json.NewEncoder(buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
	return strings.TrimRight(buf.String(), "\n")
}

func tg(text string) string {
	return "```\n" + text + "\n```"
}

func fmtTime(ts int64) string {
	if ts == 0 {
		return ""
	}
	return time.Unix(ts, 0).UTC().Format("2006-01-02 15:04")
}

func fmtUser(data *User, format string) string {
	if format == "json" {
		return toJSON(data)
	}
	lines := []string{fmt.Sprintf("%s (@%s)", data.Name, data.Username)}
	if data.Bio != "" {
		lines = append(lines, data.Bio)
	}
	lines = append(lines, fmt.Sprintf("팔로워 %s", commas(data.Followers)))
	lines = append(lines, data.URL)
	return tg(strings.Join(nonEmpty(lines), "\n"))
}

func fmtPosts(data []Post, format string) string {
	if format == "json" {
		return toJSON(data)
	}
	if len(data) == 0 {
		return tg("스레드가 없습니다.")
	}
	var lines []string
	for _, p := range data {
		lines = append(lines, fmt.Sprintf("[%s] %s", p.Code, fmtTime(p.CreatedAt)))
		for _, ln := range strings.Split(p.Text, "\n") {
			lines = append(lines, "  "+ln)
		}
		lines = append(lines, fmt.Sprintf("  ♥ %s  💬 %s  🔁 %s", commas(p.Likes), commas(p.Replies), commas(p.Reposts)))
		if p.URL != "" {
			lines = append(lines, "  "+p.URL)
		}
		lines = append(lines, "")
	}
	return tg(strings.TrimRight(strings.Join(lines, "\n"), "\n"))
}

func fmtPost(data *Post, format string) string {
	if format == "json" {
		return toJSON(data)
	}
	lines := []string{
		fmt.Sprintf("%s (@%s)", data.AuthorName, data.Author),
		fmtTime(data.CreatedAt),
		strings.Repeat("─", 50),
		data.Text,
		"",
		fmt.Sprintf("♥ %s  💬 %s  🔁 %s  Q %s", commas(data.Likes), commas(data.Replies), commas(data.Reposts), commas(data.Quotes)),
		data.URL,
	}
	return tg(strings.Join(lines, "\n"))
}

func commas(n int) string {
	s := fmt.Sprintf("%d", n)
	if n < 1000 {
		return s
	}
	var result []byte
	for i, c := range []byte(s) {
		if i > 0 && (len(s)-i)%3 == 0 {
			result = append(result, ',')
		}
		result = append(result, c)
	}
	return string(result)
}

func nonEmpty(lines []string) []string {
	var out []string
	for _, l := range lines {
		if l != "" {
			out = append(out, l)
		}
	}
	return out
}
