# Sheep Manager --- 数据库设计报告

**版本：** V1.0\
**文档状态：** 数据库设计基线\
**产品类型：** 自托管、移动端优先的羊群管理 Web 应用\
**目标规模：** 1～50 只羊

------------------------------------------------------------------------

## 1. 数据库设计目标

数据库需要支持以下核心业务：

1.  每只羊拥有永久、唯一的身份标识。
2.  每只羊可以拥有多张照片，并保留照片历史。
3.  一只母羊可以有多次独立繁殖记录。
4.  配种后自动计算预产期，支持待确认和已确认状态。
5.  每次生产可以关联多只新生小羊。
6.  羊只生命周期结束后，历史档案和繁殖数据仍然完整。

### 1.1 核心设计原则

-   使用关系型数据库。
-   内部主键与业务编号分离。
-   繁殖记录不直接存放在羊只基本信息表中。
-   生产记录不直接存放在繁殖记录表中。
-   图片文件与数据库分离。
-   通过外键保证数据关联完整性。
-   通过事务保证生产登记和小羊建档的一致性。
-   重要状态变更保留历史记录。
-   不物理删除有业务历史的羊只。

## 2. 数据库技术选型

建议 V1.0 采用 PostgreSQL。

  项目         方案
  ------------ ------------------------
  数据库       PostgreSQL
  主键         UUID
  日期类型     DATE
  时间类型     TIMESTAMPTZ
  业务编号     自动递增序列
  图片存储     文件系统 / S3 兼容存储
  数据完整性   外键、唯一约束、CHECK
  数据访问     ORM 或 SQL Repository

选择 PostgreSQL 的原因：

-   支持完善的关系约束。
-   支持事务和并发安全。
-   支持部分唯一索引。
-   支持 JSONB 扩展字段。
-   后续增加多用户和多养殖场时不需要更换数据库。

当前只有 1～50
只羊，数据库设计应优先保证数据正确性，而不是过早优化性能。

## 3. 数据库整体结构

V1.0 建议使用 10 张核心及系统表。

  表名                     用途
  ------------------------ ------------------------
  `sheep`                  羊只基本档案
  `sheep_photos`           羊只照片及历史
  `breeding_records`       配种和繁殖记录
  `birth_records`          生产记录
  `birth_lambs`            每胎小羊明细及出生结果
  `sheep_status_history`   羊只状态变更历史
  `due_date_history`       预产期调整历史
  `audit_logs`             重要操作审计
  `app_settings`           系统配置
  `users`                  用户登录认证

其中 `birth_lambs` 负责连接生产记录和新生小羊档案。

## 4. ER 关系设计

``` mermaid
erDiagram
    SHEEP ||--o{ SHEEP_PHOTOS : has
    SHEEP ||--o{ BREEDING_RECORDS : participates
    SHEEP ||--o{ BIRTH_RECORDS : gives_birth
    BREEDING_RECORDS ||--o| BIRTH_RECORDS : produces
    BIRTH_RECORDS ||--|{ BIRTH_LAMBS : contains
    SHEEP ||--o{ BIRTH_LAMBS : born_as
    SHEEP ||--o{ SHEEP_STATUS_HISTORY : tracks
    USERS ||--o{ AUDIT_LOGS : creates

    SHEEP {
        uuid id PK
        varchar sheep_code UK
        varchar name
        varchar sex
        date birth_date
        varchar status
        text notes
    }

    SHEEP_PHOTOS {
        uuid id PK
        uuid sheep_id FK
        varchar storage_key
        boolean is_current
        timestamptz uploaded_at
    }

    BREEDING_RECORDS {
        uuid id PK
        uuid sheep_id FK
        date mating_date
        int gestation_days
        date calculated_due_date
        date due_date
        varchar status
    }

    BIRTH_RECORDS {
        uuid id PK
        uuid breeding_record_id FK
        uuid sheep_id FK
        date actual_birth_date
        text notes
    }

    BIRTH_LAMBS {
        uuid id PK
        uuid birth_record_id FK
        uuid lamb_sheep_id FK
        varchar sex
        varchar outcome
    }

    SHEEP_STATUS_HISTORY {
        uuid id PK
        uuid sheep_id FK
        varchar previous_status
        varchar new_status
        date changed_at
    }

    USERS {
        uuid id PK
        varchar username UK
        varchar password_hash
    }

    AUDIT_LOGS {
        uuid id PK
        uuid user_id FK
        varchar action
        varchar entity_type
        uuid entity_id
    }
```

