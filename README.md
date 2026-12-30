# Conduit

REST API backend cho ứng dụng blog Conduit theo đặc tả [RealWorld](https://github.com/gothinkster/realworld), viết bằng Go với Echo v5 và GORM — case study học phần Golang – Echo Framework.

Đã có API tag, bài viết (Bài 2), bình luận và profile (Bài 3).

## Tài liệu

- [Hồ sơ Case study RealWorld](docs/ho-so-case-study-realworld.md): giới thiệu học phần, mô hình dữ liệu, 19 endpoint, quy ước API
- [Lộ trình học](docs/lo-trinh-hoc.md): theo dõi tiến độ 8 bài
- `docs/anh/`: ảnh kết quả chạy lệnh của từng bài

## Chạy

Cần container `conduit-db` (mục 2.7 của hồ sơ) đang chạy.

Bảng `users` và `tags` do [golang-migrate](https://github.com/golang-migrate/migrate) tạo, chạy migration trước khi chạy API:

```bash
go install -tags postgres github.com/golang-migrate/migrate/v4/cmd/migrate@latest
migrate -path migrations -database 'postgres://conduit:secret@localhost:5432/conduit?sslmode=disable' up
```

Biến môi trường: `ADDR`, `DATABASE_URL`, `DB_MAX_OPEN_CONNS` (10), `DB_MAX_IDLE_CONNS` (5), `DB_CONN_MAX_LIFETIME` (30m).

```bash
go run ./cmd/api
```

## Lệnh kiểm chứng

```bash
curl -s localhost:8080/api/tags | jq
```

Kết quả Bài 2 (commit 4912078):

![curl -s localhost:8080/api/tags | jq ở Bài 2](docs/anh/bai2-01-get-tags.png)

![curl -s localhost:8080/api/tags | jq sau TRUNCATE tags ở Bài 2](docs/anh/bai2-02-get-tags-rong.png)

```bash
go run ./cmd/seed
curl -s localhost:8080/api/articles | jq
curl -s -w '%{http_code}\n' localhost:8080/api/articles/lam-quen-echo
```

Kết quả Bài 2 (commit 21ccfe3):

![curl -s localhost:8080/api/articles | jq ở Bài 2](docs/anh/bai2-03-get-articles.png)

![curl -s localhost:8080/api/articles/:slug ở Bài 2](docs/anh/bai2-04-get-article.png)

```bash
curl -H 'Content-Type: application/json' -d '{"article":{...}}' localhost:8080/api/articles
curl -X PUT -H 'Content-Type: application/json' -d '{"article":{"body":"..."}}' localhost:8080/api/articles/<slug>
curl -X DELETE localhost:8080/api/articles/<slug>
```

Kết quả Bài 2 (commit ffe0707):

![curl POST và PUT /api/articles ở Bài 2](docs/anh/bai2-05-post-put-article.png)

![curl DELETE và JSON sai cú pháp ở Bài 2](docs/anh/bai2-06-delete-article.png)

```bash
curl -H 'Content-Type: application/json' -d '{"article":{"description":"d"}}' localhost:8080/api/articles
curl localhost:8080/api/articles/khong-ton-tai
```

Kết quả Bài 2 (commit 9d90235):

![curl lỗi 422 và 404 ở Bài 2](docs/anh/bai2-07-loi-422-404.png)

![curl lỗi 500 khi tắt conduit-db ở Bài 2](docs/anh/bai2-08-loi-500.png)

## Chống ghi đè dữ liệu khi bind (PUT /api/articles/:slug)

Request thử: `PUT /api/articles/a` với body `{"article":{"slug":"b","id":999,"body":"ghi de"}}`, rồi thêm một lần với `"slug":"c"`.

- **Trước:** handler bind body đè thẳng lên model `Article`, nên `id` và `slug` do client quyết định. Request với `slug: "b"` trả 500 vì trùng slug; request với `slug: "c"` trả 200 và chèn thêm bài có `id` 999.
- **Sau:** bài cần sửa chỉ xác định bằng slug trên path; body bind vào DTO không có `id`, `slug`, `author`. Cả hai request chỉ đổi `body` của bài `a`.

Trước khi sửa (commit 9d90235):

![PUT /api/articles/a trước khi sửa](docs/anh/bai2-09-ghi-de-truoc.png)

Sau khi sửa (commit 7ec36ab):

![PUT /api/articles/a sau khi sửa](docs/anh/bai2-10-ghi-de-sau.png)

```bash
curl -i localhost:8080/api/ping
```

Kết quả Bài 1 (commit 9f6e671):

![curl -i localhost:8080/api/ping ở Bài 1](docs/anh/bai1-01-ping.png)

```bash
docker exec conduit-db psql -U conduit -c "\dt"
docker exec conduit-db psql -U conduit -c "\d users"
```

Kết quả Bài 1 (commit 6ad24d0):

![psql \dt và \d users ở Bài 1](docs/anh/bai1-02-bang.png)

```bash
curl -i localhost:8080/api/articles/abc
curl -i localhost:8080/api/unknown
curl -i -X POST localhost:8080/api/users
```

Kết quả Bài 1 (commit 05ad66d). `GET /api/articles`, `/api/articles/:slug` và `/api/tags` đã làm thật ở Bài 2 nên không còn trả 501.

![Danh sách route in khi khởi động ở Bài 1](docs/anh/bai1-03-route.png)

![curl route thật, route lạ và route stub ở Bài 1](docs/anh/bai1-04-khung-route.png)

```bash
curl -i localhost:8080/api/panic
curl -i localhost:8080/api/sleep   # nhấn Ctrl+C ở cửa sổ server khi request đang chạy
```

Kết quả Bài 1 (commit 5ace3a1). `/api/panic` và `/api/sleep` là route tạm, đã gỡ sau khi kiểm chứng. Ctrl+C được gửi bằng một script gọi `GenerateConsoleCtrlEvent`.

![curl route panic và dấu / ở cuối ở Bài 1](docs/anh/bai1-05-recover.png)

![Graceful shutdown khi nhấn Ctrl+C ở Bài 1](docs/anh/bai1-06-graceful-shutdown.png)

```bash
migrate -path migrations -database "$DATABASE_URL" down 1
curl -s --parallel --parallel-max 20 -o NUL -w '%{http_code}\n' 'http://localhost:8080/api/articles?i=[1-8000]'
```

Kết quả Bài 1 (commit 45c0883), API chạy với `DB_MAX_OPEN_CONNS=5`:

![migrate up, down 1, up và bảng schema_migrations ở Bài 1](docs/anh/bai1-07-migrate.png)

![Số kết nối database khi chạy tải ở Bài 1](docs/anh/bai1-08-connection-pool.png)

```bash
docker exec conduit-db createdb -U conduit conduit_bai3
export DATABASE_URL='postgres://conduit:secret@localhost:5432/conduit_bai3?sslmode=disable'
migrate -path migrations -database "$DATABASE_URL" up
go run ./cmd/seed
docker exec conduit-db psql -U conduit -d conduit_bai3 -c "\d articles"
docker exec conduit-db psql -U conduit -d conduit_bai3 -c "\d article_tags"
docker exec conduit-db psql -U conduit -d conduit_bai3 -c "SELECT count(*) FROM article_tags"
```

Kết quả Bài 3 (commit 7da76f8), chạy trên database mới `conduit_bai3`. Seed tạo 5 liên kết bài viết – tag:

![migrate, seed và \d articles ở Bài 3](docs/anh/bai3-01-khoa-ngoai-articles.png)

![\d article_tags và số dòng của article_tags ở Bài 3](docs/anh/bai3-02-article-tags.png)

Từ commit này `article_tags` có khoá ngoại tới `tags`. Chạy `migrate ... down 1` khi đã có bài gắn tag sẽ xoá bảng `tags` nhưng giữ lại các dòng trong `article_tags`, nên lần chạy API hoặc seed sau đó báo lỗi `fk_article_tags_tag`; cần xoá các dòng này (`TRUNCATE article_tags`) trước khi chạy lại.

```bash
curl -s localhost:8080/api/articles/lam-quen-echo | jq
curl -s localhost:8080/api/articles | jq '.. | .password? // empty'
docker exec conduit-db psql -U conduit -d conduit_bai3 -c "SELECT * FROM tags WHERE name = 'go'"
```

Kết quả Bài 3 (commit 32373c5). Bài tạo qua `POST /api/articles` có `author` là `null` cho tới khi gắn xác thực ở Bài 4:

![curl article kèm author và tagList ở Bài 3](docs/anh/bai3-03-author-taglist.png)

![Tạo hai bài cùng tag go và kiểm tra password, email ở Bài 3](docs/anh/bai3-04-tag-khong-trung.png)

```bash
curl -H 'X-Debug-User: anna' -H 'Content-Type: application/json' -d '{"comment":{"body":"Comment moi"}}' localhost:8080/api/articles/hoc-go-co-ban/comments
curl -s localhost:8080/api/articles/hoc-go-co-ban/comments | jq -c '.comments[]'
curl localhost:8080/api/profiles/jake
curl localhost:8080/api/profiles/nobody
```

Kết quả Bài 3 (commit 5890177). `X-Debug-User` là header tạm để chọn tác giả comment, thay bằng JWT ở Bài 4:

![curl GET và POST comments ở Bài 3](docs/anh/bai3-05-comments.png)

![curl GET profile và các lỗi 404, 401 ở Bài 3](docs/anh/bai3-06-profile-va-404.png)

## So sánh cách nạp author và tag (GET /api/articles)

Đo trên database `conduit_n1` có 20 bài, 2 tác giả, 39 liên kết tag, tại commit 1cc3255. Commit này tạm thêm biến `ARTICLE_LOAD` để chọn cách nạp và `LOG_SQL` để bật GORM Logger mức Info; cả hai đã gỡ sau khi đo. Ba cách trả về cùng một JSON. Thời gian đo bằng 300 request tuần tự cho mỗi cách, tắt log SQL.

| Cách nạp | Câu lấy bài và tác giả | Câu lấy tag | Tổng số câu SQL | Trung vị | p95 |
|---|---|---|---|---|---|
| Không Preload (N+1) | 21 (1 `articles` + 20 `users`) | 20 | 41 | 11,3 ms | 19,6 ms |
| `Preload("Author")` | 2 | 2 | 4 | 1,5 ms | 2,2 ms |
| `Joins("Author")` | 1 | 2 | 3 | 1,3 ms | 2,0 ms |

Tag là quan hệ nhiều-nhiều nên cả Preload lẫn Joins đều cần thêm 2 câu (`article_tags`, `tags`). Code giữ `Preload("Author")`: chênh lệch với Joins chỉ 0,2 ms, còn Joins buộc mọi điều kiện lọc và sắp xếp phải ghi rõ tên bảng (`articles.created_at`) vì hai bảng trùng tên cột.

![Đếm số câu SQL của ba cách nạp ở Bài 3](docs/anh/bai3-07-dem-cau-sql.png)

![Thời gian phản hồi của ba cách nạp ở Bài 3](docs/anh/bai3-08-thoi-gian.png)

## Tạo bài và tag trong một transaction

`TestCreateWithTagsRollback` lưu bài thứ hai trùng slug với bài đầu, kèm một tag chưa có. Tag được tạo trước, sau đó lưu bài lỗi; transaction huỷ cả hai nên số dòng của `tags` và `article_tags` không đổi. Test cần PostgreSQL thật, không đặt `TEST_DATABASE_URL` thì bỏ qua:

```bash
export TEST_DATABASE_URL='postgres://conduit:secret@localhost:5432/conduit_bai3?sslmode=disable'
go test ./internal/repository -run TestCreateWithTagsRollback -count=1 -v
```

Kết quả Bài 3 (commit ba9fe4a):

![Số dòng tags và article_tags trước và sau lỗi trùng slug ở Bài 3](docs/anh/bai3-09-rollback-tag.png)
