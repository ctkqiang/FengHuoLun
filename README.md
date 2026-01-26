# 风火轮-多源情报集成系统

<p align="center">
  <img src="./static/logo.png" width="200" height="200" alt="logo">
</p>

**风火轮** 是一个基于 Go 语言开发的高性能、多源情报集成与自动化查询系统。它旨在通过统一 architectural API 接口，高效地整合来自商业、社会安全等多个渠道的数据，为用户提供一站式的情报中枢服务。

### 项目愿景
在海量信息的时代，获取准确数据往往需要跨越多个平台。**风火轮** 的核心价值在于：
- **打破信息孤岛**：将散落在不同源头的数据进行标准化整合。
- **极致查询效率**：利用 Go 语言的并发优势，实现快速的数据检索。
- **自动化持久化**：不仅是查询工具，更是情报仓库，支持海量数据的自动化入库与更新。

### 核心功能
1.  **商业情报中心 (TianYanCha)**：对接主流商业数据源，深度解析企业工商、股权、风险等 360 度画像。
2. **社会安全雷达 (Zhuo Tao Fan)**：自动化监控特定社会安全信息源，支持人员背景快速核查。
3.  **诈骗核查中心 (Cha Hao Ba)**：对接号码安全数据库，实时核查手机号诈骗标记与归属地信息。
4.  **证券期货失信查询 (CSRC)**：实时对接证监会失信查询系统，检索证券期货市场的失信被执行人详细记录。
5.  **情报自动仓储**：内置 GORM 持久化引擎，支持 SQLite/MySQL 双模切换，实现数据的“即查即存、自动更新”。
6.  **标准化接口服务**：全量支持 OpenAPI/Swagger 规范，提供即插即用的交互式文档。

### 技术栈
- **核心框架**: [Gin](https://github.com/gin-gonic/gin) (高性能 HTTP Web 框架)
- **持久化层**: [GORM](https://gorm.io/) (支持自动迁移、关联查询及 Upsert 逻辑)
- **文档引擎**: [Swag](https://github.com/swaggo/swag) (自动生成 OpenAPI 2.0 文档)
- **并发控制**: Go Goroutines & Channels (实现异步持久化，确保查询零延迟)

---
![web_demo](./docs/web_demo.png)
---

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
---

### 4. 手机号诈骗核查 (查号吧)

根据手机号码查询相关的诈骗标记、归属地及运营商信息。

- **路径**: `/api/scamcheck`
- **方法**: `GET`
- **cURL 示例**:
  ```bash
  curl -G http://localhost:8080/api/scamcheck --data-urlencode "phone=13800138000"
  ```
- **请求参数**:
  | 参数名 | 类型 | 必选 | 说明 |
  | :--- | :--- | :--- | :--- |
  | `phone` | string | 是 | 需要查询的手机号码 |

- **成功响应示例**:
  ```json
  {
    "county_code": "CN",
    "province_code": "广东",
    "city_code": "深圳",
    "AreaCode": "0755",
    "result": "正常号码",
    "phone_number": "13800138000",
    "operator": "中国移动"
  }
  ```

- **错误响应**:
  - `400 Bad Request`: 手机号参数为空。
  - `500 Internal Server Error`: 第三方服务调用失败。

---

### 5. 证券期货市场失信查询 (证监会)

根据姓名或身份证号查询证监会发布的失信人员（老赖）详细信息。

- **路径**: `/api/laolai`
- **方法**: `GET`
- **cURL 示例**:
  ```bash
  curl -G http://localhost:8080/api/laolai --data-urlencode "name=张三"
  ```
- **请求参数**:
  | 参数名 | 类型 | 必选 | 说明 |
  | :--- | :--- | :--- | :--- |
  | `name` | string | 是 | 需要查询的人员姓名或身份证号 |

- **成功响应示例**:
  ```json
  [
    {
      "id": 1,
      "name": "张三",
      "card_number": "11010119900101XXXX",
      "publish_date": "2023-01-01",
      "record_title": "关于对张三采取限制消费措施的决定",
      "remark": "违反财产报告制度"
    }
  ]
  ```

- **错误响应**:
  - `400 Bad Request`: 查询参数(name)为空。
  - `500 Internal Server Error`: 服务器内部错误或 API 调用失败。

### 6. API 文档 (Swagger)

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

---
 
### 🌐 全球捐赠通道

#### 国内用户

<div align="center" style="margin: 40px 0">

<div align="center">
<table>
<tr>
<td align="center" width="300">
<img src="https://github.com/ctkqiang/ctkqiang/blob/main/assets/IMG_9863.jpg?raw=true" width="200" />
<br />
<strong>🔵 支付宝</strong>（小企鹅在收金币哟~）
</td>
<td align="center" width="300">
<img src="https://github.com/ctkqiang/ctkqiang/blob/main/assets/IMG_9859.JPG?raw=true" width="200" />
<br />
<strong>🟢 微信支付</strong>（小绿龙在收金币哟~）
</td>
</tr>
</table>
</div>
</div>

#### 国际用户

<div align="center" style="margin: 40px 0">
  <a href="https://qr.alipay.com/fkx19369scgxdrkv8mxso92" target="_blank">
    <img src="https://img.shields.io/badge/Alipay-全球支付-00A1E9?style=flat-square&logo=alipay&logoColor=white&labelColor=008CD7">
  </a>
  
  <a href="https://ko-fi.com/F1F5VCZJU" target="_blank">
    <img src="https://img.shields.io/badge/Ko--fi-买杯咖啡-FF5E5B?style=flat-square&logo=ko-fi&logoColor=white">
  </a>
  
  <a href="https://donate.stripe.com/00gg2nefu6TK1LqeUY" target="_blank">
    <img src="https://img.shields.io/badge/Stripe-企业级支付-626CD9?style=flat-square&logo=stripe&logoColor=white">
  </a>
</div>

---

### 📌 开发者社交图谱

#### 技术交流

<div align="center" style="margin: 20px 0">
  <a href="https://github.com/ctkqiang" target="_blank">
    <img src="https://img.shields.io/badge/GitHub-开源仓库-181717?style=for-the-badge&logo=github">
  </a>
  
  <a href="https://stackoverflow.com/users/10758321/%e9%92%9f%e6%99%ba%e5%bc%ba" target="_blank">
    <img src="https://img.shields.io/badge/Stack_Overflow-技术问答-F58025?style=for-the-badge&logo=stackoverflow">
  </a>
  
  <a href="https://www.linkedin.com/in/ctkqiang/" target="_blank">
    <img src="https://img.shields.io/badge/LinkedIn-职业网络-0A66C2?style=for-the-badge&logo=linkedin">
  </a>
</div>

#### 社交互动

<div align="center" style="margin: 20px 0">
  <a href="https://www.instagram.com/ctkqiang" target="_blank">
    <img src="https://img.shields.io/badge/Instagram-生活瞬间-E4405F?style=for-the-badge&logo=instagram">
  </a>
  
  <a href="https://twitch.tv/ctkqiang" target="_blank">
    <img src="https://img.shields.io/badge/Twitch-技术直播-9146FF?style=for-the-badge&logo=twitch">
  </a>
  
  <a href="https://github.com/ctkqiang/ctkqiang/blob/main/assets/IMG_9245.JPG?raw=true" target="_blank">
    <img src="https://img.shields.io/badge/微信公众号-钟智强-07C160?style=for-the-badge&logo=wechat">
  </a>
</div>