关系说明：

-   一只羊可以有多张照片。
-   一只母羊可以有多条繁殖记录。
-   一条繁殖记录最多对应一条生产记录。
-   一条生产记录对应多只小羊。
-   每只存活小羊可以创建独立羊只档案。
-   每只羊可以有多条状态变更历史。

## 5. 数据表详细设计

### 5.1 `sheep` --- 羊只基本档案

这是系统最核心的主表。

  字段           类型           约束               说明
  -------------- -------------- ------------------ --------------
  `id`           UUID           PK                 内部主键
  `sheep_code`   VARCHAR(32)    UNIQUE, NOT NULL   自动编号
  `name`         VARCHAR(100)   NULL               羊只名称
  `sex`          VARCHAR(16)    NOT NULL           性别
  `birth_date`   DATE           NULL               出生日期
  `status`       VARCHAR(20)    NOT NULL           生命周期状态
  `notes`        TEXT           NULL               备注
  `created_at`   TIMESTAMPTZ    NOT NULL           创建时间
  `updated_at`   TIMESTAMPTZ    NOT NULL           更新时间

性别枚举：

-   `male`：公羊
-   `female`：母羊
-   `unknown`：未知

小羊羔不是性别类型，而是根据出生日期和成长阶段判断的年龄类别。

生命周期状态：

-   `active`：在养
-   `sold`：已出售
-   `deceased`：已死亡
-   `culled`：已淘汰

设计注意：

-   `sheep_code` 创建后不可修改。
-   不使用名称作为唯一标识。
-   出生日期允许为空。
-   羊只状态不包含怀孕和已生产。
-   怀孕和生产属于繁殖业务状态，应从繁殖记录中查询。

### 5.2 `sheep_photos` --- 羊只照片

一只羊允许有多张照片。

  字段              类型           约束       说明
  ----------------- -------------- ---------- ----------------
  `id`              UUID           PK         照片 ID
  `sheep_id`        UUID           FK         所属羊只
  `storage_key`     VARCHAR(500)   UNIQUE     文件存储标识
  `original_name`   VARCHAR(255)   NULL       原始文件名
  `mime_type`       VARCHAR(100)   NOT NULL   图片 MIME 类型
  `file_size`       BIGINT         NOT NULL   文件大小
  `is_current`      BOOLEAN        NOT NULL   是否当前照片
  `notes`           TEXT           NULL       照片说明
  `uploaded_at`     TIMESTAMPTZ    NOT NULL   上传时间

同一只羊只能有一张当前照片。建议使用 PostgreSQL 部分唯一索引：

``` sql
CREATE UNIQUE INDEX uq_sheep_current_photo
ON sheep_photos (sheep_id)
WHERE is_current = TRUE;
```

更新照片时：

1.  将旧照片的 `is_current` 设置为 `FALSE`。
2.  插入新照片。
3.  将新照片设置为 `TRUE`。
4.  在同一个事务中完成。

不要直接覆盖旧照片文件。

### 5.3 `breeding_records` --- 繁殖记录

这张表负责记录每次配种和怀孕情况。

  字段                    类型          约束           说明
  ----------------------- ------------- -------------- ----------------
  `id`                    UUID          PK             记录 ID
  `sheep_id`              UUID          FK, NOT NULL   母羊 ID
  `mating_date`           DATE          NOT NULL       配种日期
  `gestation_days`        SMALLINT      NOT NULL       妊娠期
  `calculated_due_date`   DATE          NOT NULL       系统计算预产期
  `due_date`              DATE          NOT NULL       当前有效预产期
  `due_date_adjusted`     BOOLEAN       NOT NULL       是否人工调整
  `confirmed_at`          TIMESTAMPTZ   NULL           确认怀孕时间
  `status`                VARCHAR(32)   NOT NULL       繁殖状态
  `notes`                 TEXT          NULL           备注
  `created_at`            TIMESTAMPTZ   NOT NULL       创建时间
  `updated_at`            TIMESTAMPTZ   NOT NULL       更新时间

