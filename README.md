# Go Railway Video Downloader

Railway 배포를 목표로 한 Go 기반 동영상 다운로드 작업 서버입니다. 사용자가 URL을 제출하면 서버가 작업을 큐에 넣고, 백그라운드 워커가 `yt-dlp`와 `ffmpeg`를 사용해 결과 파일을 생성합니다.

## 범위

이 서비스는 본인 소유 콘텐츠, 다운로드 권한이 있는 콘텐츠, 공개 라이선스 콘텐츠 처리를 전제로 합니다. DRM 우회, 로그인/쿠키 기반 접근, 비공개 콘텐츠 접근, 플랫폼 제한 우회는 지원하지 않습니다.

## API

```http
GET /healthz
```

```http
POST /api/jobs
Content-Type: application/json

{
  "url": "https://example.com/video",
  "format": "mp4",
  "quality": "best"
}
```

```http
GET /api/jobs/{jobId}
GET /api/jobs/{jobId}/file
```

## 로컬 실행

Go, yt-dlp, ffmpeg가 설치되어 있어야 합니다.

```bash
go test ./...
go run ./cmd/server
```

## Railway 배포

1. Railway에서 GitHub 저장소를 연결합니다.
2. 루트의 `Dockerfile`을 Railway가 자동 감지해 빌드합니다.
3. Volume을 `/data`에 마운트합니다.
4. 필요한 환경변수를 설정합니다.

```text
PORT=8080
DATA_DIR=/data
MAX_CONCURRENT_JOBS=2
MAX_FILE_SIZE_MB=500
JOB_TIMEOUT_SECONDS=1800
JOB_RETENTION_HOURS=24
```

Railway는 `PORT`를 자동 제공할 수 있으므로, 별도 설정이 있으면 Railway 값을 우선 사용합니다.

## 확장 방향

- 인메모리 job store를 PostgreSQL로 교체
- in-process queue를 Redis queue로 교체
- Railway Volume 저장을 Cloudflare R2 또는 S3로 교체
- signed URL 다운로드 제공
- 사용자 계정, quota, rate limit 추가
