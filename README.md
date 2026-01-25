# 风火轮API 接口文档

欢迎使用 **风火轮** 项目 API 文档。本系统提供公司信息查询（天眼查数据）及特定信息查询服务。

## 基础信息

- **基础 URL**: `http://localhost:8080` (默认)
- **内容类型**: `application/json`
- **API 文档 (Swagger)**: `http://localhost:8080/swagger/index.html`

---
![demo](./docs/demo.png)
---

## 接口列表

### 1. 系统健康检查

用于确认服务端是否正常运行。

- **路径**: `/ping`
- **方法**: `GET`
- **cURL 示例**:
  ```bash
  curl -X GET http://localhost:8080/ping
  ```
- **响应示例**:
  ```json
  {
    "message": "pong"
  }
  ```

---

### 2. 企业信息查询 (天眼查)

根据公司名称获取详细的企业工商信息。

- **路径**: `/api/company`
- **方法**: `GET`
- **cURL 示例**:
  ```bash
  curl -G http://localhost:8080/api/company --data-urlencode "name=某某某科技有限公司"
  ```
- **请求参数**:
  | 参数名 | 类型 | 必选 | 说明 |
  | :--- | :--- | :--- | :--- |
  | `name` | string | 是 | 需要查询的公司完整名称 |

- **成功响应示例**:
  ```json
  {
    "status_code": 200,
    "data": {
      "name": "某某某科技有限公司",
      "business_id": "12345678",
      "email_address": ["example@domain.com"],
      "website_url": "http://www.example.com",
      "phone_number": "010-88888888",
      "office_address": "某某省某某市某某路88号",
      "registration_capital": "1000万人民币",
      "number_of_employees": "100-200人",
      "compliance_officer_representative": "张某某",
      "unified_social_credit_identifier": "91320100XXXXXXXXXX",
      "established_date": "2020-01-01",
      "industry": "信息技术服务业",
      "company_scale": "中型企业",
      "status": "存续",
      "introduction": "这里是公司的简介内容示例..."
    }
  }
  ```

- **错误响应**:
  - `400 Bad Request`: 查询参数为空。
  - `500 Internal Server Error`: 爬虫触发验证码、反爬限制或网络异常。

---

### 3. 统计/查询接口 (捉逃犯)

根据姓名或身份证号查询相关人员信息。

- **路径**: `/api/tongjifan`
- **方法**: `GET`
- **cURL 示例**:
  ```bash
  # 按身份证号查询
  curl -G http://localhost:8080/api/tongjifan --data-urlencode "id=11010119900101XXXX"

  # 按姓名查询
  curl -G http://localhost:8080/api/tongjifan --data-urlencode "name=张某某"

  # 组合查询
  curl -G http://localhost:8080/api/tongjifan \
      --data-urlencode "id=11010119900101XXXX" \
      --data-urlencode "name=张某某"
  ```
- **请求参数**:
  | 参数名 | 类型 | 必选 | 说明 |
  | :--- | :--- | :--- | :--- |
  | `id` | string | 否 | 身份证号码 (需符合校验规则) |
  | `name` | string | 否 | 人员姓名 |

  > **注**: `id` 和 `name` 至少需要提供一个。

- **成功响应示例**:
  ```json
  {
    "status_code": 200,
    "data": [
      {
        "id": 0,
        "identity_number": "11010119900101XXXX",
        "identity_region": "某某省某某市",
        "name": "张某某",
        "level": "某级通缉令",
        "gender": "男/女"
      }
    ]
  }
  ```

- **错误响应**:
  - `400 Bad Request`: 参数均为空或身份证格式不合法。
  - `500 Internal Server Error`: 后端数据抓取解析失败。

### 4. API 文档 (Swagger)

项目集成了 Swagger，提供交互式的 API 文档说明。

- **文档地址**: `http://localhost:8080/swagger/index.html`
- **功能**: 查看接口详情、参数说明、响应模型，并可直接在线发起请求测试。

---

## 开发与调试

1. **依赖安装**:
   ```bash
   go mod tidy
   ```

2. **启动服务**:
   ```bash
   go run cmd/main.go
   ```

3. **生成 API 文档**:
   项目使用 [swag](https://github.com/swaggo/swag) 生成接口文档。若修改了接口注释，请运行：
   ```bash
   swag init -g cmd/main.go --output docs
   ```

4. **配置文件**:
   配置项位于 `internal/config/configs.yaml`，包括服务器端口、数据库连接及爬虫相关设置。

---

## 注意事项

- **反爬机制**: 天眼查接口具有较强的反爬措施。若频繁请求，可能会触发验证码或封禁 IP。
- **数据延迟**: 查询结果均为实时抓取，受限于源站响应速度。
- **安全性**: 生产环境下请务必配置合适的 CORS 策略及请求频率限制。