状态：

  数据库值                 中文
  ------------------------ ------------
  `pending_confirmation`   待确认
  `confirmed`              已确认怀孕
  `not_pregnant`           未受孕
  `birthed`                已生产
  `cancelled`              已取消

预产期计算：

``` text
calculated_due_date = mating_date + gestation_days
due_date = calculated_due_date
```

如果用户手动修改预产期：

``` text
due_date_adjusted = TRUE
due_date = 用户指定日期
```

关键约束：

-   只有母羊可以创建繁殖记录。
-   `gestation_days` 必须大于 0。
-   默认妊娠期为 147 天。
-   未受孕和取消记录不再产生提醒。
-   已生产记录不再产生预产提醒。
-   不允许物理删除已经产生业务历史的繁殖记录。

同一母羊存在多条有效繁殖记录时，暂时不使用数据库唯一索引禁止，而是在业务层给出警告。是否允许同时存在多条有效记录，仍需业务确认。

### 5.4 `birth_records` --- 生产记录

每次生产对应一条记录。

  字段                   类型          约束         说明
  ---------------------- ------------- ------------ --------------
  `id`                   UUID          PK           生产记录 ID
  `breeding_record_id`   UUID          FK, UNIQUE   对应繁殖记录
  `sheep_id`             UUID          FK           生产母羊
  `actual_birth_date`    DATE          NOT NULL     实际生产日期
  `notes`                TEXT          NULL         生产备注
  `created_at`           TIMESTAMPTZ   NOT NULL     创建时间
  `updated_at`           TIMESTAMPTZ   NOT NULL     更新时间

使用
`breeding_record_id UNIQUE`，保证一条繁殖记录最多只能对应一条生产记录。

生产数量从 `birth_lambs` 明细统计，避免总数量与明细数量不一致。

### 5.5 `birth_lambs` --- 新生小羊明细

每一只出生的小羊对应一条记录。

  字段                类型          约束       说明
  ------------------- ------------- ---------- -----------------
  `id`                UUID          PK         明细 ID
  `birth_record_id`   UUID          FK         所属生产记录
  `lamb_sheep_id`     UUID          FK, NULL   存活小羊档案 ID
  `sex`               VARCHAR(16)   NOT NULL   性别
  `outcome`           VARCHAR(24)   NOT NULL   出生结果
  `notes`             TEXT          NULL       备注
  `created_at`        TIMESTAMPTZ   NOT NULL   创建时间

出生结果：

-   `live`：存活
-   `stillborn`：死胎

约束：

-   存活小羊必须关联独立羊只档案。
-   死胎不创建正常在养羊只档案。
-   同一羊只不能重复关联多个出生明细。
-   每条生产记录可以拥有多条小羊明细。

例如，一只母羊生产三只小羊：

  小羊   性别   结果   羊只档案
  ------ ------ ------ -----------
  1      公     存活   SHEEP-051
  2      母     存活   SHEEP-052
  3      母     死胎   无

系统可以计算：

``` text
总产羔数 = 3
存活数量 = 2
死亡数量 = 1
```

这里的死亡数量定义为死胎数量。出生后再死亡属于另一种生命周期事件，未来应单独扩展。

### 5.6 `sheep_status_history` --- 羊只状态历史

用于追踪羊只生命周期变化。

  字段                类型          说明
  ------------------- ------------- ----------
  `id`                UUID          主键
  `sheep_id`          UUID          羊只 ID
  `previous_status`   VARCHAR(20)   原状态
  `new_status`        VARCHAR(20)   新状态
  `changed_at`        TIMESTAMPTZ   变更时间
  `notes`             TEXT          变更原因

出售、死亡或淘汰时记录状态变化，不删除羊只档案。

### 5.7 `audit_logs` --- 操作审计

用于记录关键数据操作。

  字段            类型          说明
  --------------- ------------- --------------
  `id`            UUID          主键
  `user_id`       UUID          操作用户
  `action`        VARCHAR(50)   操作类型
  `entity_type`   VARCHAR(50)   数据实体类型
  `entity_id`     UUID          实体 ID
  `old_values`    JSONB         修改前数据
  `new_values`    JSONB         修改后数据
  `created_at`    TIMESTAMPTZ   操作时间

