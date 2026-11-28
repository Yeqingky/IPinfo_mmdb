# IPinfo Lite MMDB

通过 GitHub Actions 每天拉取 [IPinfo Lite](https://ipinfo.io/lite) 数据库, 生成精简版 MMDB, 并以日期版本发布.

## 发布文件

每个 [Release](https://github.com/Yeqingky/IPinfo_mmdb/releases) 包含两个文件:

| 文件 | 说明 |
| --- | --- |
| `ipinfo_lite.mmdb` | IPinfo 提供的原始 IPinfo Lite MMDB |
| `ipinfo_lite_slim.mmdb` | 精简版 MMDB, 记录仅包含 `country_code` |

精简版由 `cmd/build-slim` 生成, 保留原始库的全部 IP 网段, 删除 `country`, `continent`, `asn` 等无关字段. MMDB 查询树中的网段本身就是 IP 区间, 因此 `start_ip` 和 `end_ip` 不作为记录字段重复存储.

### 精简版字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `country_code` | string | ISO 3166-1 alpha-2 国家代码 |

## 版本与校验

- 发行版标签为 UTC 日期 `vYYYY.MM.DD`, 例如 `v2026.11.28`.
- Release 说明中记录原始 `ipinfo_lite.mmdb` 的 SHA-256:

  ```text
  SHA256: <hash>
  ```

- 工作流启动时先请求 `https://ipinfo.io/data/ipinfo_lite.mmdb/checksums`, 将返回的 SHA-256 与最新发行版记录比较. 一致时直接结束; 尚无发行版时继续首次发布; 同一天数据发生变化时更新当天发行版.

## 工作流

- 定时运行: 每天 16:30 UTC, 即 `30 16 * * *`.
- 手动运行: 在 Actions 页面触发 `workflow_dispatch`.
- 必需 Secret: `IPINFO_TOKEN`, 用于请求 IPinfo 数据与校验和接口.

## 数据来源

数据库来自 [IPinfo Lite](https://ipinfo.io/lite), 按 [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/) 发布. 使用时请注明数据来源:

```text
IP address data powered by IPinfo (https://ipinfo.io)
```
