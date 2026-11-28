# IPinfo Lite MMDB

通过 GitHub Actions 每天拉取 [IPinfo Lite](https://ipinfo.io/lite) 数据库, 生成精简版 MMDB, 并以日期版本发布.

## 发布文件

每个 [Release](https://github.com/Yeqingky/IPinfo_mmdb/releases) 包含两个文件:

| 文件 | 说明 |
| --- | --- |
| `ipinfo_lite.mmdb` | IPinfo 提供的原始 IPinfo Lite MMDB |
| `ipinfo_lite_slim.mmdb` | 精简版 MMDB, 记录仅包含 `start_ip`, `end_ip`, `country_code` |

精简版由 `cmd/build-slim` 生成. 它会合并相邻且国家代码相同的网段, 每条记录对应一个连续 IP 区间; 查询仍然按 IP 进行, 返回该 IP 所属区间的记录.

### 精简版字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `start_ip` | string | 连续 IP 区间的起始地址 |
| `end_ip` | string | 连续 IP 区间的结束地址 |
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
