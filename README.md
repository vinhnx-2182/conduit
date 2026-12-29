# Conduit

REST API backend cho ứng dụng blog Conduit theo đặc tả [RealWorld](https://github.com/gothinkster/realworld), viết bằng Go với Echo v5 và GORM — case study học phần Golang – Echo Framework.

Đã có API tag và bài viết (Bài 2).

## Tài liệu

- [Hồ sơ Case study RealWorld](docs/ho-so-case-study-realworld.md): giới thiệu học phần, mô hình dữ liệu, 19 endpoint, quy ước API
- [Lộ trình học](docs/lo-trinh-hoc.md): theo dõi tiến độ 8 bài
- `docs/anh/`: ảnh kết quả chạy lệnh của từng bài

## Chạy

Cần container `conduit-db` (mục 2.7 của hồ sơ) đang chạy.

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
