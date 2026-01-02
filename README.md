# Connext

Teleport와 유사한 통합 인프라 접근 관리 플랫폼입니다.

## 기능

- **SSH 프록시**: 중앙 집중식 SSH 접근 관리
- **웹 터미널**: 브라우저에서 직접 SSH 접속
- **사용자 인증**: JWT 기반 인증 시스템
- **RBAC**: 역할 기반 접근 제어
- **감사 로깅**: 모든 접근 이벤트 기록

## 시작하기

### 요구사항

- Go 1.21+
- macOS / Linux

### 설치

```bash
# 의존성 설치
go mod tidy

# 서버 실행
go run cmd/server/main.go
```

### 접속

- URL: http://localhost:8080
- 기본 계정: `admin` / `admin123`

## 프로젝트 구조

```
connext/
├── cmd/
│   └── server/         # 메인 서버
├── internal/
│   ├── api/            # REST API 핸들러
│   ├── auth/           # 인증 서비스
│   ├── audit/          # 감사 로깅
│   ├── config/         # 설정 관리
│   ├── models/         # 데이터 모델
│   ├── rbac/           # RBAC 서비스
│   └── ssh/            # SSH 프록시
├── pkg/
│   └── logger/         # 로깅 유틸
├── web/
│   ├── static/         # 정적 파일
│   └── templates/      # HTML 템플릿
└── go.mod
```

## API 엔드포인트

### 인증

| Method | Endpoint | 설명 |
|--------|----------|------|
| POST | `/api/v1/auth/login` | 로그인 |
| POST | `/api/v1/auth/logout` | 로그아웃 |
| GET | `/api/v1/auth/me` | 현재 사용자 정보 |

### 서버 관리

| Method | Endpoint | 설명 |
|--------|----------|------|
| GET | `/api/v1/servers` | 서버 목록 |
| POST | `/api/v1/servers` | 서버 추가 |
| GET | `/api/v1/servers/:id` | 서버 상세 |
| PUT | `/api/v1/servers/:id` | 서버 수정 |
| DELETE | `/api/v1/servers/:id` | 서버 삭제 |
| POST | `/api/v1/servers/:id/test` | 연결 테스트 |

### 세션 관리

| Method | Endpoint | 설명 |
|--------|----------|------|
| GET | `/api/v1/sessions` | 세션 목록 |
| POST | `/api/v1/sessions` | 세션 생성 |
| DELETE | `/api/v1/sessions/:id` | 세션 종료 |

### 감사 로그

| Method | Endpoint | 설명 |
|--------|----------|------|
| GET | `/api/v1/audit/events` | 감사 로그 조회 |

## 환경 변수

| 변수 | 기본값 | 설명 |
|------|--------|------|
| `SERVER_HOST` | `0.0.0.0` | 서버 호스트 |
| `SERVER_PORT` | `8080` | 서버 포트 |
| `JWT_SECRET` | - | JWT 서명 키 |
| `AUDIT_ENABLED` | `true` | 감사 로깅 활성화 |

## 라이선스

MIT License