建议记录：

-   新增羊只。
-   修改羊只信息。
-   更新照片。
-   新增配种记录。
-   修改预产期。
-   确认怀孕。
-   登记生产。
-   修改生产记录。
-   羊只出售、死亡、淘汰。

审计记录不应允许普通业务操作随意修改。

### 5.8 `app_settings` --- 系统配置

用于管理全局业务参数。

  字段           类型           说明
  -------------- -------------- ----------------
  `key`          VARCHAR(100)   配置名称，主键
  `value`        JSONB          配置内容
  `updated_at`   TIMESTAMPTZ    修改时间

建议初始配置：

``` json
{
  "default_gestation_days": 147,
  "reminder_days_before": 5,
  "timezone": "Asia/Shanghai"
}
```

时区应在首次部署时配置，而不是强制写死。

### 5.9 `users` --- 用户认证

V1.0 虽然是单人使用，也建议独立设计用户表。

  字段              类型           说明
  ----------------- -------------- ------------
  `id`              UUID           主键
  `username`        VARCHAR(100)   登录用户名
  `password_hash`   TEXT           密码哈希
  `created_at`      TIMESTAMPTZ    创建时间
  `updated_at`      TIMESTAMPTZ    更新时间

不存储明文密码。

## 6. 数据库索引设计

考虑到当前羊群规模较小，索引不需要过度设计，但需要覆盖常用查询。

  ------------------------------------------------------------------------
  表                       索引                    目的
  ------------------------ ----------------------- -----------------------
  `sheep`                  UNIQUE(`sheep_code`)    编号查询

  `sheep`                  (`status`, `sex`)       羊群筛选

  `sheep`                  (`birth_date`)          年龄统计

  `sheep_photos`           (`sheep_id`,            照片历史
                           `uploaded_at` DESC)     

  `breeding_records`       (`sheep_id`,            繁殖历史
                           `mating_date` DESC)     

  `breeding_records`       (`status`, `due_date`)  预产提醒

  `birth_records`          (`sheep_id`,            生产历史
                           `actual_birth_date`     
                           DESC)                   

  `birth_lambs`            (`birth_record_id`)     查询一胎小羊

  `sheep_status_history`   (`sheep_id`,            状态历史
                           `changed_at` DESC)      

  `audit_logs`             (`entity_type`,         审计查询
                           `entity_id`,            
                           `created_at` DESC)      
  ------------------------------------------------------------------------

当前照片部分唯一索引：

``` sql
CREATE UNIQUE INDEX uq_sheep_current_photo
ON sheep_photos (sheep_id)
WHERE is_current = TRUE;
```

预产提醒查询：

``` sql
SELECT
    br.id,
    br.sheep_id,
    br.due_date,
    br.status
FROM breeding_records br
JOIN sheep s ON s.id = br.sheep_id
WHERE br.status IN (
    'pending_confirmation',
    'confirmed'
)
AND s.status = 'active'
AND br.due_date BETWEEN CURRENT_DATE
                    AND CURRENT_DATE + 5
ORDER BY br.due_date ASC;
```

逾期查询：

``` sql
SELECT
    br.id,
    br.sheep_id,
    br.due_date,
    br.status
FROM breeding_records br
JOIN sheep s ON s.id = br.sheep_id
WHERE br.status IN (
    'pending_confirmation',
    'confirmed'
)
AND s.status = 'active'
AND br.due_date < CURRENT_DATE
ORDER BY br.due_date ASC;
```

这里的未来预产窗口表示从今天起到未来五天，包括今天。提前提醒日期仍然是
`due_date - 5 days`。

## 7. 关键业务事务设计

### 7.1 新增羊只

``` text
BEGIN
  生成 sheep_code
  INSERT sheep
  INSERT sheep_photos（如果有照片）
COMMIT
```

如果照片上传失败，应避免产生错误的照片引用。图片文件上传与数据库事务不能天然原子化，建议使用临时文件和失败清理机制。

### 7.2 新增配种记录

