# Conduit

REST API backend cho ứng dụng blog Conduit theo đặc tả [RealWorld](https://github.com/gothinkster/realworld), viết bằng Go với Echo v5 và GORM — case study học phần Golang – Echo Framework.

Đã có `GET /api/tags` (Bài 2).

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
