# Lộ trình học Echo Framework – Theo dõi tiến độ

> Khóa: Golang – Echo Framework. Bối cảnh: [Hồ sơ Case study RealWorld](ho-so-case-study-realworld.md)
>
> Học xong mục nào thì đổi `[ ]` thành `[x]`.
>
> Danh sách dưới đây lập từ mục 1.4, 1.5, 2.5 và 2.7 của hồ sơ. Khi nhận tài liệu từng bài, thêm các ý (a), (b)... và "Yêu cầu kiểm chứng" của bài đó vào mục "Bài tập".

| Ngày | Bài | Thời lượng |
|---|---|---|
| Ngày 1 | Bài 1 | 420 phút |
| Ngày 2 | Bài 2 | 420 phút |
| Ngày 3 | Bài 3 | 420 phút |
| Ngày 4 | Bài 4 | 420 phút |
| Ngày 5 | Bài 5 + nửa đầu Bài 6 | 280 + 140 phút |
| Ngày 6 | Nửa sau Bài 6 + Bài 7 | 140 + 280 phút |
| Ngày 7 | Bài 8 | 420 phút |

## Chuẩn bị

- [x] Đọc Hồ sơ Case study RealWorld
- [x] Cài Go 1.25+ (khuyến nghị bản mới nhất), Git, curl/Postman
- [x] Cài Docker, jq
- [x] Cài Hurl (cần cho nghiệm thu ở Bài 8, có thể chạy thử từ sớm)
- [x] Chạy được container `conduit-db` (PostgreSQL 16) theo mục 2.7 của hồ sơ
- [x] Tạo repo GitHub `conduit`

Lệnh hay dùng (từ khi có code ở Bài 1):

```bash
gofmt -l .           # không in file nào
go vet ./...         # sạch
go test ./...        # pass
go test -race ./...  # Nhóm B
go run ./cmd/api     # chạy API
```

Commit sau mỗi bài tập, ví dụ `bai2: GET /api/articles`.

## Bài 1 – Setup môi trường – Làm quen Echo (420 phút, Ngày 1)

- Thực hành RealWorld: Khung route
- [x] Kiến thức nền tảng (Tầng A)
- [x] Kiến thức nâng cao (Tầng B, Nhóm B)
- [x] Kiểm tra nhanh
- [x] Bài tập Tầng A (`bai1`)
  - [x] `go mod init`, thêm `github.com/labstack/echo/v5`
  - [x] Dựng PostgreSQL 16 bằng Docker, kết nối bằng GORM
  - [x] Khung route cho RealWorld API
- [x] Bài tập Tầng B (Nhóm B)
- [x] Đối chiếu đúng Yêu cầu kiểm chứng
- [x] `gofmt -l .` sạch, `go vet ./...` sạch, `go test ./...` pass
- [x] Học cùng AI và tự đánh giá
- [x] Commit và push

## Bài 2 – CRUD cơ bản với Handler và Data Binding (420 phút, Ngày 2)

- Thực hành RealWorld: GET articles, GET article, GET tags; POST/PUT/DELETE article
- [x] Kiến thức nền tảng (Tầng A)
- [x] Kiến thức nâng cao (Tầng B, Nhóm B)
- [x] Kiểm tra nhanh
- [x] Bài tập Tầng A (`bai2`)
  - [x] `GET /api/articles` (lọc, phân trang ở Bài 5)
  - [x] `GET /api/articles/:slug`
  - [x] `POST /api/articles` (gắn xác thực ở Bài 4)
  - [x] `PUT /api/articles/:slug` (hoàn thiện ở Bài 5)
  - [x] `DELETE /api/articles/:slug` (hoàn thiện ở Bài 5)
  - [x] `GET /api/tags` (cache ở Bài 7)
- [x] Bài tập Tầng B (Nhóm B)
- [x] Đối chiếu đúng Yêu cầu kiểm chứng
- [x] `gofmt -l .` sạch, `go vet ./...` sạch, `go test ./...` pass
- [x] Học cùng AI và tự đánh giá
- [x] Commit và push

## Bài 3 – Quan hệ Model & Data Transformation (420 phút, Ngày 3)

- Thực hành RealWorld: Comments (GET, POST), GET profile
- [ ] Kiến thức nền tảng (Tầng A)
- [ ] Kiến thức nâng cao (Tầng B, Nhóm B)
- [ ] Kiểm tra nhanh
- [x] Bài tập Tầng A (`bai3`)
  - [x] `GET /api/articles/:slug/comments`
  - [x] `POST /api/articles/:slug/comments` (gắn xác thực ở Bài 4)
  - [x] `GET /api/profiles/:username` (hoàn thiện ở Bài 6)
- [ ] Bài tập Tầng B (Nhóm B)
- [ ] Đối chiếu đúng Yêu cầu kiểm chứng
- [ ] `gofmt -l .` sạch, `go vet ./...` sạch, `go test ./...` pass
- [ ] Học cùng AI và tự đánh giá
- [ ] Commit và push

## Bài 4 – Xác thực người dùng bằng JWT (420 phút, Ngày 4)

- Thực hành RealWorld: POST users, POST login, GET/PUT user
- [ ] Kiến thức nền tảng (Tầng A)
- [ ] Kiến thức nâng cao (Tầng B, Nhóm B)
- [ ] Kiểm tra nhanh
- [ ] Bài tập Tầng A (`bai4`)
  - [ ] `POST /api/users`
  - [ ] `POST /api/users/login`
  - [ ] `GET /api/user`
  - [ ] `PUT /api/user`
  - [ ] Gắn xác thực cho `POST /api/articles` và `POST /api/articles/:slug/comments`
