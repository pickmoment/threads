package main

import (
	"fmt"
	"regexp"
	"strconv"
)

const docUserThreads = "6232751443445612"

var (
	rePK        = regexp.MustCompile(`"pk":"(\d+)"`)
	reUsername  = regexp.MustCompile(`"username":"([^"]+)"`)
	reFullName  = regexp.MustCompile(`"full_name":"([^"]+)"`)
	reBio       = regexp.MustCompile(`"biography":"([^"]+)"`)
	reFollowers = regexp.MustCompile(`"follower_count":(\d+)`)
	reVerified  = regexp.MustCompile(`"is_verified":(true|false)`)
)

type User struct {
	ID        string `json:"id"`
	Username  string `json:"username"`
	Name      string `json:"name"`
	Bio       string `json:"bio"`
	Followers int    `json:"followers"`
	Verified  bool   `json:"verified"`
	URL       string `json:"url"`
}

type Post struct {
	ID         string `json:"id"`
	Code       string `json:"code"`
	Text       string `json:"text"`
	CreatedAt  int64  `json:"created_at"`
	Author     string `json:"author"`
	AuthorName string `json:"author_name"`
	Likes      int    `json:"likes"`
	Replies    int    `json:"replies"`
	Reposts    int    `json:"reposts"`
	Quotes     int    `json:"quotes"`
	URL        string `json:"url"`
}

func sub1(re *regexp.Regexp, s string) string {
	m := re.FindStringSubmatch(s)
	if m == nil {
		return ""
	}
	return m[1]
}

func sub1Int(re *regexp.Regexp, s string) int {
	v, _ := strconv.Atoi(sub1(re, s))
	return v
}

func parseUserHTML(html, username string) *User {
	uname := sub1(reUsername, html)
	if uname == "" {
		uname = username
	}
	return &User{
		ID:        sub1(rePK, html),
		Username:  uname,
		Name:      sub1(reFullName, html),
		Bio:       sub1(reBio, html),
		Followers: sub1Int(reFollowers, html),
		Verified:  sub1(reVerified, html) == "true",
		URL:       "https://www.threads.net/@" + uname,
	}
}

func getUser(username string) (*User, error) {
	s, err := newSession()
	if err != nil {
		return nil, err
	}
	html, err := s.fetchUserPage(username)
	if err != nil {
		return nil, err
	}
	return parseUserHTML(html, username), nil
}

func getUserThreads(username string, count int) ([]Post, error) {
	s, err := newSession()
	if err != nil {
		return nil, err
	}
	html, err := s.fetchUserPage(username)
	if err != nil {
		return nil, err
	}

	uid := sub1(rePK, html)
	if uid == "" {
		return nil, fmt.Errorf("유저 ID를 찾을 수 없습니다: %s", username)
	}

	data, err := s.graphql(docUserThreads, map[string]any{"userID": uid})
	if err != nil {
		return nil, err
	}

	threads := extractThreads(data)
	var posts []Post
	for _, thread := range threads {
		items, _ := thread.(map[string]any)
		if items == nil {
			continue
		}
		threadItems, _ := items["thread_items"].([]any)
		for _, ti := range threadItems {
			item, _ := ti.(map[string]any)
			if item == nil {
				continue
			}
			p, _ := item["post"].(map[string]any)
			if p == nil {
				continue
			}
			posts = append(posts, parsePost(p))
			if len(posts) >= count {
				return posts, nil
			}
		}
	}
	return posts, nil
}

func extractThreads(data map[string]any) []any {
	d, _ := data["data"].(map[string]any)
	if d == nil {
		return nil
	}
	md, _ := d["mediaData"].(map[string]any)
	if md == nil {
		return nil
	}
	threads, _ := md["threads"].([]any)
	return threads
}

func parsePost(p map[string]any) Post {
	user, _ := p["user"].(map[string]any)
	cap, _ := p["caption"].(map[string]any)
	code, _ := p["code"].(string)
	takenAt, _ := p["taken_at"].(float64)
	likeCount, _ := p["like_count"].(float64)
	pk, _ := p["pk"].(string)

	uname := ""
	fullName := ""
	if user != nil {
		uname, _ = user["username"].(string)
		fullName, _ = user["full_name"].(string)
	}

	text := ""
	if cap != nil {
		text, _ = cap["text"].(string)
	}

	appInfo, _ := p["text_post_app_info"].(map[string]any)
	replies, reposts, quotes := 0, 0, 0
	if appInfo != nil {
		if v, ok := appInfo["direct_reply_count"].(float64); ok {
			replies = int(v)
		}
		if v, ok := appInfo["repost_count"].(float64); ok {
			reposts = int(v)
		}
		if v, ok := appInfo["quote_count"].(float64); ok {
			quotes = int(v)
		}
	}

	postURL := ""
	if uname != "" && code != "" {
		postURL = fmt.Sprintf("https://www.threads.net/@%s/post/%s", uname, code)
	}

	return Post{
		ID:         pk,
		Code:       code,
		Text:       text,
		CreatedAt:  int64(takenAt),
		Author:     uname,
		AuthorName: fullName,
		Likes:      int(likeCount),
		Replies:    replies,
		Reposts:    reposts,
		Quotes:     quotes,
		URL:        postURL,
	}
}

func getPost(username, code string) (*Post, error) {
	// Fetch user's timeline and find the post by code
	posts, err := getUserThreads(username, 50)
	if err != nil {
		return nil, err
	}
	for i := range posts {
		if posts[i].Code == code {
			return &posts[i], nil
		}
	}
	// Post not found in recent timeline — return skeleton with known fields
	return &Post{
		Code:   code,
		Author: username,
		URL:    fmt.Sprintf("https://www.threads.net/@%s/post/%s", username, code),
	}, nil
}