``` text
BEGIN
  检查羊只是否存在
  检查羊只性别是否为 female
  检查羊只状态是否为 active
  计算预产期
  INSERT breeding_records
COMMIT
```

``` text
calculated_due_date = mating_date + gestation_days
due_date = calculated_due_date
status = pending_confirmation
```

### 7.3 确认怀孕

``` text
BEGIN
  查询繁殖记录
  检查当前状态是否为 pending_confirmation
  更新状态为 confirmed
  写入 confirmed_at
  写入 audit_logs
COMMIT
```

重复确认请求应安全处理，不能重复产生业务副作用。

### 7.4 登记生产

假设母羊生产两只存活小羊和一只死胎：

``` text
BEGIN

  1. 锁定对应繁殖记录
  2. 检查记录状态
  3. 检查是否已经生产
  4. 创建 birth_records
  5. 创建第一只小羊 sheep
  6. 创建第一只 birth_lambs
  7. 创建第二只小羊 sheep
  8. 创建第二只 birth_lambs
  9. 创建第三条 birth_lambs（死胎）
  10. 更新 breeding_records 为 birthed
  11. 写入审计记录

COMMIT
```

必须使用数据库事务。如果任意一步失败，所有数据库操作回滚。

建议使用：

``` sql
SELECT *
FROM breeding_records
WHERE id = $1
FOR UPDATE;
```

防止连续点击生产登记造成重复生产记录或重复创建小羊。

生产登记 API 还应支持幂等处理。

### 7.5 羊只淘汰

``` text
BEGIN
  查询羊只
  更新 sheep.status
  INSERT sheep_status_history
  INSERT audit_logs
COMMIT
```

出售、死亡、淘汰后，不删除照片、繁殖记录和生产记录，同时停止该羊的未来预产提醒。

## 8. 预产期与提醒数据设计

不建议专门创建一张 `reminders`
表来保存每一天的提醒。对于当前业务规模，预产提醒可以根据繁殖记录实时计算。

### 8.1 提醒日期

``` text
reminder_date = due_date - reminder_days_before
```

默认：

``` text
reminder_days_before = 5
```

### 8.2 三类展示数据

  类型       判断条件
  ---------- ----------------------------------
  今日预产   `due_date = 今天`
  未来预产   `今天 < due_date <= 今天 + 5 天`
  逾期       `due_date < 今天`

提前提醒可以单独计算：当天日期等于提醒日期时，进入提醒列表。

### 8.3 状态筛选

只有以下繁殖记录参与待产查询：

``` text
pending_confirmation
confirmed
```

同时要求羊只处于：

``` text
active
```

未受孕、已取消、已生产以及已经退出羊群的羊只不会产生错误提醒。

### 8.4 为什么不单独持久化提醒？

提醒是繁殖记录的派生信息。

如果用户修改预产期：

-   预产日历自动变化。
-   提醒日期自动变化。
-   不需要手动删除旧提醒。
-   不需要重新创建新提醒。

这样可以减少数据冗余和状态同步问题。

## 9. 辅助数据表：`due_date_history`

用于保存预产期调整历史。

  字段                   类型          说明
  ---------------------- ------------- -------------
  `id`                   UUID          主键
  `breeding_record_id`   UUID          繁殖记录 ID
  `old_due_date`         DATE          原预产期
  `new_due_date`         DATE          新预产期
  `reason`               TEXT          修改原因
  `changed_at`           TIMESTAMPTZ   修改时间
  `user_id`              UUID          操作用户

例如：

``` text
2027-04-27 → 2027-04-30
原因：根据实际观察调整
```

保留历史可以解释预产日期为什么发生变化。

## 10. 数据一致性与特殊情况

  场景               处理方式
  ------------------ --------------------------
  羊只没有照片       允许保存
  羊只没有出生日期   允许保存
  羊只没有名称       允许保存
  配种日期晚于今天   默认禁止，需要特殊确认
  预产期手动调整     保存调整历史
  同一母羊重复配种   警告，不直接禁止
  未受孕             停止提醒，保留记录
  母羊提前生产       记录实际生产日期
  母羊超过预产期     进入逾期列表
  羊只出售           保留全部历史
  羊只死亡           保留全部历史
  羊只淘汰           保留全部历史
  重复提交生产       拒绝重复创建
  存活小羊缺少性别   允许未知，后续补充
  死胎               记录明细，不建立在养档案

