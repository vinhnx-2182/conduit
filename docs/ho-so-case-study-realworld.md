# Hồ sơ Case study RealWorld (Conduit)

> Học phần Golang – Echo Framework: Giới thiệu học phần & Case study RealWorld

**Thời lượng toàn học phần:** 7 ngày × 7 giờ = 49 giờ (2.940 phút), như nhau cho cả hai nhóm. Nhóm A (học Tầng A) và Nhóm B (học Tầng A + B) học cùng lịch, chỉ khác cách phân bổ thời gian trong từng bài. 8 bài học chiếm trọn 7 ngày; tài liệu giới thiệu này nên đọc trước khi bắt đầu Ngày 1 và không tính vào thời lượng 7 ngày.

**Tài liệu này dùng để:** định hướng trước khi bắt đầu Bài 1, và làm hồ sơ case study tra cứu xuyên suốt 8 bài học — mọi mục "Bối cảnh đầy đủ" trong các bài đều trỏ về đây.

## 1. Giới thiệu học phần

Học phần giúp học viên xây dựng một REST API backend hoàn chỉnh bằng Go với Echo Framework và GORM, thông qua việc hiện thực lại backend của ứng dụng blog Conduit theo đặc tả RealWorld. Thay vì học rời rạc từng tính năng, mỗi bài thêm một lớp năng lực vào cùng một dự án, để cuối học phần học viên có một sản phẩm chạy được, có test và tài liệu API.

### 1.1. Mục tiêu học phần

Sau học phần, học viên làm được:

- Dựng và tổ chức dự án Go/Echo theo phân tầng handler – repository – model, kết nối PostgreSQL bằng GORM.
- Hiện thực đủ 19 endpoint RealWorld với binding, validation, response và mã lỗi đúng đặc tả.
- Mô hình hóa quan hệ dữ liệu (1-n, n-n, tự tham chiếu), trả dữ liệu lồng qua DTO, tránh lỗi N+1.
- Xác thực bằng JWT, phân quyền bằng middleware, lọc và phân trang dữ liệu.
- Viết unit test/integration test, thêm cache Redis, quản lý cấu hình bằng biến môi trường.
- Kiểm thử nghiệm thu bằng bộ test chính thức của RealWorld và viết tài liệu Swagger/OpenAPI.

### 1.2. Đối tượng và yêu cầu đầu vào

**Đối tượng:** lập trình viên mới chuyển sang Go backend, fresher/intern đã biết một ngôn ngữ lập trình và muốn làm REST API với Go.

Yêu cầu đầu vào:

- Nắm cú pháp Go cơ bản: struct, method, interface, slice/map, xử lý error, goroutine ở mức nhận biết — tham khảo A Tour of Go.
- Hiểu HTTP cơ bản: method, status code, header, JSON.
- Viết được câu SQL SELECT/INSERT/JOIN đơn giản.
- Sử dụng được Git, terminal, Docker ở mức chạy container có sẵn.

**Tài liệu tham khảo:**

