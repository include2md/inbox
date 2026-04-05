# natsws-demo 簡要整理

## 1) natsws-demo 是怎麼接到後端事件

- 前端訂閱 subject：`<namespace>.user.<user_id>.inbox.>`
- 在 demo 預設值下，等同訂閱：`TW.XX.user.u123.inbox.>`
- 所有符合這個 subject 的訊息都會顯示在 Events 面板。
- `Unread` 數字只會在收到 `...inbox.unread.changed` 時更新。

### 目前會被後端推送到這條訂閱的事件

- `<namespace>.user.<user_id>.inbox.message.inserted`
- `<namespace>.user.<user_id>.inbox.message.updated`
- `<namespace>.user.<user_id>.inbox.message.deleted`
- `<namespace>.user.<user_id>.inbox.unread.changed`

## 2) 目前用到的 NATS subjects（整理）

### 2.1 事件入口（寫入 JetStream）

- `<namespace>.inbox.message.inserted`
- `<namespace>.inbox.message.read`
- `<namespace>.inbox.message.deleted`
- Stream 設定目前收：`<namespace>.inbox.message.>`

### 2.2 Command（request/reply）

- `<namespace>.inbox.command.list`
- `<namespace>.inbox.command.get`
- `<namespace>.inbox.command.create`
- `<namespace>.inbox.command.read`
- `<namespace>.inbox.command.delete`

### 2.3 後端推送（給前端即時訂閱）

- `<namespace>.user.<user_id>.inbox.message.inserted`
- `<namespace>.user.<user_id>.inbox.message.updated`
- `<namespace>.user.<user_id>.inbox.message.deleted`
- `<namespace>.user.<user_id>.inbox.unread.changed`

## 3) DB Schema（MongoDB）

- DB 名稱：由 `INBOX_MONGO_DB` 設定（預設 `inbox`）
- Collection：`inbox_messages`

### 3.1 文件欄位

- `message_id` (string)
- `user_id` (string)
- `title` (string)
- `description` (string)
- `category` (string)
- `box` (string)
- `status` (string, 目前使用 `unread` / `read`)
- `is_deleted` (bool)
- `created_at` (datetime)
- `updated_at` (datetime)
- `read_at` (datetime, optional)
- `deleted_at` (datetime, optional)

### 3.2 Index

- unique index: `{ message_id: 1 }`
- query/sort index: `{ user_id: 1, created_at: -1 }`

## 4) Redis Schema（unread cache）

- Key 格式：`inbox:unread:<user_id>`
- Value 型態：整數（字串形式存放）
- 用途：快取每個 user 的 unread 計數

### 4.1 目前操作

- `GET inbox:unread:<user_id>`
- `INCR inbox:unread:<user_id>`
- `DECR inbox:unread:<user_id>`
- `SET inbox:unread:<user_id> <count>`
