# threads

Threads 공개 데이터를 조회하는 CLI 도구.

인증 없이 Threads 내부 API(LSD 토큰 + GraphQL)를 사용해 유저 프로필, 타임라인, 포스트 상세를 가져옵니다.
AI 에이전트(Claude Code, Codex)용 스킬 파일 설치 기능도 포함되어 있습니다.

## 설치

```bash
go install github.com/pickmoment/threads@latest
```

또는 소스에서 빌드:

```bash
git clone https://github.com/pickmoment/threads
cd threads
go build -o threads .
```

## 사용법

```
threads <명령어> [옵션]

명령어:
  user      유저 프로필 조회
  timeline  유저 타임라인 조회
  post      포스트 상세 조회
  install   AI 에이전트용 스킬 파일 설치
```

### user — 유저 프로필

```bash
threads user <username> [-f json|telegram]
```

```bash
threads user zuck
threads user mosseri -f telegram
```

반환 필드: `id`, `username`, `name`, `bio`, `followers`, `verified`, `url`

### timeline — 유저 타임라인

```bash
threads timeline <username> [-n N] [-f json|telegram]
```

| 옵션 | 기본값 | 설명 |
|------|--------|------|
| `-n` | 20 | 가져올 포스트 수 |
| `-f` | json | 출력 형식 (`json` \| `telegram`) |

```bash
threads timeline zuck
threads timeline zuck -n 10
threads timeline mosseri -n 5 -f telegram
```

반환 필드: `id`, `code`, `text`, `created_at`(unix), `author`, `author_name`, `likes`, `replies`, `reposts`, `quotes`, `url`

### post — 포스트 상세

```bash
threads post <URL_또는_username/code> [-f json|telegram]
```

URL 형식과 단축 형식 모두 지원:

```bash
# URL 형식
threads post https://www.threads.net/@zuck/post/DW4Gb79kQc0

# 단축 형식
threads post zuck/DW4Gb79kQc0
```

### install — AI 에이전트 스킬 설치

```bash
threads install
```

대화형 프롬프트에 따라 에이전트(Claude Code / Codex)와 설치 범위(global / project)를 선택합니다.
설치 후 `/thr` 명령으로 에이전트에서 바로 Threads 데이터를 조회할 수 있습니다.

## 출력 형식

- `-f json` (기본): 들여쓰기된 JSON
- `-f telegram`: 코드블록(` ``` `) 형태 — Telegram 메시지에 바로 붙여넣기 적합

## 주의사항

- 무인증 비공식 API — 서비스 약관 변경 시 동작하지 않을 수 있습니다.
- 타임라인은 최대 25개 포스트 반환 (API 제한).
- `replies` / `reposts` / `quotes`는 타임라인 조회 시 0으로 표시될 수 있습니다.
- 비공개 계정은 조회할 수 없습니다.

## 라이선스

MIT