- [A Tour of Go](https://go.dev/tour/)

### 1.3. Hai nhóm học: Nhóm A (Tầng A) và Nhóm B (Tầng A + B)

Mỗi bài học chia hai tầng kiến thức và bài tập; học viên được xếp vào một trong hai nhóm:

- **Tầng A** — mục 2 (Kiến thức nền tảng) và mục 5.1 (Bài tập Tầng A). Hoàn thành Tầng A là đủ để có RealWorld API chạy đúng đặc tả.
- **Tầng B** — mục 3 (Kiến thức nâng cao) và mục 5.2 (Bài tập Tầng B), tập trung vào hiệu năng, bảo mật, tính nhất quán dữ liệu và vận hành.

| Nhóm | Học tầng | Cách học trong mỗi bài |
|---|---|---|
| Nhóm A | Tầng A | Đọc kỹ mục 1–2, gõ lại từng đoạn code mẫu và làm đủ bài Tầng A; dành thời gian còn lại cho Học cùng AI và tự đánh giá. |
| Nhóm B | Tầng A + B | Đọc lướt Tầng A, làm nhanh bài Tầng A rồi học thêm mục 3 và làm bài Tầng B. |

> **Ghi nhớ:** Hai nhóm có cùng tổng thời lượng mỗi bài, ghi ở dòng "Thời lượng" đầu mỗi tài liệu bài học. Nên hoàn thành bài Tầng A trước rồi mới sang bài sau, vì các bài nối tiếp nhau trên cùng một mã nguồn.

### 1.4. Lộ trình 8 bài

| Bài | Chủ đề | Phần RealWorld thực hành | Thời lượng |
|---|---|---|---|
| Bài 1 | Setup môi trường – Làm quen Echo | Khung route | 420 phút |
| Bài 2 | CRUD cơ bản với Handler và Data Binding | GET articles, GET article, GET tags; POST/PUT/DELETE article | 420 phút |
| Bài 3 | Quan hệ Model & Data Transformation | Comments (GET, POST), GET profile | 420 phút |
| Bài 4 | Xác thực người dùng bằng JWT | POST users, POST login, GET/PUT user | 420 phút |
| Bài 5 | Middleware, Filtering & Pagination | Lọc, phân trang, GET feed | 280 phút |
| Bài 6 | Social Features – Like, Follow, Comment | Favorite, Follow, DELETE comment | 280 phút |
| Bài 7 | Testing & Optimization | Test, cache tags/feed | 280 phút |
| Bài 8 | Tổng kết – Build hoàn chỉnh RealWorld API | Toàn bộ 19 endpoint + Hurl | 420 phút |

### 1.5. Lịch học 7 ngày

| Ngày | Nội dung (7 giờ/ngày) |
|---|---|
| Ngày 1 | Bài 1: Setup môi trường – Làm quen Echo (420 phút) |
| Ngày 2 | Bài 2: CRUD cơ bản với Handler và Data Binding (420 phút) |
| Ngày 3 | Bài 3: Quan hệ Model & Data Transformation (420 phút) |
| Ngày 4 | Bài 4: Xác thực người dùng bằng JWT (420 phút) |
| Ngày 5 | Bài 5: Middleware, Filtering & Pagination (280 phút) + bắt đầu Bài 6 (140 phút) |
| Ngày 6 | Hoàn thành Bài 6: Social Features (140 phút) + Bài 7: Testing & Optimization (280 phút) |
| Ngày 7 | Bài 8: Tổng kết – Build hoàn chỉnh RealWorld API và nghiệm thu bằng bộ test Hurl (420 phút) |
| **Tổng** | **8 bài = 2.940 phút = 49 giờ** |

### 1.6. Cấu trúc một tài liệu bài học và cách học

Mọi tài liệu bài học dùng chung cấu trúc 7 mục, giúp học viên biết trước mình cần làm gì ở từng phần:

- **1. Mục tiêu** — năng lực đo được sau bài, chia Tầng A/Tầng B.
- **2. Kiến thức nền tảng (Tầng A)** và **3. Kiến thức nâng cao (Tầng B)** — lý thuyết kèm code mẫu, lỗi thường gặp và tài liệu tham khảo cuối mỗi tiểu mục.
- **4. Kiểm tra kiến thức nhanh** — 5 câu trắc nghiệm tình huống, làm trước khi thực hành.
- **5. Bài tập** trên case study RealWorld, mỗi bài có "Yêu cầu kiểm chứng" quan sát được.
- **6. Gợi ý Học cùng AI** — prompt mẫu để hiểu sâu và tự review, không để AI làm thay.
- **7. Tự đánh giá** — bảng tiêu chí đánh dấu khi đạt và câu hỏi tự luận.

Cách học hiệu quả:

- Đọc mục 1 và 4 trước để biết đích đến; làm quiz, câu nào chưa chắc thì đọc lại tiểu mục tương ứng.
- Bám tổng thời lượng ghi ở đầu mỗi bài; hết giờ thì ghi lại phần còn dở để bù vào buổi sau.
- Tự gõ code mẫu thay vì copy; chạy và quan sát log, đặc biệt log SQL của GORM.
- Commit Git sau mỗi bài tập với thông điệp rõ ràng (ví dụ `bai2: GET /api/articles`) để dễ quay lại.
- Chỉ đánh dấu tiêu chí ở mục 7 sau khi đã thực hiện đúng cách tự kiểm.

### 1.7. Tiêu chí hoàn thành học phần

| Nhóm | Điều kiện hoàn thành |
|---|---|
| Nhóm A (Tầng A) | Đạt toàn bộ tiêu chí Tầng A ở mục 7 của 8 bài; bộ test Hurl chính thức của RealWorld pass hết trên DB trống; có Swagger UI hoạt động. |
| Nhóm B (Tầng A + B) | Đạt điều kiện của Nhóm A và toàn bộ tiêu chí Tầng B; có integration test, không data race; ứng dụng chạy bằng docker compose và có pipeline CI. |

## 2. Case study RealWorld (Conduit)

Toàn bộ bài tập của học phần thực hiện trên một case study duy nhất. Phần này mô tả bối cảnh, phạm vi và các quy ước API mà học viên cần nắm trước khi viết dòng code đầu tiên.

### 2.1. RealWorld là gì

RealWorld là dự án mã nguồn mở được mệnh danh "the mother of all demo apps": cùng một ứng dụng thực tế được cài đặt bằng hàng trăm frontend và backend khác nhau, tất cả tuân theo một đặc tả API chung. Nhờ vậy, backend Go/Echo của học viên có thể ghép với bất kỳ frontend RealWorld nào (React, Vue, Angular...) và được kiểm bằng cùng một bộ test chính thức.

Lý do chọn RealWorld cho học phần: đủ phức tạp để có xác thực, quan hệ dữ liệu nhiều-nhiều, phân trang, phân quyền; nhưng đủ nhỏ để hoàn thành trong vài tuần; và có đặc tả rõ ràng để tự kiểm đúng/sai mà không phụ thuộc người chấm.

**Tài liệu tham khảo:**

- [RealWorld](https://github.com/gothinkster/realworld)
- [Đặc tả API chung](https://realworld-docs.netlify.app/specifications/backend/introduction/)

### 2.2. Ứng dụng Conduit và các tính năng

**Conduit** là một nền tảng blog kiểu Medium. Các tính năng chính:

- Đăng ký, đăng nhập, cập nhật hồ sơ cá nhân (username, email, bio, ảnh đại diện).
- Viết, sửa, xóa bài viết có gắn nhiều tag; mỗi bài có slug sinh từ tiêu đề.
- Xem danh sách bài viết toàn cục (Global Feed), lọc theo tag, tác giả, người đã thích; phân trang.
- Theo dõi (follow) tác giả và xem Your Feed gồm bài của những người đang theo dõi.
- Thích (favorite) bài viết, đếm lượt thích.
- Bình luận vào bài viết và xóa bình luận của chính mình.
- Xem danh sách tag phổ biến.

### 2.3. Vai trò của học viên và phạm vi

> **Bối cảnh và vai trò:** Học viên đóng vai backend developer của dự án Conduit. Đội frontend đã có giao diện hoàn chỉnh theo đặc tả RealWorld và đang dùng dữ liệu giả; nhiệm vụ của bạn là cung cấp backend thật bằng Go/Echo để frontend chuyển sang sử dụng.
>
> Phạm vi: chỉ backend (REST API + cơ sở dữ liệu + cache). Không làm giao diện. "Hợp đồng" giữa hai bên là đặc tả RealWorld — mọi tên field, status code, cấu trúc JSON phải khớp tuyệt đối.

Mỗi bài học tương ứng một mốc giao hàng: Bài 1 dựng khung, Bài 2–3 cung cấp API đọc/ghi dữ liệu, Bài 4 mở đăng ký/đăng nhập, Bài 5–6 hoàn thiện tính năng xã hội, Bài 7 đảm bảo chất lượng, Bài 8 nghiệm thu và bàn giao.

### 2.4. Mô hình dữ liệu

| Thực thể | Trường chính | Quan hệ |
|---|---|---|
| User | id, username (unique), email (unique), password (hash bcrypt), bio, image | Viết nhiều Article, Comment; follow nhiều User; favorite nhiều Article |
| Article | id, slug (unique), title, description, body, author_id, created_at, updated_at | Thuộc một User; có nhiều Comment; nhiều-nhiều với Tag |
| Comment | id, body, article_id, author_id, created_at | Thuộc một Article và một User |
| Tag | id, name (unique) | Nhiều-nhiều với Article qua article_tags |
| article_tags | article_id, tag_id (khóa chính kép) | Bảng trung gian Article–Tag |
| favorites | user_id, article_id (khóa chính kép) | Bảng trung gian User–Article |
| follows | follower_id, following_id (khóa chính kép) | Quan hệ tự tham chiếu User–User |

```text
users ──1:n── articles ──1:n── comments
  │              │
  │              └──n:n── tags         (article_tags)
  ├──n:n── articles  "favorite"        (favorites)
  └──n:n── users     "follow"          (follows)
```

### 2.5. Danh sách 19 endpoint

Đặc tả gồm 19 endpoint. Cột "Xác thực": Bắt buộc = thiếu token trả 401; Tùy chọn = khách vẫn gọi được, có token thì trả thêm trạng thái theo người xem (following, favorited). Chi tiết request/response xem RealWorld Backend Endpoints.

| # | Method | Endpoint | Xác thực | Bài |
|---|---|---|---|---|
| 1 | `POST` | `/api/users/login` | Không | 4 |
| 2 | `POST` | `/api/users` | Không | 4 |
| 3 | `GET` | `/api/user` | Bắt buộc | 4 |
| 4 | `PUT` | `/api/user` | Bắt buộc | 4 |
| 5 | `GET` | `/api/profiles/:username` | Tùy chọn | 3, 6 |
| 6 | `POST` | `/api/profiles/:username/follow` | Bắt buộc | 6 |
| 7 | `DELETE` | `/api/profiles/:username/follow` | Bắt buộc | 6 |
| 8 | `GET` | `/api/articles` | Tùy chọn | 2, 5 |
| 9 | `GET` | `/api/articles/feed` | Bắt buộc | 5 |
| 10 | `GET` | `/api/articles/:slug` | Tùy chọn | 2 |
| 11 | `POST` | `/api/articles` | Bắt buộc | 2, 4 |
| 12 | `PUT` | `/api/articles/:slug` | Bắt buộc | 2, 5 |
| 13 | `DELETE` | `/api/articles/:slug` | Bắt buộc | 2, 5 |
| 14 | `POST` | `/api/articles/:slug/comments` | Bắt buộc | 3, 4 |
| 15 | `GET` | `/api/articles/:slug/comments` | Tùy chọn | 3 |
| 16 | `DELETE` | `/api/articles/:slug/comments/:id` | Bắt buộc | 6 |
| 17 | `POST` | `/api/articles/:slug/favorite` | Bắt buộc | 6 |
| 18 | `DELETE` | `/api/articles/:slug/favorite` | Bắt buộc | 6 |
| 19 | `GET` | `/api/tags` | Không | 2, 7 |

**Tài liệu tham khảo:**

- [RealWorld Backend Endpoints](https://realworld-docs.netlify.app/specifications/backend/endpoints/)

### 2.6. Quy ước API cần tuân thủ

**Bọc dữ liệu bằng key gốc:**

Request và response luôn bọc trong một key gốc: `user`, `profile`, `article`, `articles` + `articlesCount`, `comment`, `comments`, `tags`. Tên field dùng camelCase. Xem API Response Format.

```json
{
  "article": {
    "slug": "how-to-train-your-dragon",
    "title": "How to train your dragon",
    "description": "Ever wonder how?",
    "body": "It takes a Jacobian",
    "tagList": ["dragons", "training"],
    "createdAt": "2016-02-18T03:22:56.637Z",
    "updatedAt": "2016-02-18T03:48:35.824Z",
    "favorited": false,
    "favoritesCount": 0,
    "author": {
      "username": "jake", "bio": "I work at statefarm",
      "image": "https://i.stack.imgur.com/xHWG8.jpg", "following": false
    }
  }
}
```

**Xác thực:**

Header `Authorization: Token <jwt>` — tiền tố là **Token**, không phải Bearer.

**Phân trang:**

`GET /api/articles` và `/api/articles/feed` nhận `limit` (mặc định 20) và `offset` (mặc định 0); `articlesCount` là tổng số bài khớp bộ lọc, không phải số bài trong trang. Danh sách rỗng trả `[]`, không trả `null`.

**Mã trạng thái và lỗi (theo bộ test chính thức):**

| Status | Khi nào | Ví dụ body |
|---|---|---|
| 200 / 201 | Thành công; 201 khi tạo mới (đăng ký, tạo bài, tạo comment) | `{"user": {...}}` |
| 204 | Xóa bài viết, xóa comment thành công | (không body) |
| 401 | Thiếu/sai/hết hạn token; đăng nhập sai | `{"errors":{"credentials":["invalid"]}}` |
| 403 | Đã đăng nhập nhưng không phải chủ tài nguyên | `{"errors":{"body":["forbidden"]}}` |
| 404 | Slug, username, comment không tồn tại | `{"errors":{"body":["not found"]}}` |
| 409 | Trùng email/username khi đăng ký hoặc cập nhật | `{"errors":{"email":["has already been taken"]}}` |
| 422 | Dữ liệu không hợp lệ (thiếu trường bắt buộc...) | `{"errors":{"title":["can't be blank"]}}` |

> **Lưu ý:** Trang tài liệu error-handling của RealWorld minh họa lỗi bằng key chung `body`, trong khi bộ test chính thức kiểm lỗi theo tên field và các mã 409/204. Khi hai nguồn lệch nhau, học phần thống nhất theo bộ test chính thức vì đó là tiêu chí nghiệm thu.

**Tài liệu tham khảo:**

- [API Response Format](https://realworld-docs.netlify.app/specifications/backend/api-response-format/)

### 2.7. Môi trường và công cụ

| Thành phần | Phiên bản / công cụ | Ghi chú |
|---|---|---|
| Ngôn ngữ | Go 1.25+ (khuyến nghị bản mới nhất) | Echo v5 yêu cầu tối thiểu Go 1.25 |
| Web framework | Echo v5 (`github.com/labstack/echo/v5`, bản mới nhất) | Tài liệu chính thức echo.labstack.com viết cho v5. Code Echo v4 trên mạng không dùng nguyên được (handler nhận `*echo.Context`, logger là `slog`) |
| ORM | GORM v2 + driver PostgreSQL | Có thể thay bằng MySQL 8 |
| Cơ sở dữ liệu | PostgreSQL 16 (Docker) | Dựng ở Bài 1 |
| Xác thực | echo-jwt v5, golang-jwt v5, bcrypt | Bài 4 |
| Cache | Redis 7 + go-redis v9 | Bài 7 |
| Kiểm thử | testing, httptest, testify, testcontainers-go, Hurl | Bài 7–8 |
| Tài liệu API | swag + echo-swagger v2 | Bài 8 |
| Công cụ khác | Docker, Git, curl/Postman, jq | Cài trước khi học |

```sh
docker run -d --name conduit-db -e POSTGRES_USER=conduit \
  -e POSTGRES_PASSWORD=secret -e POSTGRES_DB=conduit \
  -p 5432:5432 postgres:16
docker run -d --name conduit-redis -p 6379:6379 redis:7
```

### 2.8. Cấu trúc dự án đích

Cấu trúc dự án mà học viên sẽ có sau Bài 8 (dựng dần từ Bài 1):

```text
conduit/
├── cmd/
│   ├── api/main.go          # khởi tạo config, DB, Redis, Echo, route
│   └── seed/main.go         # sinh dữ liệu mẫu
├── internal/
│   ├── config/              # đọc biến môi trường (.env)
│   ├── models/              # User, Article, Comment, Tag, ...
│   ├── repository/          # truy vấn GORM, Scopes
│   ├── handlers/            # nhận request, trả JSON
│   ├── middleware/          # auth, optional auth, owner
│   ├── presenter/           # DTO + mapper theo format RealWorld
│   ├── service/             # cache, nghiệp vụ dùng chung
│   └── router/router.go
├── docs/                    # swagger sinh bởi swag
├── migrations/              # (Tầng B) golang-migrate
├── Dockerfile, docker-compose.yml, .env.example
└── go.mod, go.sum
```

### 2.9. Kiểm thử nghiệm thu

Nghiệm thu cuối học phần dùng bộ test API chính thức của RealWorld viết bằng Hurl. Bộ test chạy theo luồng thực tế (đăng ký → đăng nhập → bài viết → bình luận → favorite → follow → feed → xóa) và kiểm cả status code lẫn cấu trúc JSON. Học viên có thể chạy thử từ sớm để biết còn thiếu gì.

```sh
git clone https://github.com/gothinkster/realworld.git
cd realworld
HOST=http://localhost:8080 ./specs/api/run-api-tests-hurl.sh
```

> **Ghi nhớ:** Biến HOST không kèm /api vì các file test tự thêm tiền tố. Khi test fail, sửa code cho đúng đặc tả — không sửa file test. Vị trí script có thể thay đổi theo thời gian; nếu không thấy, xem README của repo RealWorld.

**Tài liệu tham khảo:**

- [Hurl](https://hurl.dev/)

## 3. Tài liệu tham khảo chung

Các nguồn chính dùng xuyên suốt học phần; tài liệu chuyên sâu cho từng chủ đề nằm ở mục "Tài liệu tham khảo" cuối mỗi tiểu mục trong các bài học.

- [Echo Framework – Documentation](https://echo.labstack.com/guide/quickstart/)
- [GORM – Documentation](https://gorm.io/docs/)
- [RealWorld – Backend Specs](https://realworld-docs.netlify.app/specifications/backend/introduction/)
- [RealWorld – GitHub repository](https://github.com/gothinkster/realworld)
- [A Tour of Go](https://go.dev/tour/)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go module layout](https://go.dev/doc/modules/layout)