- [ ] Bài tập Tầng B (Nhóm B)
- [ ] Đối chiếu đúng Yêu cầu kiểm chứng
- [ ] `gofmt -l .` sạch, `go vet ./...` sạch, `go test ./...` pass
- [ ] Học cùng AI và tự đánh giá
- [ ] Commit và push

## Bài 5 – Middleware, Filtering & Pagination (280 phút, Ngày 5)

- Thực hành RealWorld: Lọc, phân trang, GET feed
- [ ] Kiến thức nền tảng (Tầng A)
- [ ] Kiến thức nâng cao (Tầng B, Nhóm B)
- [ ] Kiểm tra nhanh
- [ ] Bài tập Tầng A (`bai5`)
  - [ ] Lọc `GET /api/articles` theo tag, tác giả, người đã thích
  - [ ] Phân trang bằng `limit`, `offset`; `articlesCount` là tổng số bài khớp bộ lọc
  - [ ] `GET /api/articles/feed`
  - [ ] Hoàn thiện `PUT` và `DELETE /api/articles/:slug`
- [ ] Bài tập Tầng B (Nhóm B)
- [ ] Đối chiếu đúng Yêu cầu kiểm chứng
- [ ] `gofmt -l .` sạch, `go vet ./...` sạch, `go test ./...` pass
- [ ] Học cùng AI và tự đánh giá
- [ ] Commit và push

## Bài 6 – Social Features – Like, Follow, Comment (280 phút, Ngày 5–6)

- Thực hành RealWorld: Favorite, Follow, DELETE comment
- [ ] Kiến thức nền tảng (Tầng A)
- [ ] Kiến thức nâng cao (Tầng B, Nhóm B)
- [ ] Kiểm tra nhanh
- [ ] Bài tập Tầng A (`bai6`)
  - [ ] `POST /api/articles/:slug/favorite`
  - [ ] `DELETE /api/articles/:slug/favorite`
  - [ ] `POST /api/profiles/:username/follow`
  - [ ] `DELETE /api/profiles/:username/follow`
  - [ ] Hoàn thiện `GET /api/profiles/:username`
  - [ ] `DELETE /api/articles/:slug/comments/:id`
- [ ] Bài tập Tầng B (Nhóm B)
- [ ] Đối chiếu đúng Yêu cầu kiểm chứng
- [ ] `gofmt -l .` sạch, `go vet ./...` sạch, `go test ./...` pass
- [ ] Học cùng AI và tự đánh giá
- [ ] Commit và push

## Bài 7 – Testing & Optimization (280 phút, Ngày 6)

- Thực hành RealWorld: Test, cache tags/feed
- [ ] Kiến thức nền tảng (Tầng A)
- [ ] Kiến thức nâng cao (Tầng B, Nhóm B)
- [ ] Kiểm tra nhanh
- [ ] Bài tập Tầng A (`bai7`)
  - [ ] Dựng Redis 7 bằng Docker (`conduit-redis`)
  - [ ] Viết test với `testing`, `httptest`, `testify`
  - [ ] Cache tags và feed bằng Redis
- [ ] Bài tập Tầng B (Nhóm B)
- [ ] Đối chiếu đúng Yêu cầu kiểm chứng
- [ ] `gofmt -l .` sạch, `go vet ./...` sạch, `go test ./...` pass
- [ ] Học cùng AI và tự đánh giá
- [ ] Commit và push

## Bài 8 – Tổng kết – Build hoàn chỉnh RealWorld API (420 phút, Ngày 7)

- Thực hành RealWorld: Toàn bộ 19 endpoint + Hurl
- [ ] Kiến thức nền tảng (Tầng A)
- [ ] Kiến thức nâng cao (Tầng B, Nhóm B)
- [ ] Kiểm tra nhanh
- [ ] Bài tập Tầng A (`bai8`)
  - [ ] Đủ 19 endpoint ở mục 2.5 của hồ sơ
  - [ ] Tài liệu API bằng swag + echo-swagger v2, mở được Swagger UI
  - [ ] Bộ test Hurl chính thức pass hết trên DB trống (mục 2.9 của hồ sơ)
- [ ] Bài tập Tầng B (Nhóm B)
- [ ] Đối chiếu đúng Yêu cầu kiểm chứng
- [ ] `gofmt -l .` sạch, `go vet ./...` sạch, `go test ./...` pass
- [ ] Học cùng AI và tự đánh giá
- [ ] Commit và push

## Tiêu chí hoàn thành học phần

- [ ] Nhóm A: đạt tiêu chí Tầng A ở mục 7 của 8 bài; bộ test Hurl chính thức pass hết trên DB trống; Swagger UI hoạt động
- [ ] Nhóm B: đạt điều kiện Nhóm A và tiêu chí Tầng B; có integration test, không data race; chạy bằng docker compose và có pipeline CI

## Ghi chú trong quá trình học

<!-- Ghi lại lỗi hay gặp, điều mới học được, câu hỏi cần hỏi Trainer -->

- Bài 1: `GET /api/articles/abc` trả 404, không phải 501 của route khung, vì route này đã được làm thật ở Bài 2 (học trước Bài 1).