### 10.1 必须区分的三个状态概念

羊只状态：

``` text
active / sold / deceased / culled
```

繁殖状态：

``` text
pending_confirmation
confirmed
not_pregnant
birthed
cancelled
```

小羊出生结果：

``` text
live / stillborn
```

三种状态不能混用。

## 11. 数据备份设计

由于照片与数据库分开存储，备份必须同时考虑两部分。

建议备份：

1.  PostgreSQL 数据库。
2.  羊只原始照片。
3.  照片历史文件。
4.  应用配置。
5.  数据库迁移版本。

建议使用一致性备份策略：

-   数据库使用 PostgreSQL 原生备份工具。
-   图片目录单独备份。
-   备份文件加密。
-   定期验证恢复流程。
-   保留多个历史备份版本。

不能只备份数据库，否则照片文件丢失后，羊只档案会失去重要的识别资料。

## 12. 数据库迁移与开发顺序

建议按以下顺序建立数据库：

  阶段   内容
  ------ ------------------------
  01     `users`
  02     `sheep`
  03     `sheep_photos`
  04     `breeding_records`
  05     `birth_records`
  06     `birth_lambs`
  07     `sheep_status_history`
  08     `due_date_history`
  09     `audit_logs`
  10     `app_settings`

每个迁移都应包含：

-   建表。
-   外键。
-   唯一约束。
-   CHECK 约束。
-   必要索引。
-   回滚逻辑。

不要把所有数据库结构写进一个无法独立回滚的大型迁移文件。

## 13. 数据库设计验收标准

  测试项               预期结果
  -------------------- --------------------
  创建羊只             自动生成唯一编号
  创建公羊繁殖记录     拒绝操作
  创建母羊配种记录     自动计算预产期
  修改妊娠期           重新计算预产期
  手动修改预产期       保留调整历史
  确认怀孕             更新繁殖状态
  标记未受孕           不再参与提醒
  一只母羊多次繁殖     历史记录互不覆盖
  登记双羔             创建两个小羊档案
  登记死胎             不创建在养羊只档案
  重复登记生产         不产生重复记录
  羊只出售             历史记录仍然可查
  更新羊只照片         旧照片仍然存在
  删除或取消繁殖记录   不破坏历史关联
  数据库恢复           羊只和照片关联正常

## 14. 最终数据库结构

  业务域     数据表
  ---------- -------------------------------------------------
  羊只档案   `sheep`、`sheep_photos`、`sheep_status_history`
  繁殖业务   `breeding_records`、`due_date_history`
  生产业务   `birth_records`、`birth_lambs`
  系统管理   `users`、`audit_logs`、`app_settings`

合计 10 张表。

## 15. 待确认的业务规则

以下事项不会阻碍基础结构设计，但正式编码前建议确定：

1.  羊只是否允许不上传照片直接保存？
2.  小羊出生后是否允许先创建档案，照片以后补充？
3.  是否允许修改已经完成的生产记录？
4.  是否允许撤销生产登记，并恢复繁殖记录状态？
5.  是否允许同一母羊同时存在多条待确认配种记录？
6.  是否需要记录小羊出生后的死亡、出售等后续事件？

建议：

-   照片全部可选。
-   生产记录允许修正，但必须保留审计历史。
-   撤销生产必须使用受控事务。
-   重复有效繁殖记录先警告。
-   小羊后续生命周期直接复用 `sheep` 状态管理。

## 16. 最终架构建议

坚持以下原则：

**数据库负责保存事实，业务层负责计算状态，前端负责展示结果。**

例如：

-   配种日期是事实。
-   预产期是计算结果，也允许人工修正。
-   是否逾期由业务层根据当前日期判断。
-   是否怀孕由繁殖记录状态确定。
-   羊群统计通过数据库查询得到。
-   小羊出生通过事务创建。

不要把今日预产、未来预产、怀孕数量等统计结果重复存入羊只主表。

对于 V1.0，建议采用：

**单体应用 + PostgreSQL + 独立照片存储。**

当前不需要引入微服务、消息队列或复杂的数据仓库。
