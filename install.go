package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const skillName = "threads"

const skillContent = `---
name: thr
description: Threads 데이터를 조회하는 스킬. 유저 프로필, 타임라인, 포스트 상세를 제공한다. 사용자가 Threads 정보를 묻거나 /thr를 입력했을 때 사용.
---

# thr (threads)

Threads 내부 API(무인증)로 공개 데이터를 가져오는 CLI 도구 ` + "`threads`" + `를 실행해 유저·포스트 데이터를 조회하는 스킬.

## CLI 위치

` + "`threads`" + ` 바이너리가 PATH에 설치되어 있어야 합니다.

모든 명령은 ` + "`threads <subcommand>`" + ` 형태로 실행합니다.

## 서브커맨드

### user — 유저 프로필

` + "```bash" + `
threads user <username> [-f json|telegram]
` + "```" + `

- 반환 필드: id, username, name, bio, followers, verified, url

` + "```bash" + `
threads user zuck
threads user mosseri
` + "```" + `

### timeline — 유저 타임라인

` + "```bash" + `
threads timeline <username> [-n N] [-f json|telegram]
` + "```" + `

- ` + "`-n`" + `: 가져올 포스트 수 (기본 20, 최대 25)
- 반환 필드: id, code, text, created_at(unix), author, author_name, likes, replies, reposts, quotes, url

` + "```bash" + `
threads timeline zuck
threads timeline zuck -n 10
` + "```" + `

### post — 포스트 상세

` + "```bash" + `
threads post <URL_또는_username/code> [-f json|telegram]
` + "```" + `

- URL: ` + "`https://www.threads.net/@zuck/post/DW4Gb79kQc0`" + `
- 단축: ` + "`zuck/DW4Gb79kQc0`" + `

` + "```bash" + `
threads post https://www.threads.net/@zuck/post/DW4Gb79kQc0
threads post zuck/DW4Gb79kQc0
` + "```" + `

## 출력 형식

- ` + "`-f json`" + ` (기본): JSON 출력
- ` + "`-f telegram`" + `: 코드블록(` + "``` ```" + `) 형태

사용자에게 보여줄 때는 ` + "`-f json`" + `으로 데이터를 받아 자연어로 정리한다.

## 사용 패턴

**"저커버그 스레즈 보여줘"**
` + "```bash" + `
threads timeline zuck -n 10
` + "```" + `

**"스레즈 프로필 알려줘"**
` + "```bash" + `
threads user zuck
` + "```" + `

**"이 스레즈 포스트 보여줘" (URL 제공 시)**
` + "```bash" + `
threads post https://www.threads.net/@zuck/post/DW4Gb79kQc0
` + "```" + `

## 주의사항

- 무인증 내부 API (LSD 토큰 + GraphQL doc_id)
- 타임라인은 최대 25개 반환 (API 제한)
- replies/reposts/quotes는 타임라인 조회 시 0으로 표시될 수 있음 (API 미포함)
- 비공개 계정 조회 불가
`

var stdin = bufio.NewReader(os.Stdin)

func ask(question string, choices []string) string {
	for {
		fmt.Print(question)
		line, _ := stdin.ReadString('\n')
		ans := strings.TrimSpace(line)
		for _, c := range choices {
			if ans == c {
				return ans
			}
		}
		fmt.Printf("  %s 중 하나를 입력하세요.\n", strings.Join(choices, "/"))
	}
}

func confirm(question string) bool {
	fmt.Print(question)
	line, _ := stdin.ReadString('\n')
	ans := strings.TrimSpace(strings.ToLower(line))
	return ans == "" || ans == "y" || ans == "yes"
}

type installTarget struct {
	agent string
	scope string
	dir   string
}

var targets = []installTarget{
	{"Claude Code", "global", filepath.Join(os.Getenv("HOME"), ".claude", "skills")},
	{"Claude Code", "project", ".claude/skills"},
	{"Codex", "global", filepath.Join(os.Getenv("HOME"), ".agents", "skills")},
	{"Codex", "project", ".agents/skills"},
}

func runInstall(_ []string) {
	fmt.Println("에이전트를 선택하세요:")
	fmt.Println("  1) Claude Code")
	fmt.Println("  2) Codex")
	agent := ask("선택 [1/2]: ", []string{"1", "2"})

	fmt.Println("\n설치 범위를 선택하세요:")
	fmt.Println("  1) global  — 모든 프로젝트에서 사용")
	fmt.Println("  2) project — 현재 프로젝트에서만 사용")
	scope := ask("선택 [1/2]: ", []string{"1", "2"})

	idx := (atoi(agent)-1)*2 + (atoi(scope) - 1)
	t := targets[idx]

	dest := filepath.Join(t.dir, skillName, "SKILL.md")
	fmt.Printf("\n설치 위치: %s\n", dest)
	if !confirm("설치할까요? [Y/n]: ") {
		fmt.Println("취소했습니다.")
		return
	}

	if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
		errExit("디렉토리 생성 실패: " + err.Error())
	}
	if err := os.WriteFile(dest, []byte(skillContent), 0644); err != nil {
		errExit("파일 쓰기 실패: " + err.Error())
	}
	fmt.Printf("\n스킬 설치 완료: %s\n", dest)
	fmt.Printf("%s에서 /thr 으로 호출할 수 있습니다.\n", t.agent)
}

func atoi(s string) int {
	if s == "2" {
		return 2
	}
	return 1
}
