-- CASCADE chỉ bỏ khoá ngoại từ article_tags (DB cũ tạo bằng AutoMigrate), không xoá bảng đó.
DROP TABLE IF EXISTS tags CASCADE;
