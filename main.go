package main

import (
	"flag"
	"fmt"
	"os"
	"regexp"
)

func usage() {
	fmt.Fprintln(os.Stderr, `Threads CLI

사용법: threads <명령어> [옵션]

명령어:
  user      유저 프로필 조회
  timeline  유저 타임라인 조회
  post      포스트 상세 조회
  install   AI 에이전트용 스킬 파일 설치

각 명령어에 -h 플래그로 도움말을 볼 수 있습니다.`)
}

func errExit(msg string) {
	fmt.Fprintf(os.Stderr, "오류: %s\n", msg)
	os.Exit(1)
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}
	switch os.Args[1] {
	case "user":
		runUser(os.Args[2:])
	case "timeline":
		runTimeline(os.Args[2:])
	case "post":
		runPost(os.Args[2:])
	case "install":
		runInstall(os.Args[2:])
	case "-h", "--help", "help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "알 수 없는 명령어: %s\n\n", os.Args[1])
		usage()
		os.Exit(1)
	}
}

func addFormatFlag(fs *flag.FlagSet) *string {
	return fs.String("f", "json", "출력 형식 (json|telegram)")
}

func runUser(args []string) {
	fs := flag.NewFlagSet("user", flag.ExitOnError)
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "사용법: threads user <username> [-f json|telegram]\n")
		fs.PrintDefaults()
	}
	format := addFormatFlag(fs)
	_ = fs.Parse(args)

	if fs.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "오류: username이 필요합니다")
		fs.Usage()
		os.Exit(1)
	}

	data, err := getUser(fs.Arg(0))
	if err != nil {
		errExit(err.Error())
	}
	fmt.Println(fmtUser(data, *format))
}

func runTimeline(args []string) {
	fs := flag.NewFlagSet("timeline", flag.ExitOnError)
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "사용법: threads timeline <username> [-n 개수] [-f json|telegram]\n")
		fs.PrintDefaults()
	}
	count := fs.Int("n", 20, "가져올 포스트 수")
	format := addFormatFlag(fs)
	_ = fs.Parse(args)

	if fs.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "오류: username이 필요합니다")
		fs.Usage()
		os.Exit(1)
	}

	data, err := getUserThreads(fs.Arg(0), *count)
	if err != nil {
		errExit(err.Error())
	}
	fmt.Println(fmtPosts(data, *format))
}

var rePostURL = regexp.MustCompile(`threads\.net/@([^/]+)/post/([A-Za-z0-9_-]+)`)
var reShortRef = regexp.MustCompile(`^@?([^/]+)/([A-Za-z0-9_-]+)$`)

func parsePostRef(ref string) (username, code string, err error) {
	if m := rePostURL.FindStringSubmatch(ref); m != nil {
		return m[1], m[2], nil
	}
	if m := reShortRef.FindStringSubmatch(ref); m != nil {
		return m[1], m[2], nil
	}
	return "", "", fmt.Errorf("포스트 URL 또는 'username/code' 형식이 필요합니다: %s", ref)
}

func runPost(args []string) {
	fs := flag.NewFlagSet("post", flag.ExitOnError)
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "사용법: threads post <URL_또는_username/code> [-f json|telegram]\n")
		fs.PrintDefaults()
	}
	format := addFormatFlag(fs)
	_ = fs.Parse(args)

	if fs.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "오류: 포스트 참조가 필요합니다")
		fs.Usage()
		os.Exit(1)
	}

	username, code, err := parsePostRef(fs.Arg(0))
	if err != nil {
		errExit(err.Error())
	}

	data, err := getPost(username, code)
	if err != nil {
		errExit(err.Error())
	}
	fmt.Println(fmtPost(data, *format))
}
