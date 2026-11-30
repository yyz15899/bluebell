# bluebell 前端 (Vue 3)

适配 bluebell Go 后端的论坛前端页面:登录注册、帖子列表(最新/热榜/社区筛选/分页)、
发帖、帖子详情(编辑/删除/点赞)、WebSocket 聊天室。

技术栈:Vue 3(`<script setup>`)+ Vue Router + Vite,无其他依赖,接口用原生 `fetch`。

## 运行方式

前提:MySQL(3306)、Redis(6379)、bluebell 后端(8080)都已启动。

```bash
cd frontend
npm install     # 首次运行装依赖
npm run dev     # 启动开发服务器
```

浏览器打开 **http://localhost:5173**

> 开发服务器在 `vite.config.js` 里配置了代理:所有 `/api` 请求(含 websocket)
> 转发到 `http://127.0.0.1:8080`,所以前端不受跨域(CORS)限制,后端代码不用改。

## 目录结构

```
frontend/
├── vite.config.js        # 代理配置(/api → 8080,websocket 去掉 Origin 头)
├── index.html
└── src/
    ├── main.js           # 入口
    ├── api.js            # fetch 封装:统一响应 {code,msg,data} 判定、token 管理、大整数 ID 处理
    ├── router.js         # 路由 + 登录守卫
    ├── toast.js          # 轻提示
    ├── style.css         # 全部样式
    └── views/
        ├── SignIn.vue    # 登录 / 注册
        ├── PostList.vue  # 帖子列表(首页)
        ├── PostDetail.vue# 帖子详情(编辑/删除/点赞)
        ├── PostCreate.vue# 发帖
        └── Chat.vue      # WebSocket 聊天室
```

## 两个重要的坑(已处理,供学习参考)

1. **雪花 ID 精度丢失**:后端 post_id/userid 是 int64 雪花 ID,超过了 JS
   `Number.MAX_SAFE_INTEGER`(2^53),`JSON.parse` 会丢掉末几位,导致"查详情/点赞"
   查错帖子。`src/api.js` 里先用正则把响应中的 `post_id/author_id/userid/uid` 捕获成
   字符串再解析;点赞接口的请求体用手工拼 JSON 的方式保证数字原样发送。

2. **WebSocket 的 Origin 校验**:后端 `coder/websocket` 的 Accept 会校验 Origin 头,
   浏览器带来的 `Origin: http://localhost:5173` 和后端 Host 不一致会被拒(403)。
   `vite.config.js` 在 `proxyReqWs` 事件里把 Origin 头移除后再转发,后端不用改。

## 后端接口对应关系

| 页面 | 接口 |
| --- | --- |
| 注册/登录 | `POST /api/v1/signup` `POST /api/v1/signin` |
| 退出登录 | `GET /api/v1/signout` |
| 社区列表 | `GET /api/v1/community` |
| 帖子列表/热榜 | `GET /api/v1/posts` `GET /api/v1/posts/hot` |
| 发帖/详情/改/删 | `POST /api/v1/post` `GET/PATCH/DELETE /api/v1/post/:postid` |
| 点赞 | `POST /api/v1/like` `{post_id, direction: 1\|-1}` |
| 聊天室 | `GET /api/v1/ws?token=xxx`(WebSocket,`{msg:"..."}` 进,广播 `{uid,username,msg,send_time}`) |

认证方式:登录后 token 存 localStorage,请求带 `Authorization: Bearer <token>`;
websocket 用 query 参数 `?token=` 传递。
