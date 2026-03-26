# Pet Diary 接口 cURL 示例

> 说明：当前项目是前后端不分离的页面应用，实际接口响应主要是 **HTML 页面** 或 **302/303 重定向**。
> 为了便于联调与文档统一，下面同时给出：
> 1) 实际 cURL 请求示例
> 2) 返回参数的 JSON 格式示例（用于理解返回字段）

Base URL:

```text
http://localhost:8080
```

---

## 1. 获取首页

### 请求

```bash
curl -X GET "http://localhost:8080/"
```

### 请求参数

```json
{}
```

### 返回参数（JSON 示例）

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "title": "宠物日记",
    "pets": [
      {
        "id": 1,
        "name": "Mimi",
        "avatar_url": "",
        "bio": "可爱小猫"
      }
    ],
    "diaries": [
      {
        "id": 10,
        "pet_id": 1,
        "title": "今天很开心",
        "content": "和朋友去散步",
        "published_at": "2026-03-22T10:00:00+08:00"
      }
    ]
  }
}
```

---

## 2. 创建宠物

### 请求

```bash
curl -X POST "http://localhost:8080/pets" \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "name=Mimi&avatar_url=&bio=可爱小猫"
```

### 请求参数

```json
{
  "name": "Mimi",
  "avatar_url": "",
  "bio": "可爱小猫"
}
```

### 返回参数（JSON 示例）

```json
{
  "code": 0,
  "message": "created",
  "data": {
    "id": 1,
    "redirect_url": "/pets/1"
  }
}
```

---

## 3. 获取宠物主页

### 请求

```bash
curl -X GET "http://localhost:8080/pets/1"
```

### 请求参数

```json
{
  "id": 1
}
```

### 返回参数（JSON 示例）

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "pet": {
      "id": 1,
      "name": "Mimi",
      "avatar_url": "",
      "bio": "可爱小猫"
    },
    "diaries": [
      {
        "id": 10,
        "title": "今天很开心",
        "content": "和朋友去散步",
        "published_at": "2026-03-22T10:00:00+08:00"
      }
    ]
  }
}
```

---

## 4. 打开发布日记页

### 请求

```bash
curl -X GET "http://localhost:8080/pets/1/diaries/new"
```

### 请求参数

```json
{
  "id": 1
}
```

### 返回参数（JSON 示例）

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "pet": {
      "id": 1,
      "name": "Mimi"
    },
    "form": {
      "title_max_length": 100,
      "content_required": true,
      "tags_format": "逗号分隔"
    }
  }
}
```

---

## 5. 发布日记（不带图片）

### 请求

```bash
curl -X POST "http://localhost:8080/pets/1/diaries" \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "title=今天很开心&content=和朋友去散步&tags=开心,散步"
```

### 请求参数

```json
{
  "pet_id": 1,
  "title": "今天很开心",
  "content": "和朋友去散步",
  "tags": "开心,散步"
}
```

### 返回参数（JSON 示例）

```json
{
  "code": 0,
  "message": "created",
  "data": {
    "id": 10,
    "redirect_url": "/diaries/10"
  }
}
```

---

## 6. 发布日记（带多图上传）

### 请求

```bash
curl -X POST "http://localhost:8080/pets/1/diaries" \
  -F "title=今天去公园" \
  -F "content=拍了很多照片" \
  -F "tags=公园,拍照" \
  -F "images=@./a.jpg" \
  -F "images=@./b.png"
```

### 请求参数

```json
{
  "pet_id": 1,
  "title": "今天去公园",
  "content": "拍了很多照片",
  "tags": "公园,拍照",
  "images": ["a.jpg", "b.png"]
}
```

### 返回参数（JSON 示例）

```json
{
  "code": 0,
  "message": "created",
  "data": {
    "id": 11,
    "redirect_url": "/diaries/11",
    "image_urls": [
      "/uploads/1711111111111_x1y2z3.jpg",
      "/uploads/1711111112222_a9b8c7.png"
    ]
  }
}
```

---

## 7. 获取日记详情

### 请求

```bash
curl -X GET "http://localhost:8080/diaries/10"
```

### 请求参数

```json
{
  "id": 10
}
```

### 返回参数（JSON 示例）

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "id": 10,
    "pet": {
      "id": 1,
      "name": "Mimi"
    },
    "title": "今天很开心",
    "content": "和朋友去散步",
    "tags": ["开心", "散步"],
    "images": [
      "/uploads/1711111111111_x1y2z3.jpg"
    ],
    "comments": [
      {
        "id": 100,
        "from_pet_id": 2,
        "from_pet_name": "Kiki",
        "content": "写得真好",
        "created_at": "2026-03-22T10:30:00+08:00"
      }
    ]
  }
}
```

---

## 8. 新增评论

### 请求

```bash
curl -X POST "http://localhost:8080/diaries/10/comments" \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "from_pet_id=2&content=写得真好"
```

### 请求参数

```json
{
  "diary_id": 10,
  "from_pet_id": 2,
  "content": "写得真好"
}
```

### 返回参数（JSON 示例）

```json
{
  "code": 0,
  "message": "created",
  "data": {
    "id": 101,
    "redirect_url": "/diaries/10"
  }
}
```

---

## 9. 按标签查询日记

### 请求

```bash
curl -X GET "http://localhost:8080/tags/开心"
```

### 请求参数

```json
{
  "name": "开心"
}
```

### 返回参数（JSON 示例）

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "tag": "开心",
    "diaries": [
      {
        "id": 10,
        "pet_id": 1,
        "title": "今天很开心",
        "published_at": "2026-03-22T10:00:00+08:00"
      }
    ]
  }
}
```

---

## 常见错误返回（JSON 示例）

```json
{
  "code": 40001,
  "message": "invalid pet id",
  "data": null
}
```

```json
{
  "code": 40401,
  "message": "pet not found",
  "data": null
}
```

```json
{
  "code": 40002,
  "message": "file xxx.exe type is not allowed",
  "data": null
}
```
